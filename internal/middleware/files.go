package middleware

import (
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
)

func init() {
	_ = mime.AddExtensionType(".webmanifest", "application/manifest+json")
}

// ServeFSFile serves a single regular file from fsys. Directories, dotfiles and
// path traversal attempts yield 404: there is never a directory listing.
func ServeFSFile(w http.ResponseWriter, r *http.Request, fsys fs.FS, name string, cache string) bool {
	name = strings.TrimPrefix(path.Clean("/"+name), "/")
	if name == "" || name == "." || !fs.ValidPath(name) {
		return false
	}
	for _, seg := range strings.Split(name, "/") {
		if strings.HasPrefix(seg, ".") {
			return false
		}
	}
	st, err := fs.Stat(fsys, name)
	if err != nil || !st.Mode().IsRegular() {
		return false
	}
	f, err := fsys.Open(name)
	if err != nil {
		return false
	}
	defer f.Close()
	rs, ok := f.(io.ReadSeeker)
	if !ok {
		return false
	}
	if ct := mime.TypeByExtension(path.Ext(name)); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	if cache != "" {
		w.Header().Set("Cache-Control", cache)
	}
	http.ServeContent(w, r, path.Base(name), st.ModTime(), rs)
	return true
}

// NoListFileServer serves files under prefix from fsys without ever listing directories.
func NoListFileServer(prefix string, fsys fs.FS, cache string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, prefix)
		if !ServeFSFile(w, r, fsys, name, cache) {
			http.NotFound(w, r)
		}
	}
}
