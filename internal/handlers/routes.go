package handlers

import (
	"net/http"
	"strings"
)

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	switch {
	case path == "/" && r.Method == http.MethodGet:
		a.Index(w, r)
	case path == "/about" && r.Method == http.MethodGet:
		a.About(w, r)
	case path == "/search" && r.Method == http.MethodGet:
		a.Search(w, r)
	case path == "/search/syntax" && r.Method == http.MethodGet:
		a.SearchSyntax(w, r)
	case path == "/fragments/photos" && r.Method == http.MethodGet:
		a.PhotoRailFragment(w, r)
	case path == "/fragments/videos" && r.Method == http.MethodGet:
		a.VideoRailFragment(w, r)
	case path == "/fragments/photo" && r.Method == http.MethodGet:
		a.PhotoLightbox(w, r)
	case path == "/fragments/video" && r.Method == http.MethodGet:
		a.VideoLightbox(w, r)
	case path == "/upload/photo" && r.Method == http.MethodPost:
		a.UploadPhoto(w, r)
	case path == "/upload/video/url" && r.Method == http.MethodPost:
		a.VideoDirectUploadURL(w, r)
	case path == "/upload/video/complete" && r.Method == http.MethodPost:
		a.VideoUploadComplete(w, r)
	case path == "/webhooks/stream" && r.Method == http.MethodPost:
		a.StreamWebhook(w, r)
	case strings.HasPrefix(path, "/static/"):
		a.ServeStatic(w, r)
	case strings.HasSuffix(path, "/image") && strings.HasPrefix(path, "/photos/"):
		a.PhotoImage(w, r)
	default:
		http.NotFound(w, r)
	}
}
