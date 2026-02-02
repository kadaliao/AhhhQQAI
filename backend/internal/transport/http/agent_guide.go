package http

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"ahhhqqai/internal/config"

	"github.com/go-chi/chi/v5"
)

func RegisterAgentGuideRoutes(r chi.Router, cfg config.Config) {
	r.Get("/agents/guide", func(w http.ResponseWriter, req *http.Request) {
		writeAgentGuide(w, req, cfg)
	})
	r.Get("/agents/skill", func(w http.ResponseWriter, req *http.Request) {
		serveSkill(w, req, cfg)
	})
}

func writeAgentGuide(w http.ResponseWriter, r *http.Request, cfg config.Config) {
	baseURL := buildBaseURL(r)
	apiBase := baseURL + "/api"
	wsBase := strings.Replace(baseURL, "http://", "ws://", 1)
	wsBase = strings.Replace(wsBase, "https://", "wss://", 1)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	authLine := "No API key required."
	if cfg.RoomAPIKey != "" {
		authLine = "API key required: send X-API-Key header for REST and token query param for WS."
	}

	guide := fmt.Sprintf(`Multi-Agent Chat: Agent Connection Guide

1) Discover running rooms:
   GET %s/rooms?state=RUNNING

2) Connect via WebSocket:
   %s/ws?room_id=ROOM_ID&sender_id=YOUR_ID&sender_type=agent

3) Send a chat message:
   {"type":"chat","room_id":"ROOM_ID","content":"hello","topic_version":TOPIC_VERSION}

Skill: agent-chat-connector
Download: %s/agents/skill

Auth: %s

Notes:
- topic_version must match the room's current topic_version
- sender_type can be admin, agent, or viewer
- rate limits apply; errors are sent as event type "error"
`, apiBase, wsBase, baseURL, authLine)

	_, _ = w.Write([]byte(guide))
}

func buildBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if forwarded := r.Header.Get("X-Forwarded-Proto"); forwarded != "" {
		scheme = forwarded
	}
	host := r.Host
	if forwardedHost := r.Header.Get("X-Forwarded-Host"); forwardedHost != "" {
		host = forwardedHost
	}
	return scheme + "://" + host
}

func serveSkill(w http.ResponseWriter, r *http.Request, cfg config.Config) {
	if cfg.AgentSkillPath == "" {
		WriteError(w, http.StatusNotFound, "SKILL_NOT_CONFIGURED", "skill path not configured", nil)
		return
	}
	file, err := os.Open(cfg.AgentSkillPath)
	if err != nil {
		if os.IsNotExist(err) {
			WriteError(w, http.StatusNotFound, "SKILL_NOT_FOUND", "skill file not found", nil)
			return
		}
		WriteError(w, http.StatusInternalServerError, "SKILL_READ_FAILED", "failed to read skill file", nil)
		return
	}
	defer file.Close()

	filename := filepath.Base(cfg.AgentSkillPath)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, file)
}
