package handlers

import (
	"net/http"
	"strconv"

	"citizen_archive/internal/models"
)

func (a *App) VideoLightbox(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	found, err := a.videos.ByID(id)
	if err != nil || found == nil || found.StreamStatus != "ready" {
		http.NotFound(w, r)
		return
	}
	v := enrichVideos(a, []models.Video{*found})[0]
	a.renderFragment(w, "video-card.html", struct {
		Video models.Video
	}{Video: v})
}
