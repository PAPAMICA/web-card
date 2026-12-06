package middleware

import (
	"net"
	"net/http"
	"strings"
)

// TrustedProxyRealIP only trusts X-Forwarded-For when the remote peer is in trusted proxies.
func TrustedProxyRealIP(trusted []string) func(http.Handler) http.Handler {
	set := map[string]struct{}{}
	for _, t := range trusted {
		set[strings.TrimSpace(t)] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			peer := strings.TrimSpace(strings.Split(r.RemoteAddr, ":")[0])
			if _, ok := set[peer]; ok {
				if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
					parts := strings.Split(xff, ",")
					r.RemoteAddr = strings.TrimSpace(parts[0]) + ":0"
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return strings.TrimSpace(r.RemoteAddr)
	}
	return host
}