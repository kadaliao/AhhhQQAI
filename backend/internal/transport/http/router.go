package http

import (
	"net/http"

	"ahhhqqai/internal/config"
	"ahhhqqai/internal/services"
	wstransport "ahhhqqai/internal/transport/ws"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type RouterDeps struct {
	Config     config.Config
	Rooms      *services.RoomService
	Messages   *services.MessageService
	Moderation *services.ModerationService
	Hub        *wstransport.Hub
}

func NewRouter(deps RouterDeps) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(CORSMiddleware)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	RegisterAgentGuideRoutes(r, deps.Config)

	r.Route("/api", func(api chi.Router) {
		api.Use(RequireAPIKey(deps.Config))
		RegisterRoomRoutes(api, &RoomHandler{Rooms: deps.Rooms, Messages: deps.Messages})
		if deps.Moderation != nil {
			RegisterModerationRoutes(api, &ModerationHandler{Moderation: deps.Moderation, Hub: deps.Hub})
		}
	})

	if deps.Hub != nil {
		wsHandler := wstransport.NewChatHandler(deps.Hub, deps.Rooms, deps.Messages, deps.Config)
		r.Get("/ws", wsHandler.ServeHTTP)
	}

	return r
}
