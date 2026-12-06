package middleware

import (
	"net/http"
	"strings"
)

// LimitBody caps JSON request bodies. Multipart uploads are bounded by their own
// handlers (MAX_UPLOAD_BYTES), which wrap the body with a dedicated limit.
func LimitBody(max int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Body != nil && !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
				r.Body = http.MaxBytesReader(w, r.Body, max)
			}
			next.ServeHTTP(w, r)
		})
	}
}
