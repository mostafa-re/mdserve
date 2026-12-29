package server

import (
	"encoding/json"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func searchFor(t *testing.T, srv *Server, q string) []searchDoc {
	t.Helper()
	rec := get(t, srv, "/api/search?q="+url.QueryEscape(q))
	var docs []searchDoc
	if err := json.Unmarshal(rec.Body.Bytes(), &docs); err != nil || docs == nil {
		t.Fatalf("search %q: status %d, body %q, err %v", q, rec.Code, rec.Body.String(), err)
	}
	return docs
}

func TestSearch(t *testing.T) {
	srv, dir := newTestServer(t)
	mustWrite(t, filepath.Join(dir, "a.md"), "# A\n\nThe Quick\nbrown fox. quick (a+b) تست فارسی\nquick quick quick\n")
	mustWrite(t, filepath.Join(dir, ".hidden.md"), "quick")
	mustWrite(t, filepath.Join(dir, "long.md"), strings.Repeat("é", 500)+"needle"+strings.Repeat("ü", 500))

	docs := searchFor(t, srv, "QUICK")
	if len(docs) != 1 || docs[0].Relpath != "a.md" || docs[0].Total != 5 || len(docs[0].Hits) != 3 {
		t.Fatalf("QUICK: %+v", docs)
	}
	if h := docs[0].Hits[1]; h.N != 1 || h.Match != "quick" || !strings.HasSuffix(h.Before, "brown fox. ") {
		t.Errorf("second hit: %+v", h)
	}
	// words split by a line wrap still match, and regexp syntax is literal
	for _, q := range []string{"quick brown", "(a+b)", "تست"} {
		if got := searchFor(t, srv, q); len(got) != 1 || got[0].Total != 1 {
			t.Errorf("%q: %+v", q, got)
		}
	}
	// a snippet stays on the match's own line
	if h := searchFor(t, srv, "(a+b)")[0].Hits[0]; h.Before != "brown fox. quick " || h.After != " تست فارسی" {
		t.Errorf("snippet crossed a line: %+v", h)
	}
	// nor does it start with the line's own Markdown markers
	mustWrite(t, filepath.Join(dir, "marks.md"), "> - marked one\n\n## marked two\n\n12. marked three\n\n-marked")
	for i, h := range searchFor(t, srv, "marked")[0].Hits {
		if h.Before != "" {
			t.Errorf("hit %d starts with markers: %+v", i, h)
		}
	}
	h := searchFor(t, srv, "needle")[0].Hits[0]
	if n := utf8.RuneCountInString(h.Before); n > 70 || n < 20 || !utf8.ValidString(h.Before+h.After) {
		t.Errorf("snippet not trimmed cleanly: %+v", h)
	}
	for _, q := range []string{"", "q", " ", "zzz", "\xff\xfe"} {
		if got := searchFor(t, srv, q); len(got) != 0 {
			t.Errorf("%q: %+v", q, got)
		}
	}
}

func TestSearchHonorsExclude(t *testing.T) {
	srv, _ := excludeTree(t)
	if got := searchFor(t, srv, "Secret"); len(got) != 0 {
		t.Errorf("search leaked an excluded doc: %+v", got)
	}
}

func TestCheckLinks(t *testing.T) {
	srv, dir := newTestServer(t)
	mustWrite(t, filepath.Join(dir, "pic.png"), "x")
	mustWrite(t, filepath.Join(dir, "empty", "data.txt"), "x")
	mustWrite(t, filepath.Join(dir, ".env"), "x")
	mustWrite(t, filepath.Join(dir, "good.md"), strings.Join([]string{
		"# Good One", "[a](guide/intro.md#intro)", "[b](#good-one)", "[c](guide/)", "![d](pic.png)", "[e](/README.md)",
		"[f](https://nope.invalid/x.md)", "[g](mailto:a@b.c)", "`[h](nope.md)`", "x[^1]", "[^1]: note",
	}, "\n\n"))
	mustWrite(t, filepath.Join(dir, "guide", "bad.md"), strings.Join([]string{
		"# Bad", "[a](nope.md)", "[b](intro.md#nope)", "[c](#nope)", "[d](../../up.md)", "![e](gone.png)", "[f](../empty/)", "[g](../.env)", "[again](nope.md)",
	}, "\n\n"))
	broken, docs, err := srv.CheckLinks()
	if err != nil {
		t.Fatal(err)
	}
	if docs != 4 {
		t.Errorf("checked %d docs, want 4", docs)
	}
	var got []string
	for _, b := range broken {
		got = append(got, b.String())
	}
	want := []string{
		"guide/bad.md:3: nope.md: not found",
		"guide/bad.md:5: intro.md#nope: guide/intro.md has no heading #nope",
		"guide/bad.md:7: #nope: guide/bad.md has no heading #nope",
		"guide/bad.md:9: ../../up.md: outside the docs folder",
		"guide/bad.md:11: gone.png: not found",
		"guide/bad.md:13: ../empty/: folder has no docs",
		"guide/bad.md:15: ../.env: not found",
		"guide/bad.md:17: nope.md: not found",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// The static site is the live reader's own page, with the doc already in it and
// its data in scripts, which a page opened from disk can load.
func TestBuildIsTheReader(t *testing.T) {
	srv, dir := newTestServer(t)
	mustWrite(t, filepath.Join(dir, "rich.md"), "# Rich\n\nA&B <b>bold</b> $x$\n\n<!-- secret -->\n[//]: # (hidden)\n\n```mermaid\nflowchart LR\n```\n")
	out := t.TempDir()
	if err := srv.BuildStatic(out); err != nil {
		t.Fatal(err)
	}
	nav := read(t, out, "vendor", "nav.js")
	if !strings.Contains(nav, `"relpath":"guide/intro.md"`) || strings.Contains(nav, "mtime") {
		t.Errorf("nav.js = %s", nav)
	}
	text := read(t, out, "vendor", "search.js")
	if !strings.Contains(text, `"rich.md":"Rich\nA\u0026B bold $x$\n`) || strings.Contains(text, "secret") || strings.Contains(text, "hidden") {
		t.Errorf("search.js = %s", text)
	}
	page := read(t, out, "guide", "intro.md.html")
	for _, want := range []string{
		`src="../vendor/nav.js"`, `root:"../"`, `doc:"guide/intro.md"`,
		`id="tree"`, `id="toc"`, `id="filter"`, `id="b-theme"`, `id="findbar"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("static page missing %s", want)
		}
	}
	if left := reSentinel.FindString(page); left != "" {
		t.Errorf("sentinel %s left in page", left)
	}
	// libraries a doc doesn't need would only slow it down
	rich := read(t, out, "rich.md.html")
	for _, lib := range []string{"mermaid.min.js", "katex.min.js"} {
		if strings.Contains(page, `src="../vendor/`+lib) || !strings.Contains(rich, `src="vendor/`+lib) {
			t.Errorf("%s: want it in rich.md only", lib)
		}
	}
}

// A mistyped doc URL gets the reader, which explains the problem.
func TestMissingDocGetsReader(t *testing.T) {
	srv, _ := newTestServer(t)
	rec := get(t, srv, "/guide/nope.md")
	if rec.Code != 404 || !strings.Contains(rec.Body.String(), `id="viewport"`) {
		t.Errorf("status %d, body %.80q", rec.Code, rec.Body.String())
	}
	if rec := get(t, srv, "/nope.png"); rec.Code != 404 || strings.Contains(rec.Body.String(), "<html") {
		t.Errorf("a missing asset should be a plain 404, got %d %.80q", rec.Code, rec.Body.String())
	}
}
