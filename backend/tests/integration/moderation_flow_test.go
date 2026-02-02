package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"ahhhqqai/tests/testutil"

	"github.com/gorilla/websocket"
)

type moderationEvent struct {
	Type                 string `json:"type"`
	Event                string `json:"event"`
	RoomID               string `json:"room_id"`
	Seq                  int64  `json:"seq"`
	Topic                string `json:"topic"`
	TopicVersion         int    `json:"topic_version"`
	State                string `json:"state"`
	Code                 string `json:"code"`
	ExpectedTopicVersion *int   `json:"expected_topic_version"`
}

func TestModerationFlow(t *testing.T) {
	ts := testutil.NewTestServer(t)
	defer ts.Close()

	room := createRoom(t, ts.Server.URL, "Start Topic")

	adminConn := dialWS(t, ts.Server.URL, room.ID, "admin-1", "admin")
	defer adminConn.Close()
	viewerConn := dialWS(t, ts.Server.URL, room.ID, "viewer-1", "viewer")
	defer viewerConn.Close()

	updated := updateTopic(t, ts.Server.URL, room.ID, "Next Topic")
	if updated.TopicVersion != room.TopicVersion+1 {
		t.Fatalf("expected topic_version %d, got %d", room.TopicVersion+1, updated.TopicVersion)
	}

	adminTopicEvent := readWSEvent(t, adminConn)
	viewerTopicEvent := readWSEvent(t, viewerConn)
	if adminTopicEvent.Event != "topic_updated" || viewerTopicEvent.Event != "topic_updated" {
		t.Fatalf("expected topic_updated event")
	}
	if adminTopicEvent.TopicVersion != updated.TopicVersion || viewerTopicEvent.TopicVersion != updated.TopicVersion {
		t.Fatalf("topic_version mismatch: %d vs %d", adminTopicEvent.TopicVersion, viewerTopicEvent.TopicVersion)
	}

	if err := viewerConn.WriteJSON(chatMessage{
		Type:         "chat",
		RoomID:       room.ID,
		Content:      "stale message",
		TopicVersion: room.TopicVersion,
	}); err != nil {
		t.Fatalf("write ws: %v", err)
	}
	staleErr := readWSEvent(t, viewerConn)
	if staleErr.Event != "error" || staleErr.Code != "TOPIC_VERSION_MISMATCH" {
		t.Fatalf("expected TOPIC_VERSION_MISMATCH, got %+v", staleErr)
	}
	if staleErr.ExpectedTopicVersion == nil || *staleErr.ExpectedTopicVersion != updated.TopicVersion {
		t.Fatalf("expected expected_topic_version %d, got %+v", updated.TopicVersion, staleErr.ExpectedTopicVersion)
	}

	paused := updateState(t, ts.Server.URL, room.ID, "pause")
	if paused.State != "PAUSED" {
		t.Fatalf("expected state PAUSED, got %s", paused.State)
	}

	adminPause := readWSEvent(t, adminConn)
	viewerPause := readWSEvent(t, viewerConn)
	if adminPause.Event != "room_state" || viewerPause.Event != "room_state" {
		t.Fatalf("expected room_state event")
	}
	if adminPause.State != "PAUSED" || viewerPause.State != "PAUSED" {
		t.Fatalf("expected PAUSED state")
	}

	if err := viewerConn.WriteJSON(chatMessage{
		Type:         "chat",
		RoomID:       room.ID,
		Content:      "blocked message",
		TopicVersion: updated.TopicVersion,
	}); err != nil {
		t.Fatalf("write ws: %v", err)
	}
	blocked := readWSEvent(t, viewerConn)
	if blocked.Event != "error" || blocked.Code != "ROOM_NOT_RUNNING" {
		t.Fatalf("expected ROOM_NOT_RUNNING, got %+v", blocked)
	}

	resumed := updateState(t, ts.Server.URL, room.ID, "resume")
	if resumed.State != "RUNNING" {
		t.Fatalf("expected state RUNNING, got %s", resumed.State)
	}

	adminResume := readWSEvent(t, adminConn)
	viewerResume := readWSEvent(t, viewerConn)
	if adminResume.State != "RUNNING" || viewerResume.State != "RUNNING" {
		t.Fatalf("expected RUNNING state")
	}

	if err := viewerConn.WriteJSON(chatMessage{
		Type:         "chat",
		RoomID:       room.ID,
		Content:      "allowed message",
		TopicVersion: updated.TopicVersion,
	}); err != nil {
		t.Fatalf("write ws: %v", err)
	}
	viewerMsg := readWSEvent(t, viewerConn)
	if viewerMsg.Event != "message" {
		t.Fatalf("expected message event, got %+v", viewerMsg)
	}
	adminMsg := readWSEvent(t, adminConn)
	if adminMsg.Event != "message" {
		t.Fatalf("expected message event for admin, got %+v", adminMsg)
	}

	stopped := updateState(t, ts.Server.URL, room.ID, "stop")
	if stopped.State != "STOPPED" {
		t.Fatalf("expected state STOPPED, got %s", stopped.State)
	}

	adminStop := readWSEvent(t, adminConn)
	viewerStop := readWSEvent(t, viewerConn)
	if adminStop.State != "STOPPED" || viewerStop.State != "STOPPED" {
		t.Fatalf("expected STOPPED state")
	}

	if err := viewerConn.WriteJSON(chatMessage{
		Type:         "chat",
		RoomID:       room.ID,
		Content:      "blocked after stop",
		TopicVersion: updated.TopicVersion,
	}); err != nil {
		t.Fatalf("write ws: %v", err)
	}
	stoppedErr := readWSEvent(t, viewerConn)
	if stoppedErr.Event != "error" || stoppedErr.Code != "ROOM_NOT_RUNNING" {
		t.Fatalf("expected ROOM_NOT_RUNNING after stop, got %+v", stoppedErr)
	}
}

func updateTopic(t *testing.T, baseURL, roomID, topic string) roomResponse {
	t.Helper()
	payload := map[string]string{"topic": topic}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/rooms/"+roomID+"/topic", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("build update topic request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("update topic: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	var room roomResponse
	if err := json.NewDecoder(resp.Body).Decode(&room); err != nil {
		t.Fatalf("decode room: %v", err)
	}
	return room
}

func updateState(t *testing.T, baseURL, roomID, action string) roomResponse {
	t.Helper()
	payload := map[string]string{"action": action}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/rooms/"+roomID+"/state", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("build update state request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("update state: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	var room roomResponse
	if err := json.NewDecoder(resp.Body).Decode(&room); err != nil {
		t.Fatalf("decode room: %v", err)
	}
	return room
}

func readWSEvent(t *testing.T, conn *websocket.Conn) moderationEvent {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read ws: %v", err)
	}
	var event moderationEvent
	if err := json.Unmarshal(data, &event); err != nil {
		t.Fatalf("unmarshal event: %v", err)
	}
	return event
}
