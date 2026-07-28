package handlers

import (
	"net/http"

	"citizen_archive/internal/models"
)

func (a *App) Index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	data := a.basePageData(r)
	photos, err := a.photos.ListRecent(40)
	if err != nil {
		http.Error(w, "failed to load photos", http.StatusInternalServerError)
		return
	}
	videos, err := a.videos.ListReady(40)
	if err != nil {
		http.Error(w, "failed to load videos", http.StatusInternalServerError)
		return
	}
	data.Photos = enrichPhotos(photos)
	data.Videos = enrichVideos(a, videos)
	a.render(w, "layout.html", data)
}

func (a *App) PhotoRailFragment(w http.ResponseWriter, r *http.Request) {
	photos, err := a.photos.ListRecent(40)
	if err != nil {
		http.Error(w, "failed to load photos", http.StatusInternalServerError)
		return
	}
	a.renderFragment(w, "photo-row.html", struct {
		Photos []models.Photo
	}{Photos: enrichPhotos(photos)})
}

func (a *App) VideoRailFragment(w http.ResponseWriter, r *http.Request) {
	videos, err := a.videos.ListReady(40)
	if err != nil {
		http.Error(w, "failed to load videos", http.StatusInternalServerError)
		return
	}
	a.renderFragment(w, "video-row.html", struct {
		Videos []models.Video
	}{Videos: enrichVideos(a, videos)})
}

func enrichVideos(a *App, videos []models.Video) []models.Video {
	for i := range videos {
		videos[i].ThumbnailGIF = a.stream.ThumbnailGIFURL(videos[i].StreamUID)
		videos[i].ThumbnailPoster = a.stream.ThumbnailPosterURL(videos[i].StreamUID)
		videos[i].PlayerURL = a.stream.PlayerIframeURL(videos[i].StreamUID)
	}
	return videos
}

func (a *App) About(w http.ResponseWriter, r *http.Request) {
	data := a.basePageData(r)
	data.ContentPage = "about"
	a.render(w, "layout.html", data)
}
