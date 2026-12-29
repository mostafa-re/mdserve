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
