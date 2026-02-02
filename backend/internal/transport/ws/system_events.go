package ws

import (
	"encoding/json"
	"time"

	"ahhhqqai/internal/domain"
)

type topicUpdatedEvent struct {
	Type         string `json:"type"`
	Event        string `json:"event"`
	RoomID       string `json:"room_id"`
	Topic        string `json:"topic"`
	TopicVersion int    `json:"topic_version"`
	Ts           int64  `json:"ts"`
}

type roomStateEvent struct {
	Type   string `json:"type"`
	Event  string `json:"event"`
	RoomID string `json:"room_id"`
	State  string `json:"state"`
	Ts     int64  `json:"ts"`
}

func BuildTopicUpdatedEvent(roomID, topic string, version int) ([]byte, error) {
	payload := topicUpdatedEvent{
		Type:         "event",
		Event:        "topic_updated",
		RoomID:       roomID,
		Topic:        topic,
		TopicVersion: version,
		Ts:           time.Now().UTC().Unix(),
	}
	return json.Marshal(payload)
}

func BuildRoomStateEvent(roomID string, state domain.RoomState) ([]byte, error) {
	payload := roomStateEvent{
		Type:   "event",
		Event:  "room_state",
		RoomID: roomID,
		State:  string(state),
		Ts:     time.Now().UTC().Unix(),
	}
	return json.Marshal(payload)
}
