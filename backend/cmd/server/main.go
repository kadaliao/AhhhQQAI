package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"ahhhqqai/internal/config"
	"ahhhqqai/internal/services"
	"ahhhqqai/internal/storage"
	httptransport "ahhhqqai/internal/transport/http"
	wstransport "ahhhqqai/internal/transport/ws"
)

func main() {
	cfg := config.Load()
	addr := cfg.HTTPAddr

	if err := ensureDBDir(cfg.DBPath); err != nil {
		log.Fatalf("ensure db dir: %v", err)
	}

	db, err := storage.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("close db: %v", err)
		}
	}()

	if err := storage.Migrate(db, cfg.MigrationsPath); err != nil {
		log.Fatalf("migrate db: %v", err)
	}

	roomRepo := storage.NewRoomRepository(db)
	messageRepo := storage.NewMessageRepository(db)

	roomService := services.NewRoomService(roomRepo)
	messageService := services.NewMessageService(roomRepo, messageRepo)
	moderationService := services.NewModerationService(roomRepo)

	hub := wstransport.NewHub()
	go hub.Run()

	router := httptransport.NewRouter(httptransport.RouterDeps{
		Config:     cfg,
		Rooms:      roomService,
		Messages:   messageService,
		Moderation: moderationService,
		Hub:        hub,
	})

	log.Printf("server listening on %s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal(err)
	}
}

func ensureDBDir(path string) error {
	dir := filepath.Dir(path)
	if dir == "." || dir == "" {
		return nil
	}
	return os.MkdirAll(dir, 0o755)
}
