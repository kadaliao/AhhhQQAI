package contract

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"ahhhqqai/tests/testutil"
)

type updateTopicRequest struct {
	Topic string `json:"topic"`
}

type updateStateRequest struct {
	Action string `json:"action"`
}

func TestModerationTopicAndStateContracts(t *testing.T) {
	ts := testutil.NewTestServer(t)
	defer ts.Close()

	room := createRoom(t, ts.Server.URL, "Initial Topic")

	updated := updateTopic(t, ts.Server.URL, room.ID, "New Topic")
	if updated.Topic != "New Topic" {
		t.Fatalf("expected updated topic, got %q", updated.Topic)
	}
	if updated.TopicVersion != room.TopicVersion+1 {
		t.Fatalf("expected topic_version %d, got %d", room.TopicVersion+1, updated.TopicVersion)
	}

	paused := updateState(t, ts.Server.URL, room.ID, "pause")
	if paused.State != "PAUSED" {
		t.Fatalf("expected state PAUSED, got %s", paused.State)
	}

	resumed := updateState(t, ts.Server.URL, room.ID, "resume")
	if resumed.State != "RUNNING" {
		t.Fatalf("expected state RUNNING, got %s", resumed.State)
	}

	stopped := updateState(t, ts.Server.URL, room.ID, "stop")
	if stopped.State != "STOPPED" {
		t.Fatalf("expected state STOPPED, got %s", stopped.State)
	}
}

func updateTopic(t *testing.T, baseURL, roomID, topic string) roomResponse {
	t.Helper()
	payload, _ := json.Marshal(updateTopicRequest{Topic: topic})
	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/rooms/"+roomID+"/topic", bytes.NewReader(payload))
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
	payload, _ := json.Marshal(updateStateRequest{Action: action})
	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/rooms/"+roomID+"/state", bytes.NewReader(payload))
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
