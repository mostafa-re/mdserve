package server

import (
	"bytes"
	"io"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	maxSearchDocs  = 50
	maxSearchHits  = 3  // shown per doc; Total counts them all
	snippetContext = 60 // runes kept on each side of a match
)

// searchDoc is one doc in the /api/search JSON.
type searchDoc struct {
	Relpath string      `json:"relpath"`
	Total   int         `json:"total"`
	Hits    []searchHit `json:"hits"`
}

// searchHit is one match with its surrounding text. N is its position among the
// doc's matches, so the reader can jump to the same one.
type searchHit struct {
	N      int    `json:"n"`
	Before string `json:"before"`
	Match  string `json:"match"`
	After  string `json:"after"`
}

// serveSearch answers GET /api/search?q=<text>.
func (s *Server) serveSearch(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.search(r.URL.Query().Get("q")))
}

// search finds q in the Markdown source of every doc, ignoring case. A space in
// q matches any whitespace, so a phrase is found across a line wrap.
//
// ponytail: reads every doc per query; add an index if big trees feel slow.
func (s *Server) search(q string) []searchDoc {
	out := []searchDoc{}
	words := strings.Fields(q)
	if utf8.RuneCountInString(strings.Join(words, " ")) < 2 {
		return out
	}
	for i, w := range words {
		words[i] = regexp.QuoteMeta(w)
	}
	re, err := regexp.Compile("(?i)" + strings.Join(words, `\s+`))
	if err != nil { // q is not valid UTF-8
		return out
	}
	for _, rel := range slices.Sorted(maps.Keys(s.flattenMtimes())) {
		raw, err := s.readDoc(rel)
		if err != nil {
			continue
		}
		locs := re.FindAllIndex(raw, -1)
		if len(locs) == 0 {
			continue
		}
		doc := searchDoc{Relpath: rel, Total: len(locs)}
		for n, loc := range locs[:min(len(locs), maxSearchHits)] {
			doc.Hits = append(doc.Hits, searchHit{
				N:      n,
				Before: lastRunes(raw[:loc[0]]),
				Match:  oneLine(raw[loc[0]:loc[1]]),
				After:  firstRunes(raw[loc[1]:]),
			})
		}
		if out = append(out, doc); len(out) == maxSearchDocs {
			break
		}
	}
	return out
}

var (
	reSpaces = regexp.MustCompile(`\s+`)
	// what a line of Markdown can open with: quote, heading, and list markers
	reMarkers = regexp.MustCompile(`^(?:\s*(?:>|#{1,6}\s|[-*+]\s|\d{1,9}[.)]\s))+\s*`)
)

func oneLine(b []byte) string { return string(reSpaces.ReplaceAll(b, []byte(" "))) }

// firstRunes and lastRunes give the context after and before a match, up to
// the end of its line.
func firstRunes(b []byte) string {
	b, _, _ = bytes.Cut(b, []byte("\n"))
	i := 0
	for n := 0; n < snippetContext && i < len(b); n++ {
		_, size := utf8.DecodeRune(b[i:])
		i += size
	}
	return oneLine(b[:i])
}

func lastRunes(b []byte) string {
	b = reMarkers.ReplaceAll(b[bytes.LastIndexByte(b, '\n')+1:], nil)
	i := len(b)
	for n := 0; n < snippetContext && i > 0; n++ {
		_, size := utf8.DecodeLastRune(b[:i])
		i -= size
	}
	return oneLine(b[i:])
}

// readDoc returns a doc's Markdown source.
func (s *Server) readDoc(rel string) ([]byte, error) {
	f, _, err := s.openPath(rel)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}
