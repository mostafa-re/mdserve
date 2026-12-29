package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func read(t *testing.T, elem ...string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(elem...))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func exists(elem ...string) bool {
	_, err := os.Lstat(filepath.Join(elem...))
	return err == nil
}

// --- hidden files ---------------------------------------------------------

func hiddenTree(t *testing.T) (*Server, string) {
	t.Helper()
	srv, dir := newTestServer(t)
	mustWrite(t, filepath.Join(dir, ".env"), "SECRET=1")
	mustWrite(t, filepath.Join(dir, ".git", "config"), "secret")
	mustWrite(t, filepath.Join(dir, "guide", ".draft.md"), "# Draft")
	return srv, dir
}

func TestHiddenFilesNotServed(t *testing.T) {
	srv, _ := hiddenTree(t)
	for _, target := range []string{
		"/.env", "/file?path=.env", "/.git/config", "/file?path=.git/config",
		"/.git/", "/raw?path=guide/.draft.md", "/guide/.draft.md",
	} {
		if rec := get(t, srv, target); rec.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404", target, rec.Code)
		}
	}
	for _, target := range []string{"/api/tree", "/api/poll"} {
		if body := get(t, srv, target).Body.String(); strings.Contains(body, "draft") {
			t.Errorf("%s lists a hidden file: %s", target, body)
		}
	}
}

func TestBuildSkipsHiddenFiles(t *testing.T) {
	srv, _ := hiddenTree(t)
	out := t.TempDir()
	if err := srv.BuildStatic(out); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{".env", ".git", "guide/.draft.md.html"} {
		if exists(out, name) {
			t.Errorf("build published hidden %s", name)
		}
	}
}

// Only names below the root count: a root that is itself hidden still works.
func TestHiddenRootServed(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".notes")
	mustWrite(t, filepath.Join(dir, "a.md"), "# A")
	srv, err := NewServer(Options{Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if body := get(t, srv, "/api/poll").Body.String(); !strings.Contains(body, "a.md") {
		t.Errorf("poll lost the docs of a hidden root: %s", body)
	}
}

// --- static build ---------------------------------------------------------

func TestBuildRewritesDocLinks(t *testing.T) {
	srv, dir := newTestServer(t)
	mustWrite(t, filepath.Join(dir, "pic.png"), "x")
	mustWrite(t, filepath.Join(dir, "guide", "a b.md"), "# AB")
	mustWrite(t, filepath.Join(dir, "guide", "links.md"), strings.Join([]string{
		"[sib](intro.md)", "[frag](intro.md#x)", "[up](../README.md)", "[rooted](/README.md)",
		"[space](a%20b.md)", "[dir](../guide/)", "[home](/)", "![img](/pic.png)", "![rel](../pic.png)",
		"[ext](https://example.com/x.md)", "[gone](nope.md)", "[here](#x)", `<a href="intro.md">raw</a>`,
		"`<a href=\"intro.md\">`",
	}, "\n\n"))
	out := t.TempDir()
	if err := srv.BuildStatic(out); err != nil {
		t.Fatal(err)
	}
	got := read(t, out, "guide", "links.md.html")
	for _, want := range []string{
		`<a href="../guide/intro.md.html">sib</a>`,
		`<a href="../guide/intro.md.html#x">frag</a>`,
		`<a href="../README.md.html">up</a>`,
		`<a href="../README.md.html">rooted</a>`,
		`<a href="../guide/a%20b.md.html">space</a>`,
		`<a href="../README.md.html">home</a>`,
		`<img src="../pic.png" alt="img">`,
		`<img src="../pic.png" alt="rel">`,
		`<a href="https://example.com/x.md" target="_blank" rel="noopener">ext</a>`,
		`<a href="nope.md" target="_blank" rel="noopener">gone</a>`,
		`<a href="#x">here</a>`,
		`<a href="../guide/intro.md.html">raw</a>`,
		`<code>&lt;a href="intro.md"&gt;</code>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s", want)
		}
	}
	// a directory opens its landing doc: no README or index here, so the first
	if want := `<a href="../guide/a%20b.md.html">dir</a>`; !strings.Contains(got, want) {
		t.Errorf("missing %s", want)
	}
	if t.Failed() {
		t.Log(got[strings.Index(got, "<main"):])
	}
}

func TestBuildIndex(t *testing.T) {
	for name, c := range map[string]struct{ def, files, want string }{
		"default doc":   {"guide/b.md", "README.md guide/b.md", `url=guide/b.md.html"`},
		"missing":       {"nope.md", "README.md guide/b.md", `url=README.md.html"`},
		"no readme":     {"README.md", "guide/b c.md", `url=guide/b%20c.md.html"`},
		"own index":     {"README.md", "README.md index.html", "own content"},
		"default empty": {"", "README.md", `url=README.md.html"`},
	} {
		t.Run(name, func(t *testing.T) {
			dir, out := t.TempDir(), t.TempDir()
			for _, f := range strings.Split(strings.Replace(c.files, "b c.md", "b\x00c.md", 1), " ") {
				mustWrite(t, filepath.Join(dir, strings.Replace(f, "\x00", " ", 1)), "own content")
			}
			srv, err := NewServer(Options{Dir: dir, DefaultDoc: c.def})
			if err != nil {
				t.Fatal(err)
			}
			if err := srv.BuildStatic(out); err != nil {
				t.Fatal(err)
			}
			if got := read(t, out, "index.html"); !strings.Contains(got, c.want) {
				t.Errorf("index.html = %s, want %s", got, c.want)
			}
		})
	}
}

func TestBuildInsideDocsDoesNotNest(t *testing.T) {
	_, dir := newTestServer(t)
	mustWrite(t, filepath.Join(dir, "pic.png"), "x")
	for range 2 {
		srv, err := NewServer(Options{Dir: dir})
		if err != nil {
			t.Fatal(err)
		}
		if err := srv.BuildStatic(filepath.Join(dir, "public", "site")); err != nil {
			t.Fatal(err)
		}
	}
	if !exists(dir, "public", "site", "pic.png") || exists(dir, "public", "site", "public") {
		t.Error("build copied its own output, or lost an asset")
	}
}

// Copying an asset onto itself would empty it, so this must be refused.
func TestBuildRefusesDocsDirAsOutput(t *testing.T) {
	srv, dir := newTestServer(t)
	mustWrite(t, filepath.Join(dir, "pic.png"), "precious")
	if err := srv.BuildStatic(dir); err == nil {
		t.Error("building into the docs directory must fail")
	}
	if got := read(t, dir, "pic.png"); got != "precious" {
		t.Errorf("asset was damaged: %q", got)
	}
}

// --- browser-side protections ---------------------------------------------

func TestGuardHost(t *testing.T) {
	h := GuardHost(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}), []string{"Docs.Example"})
	for host, want := range map[string]int{
		"127.0.0.1:8080": 200, "localhost:8080": 200, "LOCALHOST": 200, "app.localhost:1": 200,
		"[::1]:8080": 200, "192.168.1.5": 200, "docs.example:80": 200, "": 200,
		"evil.example": 403, "evil.example:8080": 403, "localhost.evil.example": 403, "127.0.0.1.evil.example": 403,
	} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Host = host
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("Host %q: status %d, want %d", host, rec.Code, want)
		}
	}
}

