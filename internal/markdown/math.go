package markdown

import "strings"

// Math is passed through as written, delimiters included, for KaTeX to render in
// the browser. Reading it as Markdown would drop the \\ between matrix rows and
// turn a pair of _ or * into emphasis. The live reader's marked extension in
// internal/web follows the same rules.

// mathBlock reports whether a display formula, $$…$$ or \[…\], starts at line i
// and ends at the end of a later (or the same) line with no blank line between.
// next is the line after it. In the middle of a line, \[ stays an escaped
// bracket, which many tools write.
func mathBlock(lines []string, i int) (next int, ok bool) {
	body := strings.TrimSpace(lines[i])
	end := "$$"
	switch {
	case leadingSpaces(lines[i]) > 3:
		return i, false
	case strings.HasPrefix(body, "$$"):
	case strings.HasPrefix(body, `\[`):
		end = `\]`
	default:
		return i, false
	}
	body = body[2:]
	empty := true
	for j := i; ; body = lines[j] {
		tex, after, closed := strings.Cut(body, end)
		empty = empty && strings.TrimSpace(tex) == ""
		if closed {
			return j + 1, !empty && strings.TrimSpace(after) == ""
		}
		if j++; j == len(lines) || strings.TrimSpace(lines[j]) == "" {
			return i, false
		}
	}
}

// mathSpan returns the length of the inline formula at the start of s, or 0.
func mathSpan(s string) int {
	switch {
	case strings.HasPrefix(s, "$$"):
		return delimited(s, "$$")
	case strings.HasPrefix(s, `\(`):
		if n := delimited(s, `\)`); !strings.Contains(s[:n], "`") {
			return n
		}
	case strings.HasPrefix(s, "$"):
		return dollarSpan(s)
	}
	return 0
}

func delimited(s, end string) int {
	n := strings.Index(s[2:], end)
	if n < 0 || strings.TrimSpace(s[2:2+n]) == "" {
		return 0
	}
	return n + 4
}

// dollarSpan is mathSpan for $…$. Prices must stay text, so there is no space
// just inside the dollars, no digit after them, and a formula that starts with a
// digit needs some TeX in it: $2\pi$ is math, "$5 or 10$" is not.
func dollarSpan(s string) int {
	if len(s) < 3 || isFlankWS(s[1]) {
		return 0
	}
	digit := func(i int) bool { return i < len(s) && s[i] >= '0' && s[i] <= '9' }
	tex, space := false, false
	for i := 1; i < len(s); i++ {
		switch c := s[i]; c {
		case '`':
			return 0
		case '$':
			if space || digit(i+1) || (digit(1) && !tex) {
				return 0
			}
			return i + 1
		case '\\':
			i++
			tex, space = true, false
		default:
			tex = tex || c == '^' || c == '_'
			space = isFlankWS(c)
		}
	}
	return 0
}
