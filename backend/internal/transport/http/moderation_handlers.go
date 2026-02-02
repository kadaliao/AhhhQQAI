package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"ahhhqqai/internal/services"
	wstransport "ahhhqqai/internal/transport/ws"

	"github.com/go-chi/chi/v5"
)

type ModerationHandler struct {
	Moderation *services.ModerationService
	Hub        *wstransport.Hub
}

type updateTopicRequest struct {
	Topic string `json:"topic"`
}

type updateStateRequest struct {
	Action string `json:"action"`
}

func RegisterModerationRoutes(r chi.Router, handler *ModerationHandler) {
	r.Post("/rooms/{room_id}/topic", handler.UpdateTopic)
	r.Post("/rooms/{room_id}/state", handler.UpdateState)
}

func (h *ModerationHandler) UpdateTopic(w http.ResponseWriter, r *http.Request) {
	roomID := chi.URLParam(r, "room_id")
	var req updateTopicRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid json", nil)
		return
	}

	room, err := h.Moderation.UpdateTopic(r.Context(), roomID, req.Topic)
	if err != nil {
		switch err {
		case services.ErrRoomNotFound:
			WriteError(w, http.StatusNotFound, "ROOM_NOT_FOUND", "room not found", nil)
		case services.ErrInvalidTopic:
			WriteError(w, http.StatusBadRequest, "INVALID_TOPIC", "topic required", nil)
		case services.ErrRoomStopped:
			WriteError(w, http.StatusConflict, "ROOM_STOPPED", "room is stopped", nil)
		default:
			WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update topic", nil)
		}
		return
	}

	if h.Hub != nil {
		if payload, err := wstransport.BuildTopicUpdatedEvent(room.ID, room.Topic, room.TopicVersion); err == nil {
			h.Hub.Broadcast(room.ID, payload)
		}
	}
	writeJSON(w, http.StatusOK, toRoomResponse(room))
}

func (h *ModerationHandler) UpdateState(w http.ResponseWriter, r *http.Request) {
	roomID := chi.URLParam(r, "room_id")
	var req updateStateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid json", nil)
		return
	}
	req.Action = strings.TrimSpace(req.Action)
	if req.Action == "" {
		WriteError(w, http.StatusBadRequest, "INVALID_ACTION", "action required", nil)
		return
	}

	room, err := h.Moderation.UpdateState(r.Context(), roomID, req.Action)
	if err != nil {
		switch err {
		case services.ErrRoomNotFound:
			WriteError(w, http.StatusNotFound, "ROOM_NOT_FOUND", "room not found", nil)
		case services.ErrInvalidAction:
			WriteError(w, http.StatusBadRequest, "INVALID_ACTION", "invalid action", nil)
		case services.ErrInvalidTransition:
			WriteError(w, http.StatusBadRequest, "INVALID_STATE_TRANSITION", "invalid state transition", nil)
		default:
			WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update state", nil)
		}
		return
	}

	if h.Hub != nil {
		if payload, err := wstransport.BuildRoomStateEvent(room.ID, room.State); err == nil {
			h.Hub.Broadcast(room.ID, payload)
		}
	}
	writeJSON(w, http.StatusOK, toRoomResponse(room))
}
