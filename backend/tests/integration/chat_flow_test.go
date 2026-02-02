package integration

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
	Type   string `json:"type"`
	Event  string `json:"event"`
	Seq    int64  `json:"seq"`
	RoomID string `json:"room_id"`
}

func TestCreateJoinBroadcastFlow(t *testing.T) {
	ts := testutil.NewTestServer(t)
	defer ts.Close()

	room := createRoom(t, ts.Server.URL, "integration")

	connA := dialWS(t, ts.Server.URL, room.ID, "agent-a", "agent")
	defer connA.Close()
	connB := dialWS(t, ts.Server.URL, room.ID, "agent-b", "agent")
	defer connB.Close()

	if err := connA.WriteJSON(chatMessage{
		Type:         "chat",
		RoomID:       room.ID,
		Content:      "hello",
		TopicVersion: room.TopicVersion,
	}); err != nil {
		t.Fatalf("write ws: %v", err)
	}

	eventA := readEvent(t, connA)
	eventB := readEvent(t, connB)

	if eventA.Seq != eventB.Seq {
		t.Fatalf("seq mismatch: %d vs %d", eventA.Seq, eventB.Seq)
	}
	if eventA.RoomID != room.ID || eventB.RoomID != room.ID {
		t.Fatalf("room mismatch")
	}
}

type roomResponse struct {
	ID           string `json:"id"`
	Topic        string `json:"topic"`
	TopicVersion int    `json:"topic_version"`
	State        string `json:"state"`
}

func createRoom(t *testing.T, baseURL, topic string) roomResponse {
	t.Helper()
	payload := strings.NewReader("{\"topic\":\"" + topic + "\"}")
	resp, err := http.Post(baseURL+"/api/rooms", "application/json", payload)
	if err != nil {
		t.Fatalf("create room: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode)
	}
	var room roomResponse
	if err := json.NewDecoder(resp.Body).Decode(&room); err != nil {
		t.Fatalf("decode room: %v", err)
	}
	return room
}

func dialWS(t *testing.T, baseURL, roomID, senderID, senderType string) *websocket.Conn {
	t.Helper()
	wsURL := "ws" + strings.TrimPrefix(baseURL, "http") + "/ws?room_id=" + roomID + "&sender_id=" + senderID + "&sender_type=" + senderType
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, http.Header{})
	if err != nil {
		t.Fatalf("dial ws: %v", err)
	}
	return conn
}

func readEvent(t *testing.T, conn *websocket.Conn) messageEvent {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read ws: %v", err)
	}
	var event messageEvent
	if err := json.Unmarshal(data, &event); err != nil {
		t.Fatalf("unmarshal event: %v", err)
	}
	return event
}
