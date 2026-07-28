package handlers

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"citizen_archive/internal/models"
)

func (a *App) PhotoImage(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/photos/")
	idStr = strings.TrimSuffix(idStr, "/image")
	idStr = strings.Trim(idStr, "/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	photo, err := a.photos.ByID(id)
	if err != nil || photo == nil {
		http.NotFound(w, r)
		return
	}
	rc, contentType, err := a.storage.Get(photo.R2Key)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer rc.Close()
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	io.Copy(w, rc)
}

func enrichPhotos(photos []models.Photo) []models.Photo {
	for i := range photos {
		photos[i].ImageURL = fmt.Sprintf("/photos/%d/image", photos[i].ID)
	}
	return photos
}

func (a *App) PhotoLightbox(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	photo, err := a.photos.ByID(id)
	if err != nil || photo == nil {
		http.NotFound(w, r)
		return
	}
	photo.ImageURL = fmt.Sprintf("/photos/%d/image", photo.ID)
	a.renderFragment(w, "photo-card.html", struct {
		Photo models.Photo
	}{Photo: *photo})
}
