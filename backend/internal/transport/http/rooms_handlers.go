package http

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"ahhhqqai/internal/domain"
	"ahhhqqai/internal/services"

	"github.com/go-chi/chi/v5"
)

type RoomHandler struct {
	Rooms    *services.RoomService
	Messages *services.MessageService
}

type createRoomRequest struct {
	Topic string `json:"topic"`
}

type roomResponse struct {
	ID           string `json:"id"`
	Topic        string `json:"topic"`
	TopicVersion int    `json:"topic_version"`
	State        string `json:"state"`
	Seq          int64  `json:"seq"`
}

type messageResponse struct {
	RoomID       string `json:"room_id"`
	Seq          int64  `json:"seq"`
	SenderID     string `json:"sender_id"`
	SenderType   string `json:"sender_type"`
	Content      string `json:"content"`
	TopicVersion int    `json:"topic_version"`
	Ts           int64  `json:"ts"`
}

func RegisterRoomRoutes(r chi.Router, handler *RoomHandler) {
	r.Post("/rooms", handler.CreateRoom)
	r.Get("/rooms", handler.ListRooms)
	r.Get("/rooms/{room_id}", handler.GetRoom)
	r.Get("/rooms/{room_id}/messages", handler.ListMessages)
}

func (h *RoomHandler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	var req createRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid json", nil)
		return
	}
	room, err := h.Rooms.Create(r.Context(), req.Topic)
	if err != nil {
		if err == services.ErrInvalidTopic {
			WriteError(w, http.StatusBadRequest, "INVALID_TOPIC", "topic required", nil)
			return
		}
		WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create room", nil)
		return
	}

	writeJSON(w, http.StatusCreated, toRoomResponse(room))
}

func (h *RoomHandler) GetRoom(w http.ResponseWriter, r *http.Request) {
	roomID := chi.URLParam(r, "room_id")
	room, err := h.Rooms.Get(r.Context(), roomID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch room", nil)
		return
	}
	if room == nil {
		WriteError(w, http.StatusNotFound, "ROOM_NOT_FOUND", "room not found", nil)
		return
	}
	writeJSON(w, http.StatusOK, toRoomResponse(room))
}

func (h *RoomHandler) ListMessages(w http.ResponseWriter, r *http.Request) {
	roomID := chi.URLParam(r, "room_id")
	limit := 100
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}
	if limit <= 0 {
		WriteError(w, http.StatusBadRequest, "INVALID_LIMIT", "limit must be positive", nil)
		return
	}
	if limit > 500 {
		limit = 500
	}

	messages, err := h.Messages.ListRecent(r.Context(), roomID, limit)
	if err != nil {
		if err == services.ErrRoomNotFound {
			WriteError(w, http.StatusNotFound, "ROOM_NOT_FOUND", "room not found", nil)
			return
		}
		WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list messages", nil)
		return
	}

	resp := make([]messageResponse, 0, len(messages))
	for _, msg := range messages {
		resp = append(resp, toMessageResponse(msg))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *RoomHandler) ListRooms(w http.ResponseWriter, r *http.Request) {
	state := strings.TrimSpace(r.URL.Query().Get("state"))
	if state == "" {
		state = string(domain.RoomRunning)
	}
	parsedState := domain.RoomState(strings.ToUpper(state))
	switch parsedState {
	case domain.RoomRunning, domain.RoomPaused, domain.RoomStopped:
	default:
		WriteError(w, http.StatusBadRequest, "INVALID_STATE", "state must be RUNNING, PAUSED, or STOPPED", nil)
		return
	}

	limit := 50
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}
	if limit <= 0 {
		WriteError(w, http.StatusBadRequest, "INVALID_LIMIT", "limit must be positive", nil)
		return
	}
	if limit > 500 {
		limit = 500
	}

	rooms, err := h.Rooms.ListByState(r.Context(), parsedState, limit)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list rooms", nil)
		return
	}

	resp := make([]roomResponse, 0, len(rooms))
	for i := range rooms {
		room := rooms[i]
		resp = append(resp, toRoomResponse(&room))
	}
	writeJSON(w, http.StatusOK, resp)
}

func toRoomResponse(room *domain.Room) roomResponse {
	return roomResponse{
		ID:           room.ID,
		Topic:        room.Topic,
		TopicVersion: room.TopicVersion,
		State:        string(room.State),
		Seq:          room.Seq,
	}
}

func toMessageResponse(msg domain.Message) messageResponse {
	return messageResponse{
		RoomID:       msg.RoomID,
		Seq:          msg.Seq,
		SenderID:     msg.SenderID,
		SenderType:   strings.ToLower(string(msg.SenderRole)),
		Content:      msg.Content,
		TopicVersion: msg.TopicVersion,
		Ts:           msg.CreatedAt.Unix(),
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
