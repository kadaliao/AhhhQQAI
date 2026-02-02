package integration

import (
	"encoding/json"
	"testing"
	"time"

	"ahhhqqai/tests/testutil"

	"github.com/gorilla/websocket"
)

type rateLimitEvent struct {
	Type  string `json:"type"`
	Event string `json:"event"`
	Code  string `json:"code"`
}

func TestRateLimitSender(t *testing.T) {
	ts := testutil.NewTestServerWithRateLimits(t, 1, 2, 100, 100)
	defer ts.Close()

	room := createRoom(t, ts.Server.URL, "ratelimit sender")
	conn := dialWS(t, ts.Server.URL, room.ID, "sender-a", "viewer")
	defer conn.Close()

	if err := conn.WriteJSON(chatMessage{
		Type:         "chat",
		RoomID:       room.ID,
		Content:      "one",
		TopicVersion: room.TopicVersion,
	}); err != nil {
		t.Fatalf("write ws: %v", err)
	}
	first := readRateLimitEvent(t, conn)
	if first.Event != "message" {
		t.Fatalf("expected message, got %+v", first)
	}

	if err := conn.WriteJSON(chatMessage{
		Type:         "chat",
		RoomID:       room.ID,
		Content:      "two",
		TopicVersion: room.TopicVersion,
	}); err != nil {
		t.Fatalf("write ws: %v", err)
	}
	second := readRateLimitEvent(t, conn)
	if second.Event != "message" {
		t.Fatalf("expected message, got %+v", second)
	}

	if err := conn.WriteJSON(chatMessage{
		Type:         "chat",
		RoomID:       room.ID,
		Content:      "three",
		TopicVersion: room.TopicVersion,
	}); err != nil {
		t.Fatalf("write ws: %v", err)
	}
	limited := readRateLimitEvent(t, conn)
	if limited.Event != "error" || limited.Code != "RATE_LIMIT_SENDER" {
		t.Fatalf("expected RATE_LIMIT_SENDER, got %+v", limited)
	}
}

func TestRateLimitRoom(t *testing.T) {
	ts := testutil.NewTestServerWithRateLimits(t, 100, 100, 1, 1)
	defer ts.Close()

	room := createRoom(t, ts.Server.URL, "ratelimit room")
	conn := dialWS(t, ts.Server.URL, room.ID, "sender-b", "viewer")
	defer conn.Close()

	if err := conn.WriteJSON(chatMessage{
		Type:         "chat",
		RoomID:       room.ID,
		Content:      "one",
		TopicVersion: room.TopicVersion,
	}); err != nil {
		t.Fatalf("write ws: %v", err)
	}
	first := readRateLimitEvent(t, conn)
	if first.Event != "message" {
		t.Fatalf("expected message, got %+v", first)
	}

	if err := conn.WriteJSON(chatMessage{
		Type:         "chat",
		RoomID:       room.ID,
		Content:      "two",
		TopicVersion: room.TopicVersion,
	}); err != nil {
		t.Fatalf("write ws: %v", err)
	}
	limited := readRateLimitEvent(t, conn)
	if limited.Event != "error" || limited.Code != "RATE_LIMIT_ROOM" {
		t.Fatalf("expected RATE_LIMIT_ROOM, got %+v", limited)
	}
}

func readRateLimitEvent(t *testing.T, conn *websocket.Conn) rateLimitEvent {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read ws: %v", err)
	}
	var event rateLimitEvent
	if err := json.Unmarshal(data, &event); err != nil {
		t.Fatalf("unmarshal event: %v", err)
	}
	return event
}
