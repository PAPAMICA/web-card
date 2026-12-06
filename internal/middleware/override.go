package middleware

import (
	"net/http"
	"strings"
)

// MethodOverrideHeader lets the front-end tunnel PUT/PATCH/DELETE through POST.
// Some reverse proxies (WAF rules, static-site method filters) reject those verbs
// before they reach the app; POST is always let through.
const MethodOverrideHeader = "X-HTTP-Method-Override"

// MethodOverride rewrites POST requests under prefix carrying MethodOverrideHeader.
// It must run before routing and before SameOrigin, which then checks the request
// as the overridden verb. A custom header cannot be sent cross-site without a CORS
// preflight, which the app never grants.
func MethodOverride(prefix string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, prefix) {
				switch m := strings.ToUpper(strings.TrimSpace(r.Header.Get(MethodOverrideHeader))); m {
				case http.MethodPut, http.MethodPatch, http.MethodDelete:
					r.Method = m
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
