package http

import (
	"net/http"

	"ahhhqqai/internal/config"
)

func RequireAPIKey(cfg config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if cfg.RoomAPIKey == "" {
				next.ServeHTTP(w, r)
				return
			}
			if r.Header.Get("X-API-Key") != cfg.RoomAPIKey {
				WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid api key", nil)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
