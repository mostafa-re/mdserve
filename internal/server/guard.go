package server

import (
	"net"
	"net/http"
	"slices"
	"strings"
)

// GuardHost rejects requests whose Host is a domain name other than localhost
// or one in allowed. A server on loopback is otherwise readable by any website
// the user visits: the site re-points its own domain at 127.0.0.1 ("DNS
// rebinding") and the browser treats the two as one origin. An IP address can't
// be re-pointed, so any IP passes.
func GuardHost(h http.Handler, allowed []string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if name, _, err := net.SplitHostPort(host); err == nil {
			host = name
		}
		host = strings.ToLower(strings.Trim(host, "[]"))
		ok := host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") ||
			net.ParseIP(host) != nil ||
			slices.ContainsFunc(allowed, func(a string) bool { return strings.EqualFold(a, host) })
		if !ok {
			http.Error(w, "mdserve: unexpected host name; allow it with --allow-host "+host, http.StatusForbidden)
			return
		}
		h.ServeHTTP(w, r)
	})
}
