package domain

import "time"

type Message struct {
	ID           int64
	RoomID       string
	Seq          int64
	SenderID     string
	SenderRole   ParticipantRole
	Content      string
	TopicVersion int
	CreatedAt    time.Time
}
