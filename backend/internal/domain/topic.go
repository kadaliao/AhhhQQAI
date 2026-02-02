package domain

import "time"

type Topic struct {
	RoomID    string
	Topic     string
	Version   int
	UpdatedAt time.Time
}
