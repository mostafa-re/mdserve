package server

import (
	"bytes"
	"fmt"
	"html"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/mostafa-re/mdserve/internal/markdown"
)

// BrokenLink is a link or image whose target the reader could not open.
type BrokenLink struct {
	Doc    string
	Line   int
	Link   string
	Reason string
}

func (b BrokenLink) String() string {
	return fmt.Sprintf("%s:%d: %s: %s", b.Doc, b.Line, b.Link, b.Reason)
}

var reID = regexp.MustCompile(`(?i)\s(?:id|name)="([^"]*)"`)

// CheckLinks finds links between docs, to headings, and to local files that lead
// nowhere, and reports how many docs it read. Links to other sites are not
// checked: mdserve stays offline.
func (s *Server) CheckLinks() (broken []BrokenLink, docs int, err error) {
	raws, bodies, ids := map[string][]byte{}, map[string]string{}, map[string]map[string]bool{}
	for rel := range s.flattenMtimes() {
		raw, err := s.readDoc(rel)
		if err != nil {
			return nil, 0, err
		}
		raws[rel], bodies[rel], ids[rel] = raw, string(markdown.Render(raw)), map[string]bool{}
		for _, m := range reID.FindAllStringSubmatch(bodies[rel], -1) {
			ids[rel][html.UnescapeString(m[1])] = true
		}
	}
	tree := s.buildAPITree(s.docDir, "")
	for _, doc := range slices.Sorted(maps.Keys(bodies)) {
		from := map[string]int{} // link -> where in the source to look for its next use
		for _, tag := range reLinkTag.FindAllString(bodies[doc], -1) {
			for _, m := range reLinkAttr.FindAllStringSubmatch(tag, -1) {
				link := html.UnescapeString(m[2][1 : len(m[2])-1])
				line, next := findLink(raws[doc], link, from[link])
				from[link] = next
				if reason := s.linkProblem(doc, link, tree, ids); reason != "" {
					broken = append(broken, BrokenLink{doc, line, link, reason})
				}
			}
		}
	}
	return broken, len(bodies), nil
}

// linkProblem says why link, written in doc, leads nowhere, or returns "".
func (s *Server) linkProblem(doc, link string, tree []apiNode, ids map[string]map[string]bool) string {
	target, frag, ok := s.resolveLink(doc, link)
	if !ok {
		return ""
	}
	if target == ".." || strings.HasPrefix(target, "../") {
		return "outside the docs folder"
	}
	if to := docFor(tree, target); to != "" {
		if frag != "" && !ids[to][frag] {
			return to + " has no heading #" + frag
		}
		return ""
	}
	f, info, err := s.openPath(target)
	if err != nil {
		return "not found"
	}
	defer f.Close()
	if info.IsDir() {
		return "folder has no docs"
	}
	return ""
}

// findLink returns the source line of the next use of link at or after from, and
// where to resume. The renderer keeps no positions, so this looks for the text;
// a link it can't find (written with escapes, say) is put on line 1.
func findLink(raw []byte, link string, from int) (line, next int) {
	loc := regexp.MustCompile(`[(<"'\s]` + regexp.QuoteMeta(link)).FindIndex(raw[from:])
	if loc == nil {
		return 1, from
	}
	return bytes.Count(raw[:from+loc[0]+1], []byte("\n")) + 1, from + loc[1]
}
