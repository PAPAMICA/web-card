package httpapi

import "strings"

func isSPARoute(path string) bool {
	if path == "/" || path == "/index.html" {
		return true
	}
	switch path {
	case "/qr", "/signatures", "/contact":
		return true
	}
	if strings.HasPrefix(path, "/app") || strings.HasPrefix(path, "/card/") {
		return true
	}
	return false
}

func isPublicCardPath(path string) bool {
	if !strings.HasPrefix(path, "/") {
		return false
	}
	rest := strings.TrimPrefix(path, "/")
	if i := strings.Index(rest, "/"); i >= 0 {
		rest = rest[:i]
	}
	if rest == "" {
		return false
	}
	return true
}