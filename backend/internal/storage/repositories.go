package storage

import (
	"context"

	"ahhhqqai/internal/domain"
)

type RoomRepository interface {
	Create(ctx context.Context, room *domain.Room) error
	Get(ctx context.Context, roomID string) (*domain.Room, error)
	Update(ctx context.Context, room *domain.Room) error
	ListByState(ctx context.Context, state domain.RoomState, limit int) ([]domain.Room, error)
}

type MessageRepository interface {
	Append(ctx context.Context, message *domain.Message) error
	ListRecent(ctx context.Context, roomID string, limit int) ([]domain.Message, error)
}

type ParticipantRepository interface {
	Upsert(ctx context.Context, participant *domain.Participant) error
	ListByRoom(ctx context.Context, roomID string) ([]domain.Participant, error)
}
