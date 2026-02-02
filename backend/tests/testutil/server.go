package testutil

import (
	"database/sql"
	"path/filepath"
	"runtime"
	"testing"

	"ahhhqqai/internal/config"
	"ahhhqqai/internal/services"
	"ahhhqqai/internal/storage"
	httptransport "ahhhqqai/internal/transport/http"
	wstransport "ahhhqqai/internal/transport/ws"

	"net/http/httptest"
)

type TestServer struct {
	Server         *httptest.Server
	DB             *sql.DB
	Hub            *wstransport.Hub
	Config         config.Config
	RoomService    *services.RoomService
	MessageService *services.MessageService
	Moderation     *services.ModerationService
}

func NewTestServer(t *testing.T) *TestServer {
	t.Helper()

	cfg := config.Config{
		Env:                  "test",
		HTTPAddr:             ":0",
		DBPath:               filepath.Join(t.TempDir(), "test.db"),
		RoomAPIKey:           "",
		RateLimitSender:      1,
		RateLimitSenderBurst: 3,
		RateLimitRoom:        10,
		RateLimitRoomBurst:   10,
		MigrationsPath:       migrationsPath(),
	}

	db, err := storage.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := storage.Migrate(db, cfg.MigrationsPath); err != nil {
		_ = db.Close()
		t.Fatalf("migrate db: %v", err)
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

	srv := httptest.NewServer(router)

	return &TestServer{
		Server:         srv,
		DB:             db,
		Hub:            hub,
		Config:         cfg,
		RoomService:    roomService,
		MessageService: messageService,
		Moderation:     moderationService,
	}
}

func (ts *TestServer) Close() {
	if ts.Server != nil {
		ts.Server.Close()
	}
	if ts.DB != nil {
		_ = ts.DB.Close()
	}
}

func migrationsPath() string {
	_, filename, _, _ := runtime.Caller(0)
	base := filepath.Dir(filename)
	return filepath.Join(base, "..", "..", "internal", "storage", "migrations")
}
