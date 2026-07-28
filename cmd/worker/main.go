package main

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/syumai/workers"
	"github.com/syumai/workers/cloudflare"
	_ "github.com/syumai/workers/cloudflare/d1"

	"citizen_archive/internal/cache"
	"citizen_archive/internal/config"
	"citizen_archive/internal/db"
	"citizen_archive/internal/handlers"
	"citizen_archive/internal/session"
	"citizen_archive/internal/storage"
	"citizen_archive/internal/stream"
)

func main() {
	cfg := config.FromEnv(cloudflare.Getenv)

	sqlDB, err := sql.Open("d1", config.D1Binding)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}

	photosRepo := db.NewPhotos(sqlDB)
	videosRepo := db.NewVideos(sqlDB)
	usersRepo := db.NewUsers(sqlDB)
	searchRepo := db.NewSearch(sqlDB)
	photoStorage := storage.NewPhotos(config.R2Binding)
	streamClient := stream.NewClient(cfg)
	kvCache, err := cache.NewKV(config.KVBinding)
	if err != nil {
		log.Fatalf("kv: %v", err)
	}

	app, err := handlers.NewApp(cfg, photosRepo, videosRepo, usersRepo, searchRepo, photoStorage, streamClient, kvCache)
	if err != nil {
		log.Fatalf("app: %v", err)
	}

	sessions := session.NewMiddleware(kvCache, usersRepo)
	var handler http.Handler = app
	handler = sessions.Wrap(handler)

	workers.Serve(handler)
}