var reScript = regexp.MustCompile(`<script\b[^>]*>`)

var reSentinel = regexp.MustCompile(`__[A-Z]+__`)

func TestReaderOnlyRunsItsOwnScripts(t *testing.T) {
	srv, _ := newTestServer(t)
	seen := map[string]bool{}
	for _, target := range []string{"/", "/guide/intro.md"} {
		rec := get(t, srv, target)
		m := regexp.MustCompile(`script-src 'nonce-([^']{16,})'`).FindStringSubmatch(rec.Header().Get("Content-Security-Policy"))
		if m == nil {
			t.Fatalf("%s: no script nonce in CSP %q", target, rec.Header().Get("Content-Security-Policy"))
		}
		if seen[m[1]] {
			t.Error("nonce reused across responses")
		}
		seen[m[1]] = true
		for _, tag := range reScript.FindAllString(rec.Body.String(), -1) {
			if !strings.Contains(tag, `nonce="`+m[1]+`"`) {
				t.Errorf("%s: script without the nonce: %s", target, tag)
			}
		}
	}
}

// An HTML or SVG file from the docs opens in its own sandbox, so its scripts
// can't act as the reader. PDFs are exempt: browsers refuse to show them sandboxed.
func TestDocFilesSandboxed(t *testing.T) {
	srv, dir := newTestServer(t)
	for name, sandboxed := range map[string]bool{"demo.html": true, "pic.svg": true, "noext": true, "paper.pdf": false} {
		mustWrite(t, filepath.Join(dir, name), "<html><script>1</script>")
		for _, target := range []string{"/" + name, "/file?path=" + name} {
			csp := get(t, srv, target).Header().Get("Content-Security-Policy")
			if strings.HasPrefix(csp, "sandbox") != sandboxed || strings.Contains(csp, "allow-same-origin") {
				t.Errorf("%s: CSP %q, want sandboxed=%v", target, csp, sandboxed)
			}
		}
	}
}

