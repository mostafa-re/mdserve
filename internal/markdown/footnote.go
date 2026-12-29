package markdown

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// The markup here matches marked-footnote's, which the live reader uses.

var (
	reNoteDef = regexp.MustCompile(`^\[\^([^\]\n]+)\]:(?:[ \t]+(.*))?$`)
	reNoteRef = regexp.MustCompile(`^\[\^([^\]\n]+)\]`)
	reNoteAny = regexp.MustCompile(`\[\^[^\]\n]+\]`)
)

// footnotes holds a document's [^label] notes; list items share it.
type footnotes struct {
	defs  map[string][]string // label -> its Markdown lines
	order []string            // labels in order of first reference
	refs  map[string]int      // label -> times referenced
}

// collect records the definition starting at lines[i], if there is one, and
// returns the index of the line after it: the note is its first line plus any
// following lines indented by four or more columns.
func (f *footnotes) collect(lines []string, i int) (next int, ok bool) {
	m := reNoteDef.FindStringSubmatch(lines[i])
	if m == nil {
		return i, false
	}
	note, end := []string{m[2]}, i+1
	for j := i + 1; j < len(lines); j++ {
		if strings.TrimSpace(lines[j]) == "" {
			continue // kept only if an indented line follows
		}
		if indentWidth(lines[j]) < 4 {
			break
		}
		for ; end <= j; end++ {
			note = append(note, trimIndent(lines[end], 4))
		}
	}
	if _, dup := f.defs[m[1]]; !dup {
		f.defs[m[1]] = note
	}
	return end, true
}

// ref renders the reference at the start of s and returns its length. A label
// without a definition is left as text.
func (f *footnotes) ref(s string) (html string, n int, ok bool) {
	m := reNoteRef.FindStringSubmatch(s)
	if m == nil || f.defs[m[1]] == nil {
		return "", 0, false
	}
	label := m[1]
	if f.refs[label]++; f.refs[label] == 1 {
		f.order = append(f.order, label)
	}
	num := 1
	for f.order[num-1] != label {
		num++
	}
	id := noteID(label)
	return `<sup><a id="footnote-ref-` + id + refSuffix(f.refs[label]) + `" href="#footnote-` + id +
		`" data-footnote-ref aria-describedby="footnote-label">` + strconv.Itoa(num) + `</a></sup>`, len(m[0]), true
}

func noteID(label string) string { return escapeAttr(url.PathEscape(label)) }

func refSuffix(n int) string {
	if n == 1 {
		return ""
	}
	return "-" + strconv.Itoa(n)
}

// footnoteSection renders the referenced notes at the end of the document.
func (r *renderer) footnoteSection() {
	if len(r.notes.order) == 0 {
		return
	}
	// Render the notes first: a note can cite another, which adds to order.
	var bodies []string
	for i := 0; i < len(r.notes.order); i++ {
		bodies = append(bodies, r.renderItem(r.notes.defs[r.notes.order[i]]))
	}
	r.b.WriteString("<section class=\"footnotes\" data-footnotes>\n<h2 id=\"footnote-label\" class=\"sr-only\">Footnotes</h2>\n<ol>\n")
	for i, body := range bodies {
		label := r.notes.order[i]
		id := noteID(label)
		var back strings.Builder
		for n := 1; n <= r.notes.refs[label]; n++ {
			back.WriteString(` <a href="#footnote-ref-` + id + refSuffix(n) + `" data-footnote-backref aria-label="Back to reference ` + escapeAttr(label) + `">↩`)
			if n > 1 {
				back.WriteString("<sup>" + strconv.Itoa(n) + "</sup>")
			}
			back.WriteString("</a>")
		}
		text, inPara := strings.CutSuffix(body, "</p>")
		r.b.WriteString(`<li id="footnote-` + id + "\">\n" + text + back.String())
		if inPara {
			r.b.WriteString("</p>")
		}
		r.b.WriteString("\n</li>\n")
	}
	r.b.WriteString("</ol>\n</section>\n")
}
