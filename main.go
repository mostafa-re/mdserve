// Command mdserve serves a directory of Markdown files as browsable HTML, or
// renders them to a static site: free-port fallback, browser auto-open, and
// live-reload on save. Zero third-party dependencies — pure standard library,
// with a small built-in Markdown renderer (internal/markdown) for the static
// build.
package main

import (
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/mostafa-re/mdserve/internal/ansi"
	"github.com/mostafa-re/mdserve/internal/server"
)

// pseudoVersion matches Go's synthetic module pseudo-versions, whose tail is a
// 14-digit UTC timestamp and a 12-hex commit (e.g. v0.3.1-0.20260612135040-deaa63af60d0).
var pseudoVersion = regexp.MustCompile(`[0-9]{14}-[0-9a-f]{12}`)

const usage = `mdserve — serve a directory of Markdown as browsable HTML.

usage:
  mdserve [flags] [path]    serve a folder, or open one .md file in its folder
  mdserve serve [flags]     start a live server (default if no command given)
  mdserve build [flags]     render to a static HTML tree and exit
  mdserve check [flags]     report broken links between docs; exit 1 if any
  mdserve update [--check]  replace this binary with the latest release
  mdserve version           print the version (release tag, or dev+<commit>)

serve flags:
  --dir string          directory of .md files (default ".", the current dir)
  --addr string         listen address; falls back to a free port if taken (default "127.0.0.1:8080")
  --default-doc string  doc opened first (default "README.md")
  --exclude glob        hide dirs/files matching a glob (repeatable, comma-separated)
  --allow-host name     also answer to this host name, e.g. behind a proxy (repeatable)
  --open                open the default browser at the served URL
  --no-reload           disable live-reload polling
  --no-update-check     don't check GitHub for a newer release on launch
  --no-cdn              deprecated: vendor assets are always embedded (no-op)

build flags:
  --dir string          directory of .md files (default ".", the current dir)
  --out string          output directory (required)
  --default-doc string  index doc (default "README.md")
  --exclude glob        skip dirs/files matching a glob (repeatable, comma-separated)
  --no-cdn              deprecated: vendor assets are always embedded (no-op)

check flags:
  --dir string          directory of .md files (default ".", the current dir)
  --exclude glob        skip dirs/files matching a glob (repeatable, comma-separated)

The update check (serve) skips dev builds, caches its result ~24h, fails
silently, and can be disabled with --no-update-check or MDSERVE_NO_UPDATE_CHECK.
`

// version is the release tag, injected via -ldflags -X main.version=<tag> by the
// release workflow. Local builds leave it "dev"; versionString then derives a
// dev+<commit> string from Go's embedded VCS stamp.
var version = "dev"

// repoSlug is the GitHub owner/repo used by `mdserve update` and install.sh.
const repoSlug = "mostafa-re/mdserve"

// versionString reports the build version: the release tag baked in via -ldflags,
// else the module version from `go install <pkg>@vX`, else "dev+<short-commit>"
// from the embedded VCS stamp (with -dirty when the tree was modified).
func versionString() string {
	if version != "dev" && version != "" {
		return version
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	// A clean release tag from `go install <pkg>@vX.Y.Z`. Ignore Go's synthetic
	// pseudo-versions (vX.Y.Z-0.<timestamp>-<commit>) — for those the user wants
	// the dev+<commit> form below, not the noisy pseudo-version.
	if v := info.Main.Version; v != "" && v != "(devel)" && !pseudoVersion.MatchString(v) {
		return v
	}
	var rev, modified string
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			modified = s.Value
		}
	}
	if rev == "" {
		return "dev"
	}
	if len(rev) > 12 {
		rev = rev[:12]
	}
	v := "dev+" + rev
	if modified == "true" {
		v += "-dirty"
	}
	return v
}

// defaultAddr binds loopback, not the wildcard ":8080". A wildcard bind succeeds
// even when another process already holds 127.0.0.1:8080, which would shadow the
// advertised http://127.0.0.1:8080/ URL with that other process's responses; a
// loopback bind instead fails with EADDRINUSE so listen() falls back to a free
// port. Loopback also keeps a local docs server off the LAN.
const defaultAddr = "127.0.0.1:8080"

// defaultDir is the current working directory: a bare `mdserve` (no flags)
// serves whatever repo you're standing in, instead of assuming a ./docs subdir.
const defaultDir = "."

