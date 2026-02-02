package contract

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"ahhhqqai/tests/testutil"
)

type roomResponse struct {
	ID           string `json:"id"`
	Topic        string `json:"topic"`
	TopicVersion int    `json:"topic_version"`
	State        string `json:"state"`
	Seq          int64  `json:"seq"`
}

type createRoomRequest struct {
	Topic string `json:"topic"`
}

func TestRoomCreateGetReplayContracts(t *testing.T) {
	ts := testutil.NewTestServer(t)
	defer ts.Close()

	created := createRoom(t, ts.Server.URL, "Should AI vote?")
	if created.ID == "" {
		t.Fatalf("expected room id")
	}
	if created.TopicVersion != 1 {
		t.Fatalf("expected topic_version 1, got %d", created.TopicVersion)
	}
	if created.State != "RUNNING" {
		t.Fatalf("expected state RUNNING, got %s", created.State)
	}

	got := getRoom(t, ts.Server.URL, created.ID)
	if got.ID != created.ID || got.Topic != created.Topic {
		t.Fatalf("room mismatch: %+v vs %+v", got, created)
	}

	messages := getMessages(t, ts.Server.URL, created.ID)
	if len(messages) != 0 {
		t.Fatalf("expected no messages, got %d", len(messages))
	}
}

func TestRoomListRunningContracts(t *testing.T) {
	ts := testutil.NewTestServer(t)
	defer ts.Close()

	roomA := createRoom(t, ts.Server.URL, "Topic A")
	roomB := createRoom(t, ts.Server.URL, "Topic B")

	rooms := listRooms(t, ts.Server.URL, "RUNNING")
	if len(rooms) < 2 {
		t.Fatalf("expected at least 2 rooms, got %d", len(rooms))
	}

	foundA := false
	foundB := false
	for _, room := range rooms {
		if room.ID == roomA.ID {
			foundA = true
		}
		if room.ID == roomB.ID {
			foundB = true
		}
	}
	if !foundA || !foundB {
		t.Fatalf("expected created rooms in list")
	}
}

func TestAgentGuideContract(t *testing.T) {
	ts := testutil.NewTestServer(t)
	defer ts.Close()

	resp, err := http.Get(ts.Server.URL + "/agents/guide")
	if err != nil {
		t.Fatalf("get guide: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
}

func createRoom(t *testing.T, baseURL, topic string) roomResponse {
	t.Helper()

	payload, _ := json.Marshal(createRoomRequest{Topic: topic})
	resp, err := http.Post(baseURL+"/api/rooms", "application/json", bytes.NewReader(payload))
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

func getRoom(t *testing.T, baseURL, roomID string) roomResponse {
	t.Helper()

	resp, err := http.Get(baseURL + "/api/rooms/" + roomID)
	if err != nil {
		t.Fatalf("get room: %v", err)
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

func getMessages(t *testing.T, baseURL, roomID string) []map[string]any {
	t.Helper()

	resp, err := http.Get(baseURL + "/api/rooms/" + roomID + "/messages?limit=20")
	if err != nil {
		t.Fatalf("get messages: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	var messages []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&messages); err != nil {
		t.Fatalf("decode messages: %v", err)
	}
	return messages
}

func listRooms(t *testing.T, baseURL, state string) []roomResponse {
	t.Helper()

	req, err := http.NewRequest(http.MethodGet, baseURL+"/api/rooms?state="+state, nil)
	if err != nil {
		t.Fatalf("build list rooms request: %v", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("list rooms: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	var rooms []roomResponse
	if err := json.NewDecoder(resp.Body).Decode(&rooms); err != nil {
		t.Fatalf("decode rooms: %v", err)
	}
	return rooms
}
