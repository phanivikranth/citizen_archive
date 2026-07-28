package handlers

import (
	"html/template"
	"net/http"

	"citizen_archive/internal/cache"
	"citizen_archive/internal/config"
	"citizen_archive/internal/db"
	"citizen_archive/internal/models"
	"citizen_archive/internal/session"
	"citizen_archive/internal/storage"
	"citizen_archive/internal/stream"
	tmpl "citizen_archive/templates"
)

type App struct {
	cfg     config.Config
	tmpl    *template.Template
	photos  *db.Photos
	videos  *db.Videos
	users   *db.Users
	search  *db.Search
	storage *storage.Photos
	stream  *stream.Client
	cache   *cache.KV
}

func NewApp(
	cfg config.Config,
	photos *db.Photos,
	videos *db.Videos,
	users *db.Users,
	search *db.Search,
	storage *storage.Photos,
	streamClient *stream.Client,
	cache *cache.KV,
) (*App, error) {
	t, err := tmpl.Parse()
	if err != nil {
		return nil, err
	}
	return &App{
		cfg:     cfg,
		tmpl:    t,
		photos:  photos,
		videos:  videos,
		users:   users,
		search:  search,
		storage: storage,
		stream:  streamClient,
		cache:   cache,
	}, nil
}

func (a *App) basePageData(r *http.Request) models.PageData {
	return models.PageData{
		User:                    userFrom(r),
		AuthBaseURL:             a.cfg.AuthBaseURL,
		AppBaseURL:              a.cfg.AppBaseURL,
		StreamCustomerSubdomain: a.cfg.StreamCustomerSubdomain,
	}
}

func userFrom(r *http.Request) *models.User {
	return session.UserFromContext(r.Context())
}
