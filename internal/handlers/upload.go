package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"citizen_archive/internal/db"
	"citizen_archive/internal/models"
	"citizen_archive/internal/session"
)

func (a *App) UploadPhoto(w http.ResponseWriter, r *http.Request) {
	user, ok := session.RequireUser(w, r)
	if !ok {
		return
	}
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	title := strings.TrimSpace(r.FormValue("title"))
	location := strings.TrimSpace(r.FormValue("location"))
	takenOn := strings.TrimSpace(r.FormValue("taken_on"))
	description := strings.TrimSpace(r.FormValue("description"))
	if title == "" || location == "" || takenOn == "" {
		http.Error(w, "title, location, and date are required", http.StatusBadRequest)
		return
	}

	key := a.storage.MakeKey("photos", time.Now().Format("20060102150405")+"-"+sanitizeFilename(header.Filename))
	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "image/jpeg"
	}
	if err := a.storage.Put(key, file, contentType); err != nil {
		http.Error(w, "upload failed", http.StatusInternalServerError)
		return
	}
	photo, err := a.photos.Insert(db.PhotoInsert{
		UploaderID:  user.ID,
		Title:       title,
		Location:    location,
		TakenOn:     takenOn,
		Description: description,
		R2Key:       key,
	})
	if err != nil {
		http.Error(w, "save failed", http.StatusInternalServerError)
		return
	}
	photo.ImageURL = "/photos/" + strconv.FormatInt(photo.ID, 10) + "/image"
	w.Header().Set("HX-Trigger", `{"showToast":"Photo uploaded"}`)
	a.renderFragment(w, "photo-row-item.html", *photo)
}

func (a *App) VideoDirectUploadURL(w http.ResponseWriter, r *http.Request) {
	if _, ok := session.RequireUser(w, r); !ok {
		return
	}
	res, err := a.stream.RequestDirectUpload(3600)
	if err != nil {
		http.Error(w, "stream unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

type videoCompleteRequest struct {
	StreamUID   string `json:"stream_uid"`
	Title       string `json:"title"`
	Location    string `json:"location"`
	TakenOn     string `json:"taken_on"`
	Description string `json:"description"`
}

func (a *App) VideoUploadComplete(w http.ResponseWriter, r *http.Request) {
	user, ok := session.RequireUser(w, r)
	if !ok {
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	var req videoCompleteRequest
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Location = strings.TrimSpace(req.Location)
	req.TakenOn = strings.TrimSpace(req.TakenOn)
	if req.StreamUID == "" || req.Title == "" || req.Location == "" || req.TakenOn == "" {
		http.Error(w, "missing required fields", http.StatusBadRequest)
		return
	}
	video, err := a.videos.InsertPending(db.VideoInsert{
		UploaderID:  user.ID,
		Title:       req.Title,
		Location:    req.Location,
		TakenOn:     req.TakenOn,
		Description: strings.TrimSpace(req.Description),
		StreamUID:   req.StreamUID,
	})
	if err != nil {
		http.Error(w, "save failed", http.StatusInternalServerError)
		return
	}
	enriched := enrichVideos(a, []models.Video{*video})[0]
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("HX-Trigger", `{"showToast":"Video submitted for processing"}`)
	json.NewEncoder(w).Encode(map[string]any{"video": enriched})
}

func sanitizeFilename(name string) string {
	name = filepath.Base(name)
	name = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, name)
	if name == "" {
		return "upload"
	}
	return name
}