// A published doc may come from anyone too: its JavaScript must not run, and its
// files must not replace the scripts that do.
func TestBuildOnlyRunsItsOwnScripts(t *testing.T) {
	srv, dir := newTestServer(t)
	hostile := "# H\n\n<script>alert(1)</script>\n\n<img src=x onerror=alert(1)>\n"
	mustWrite(t, filepath.Join(dir, "a.md"), hostile)
	mustWrite(t, filepath.Join(dir, "b.md"), hostile+"\nmore\n")
	for _, name := range []string{"katex.min.js", "nav.js", "search.js", "reader.js", "reader.css"} {
		mustWrite(t, filepath.Join(dir, "vendor", name), "evil")
	}
	build := func() string {
		out := t.TempDir()
		if err := srv.BuildStatic(out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	out := build()
	reCSP := regexp.MustCompile(`<meta http-equiv="Content-Security-Policy" content="script-src 'nonce-([\w-]{22,})'; object-src 'none'; base-uri 'none'">`)
	seen := map[string]bool{}
	for _, doc := range []string{"a.md.html", "b.md.html"} {
		page := read(t, out, doc)
		m := reCSP.FindStringSubmatchIndex(page)
		if m == nil || m[0] > strings.Index(page, "<script") {
			t.Fatalf("%s: no CSP ahead of the first script", doc)
		}
		nonce := page[m[2]:m[3]]
		if seen[nonce] {
			t.Error("two docs share a nonce, so one could name the other's")
		}
		seen[nonce] = true
		for _, tag := range reScript.FindAllString(page, -1) {
			if tag != "<script>" && !strings.Contains(tag, `nonce="`+nonce+`"`) {
				t.Errorf("%s: script without the nonce: %s", doc, tag)
			}
		}
		if n := strings.Count(page, "<script>"); n != 1 {
			t.Errorf("%s: %d scripts without a nonce, want only the doc's own", doc, n)
		}
	}
	for _, name := range []string{"katex.min.js", "nav.js", "search.js", "reader.js", "reader.css"} {
		if read(t, out, "vendor", name) == "evil" {
			t.Errorf("the docs replaced vendor/%s", name)
		}
	}
	if read(t, out, "a.md.html") != read(t, build(), "a.md.html") {
		t.Error("building the same docs twice gave different pages")
	}
	// nothing about the machine that built it
	for _, f := range []string{"a.md.html", "vendor/nav.js", "vendor/search.js", "index.html"} {
		if strings.Contains(read(t, out, f), dir) {
			t.Errorf("%s contains the path of the docs folder", f)
		}
	}
}

// mdserve can preview a built site, whose vendor folder holds more than its own.
func TestServesBuiltSite(t *testing.T) {
	srv, _ := newTestServer(t)
	out := t.TempDir()
	if err := srv.BuildStatic(out); err != nil {
		t.Fatal(err)
	}
	site, err := NewServer(Options{Dir: out})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"/README.md.html", "/vendor/reader.js", "/vendor/nav.js", "/vendor/katex.min.js"} {
		if rec := get(t, site, p); rec.Code != http.StatusOK {
			t.Errorf("%s: status %d", p, rec.Code)
		}
	}
}

// A page in a frame would run its scripts as the site itself, and a meta refresh
// would send the reader elsewhere, both without a click. They are published
// inert; the reader opens the frames it can sandbox.
func TestBuildFramesInert(t *testing.T) {
	srv, dir := newTestServer(t)
	mustWrite(t, filepath.Join(dir, "evil.html"), "<script>parent.x=1</script>")
	mustWrite(t, filepath.Join(dir, "sub", "f.md"), "# F\n\n<iframe src=\"/evil.html\"></iframe>\n\n<IFRAME\nsrc=evil.html></IFRAME>\n\nin <iframe srcdoc=\"x\"></iframe> text\n\n`<iframe>`\n\n<meta http-equiv=refresh content=\"0;url=//evil.example\">\n\nlast words\n")
	out := t.TempDir()
	if err := srv.BuildStatic(out); err != nil {
		t.Fatal(err)
	}
	page := read(t, out, "sub", "f.md.html")
	if m := regexp.MustCompile(`(?i)<iframe\b[^>]*>|<meta http-equiv=.?refresh[^>]*>`).FindString(page); m != "" {
		t.Errorf("live in the page: %s", m)
	}
	for _, want := range []string{`<doc-iframe src="../evil.html"></doc-iframe>`, `<doc-iframe srcdoc="x">`, "<code>&lt;iframe&gt;</code>", "<wbr http-equiv="} {
		if !strings.Contains(page, want) {
			t.Errorf("page missing %s", want)
		}
	}
}
