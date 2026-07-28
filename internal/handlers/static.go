package handlers

import (
	"io"
	"net/http"
	"path"
	"strings"

	staticfiles "citizen_archive/static"
)

func (a *App) ServeStatic(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/static/")
	name = path.Clean(name)
	if name == "." || strings.HasPrefix(name, "..") {
		http.NotFound(w, r)
		return
	}
	file, err := staticfiles.FS.Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	switch {
	case strings.HasSuffix(name, ".css"):
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	case strings.HasSuffix(name, ".js"):
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	}
	io.Copy(w, file)
}
