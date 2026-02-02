package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"ahhhqqai/internal/domain"
	"ahhhqqai/internal/storage"
)

var ErrInvalidTopic = errors.New("invalid topic")

type RoomService struct {
	repo storage.RoomRepository
}

func NewRoomService(repo storage.RoomRepository) *RoomService {
	return &RoomService{repo: repo}
}

func (s *RoomService) Create(ctx context.Context, topic string) (*domain.Room, error) {
	topic = strings.TrimSpace(topic)
	if topic == "" {
		return nil, ErrInvalidTopic
	}

	now := time.Now().UTC()
	room := &domain.Room{
		ID:           generateID(),
		Topic:        topic,
		TopicVersion: 1,
		State:        domain.RoomRunning,
		Seq:          0,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.Create(ctx, room); err != nil {
		return nil, err
	}
	return room, nil
}

func (s *RoomService) Get(ctx context.Context, roomID string) (*domain.Room, error) {
	return s.repo.Get(ctx, roomID)
}

func (s *RoomService) Update(ctx context.Context, room *domain.Room) error {
	return s.repo.Update(ctx, room)
}

func (s *RoomService) ListByState(ctx context.Context, state domain.RoomState, limit int) ([]domain.Room, error) {
	return s.repo.ListByState(ctx, state, limit)
}

func generateID() string {
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