// banner is printed once at serve start.
const banner = `
  ┌────────────────────────────────────────┐
  │   mdserve · browse markdown as html    │
  └────────────────────────────────────────┘`

func main() {
	args := os.Args[1:]
	cmd := "serve"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		cmd, args = args[0], args[1:]
	}
	switch cmd {
	case "serve":
		runServe(args)
	case "build":
		runBuild(args)
	case "check":
		runCheck(args)
	case "update", "self-update", "upgrade":
		runUpdate(args)
	case "version", "--version", "-v":
		line := "mdserve " + versionString()
		if ind := updateIndicator(os.Getenv("MDSERVE_NO_UPDATE_CHECK") == ""); ind != "" {
			line += "   " + ind
		}
		fmt.Println(line)
	case "help", "-h", "--help":
		fmt.Print(usage)
	default:
		// mdserve notes.md, mdserve docs/ — a mistyped .md path gets a file error
		if _, err := os.Stat(cmd); err == nil || strings.EqualFold(filepath.Ext(cmd), ".md") {
			runServe(os.Args[1:])
			return
		}
		fmt.Fprintln(os.Stderr, "mdserve: unknown command:", cmd)
		fmt.Print(usage)
		os.Exit(2)
	}
}

// stringList is a flag.Value collecting --exclude: repeatable and
// comma-separated, so --exclude a --exclude b,c yields [a b c].
type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }
func (s *stringList) Set(v string) error {
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			*s = append(*s, p)
		}
	}
	return nil
}

// parseWithPath parses flags around one optional path argument, which may come
// before, between, or after them.
func parseWithPath(fs *flag.FlagSet, args []string) (target string, err error) {
	if err := fs.Parse(args); err != nil {
		return "", err
	}
	if fs.NArg() > 0 {
		target = fs.Arg(0)
		if err := fs.Parse(fs.Args()[1:]); err != nil {
			return "", err
		}
	}
	if fs.NArg() > 0 {
		return "", fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	return target, nil
}

// pathTarget turns a path argument into the folder to serve and, for a file, the
// doc to open in it.
func pathTarget(p string) (dir, doc string, err error) {
	info, err := os.Stat(p)
	if err != nil {
		return "", "", err
	}
	if info.IsDir() {
		return p, "", nil
	}
	real, err := filepath.EvalSymlinks(p)
	if err != nil {
		return "", "", err
	}
	dir, doc = filepath.Split(real)
	switch {
	case !strings.EqualFold(filepath.Ext(doc), ".md"):
		return "", "", fmt.Errorf("%s is not a folder or a .md file", p)
	case strings.HasPrefix(doc, "."):
		return "", "", fmt.Errorf("%s is a hidden file, which mdserve never serves", p)
	}
	return filepath.Clean(dir), doc, nil
}

// runCheck prints broken links, one per line as file:line, and exits 1 if there
// are any, so it can gate CI.
func runCheck(args []string) {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	dir := fs.String("dir", defaultDir, "directory of .md files")
	var exclude stringList
	fs.Var(&exclude, "exclude", "glob(s) to skip (repeatable, comma-separated)")
	target, err := parseWithPath(fs, args)
	if err != nil {
		fatal(err)
	}
	if target != "" {
		*dir = target
	}
	srv, err := server.NewServer(server.Options{Dir: *dir, Exclude: exclude})
	if err != nil {
		fatal(err)
	}
	broken, docs, err := srv.CheckLinks()
	if err != nil {
		fatal(err)
	}
	for _, b := range broken {
		fmt.Println(b)
	}
	if len(broken) > 0 {
		fatal(fmt.Errorf("%s in %s", pl(len(broken), "broken link", "broken links"), pl(docs, "doc", "docs")))
	}
	fmt.Printf("mdserve: no broken links in %s\n", pl(docs, "doc", "docs"))
}

func runServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	dir := fs.String("dir", defaultDir, "directory of .md files")
	addr := fs.String("addr", defaultAddr, "listen address (free-port fallback if taken)")
	defDoc := fs.String("default-doc", "README.md", "doc opened at /")
	var exclude stringList
	fs.Var(&exclude, "exclude", "glob(s) to hide from serving (repeatable, comma-separated)")
	var allowHost stringList
	fs.Var(&allowHost, "allow-host", "extra host name(s) to answer to (repeatable, comma-separated)")
	open := fs.Bool("open", false, "open the browser")
	noReload := fs.Bool("no-reload", false, "disable live-reload polling")
	noUpdate := fs.Bool("no-update-check", false, "don't check GitHub for a newer release on launch")
	noCDN := fs.Bool("no-cdn", false, "deprecated: vendor assets are always embedded (no-op)")
	target, err := parseWithPath(fs, args)
	if err != nil {
		fatal(err)
	}
	_ = noCDN
	doc := "" // doc named on the command line
	if target != "" {
		if *dir != defaultDir {
			fatal(fmt.Errorf("give either a path or --dir, not both"))
		}
		if *dir, doc, err = pathTarget(target); err != nil {
			fatal(err)
		}
	}

	updateCheck := !*noUpdate && os.Getenv("MDSERVE_NO_UPDATE_CHECK") == ""
	srv, err := server.NewServer(server.Options{Dir: *dir, DefaultDoc: *defDoc, Reload: !*noReload, Exclude: exclude, Version: versionString()})
	if err != nil {
		fatal(err)
	}
	ln, shown, err := listen(*addr)
	if err != nil {
		fatal(err)
	}
	// the doc goes in the URL: the page at / reopens whatever was read last
	home := url.URL{Scheme: "http", Host: shown, Path: "/" + doc}
	files, dirs := srv.Stats()
	fmt.Println(banner)
	// indicator sits inline after the version; cached ~24h, ≤5s on a cold check
	if ind := updateIndicator(updateCheck); ind != "" {
		fmt.Printf("  %s   %s\n", versionString(), ind)
	} else {
		fmt.Printf("  %s\n", versionString())
	}
	fmt.Printf("  %s\n", srv.Dir())
	fmt.Printf("  %s · %s\n\n", pl(files, "markdown file", "markdown files"), pl(dirs, "directory", "directories"))
	fmt.Printf("  ➜  %s\n", home.String())
	fmt.Printf("  %s\n\n", ansi.Paint("90", "Ctrl+C to stop"))
	if *open {
		openBrowser(home.String())
	}
	var handler http.Handler = srv
	if ln.Addr().(*net.TCPAddr).IP.IsLoopback() {
		handler = server.GuardHost(srv, allowHost)
	}
	httpSrv := &http.Server{Handler: server.LogRequests(handler)} //nolint:gosec // local dev server
	if err := httpSrv.Serve(ln); err != nil && err != http.ErrServerClosed {
		fatal(err)
	}
}

