// Package server serves the single-page Markdown reader and its data endpoints,
// and renders the static build. Markdown is rendered in the browser (marked.js)
// for the live reader; the static build renders it with internal/markdown.
package server

import (
	"bufio"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mostafa-re/mdserve/internal/ansi"
	"github.com/mostafa-re/mdserve/internal/markdown"
	"github.com/mostafa-re/mdserve/internal/web"
)

// faviconSVG is the mdserve mark, served at /favicon.svg and /favicon.ico so a
// browser's default favicon probe gets a 200 instead of a 404. (The in-page
// favicon is a theme-colored data-URI managed by the client.)
const faviconSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><rect width="32" height="32" rx="7" fill="#2f81f7"/><path d="M9 11h14M9 16h14M9 21h9" fill="none" stroke="#fff" stroke-width="2.4" stroke-linecap="round"/></svg>`

// Options configures a Server.
type Options struct {
	Dir        string   // directory of .md files
	DefaultDoc string   // rel path opened first when none is in the URL hash / history
	Reload     bool     // when true (serve), the page polls /api/poll for live-reload
	Exclude    []string // glob patterns of dirs/files to hide from serving and build
	Version    string   // build version string, substituted into the reader's footer
}

// Server serves the single-page Markdown reader and its data endpoints. Markdown
// is rendered in the browser (marked.js) from /raw; the file tree comes from
// /api/tree; change detection from /api/poll; vendor assets from /vendor/. No
// file is cached server-side — each request re-reads from disk.
type Server struct {
	docDir  string
	opts    Options
	exclude []string // validated, lowercased copy of opts.Exclude (empty dropped)
	page    string   // the live reader: web.PageHTML filled in, but for the nonce
	outRel  string   // lowercased relpath of a build output inside docDir, never read back
	warned  sync.Map // relpaths of unreadable symlinks already reported
}

// NewServer constructs a Server rooted at opts.Dir.
func NewServer(opts Options) (*Server, error) {
	if opts.DefaultDoc == "" {
		opts.DefaultDoc = "README.md"
	}
	abs, err := filepath.Abs(opts.Dir)
	if err != nil {
		return nil, fmt.Errorf("abs(%s): %w", opts.Dir, err)
	}
	if info, err := os.Stat(abs); err != nil {
		return nil, fmt.Errorf("stat %s: %w", abs, err)
	} else if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", abs)
	}
	var exclude []string
	for _, pat := range opts.Exclude {
		pat = strings.TrimSpace(pat)
		if pat == "" {
			continue
		}
		if _, err := path.Match(pat, "x"); err != nil {
			return nil, fmt.Errorf("invalid --exclude pattern %q: %w", pat, err)
		}
		// lowercase so matching is case-insensitive, matching how case-insensitive
		// filesystems (macOS/Windows) resolve the path — otherwise an excluded file
		// stays directly fetchable via a differently-cased URL (e.g. Secret/x.md).
		exclude = append(exclude, strings.ToLower(pat))
	}
	s := &Server{docDir: abs, opts: opts, exclude: exclude}
	s.page = s.fillPage(opts.Reload, "null", "/", "mdserve", "mdserve", "", []string{
		"marked.min.js", "marked-footnote.umd.js", "highlight.min.js", "mermaid.min.js", "katex.min.js", "auto-render.min.js",
	})
	return s, nil
}

// fillPage fills in web.PageHTML. doc is the JSON name of the doc a static page
// holds, with its HTML in body; the live reader has neither ("null"). root leads
// to the site root, and libs are the vendor scripts to load.
func (s *Server) fillPage(reload bool, doc, root, title, name, body string, libs []string) string {
	var tags strings.Builder
	for _, lib := range libs {
		fmt.Fprintf(&tags, "<script nonce=\"__NONCE__\" src=\"%svendor/%s\"></script>\n", root, lib)
	}
	page := strings.Replace(web.PageHTML, "__LIBS__", tags.String(), 1)
	if doc != "null" {
		page = strings.NewReplacer(
			"<style>\n"+web.ReaderCSS+"</style>", `<link rel="stylesheet" href="__ROOT__vendor/reader.css">`,
			"<script nonce=\"__NONCE__\">\n"+web.ReaderJS+"</script>", `<script nonce="__NONCE__" src="__ROOT__vendor/reader.js"></script>`,
			// The live reader sends its CSP as a header, which a file can't. A digest
			// of the doc is a safe nonce: a doc can't contain its own.
			`<meta charset="utf-8">`, `<meta charset="utf-8">`+"\n"+`<meta http-equiv="Content-Security-Policy" content="`+scriptPolicy("__NONCE__")+`">`,
		).Replace(page)
		sum := sha256.Sum256([]byte(doc + "\n" + body))
		page = strings.ReplaceAll(page, "__NONCE__", base64.RawURLEncoding.EncodeToString(sum[:]))
	}
	return strings.NewReplacer(
		"__RELOAD__", strconv.FormatBool(reload),
		"__DEFAULT__", jsonString(s.opts.DefaultDoc),
		"__VERSION__", html.EscapeString(s.opts.Version),
		"__DOC__", doc,
		"__ROOT__", root,
		"__TITLE__", html.EscapeString(title),
		"__NAME__", html.EscapeString(name),
		"__BODY__", body,
	).Replace(page)
}

func jsonString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// isExcluded reports whether a slash-separated path under docDir is off limits:
// hidden (any segment starting with "." — .env, .git), build output (_site, or
// the running build's own), or matching an --exclude pattern: either the full relpath, or (for slashless patterns) any
// single path segment — so "node_modules" prunes that dir and its whole subtree
// at any depth, "*.private.md" matches by filename, "drafts/*" by path. Matching
// is case-insensitive (patterns are lowercased in NewServer).
func (s *Server) isExcluded(rel string) bool {
	rel = strings.ToLower(path.Clean(rel))
	if rel == "." || rel == "/" {
		return false
	}
	segs := strings.Split(rel, "/")
	for _, seg := range segs {
		if strings.HasPrefix(seg, ".") || seg == "_site" {
			return true
		}
	}
	if s.outRel != "" && (rel == s.outRel || strings.HasPrefix(rel, s.outRel+"/")) {
		return true
	}
	for _, pat := range s.exclude {
		if ok, _ := path.Match(pat, rel); ok {
			return true
		}
		if !strings.Contains(pat, "/") {
			for _, seg := range segs {
				if ok, _ := path.Match(pat, seg); ok {
					return true
				}
			}
		}
	}
	return false
}

// ServeHTTP routes:
//
//	GET /                 → the reader shell (HTML)
//	GET /api/tree         → JSON folder tree {root, rootPath, tree:[...]}
//	GET /api/poll         → JSON {relpath: mtime} for live-reload
//	GET /api/search?q=    → JSON matches in the text of every doc
//	GET /raw?path=<rel>   → raw Markdown bytes (path-safe, .md only)
//	GET /vendor/<name>    → embedded vendor asset
//	GET /<path>           → reader for Markdown/directories, or a local asset
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch p := r.URL.Path; {
	case p == "/" || p == "/index.html":
		s.servePage(w, http.StatusOK)
	case p == "/favicon.svg" || p == "/favicon.ico":
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		_, _ = io.WriteString(w, faviconSVG)
	case p == "/api/tree":
		writeJSON(w, map[string]any{
			"root":     filepath.Base(s.docDir),
			"rootPath": s.docDir,
			"tree":     s.buildAPITree(s.docDir, ""),
		})
	case p == "/api/poll":
		writeJSON(w, s.flattenMtimes())
	case p == "/api/search":
		s.serveSearch(w, r)
	case p == "/raw":
		s.serveRaw(w, r)
	case p == "/file":
		s.serveFile(w, r)
	case strings.HasPrefix(p, "/vendor/") && web.IsVendor(strings.TrimPrefix(p, "/vendor/")):
		web.ServeVendor(w, r, strings.TrimPrefix(p, "/vendor/"))
	default:
		f, info, err := s.openPath(p)
		if err != nil {
			if strings.EqualFold(path.Ext(p), ".md") {
				s.servePage(w, http.StatusNotFound) // it explains, and offers the other docs
			} else {
				http.NotFound(w, r)
			}
			return
		}
		defer f.Close()
		if info.IsDir() || strings.EqualFold(path.Ext(p), ".md") {
			s.servePage(w, http.StatusOK)
		} else {
			serveAsset(w, r, f, info)
		}
	}
}

// scriptPolicy is a CSP that runs only the scripts carrying nonce: the page's own.
func scriptPolicy(nonce string) string {
	return "script-src 'nonce-" + nonce + "'; object-src 'none'; base-uri 'none'"
}

// servePage writes the reader shell. Its CSP lets only the shell's own scripts
// run, so JavaScript inside a Markdown file (raw HTML) stays inert: a doc from
// someone else's repo can't read the other docs.
func (s *Server) servePage(w http.ResponseWriter, status int) {
	nonce := rand.Text()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", scriptPolicy(nonce))
	w.WriteHeader(status)
	_, _ = io.WriteString(w, strings.ReplaceAll(s.page, "__NONCE__", nonce))
}

// serveAsset writes a non-Markdown file. Opened directly, an HTML or SVG file
// would run its scripts as the reader's origin, so it gets a sandbox of its own.
// Browsers refuse to show a sandboxed PDF, and a PDF can't script the page.
func serveAsset(w http.ResponseWriter, r *http.Request, f *os.File, info os.FileInfo) {
	if !strings.EqualFold(path.Ext(info.Name()), ".pdf") {
		w.Header().Set("Content-Security-Policy", "sandbox allow-scripts allow-popups allow-forms allow-modals allow-downloads")
	}
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

// serveRaw returns the raw Markdown for ?path=<rel>, resolved safely inside
// docDir.
func (s *Server) serveRaw(w http.ResponseWriter, r *http.Request) {
	rel := r.URL.Query().Get("path")
	if !strings.EqualFold(path.Ext(rel), ".md") {
		http.NotFound(w, r)
		return
	}
	f, info, err := s.openPath(rel)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	if info.IsDir() {
		http.NotFound(w, r)
		return
	}
	b, err := io.ReadAll(f)
	if err != nil {
		http.Error(w, "could not read file", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(b)
}

// serveFile serves any file referenced by a doc (images, etc.) from ?path=<rel>,
// resolved safely inside docDir — so ![](diagram.png), <img src="x.svg"> and
// links to local assets work. ServeContent handles content types and ranges
// using the already-opened file, without reopening a potentially changed symlink.
func (s *Server) serveFile(w http.ResponseWriter, r *http.Request) {
	f, info, err := s.openPath(r.URL.Query().Get("path"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	if info.IsDir() {
		http.NotFound(w, r)
		return
	}
	serveAsset(w, r, f, info)
}

// openPath confines reads to docDir, including symlinks and concurrent changes
// to them. Keep the opened descriptor through the read instead of checking an
// absolute path and reopening it later.
func (s *Server) openPath(rel string) (*os.File, os.FileInfo, error) {
	clean := path.Clean("/" + rel)[1:]
	if clean == "" {
		clean = "."
	}
	for p := clean; p != "."; p = path.Dir(p) {
		if s.isExcluded(p) {
			return nil, nil, fs.ErrNotExist
		}
	}
	name := filepath.FromSlash(clean)
	f, err := os.OpenInRoot(s.docDir, name)
	if err != nil {
		// os.Root refuses every absolute symlink, even one pointing back inside
		// the root. Resolve it and retry; the retry is still confined to the root.
		root, rootErr := filepath.EvalSymlinks(s.docDir)
		target, targetErr := filepath.EvalSymlinks(filepath.Join(s.docDir, name))
		if rootErr != nil || targetErr != nil {
			return nil, nil, err
		}
		if name, err = filepath.Rel(root, target); err != nil {
			return nil, nil, err
		}
		if f, err = os.OpenInRoot(s.docDir, name); err != nil {
			return nil, nil, err
		}
	}
	info, err := f.Stat()
	if err != nil || (!info.IsDir() && !info.Mode().IsRegular()) {
		f.Close()
		return nil, nil, fs.ErrNotExist
	}
	return f, info, nil
}

// fileInfo stats a directory entry, following a symlink to its target. It
// reports false for a symlink that can't be served (it leaves docDir, dangles,
// or points at a directory), noting each one once on stderr.
func (s *Server) fileInfo(d fs.DirEntry, rel string) (fs.FileInfo, bool) {
	if d.Type()&fs.ModeSymlink == 0 {
		info, err := d.Info()
		return info, err == nil
	}
	f, info, err := s.openPath(rel)
	if err == nil {
		defer f.Close()
		if !info.IsDir() {
			return info, true
		}
	}
	if _, seen := s.warned.LoadOrStore(rel, true); !seen {
		fmt.Fprintf(os.Stderr, "mdserve: skipping symlink %s (target is missing, a directory, or outside %s)\n", rel, s.docDir)
	}
	return nil, false
}

// apiNode is one entry in the /api/tree JSON: a directory (with Children) or a
// .md leaf (with Mtime). Shapes match the reader's client expectations.
type apiNode struct {
	Type     string    `json:"type"`
	Name     string    `json:"name"`
	Relpath  string    `json:"relpath"`
	Mtime    float64   `json:"mtime,omitempty"`
	Children []apiNode `json:"children,omitempty"`
}

// buildAPITree builds a recursive .md tree under absDir: directories first
// (pruned when they contain no markdown), then files, each group sorted
// case-insensitively. Paths that isExcluded rejects are skipped.
func (s *Server) buildAPITree(absDir, rel string) []apiNode {
	entries, err := os.ReadDir(absDir)
	if err != nil {
		return []apiNode{}
	}
	var dirs, files []os.DirEntry
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e)
		} else if strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			files = append(files, e)
		}
	}
	byNameFold := func(s []os.DirEntry) {
		sort.Slice(s, func(i, j int) bool {
			return strings.ToLower(s[i].Name()) < strings.ToLower(s[j].Name())
		})
	}
	byNameFold(dirs)
	byNameFold(files)

	out := []apiNode{}
	for _, d := range dirs {
		childRel := relJoin(rel, d.Name())
		if s.isExcluded(childRel) {
			continue
		}
		if ch := s.buildAPITree(filepath.Join(absDir, d.Name()), childRel); len(ch) > 0 {
			out = append(out, apiNode{Type: "dir", Name: d.Name(), Relpath: childRel, Children: ch})
		}
	}
	for _, f := range files {
		fileRel := relJoin(rel, f.Name())
		if s.isExcluded(fileRel) {
			continue
		}
		info, ok := s.fileInfo(f, fileRel)
		if !ok {
			continue
		}
		mt := float64(info.ModTime().UnixNano()) / 1e9
		out = append(out, apiNode{Type: "file", Name: f.Name(), Relpath: fileRel, Mtime: mt})
	}
	return out
}

// Dir returns the absolute root directory the server is serving.
func (s *Server) Dir() string { return s.docDir }

// Stats counts the .md files served and the distinct directories that contain
// them (including the root) — reported at startup.
func (s *Server) Stats() (files, dirs int) {
	m := s.flattenMtimes()
	files = len(m)
	seen := map[string]struct{}{".": {}}
	for rel := range m {
		for d := path.Dir(rel); d != "." && d != "/" && d != ""; d = path.Dir(d) {
			seen[d] = struct{}{}
		}
	}
	return files, len(seen)
}

func relJoin(rel, name string) string {
	if rel == "" {
		return name
	}
	return rel + "/" + name
}

// extractTitle returns the first H1, or "" if the file doesn't lead with one.
func extractTitle(src []byte) string {
	scanner := bufio.NewScanner(strings.NewReader(string(src)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "# "))
		}
	}
	return ""
}

// BuildStatic renders each .md under docDir into the reader page under
// outDir, and copies the embedded vendor bundle alongside, so the result is a
// fully-offline static site. Used by `mdserve build`.
func (s *Server) BuildStatic(outDir string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	if err := s.setOutput(outDir); err != nil {
		return err
	}
	if err := s.copyAssets(outDir); err != nil {
		return err
	}
	// after the docs' own files, so that none of them can replace a script
	if err := web.CopyVendor(outDir); err != nil {
		return err
	}
	name := filepath.Base(s.docDir)
	tree := s.buildAPITree(s.docDir, "")
	entries := s.flattenMtimes()
	rels := make([]string, 0, len(entries))
	for rel := range entries {
		rels = append(rels, rel)
	}
	sort.Strings(rels)
	texts := map[string]string{}
	for _, rel := range rels {
		raw, err := s.readDoc(rel)
		if err != nil {
			return err
		}
		title := extractTitle(raw)
		if title == "" {
			title = path.Base(rel)
		}
		depth := strings.Count(rel, "/")
		root := strings.Repeat("../", depth)
		body := s.rewriteLinks(inert(string(markdown.Render(raw))), rel, tree)
		texts[rel] = plainText(body)
		page := s.fillPage(false, jsonString(rel), root, title+" — "+name, name, body, libsFor(body))
		outPath := filepath.Join(outDir, filepath.FromSlash(rel)+".html")
		if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(outPath, []byte(page), 0o644); err != nil {
			return err
		}
	}
	// All pages share the rest. The tree and the search text are scripts, not JSON,
	// because a page opened from disk can't fetch.
	vendor := filepath.Join(outDir, "vendor")
	css := strings.ReplaceAll(web.ReaderCSS, "__ROOT__vendor/", "")
	if err := os.WriteFile(filepath.Join(vendor, "reader.css"), []byte(css), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(vendor, "reader.js"), []byte(web.ReaderJS), 0o644); err != nil {
		return err
	}
	if err := writeScript(vendor, "nav.js", "MDNAV", map[string]any{"root": name, "tree": withoutMtimes(tree)}); err != nil {
		return err
	}
	if err := writeScript(vendor, "search.js", "MDTEXT", texts); err != nil {
		return err
	}
	return s.writeIndex(outDir, tree)
}

var (
	reFrame = regexp.MustCompile(`(?i)<(/?)iframe\b`)
	reMeta  = regexp.MustCompile(`(?i)<meta\b`)
)

// inert renames the tags that act without a script, which the CSP can't stop: a
// frame loads a page, and a meta refresh leaves this one. The reader does the same
// for a live doc, and opens the frames it can sandbox (openFrame in internal/web).
func inert(body string) string {
	// <wbr> shows nothing and, like <meta>, takes no closing tag
	return reMeta.ReplaceAllString(reFrame.ReplaceAllString(body, "<${1}doc-iframe"), "<wbr")
}

// libsFor lists the scripts a static page needs, so that a plain one doesn't
// load megabytes of Mermaid.
func libsFor(body string) []string {
	libs := []string{"nav.js"}
	if strings.Contains(body, "<pre>") {
		libs = append(libs, "highlight.min.js")
	}
	if strings.Contains(body, "language-mermaid") {
		libs = append(libs, "mermaid.min.js")
	}
	if strings.Contains(body, "$") || strings.Contains(body, `\(`) || strings.Contains(body, `\[`) {
		libs = append(libs, "katex.min.js", "auto-render.min.js")
	}
	return libs
}

var (
	reNotText = regexp.MustCompile(`(?is)<!--.*?(?:-->|$)|<script\b.*?</script\s*>|<style\b.*?</style\s*>|<[^>]*>`)
	reBlanks  = regexp.MustCompile(`\s*\n\s*`)
)

// plainText is the text a reader sees in a rendered doc. Search uses it rather
// than the Markdown source, whose comments are not meant for publishing.
func plainText(body string) string {
	text := html.UnescapeString(reNotText.ReplaceAllString(body, ""))
	return strings.TrimSpace(reBlanks.ReplaceAllString(text, "\n"))
}

// writeScript writes a script that sets window.<name> to v.
func writeScript(dir, file, name string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, file), []byte("window."+name+"="+string(b)+";\n"), 0o644)
}

// withoutMtimes copies tree without file times, so rebuilding the same docs
// gives the same site.
func withoutMtimes(tree []apiNode) []apiNode {
	out := slices.Clone(tree)
	for i := range out {
		out[i].Mtime = 0
		out[i].Children = withoutMtimes(out[i].Children)
	}
	return out
}

// setOutput records where a build writes, so the build never reads its own
// output back. The docs directory itself is refused: copying an asset onto
// itself would empty it.
func (s *Server) setOutput(outDir string) error {
	docs, err := filepath.EvalSymlinks(s.docDir)
	if err != nil {
		return err
	}
	out, err := filepath.Abs(outDir)
	if err != nil {
		return err
	}
	if out, err = filepath.EvalSymlinks(out); err != nil {
		return err
	}
	docsInfo, err := os.Stat(docs)
	if err != nil {
		return err
	}
	outInfo, err := os.Stat(out)
	if err != nil {
		return err
	}
	if os.SameFile(docsInfo, outInfo) {
		return fmt.Errorf("output directory %s is the docs directory; choose another", outDir)
	}
	s.outRel = ""
	if rel, err := filepath.Rel(docs, out); err == nil && filepath.IsLocal(rel) {
		s.outRel = strings.ToLower(filepath.ToSlash(rel))
	}
	return nil
}

// writeIndex makes the site root open the default doc (or the landing doc when
// that is missing). It redirects rather than copies, so the doc's relative links
// keep working. An index.html of the docs' own wins.
func (s *Server) writeIndex(outDir string, tree []apiNode) error {
	if f, _, err := s.openPath("index.html"); err == nil {
		return f.Close()
	}
	doc := docFor(tree, path.Clean("/" + s.opts.DefaultDoc)[1:])
	if doc == "" {
		doc = landing(tree)
	}
	if doc == "" {
		return nil
	}
	to := html.EscapeString(relURL("", doc+".html", ""))
	page := `<!doctype html><meta charset="utf-8"><title>mdserve</title>` +
		`<meta http-equiv="refresh" content="0; url=` + to + `"><a href="` + to + `">Open the docs</a>` + "\n"
	return os.WriteFile(filepath.Join(outDir, "index.html"), []byte(page), 0o644)
}

// copyAssets mirrors every non-Markdown file under docDir into outDir (same
// relative paths), so images and other assets referenced by the docs resolve in
// the static site. Paths that isExcluded rejects, and symlinks that can't be
// served, are skipped.
func (s *Server) copyAssets(outDir string) error {
	return filepath.WalkDir(s.docDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(s.docDir, p)
		if err != nil {
			return err
		}
		slashRel := filepath.ToSlash(rel)
		if d.IsDir() {
			if s.isExcluded(slashRel) {
				return fs.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			return nil
		}
		if s.isExcluded(slashRel) {
			return nil
		}
		if _, ok := s.fileInfo(d, slashRel); !ok {
			return nil
		}
		dst := filepath.Join(outDir, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		return s.copyFile(slashRel, dst)
	})
}

func (s *Server) copyFile(src, dst string) (err error) {
	in, _, err := s.openPath(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := out.Close(); err == nil {
			err = cerr
		}
	}()
	_, err = io.Copy(out, in)
	return err
}

// statusWriter records the response status code for request logging.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

func statusColor(c int) string {
	switch {
	case c >= 500:
		return "31" // red
	case c >= 400:
		return "33" // yellow
	case c >= 300:
		return "36" // cyan
	default:
		return "32" // green
	}
}

func durColor(d time.Duration) string {
	switch {
	case d < time.Millisecond:
		return "90" // gray (fast)
	case d < 25*time.Millisecond:
		return "32" // green
	case d < 150*time.Millisecond:
		return "33" // yellow
	default:
		return "31" // red
	}
}

// logRequests prints one aligned, colorized line per request — like a structured
// access logger:
//
//	15:04:05.000  200  GET   1.204ms  /raw?path=README.md
//
// Columns: time (gray), status (by class), method (gray), duration (by speed),
// path. The 2s poll and the static vendor assets are skipped so the log stays a
// readable record of page / doc / API views.
func LogRequests(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/poll" || strings.HasPrefix(r.URL.Path, "/vendor/") {
			h.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w}
		h.ServeHTTP(sw, r)
		if sw.status == 0 {
			sw.status = http.StatusOK
		}
		dur := time.Since(start).Round(time.Microsecond)
		target := r.URL.Path
		if r.URL.RawQuery != "" {
			target += "?" + r.URL.RawQuery
		}
		fmt.Printf("%s  %s  %s  %s  %s\n",
			ansi.Paint("90", start.Format("15:04:05.000")),
			ansi.Paint(statusColor(sw.status), fmt.Sprintf("%3d", sw.status)),
			ansi.Paint("90", fmt.Sprintf("%-4s", r.Method)),
			ansi.Paint(durColor(dur), fmt.Sprintf("%10s", dur.String())),
			target,
		)
	})
}
