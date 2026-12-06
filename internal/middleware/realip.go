package middleware

import (
	"net"
	"net/http"
	"strings"
)

// TrustedProxyRealIP rewrites RemoteAddr from X-Forwarded-For only when the TCP peer
// belongs to one of the trusted networks. The chain is walked from right to left and
// the first address that is not itself a trusted proxy is used as the client IP.
func TrustedProxyRealIP(trusted []*net.IPNet) func(http.Handler) http.Handler {
	isTrusted := func(ip net.IP) bool {
		for _, n := range trusted {
			if n.Contains(ip) {
				return true
			}
		}
		return false
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			peer := net.ParseIP(hostOnly(r.RemoteAddr))
			if peer != nil && isTrusted(peer) {
				if client := clientFromXFF(r.Header.Values("X-Forwarded-For"), isTrusted); client != nil {
					r.RemoteAddr = net.JoinHostPort(client.String(), "0")
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func clientFromXFF(values []string, isTrusted func(net.IP) bool) net.IP {
	var hops []string
	for _, v := range values {
		for _, p := range strings.Split(v, ",") {
			if p = strings.TrimSpace(p); p != "" {
				hops = append(hops, p)
			}
		}
	}
	var last net.IP
	for i := len(hops) - 1; i >= 0; i-- {
		ip := net.ParseIP(hostOnly(hops[i]))
		if ip == nil {
			return last
		}
		last = ip
		if !isTrusted(ip) {
			return ip
		}
	}
	return last
}

func hostOnly(addr string) string {
	addr = strings.TrimSpace(addr)
	if h, _, err := net.SplitHostPort(addr); err == nil {
		return h
	}
	return strings.Trim(addr, "[]")
}

func ClientIP(r *http.Request) string {
	return hostOnly(r.RemoteAddr)
}
