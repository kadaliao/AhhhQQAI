package domain

import "time"

type RoomState string

const (
	RoomRunning RoomState = "RUNNING"
	RoomPaused  RoomState = "PAUSED"
	RoomStopped RoomState = "STOPPED"
)

type Room struct {
	ID           string
	Topic        string
	TopicVersion int
	State        RoomState
	Seq          int64
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