func runBuild(args []string) {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	dir := fs.String("dir", defaultDir, "directory of .md files")
	out := fs.String("out", "", "output directory (required)")
	defDoc := fs.String("default-doc", "README.md", "index doc")
	var exclude stringList
	fs.Var(&exclude, "exclude", "glob(s) to skip from the build (repeatable, comma-separated)")
	noCDN := fs.Bool("no-cdn", false, "deprecated: vendor assets are always embedded (no-op)")
	_ = fs.Parse(args)
	_ = noCDN
	if *out == "" {
		fatal(fmt.Errorf("build requires --out"))
	}
	srv, err := server.NewServer(server.Options{Dir: *dir, DefaultDoc: *defDoc, Exclude: exclude, Version: versionString()})
	if err != nil {
		fatal(err)
	}
	if err := srv.BuildStatic(*out); err != nil {
		fatal(err)
	}
	fmt.Printf("mdserve: rendered %s -> %s\n", *dir, *out)
}

// listen binds addr; if its port is already in use, it retries on an
// OS-assigned free port (:0), preserving the host part. net.Listen on :0 is the
// race-free way to grab a guaranteed-free port — never scan a range.
func listen(addr string) (net.Listener, string, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		host, _, splitErr := net.SplitHostPort(addr)
		if splitErr != nil {
			host = ""
		}
		ln, err = net.Listen("tcp", net.JoinHostPort(host, "0"))
		if err != nil {
			return nil, "", err
		}
		// the requested port was busy — fall back to a free one, quietly.
	}
	return ln, displayAddr(ln), nil
}

// displayAddr renders a listener's address with an unspecified host (0.0.0.0/::)
// shown as 127.0.0.1 so the printed URL is clickable.
func displayAddr(ln net.Listener) string {
	a := ln.Addr().(*net.TCPAddr)
	host := a.IP.String()
	if a.IP.IsUnspecified() {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, strconv.Itoa(a.Port))
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "mdserve:", err)
	os.Exit(1)
}

// pl renders a count with a singular/plural noun: pl(1,"file","files") → "1 file".
func pl(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
