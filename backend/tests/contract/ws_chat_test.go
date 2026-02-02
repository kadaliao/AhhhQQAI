package contract

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"ahhhqqai/tests/testutil"

	"github.com/gorilla/websocket"
)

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

func TestWSChatSchemaContract(t *testing.T) {
	ts := testutil.NewTestServer(t)
	defer ts.Close()

	room := createRoom(t, ts.Server.URL, "WebSocket Chat")

	wsURL := toWSURL(ts.Server.URL) + "/ws?room_id=" + room.ID + "&sender_id=agent-alice&sender_type=agent"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, http.Header{})
	if err != nil {
		t.Fatalf("dial ws: %v", err)
	}
	defer conn.Close()

	if err := conn.WriteJSON(chatMessage{
		Type:         "chat",
		RoomID:       room.ID,
		Content:      "hello world",
		TopicVersion: room.TopicVersion,
	}); err != nil {
		t.Fatalf("write ws: %v", err)
	}

	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read ws: %v", err)
	}

	var event messageEvent
	if err := json.Unmarshal(data, &event); err != nil {
		t.Fatalf("unmarshal event: %v", err)
	}

	if event.Type != "event" || event.Event != "message" {
		t.Fatalf("unexpected event type: %+v", event)
	}
	if event.RoomID != room.ID || event.TopicVersion != room.TopicVersion {
		t.Fatalf("room or topic mismatch: %+v", event)
	}
	if event.Seq != 1 {
		t.Fatalf("expected seq 1, got %d", event.Seq)
	}
	if event.SenderID != "agent-alice" || event.SenderType != "agent" {
		t.Fatalf("unexpected sender: %+v", event)
	}
}

func toWSURL(httpURL string) string {
	return "ws" + strings.TrimPrefix(httpURL, "http")
}
