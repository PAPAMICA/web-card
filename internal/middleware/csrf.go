package middleware

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

// SameOrigin rejects state-changing requests whose Origin (or Referer) does not
// match the public host. Browsers always send Origin on cross-site POST/PUT/PATCH/DELETE,
// so this blocks CSRF even for multipart bodies that bypass CORS preflight.
// Requests without Origin/Referer are accepted only when Sec-Fetch-Site does not
// flag them as cross-site (non-browser clients such as curl send neither).
func SameOrigin(publicHost string) func(http.Handler) http.Handler {
	publicHost = strings.ToLower(publicHost)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
				next.ServeHTTP(w, r)
				return
			}
			if !originAllowed(r, publicHost) {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusForbidden)
				_ = json.NewEncoder(w).Encode(map[string]string{"error": "origine refusée", "code": "csrf"})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func originAllowed(r *http.Request, publicHost string) bool {
	if o := r.Header.Get("Origin"); o != "" && o != "null" {
		return hostMatches(o, publicHost, r.Host)
	}
	if ref := r.Header.Get("Referer"); ref != "" {
		return hostMatches(ref, publicHost, r.Host)
	}
	return r.Header.Get("Sec-Fetch-Site") != "cross-site"
}

func hostMatches(raw, publicHost, reqHost string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return false
	}
	h := strings.ToLower(u.Host)
	return h == publicHost || (reqHost != "" && h == strings.ToLower(reqHost) && publicHost == "")
}
