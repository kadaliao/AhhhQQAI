package ws

import (
	"encoding/json"
	"net/http"
	"strings"

	"ahhhqqai/internal/config"
	"ahhhqqai/internal/domain"
	"ahhhqqai/internal/ratelimit"
	"ahhhqqai/internal/services"

	"github.com/gorilla/websocket"
)

type ChatHandler struct {
	hub      *Hub
	rooms    *services.RoomService
	messages *services.MessageService
	cfg      config.Config
	senders  *ratelimit.Limiter
	roomsRL  *ratelimit.Limiter
	upgrader websocket.Upgrader
}

type chatMessage struct {
	Type         string `json:"type"`
	RoomID       string `json:"room_id"`
	Content      string `json:"content"`
	TopicVersion int    `json:"topic_version"`
}

type messageEvent struct {
	Type         string `json:"type"`
	Event        string `json:"event"`
	Seq          int64  `json:"seq"`
	RoomID       string `json:"room_id"`
	SenderID     string `json:"sender_id"`
	SenderType   string `json:"sender_type"`
	Content      string `json:"content"`
	TopicVersion int    `json:"topic_version"`
	Ts           int64  `json:"ts"`
}

func NewChatHandler(hub *Hub, rooms *services.RoomService, messages *services.MessageService, cfg config.Config) *ChatHandler {
	return &ChatHandler{
		hub:      hub,
		rooms:    rooms,
		messages: messages,
		cfg:      cfg,
		senders:  ratelimit.NewLimiter(domain.ScopeSender, cfg.RateLimitSender, cfg.RateLimitSenderBurst),
		roomsRL:  ratelimit.NewLimiter(domain.ScopeRoom, cfg.RateLimitRoom, cfg.RateLimitRoomBurst),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return isOriginAllowed(cfg.WSAllowedOrigins, r.Header.Get("Origin"))
			},
		},
	}
}

func (h *ChatHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := ValidateToken(h.cfg, r); err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	roomID := strings.TrimSpace(r.URL.Query().Get("room_id"))
	if roomID == "" {
		http.Error(w, "room_id required", http.StatusBadRequest)
		return
	}

	room, err := h.rooms.Get(r.Context(), roomID)
	if err != nil {
		http.Error(w, "failed to load room", http.StatusInternalServerError)
		return
	}
	if room == nil {
		http.Error(w, "room not found", http.StatusNotFound)
		return
	}

	senderID := strings.TrimSpace(r.URL.Query().Get("sender_id"))
	if senderID == "" {
		senderID = "guest"
	}
	role := parseRole(r.URL.Query().Get("sender_type"))

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	client := NewClient(h.hub, conn, roomID)
	h.hub.register <- client
	go client.writePump()

	configureReadConn(conn)
	defer func() {
		h.hub.unregister <- client
		_ = conn.Close()
	}()

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			break
		}
		if err := h.handleMessage(r, client, senderID, role, data); err != nil {
			if protocolErr, ok := err.(*ProtocolError); ok {
				payload, encErr := BuildErrorEvent(protocolErr.Code, protocolErr.ExpectedTopicVersion)
				if encErr == nil {
					client.send <- payload
				}
				continue
			}
			break
		}
	}
}

func (h *ChatHandler) handleMessage(r *http.Request, client *Client, senderID string, role domain.ParticipantRole, data []byte) error {
	var msg chatMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return &ProtocolError{Code: "INVALID_MESSAGE"}
	}
	if msg.Type != "chat" {
		return &ProtocolError{Code: "INVALID_MESSAGE"}
	}
	if msg.RoomID != client.roomID {
		return &ProtocolError{Code: "ROOM_MISMATCH"}
	}
	if strings.TrimSpace(msg.Content) == "" {
		return &ProtocolError{Code: "EMPTY_MESSAGE"}
	}

	room, err := h.rooms.Get(r.Context(), client.roomID)
	if err != nil {
		return err
	}
	if room == nil {
		return &ProtocolError{Code: "ROOM_NOT_FOUND"}
	}
	if room.State != domain.RoomRunning {
		return &ProtocolError{Code: "ROOM_NOT_RUNNING"}
	}
	if msg.TopicVersion != room.TopicVersion {
		return &ProtocolError{Code: "TOPIC_VERSION_MISMATCH", ExpectedTopicVersion: &room.TopicVersion}
	}

	if err := h.senders.Allow(senderKey(client.roomID, senderID)); err != nil {
		return &ProtocolError{Code: RateLimitCode(domain.ScopeSender)}
	}
	if err := h.roomsRL.Allow(client.roomID); err != nil {
		return &ProtocolError{Code: RateLimitCode(domain.ScopeRoom)}
	}

	stored, err := h.messages.Append(r.Context(), client.roomID, senderID, role, msg.Content, msg.TopicVersion)
	if err != nil {
		switch e := err.(type) {
		case *services.TopicMismatchError:
			return &ProtocolError{Code: "TOPIC_VERSION_MISMATCH", ExpectedTopicVersion: &e.Expected}
		default:
			if err == services.ErrRoomNotFound {
				return &ProtocolError{Code: "ROOM_NOT_FOUND"}
			}
			if err == services.ErrRoomNotRunning {
				return &ProtocolError{Code: "ROOM_NOT_RUNNING"}
			}
			return err
		}
	}

	event := messageEvent{
		Type:         "event",
		Event:        "message",
		Seq:          stored.Seq,
		RoomID:       stored.RoomID,
		SenderID:     senderID,
		SenderType:   strings.ToLower(string(role)),
		Content:      stored.Content,
		TopicVersion: stored.TopicVersion,
		Ts:           stored.CreatedAt.Unix(),
	}
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	h.hub.Broadcast(client.roomID, payload)
	return nil
}

type ProtocolError struct {
	Code                 string
	ExpectedTopicVersion *int
}

func (e *ProtocolError) Error() string {
	return e.Code
}

func parseRole(raw string) domain.ParticipantRole {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "admin":
		return domain.RoleAdmin
	case "agent":
		return domain.RoleAgent
	default:
		return domain.RoleViewer
	}
}

func senderKey(roomID, senderID string) string {
	return roomID + ":" + senderID
}

func isOriginAllowed(allowed []string, origin string) bool {
	if len(allowed) == 0 {
		return true
	}
	if origin == "" {
		return true
	}
	for _, candidate := range allowed {
		if origin == candidate {
			return true
		}
	}
	return false
}
