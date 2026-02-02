package ws

import (
	"errors"
	"net/http"

	"ahhhqqai/internal/config"
)

var ErrUnauthorized = errors.New("unauthorized")

func ValidateToken(cfg config.Config, r *http.Request) error {
	if cfg.RoomAPIKey == "" {
		return nil
	}
	if r.URL.Query().Get("token") != cfg.RoomAPIKey {
		return ErrUnauthorized
	}
	return nil
}
