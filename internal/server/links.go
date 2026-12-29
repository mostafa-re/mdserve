package server

import (
	"html"
	"net/url"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// resolveLink maps a link written in doc (a slash relpath) to the path it names
// under docDir, by the reader's rules (localURL in internal/web): relative to
// the doc, from the root with a leading "/", or an absolute disk path inside the
// root. ok is false for links to other sites. A target outside docDir keeps its
// leading "../".
func (s *Server) resolveLink(doc, href string) (target, frag string, ok bool) {
	u, err := url.Parse(strings.TrimSpace(href))
	if err != nil || u.Scheme != "" || u.Host != "" {
		return "", "", false
	}
	p := u.Path
	if root := filepath.ToSlash(s.docDir); strings.HasPrefix(p, root+"/") {
		p = strings.TrimPrefix(p, root)
	}
	switch {
	case p == "":
		return doc, u.Fragment, true
	case p[0] == '/':
		p = path.Clean(p)[1:]
	default:
		p = path.Join(path.Dir(doc), p)
	}
	if p == "." {
		p = ""
	}
	return p, u.Fragment, true
}

// docFor returns the doc that rel opens: itself, or for a directory ("" is the
// root) its landing doc. It returns "" when rel names neither.
func docFor(nodes []apiNode, rel string) string {
	if rel == "" {
		return landing(nodes)
	}
	for _, n := range nodes {
		switch {
		case n.Relpath == rel && n.Type == "file":
			return rel
		case n.Relpath == rel:
			return landing(n.Children)
		case strings.HasPrefix(rel, n.Relpath+"/"):
			return docFor(n.Children, rel)
		}
	}
	return ""
}

var reHome = regexp.MustCompile(`(?i)^(index|home)\b`)

// landing picks the doc a directory opens: README, then index/home, then the
// first doc in it or below. It mirrors firstFile in internal/web.
func landing(nodes []apiNode) string {
	var home, first string
	for _, n := range nodes {
		switch {
		case n.Type != "file":
		case strings.HasPrefix(strings.ToLower(n.Name), "readme"):
			return n.Relpath
		case home == "" && reHome.MatchString(n.Name):
			home = n.Relpath
		case first == "":
			first = n.Relpath
		}
	}
	if home != "" {
		return home
	}
	if first != "" {
		return first
	}
	for _, n := range nodes {
		if f := landing(n.Children); f != "" {
			return f
		}
	}
	return ""
}

var (
	reLinkTag  = regexp.MustCompile(`(?i)<(?:a|img|source|video|audio|doc-iframe)\s[^>]*>`)
	reLinkAttr = regexp.MustCompile(`(?i)(\s(?:href|src|poster)=)("[^"]*"|'[^']*')`)
)

// rewriteLinks points the links of a rendered doc at the static site's files:
// guide.md becomes guide.md.html, a directory its landing page, and a
// root-relative path a relative one, so the site works from any folder or URL.
func (s *Server) rewriteLinks(body, doc string, tree []apiNode) string {
	return reLinkTag.ReplaceAllStringFunc(body, func(tag string) string {
		internal := false
		tag = reLinkAttr.ReplaceAllStringFunc(tag, func(attr string) string {
			m := reLinkAttr.FindStringSubmatch(attr)
			href := html.UnescapeString(m[2][1 : len(m[2])-1])
			if strings.HasPrefix(href, "#") {
				return attr
			}
			target, frag, ok := s.resolveLink(doc, href)
			if !ok {
				return attr
			}
			if to := docFor(tree, target); to != "" {
				target, internal = to+".html", true
			} else if href[0] != '/' {
				return attr // a relative asset link already works
			}
			return m[1] + `"` + html.EscapeString(relURL(doc, target, frag)) + `"`
		})
		if internal { // stay in the tab, as in the live reader
			tag = strings.Replace(tag, ` target="_blank" rel="noopener"`, "", 1)
		}
		return tag
	})
}

// relURL is the URL of target (a path under the site root) as seen from doc.
func relURL(doc, target, frag string) string {
	u := url.URL{Path: strings.Repeat("../", strings.Count(doc, "/")) + target, Fragment: frag}
	return u.String()
}
