package domain

import "time"

type ParticipantRole string

type ParticipantStatus string

const (
	RoleAdmin  ParticipantRole = "ADMIN"
	RoleViewer ParticipantRole = "VIEWER"
	RoleAgent  ParticipantRole = "AGENT"
)

const (
	StatusConnected    ParticipantStatus = "CONNECTED"
	StatusDisconnected ParticipantStatus = "DISCONNECTED"
)

type Participant struct {
	ID          string
	RoomID      string
	Role        ParticipantRole
	DisplayName string
	Status      ParticipantStatus
	LastSeenAt  time.Time
}
