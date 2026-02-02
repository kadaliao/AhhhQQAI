package services

import (
	"context"
	"errors"
	"strings"

	"ahhhqqai/internal/domain"
	"ahhhqqai/internal/storage"
)

var ErrInvalidAction = errors.New("invalid action")
var ErrInvalidTransition = errors.New("invalid transition")
var ErrRoomStopped = errors.New("room stopped")

type ModerationService struct {
	roomRepo storage.RoomRepository
}

func NewModerationService(roomRepo storage.RoomRepository) *ModerationService {
	return &ModerationService{roomRepo: roomRepo}
}

func (s *ModerationService) UpdateTopic(ctx context.Context, roomID, topic string) (*domain.Room, error) {
	room, err := s.roomRepo.Get(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, ErrRoomNotFound
	}
	if room.State == domain.RoomStopped {
		return nil, ErrRoomStopped
	}

	topic = strings.TrimSpace(topic)
	if topic == "" {
		return nil, ErrInvalidTopic
	}

	room.Topic = topic
	room.TopicVersion++
	if err := s.roomRepo.Update(ctx, room); err != nil {
		return nil, err
	}
	return room, nil
}

func (s *ModerationService) UpdateState(ctx context.Context, roomID, action string) (*domain.Room, error) {
	room, err := s.roomRepo.Get(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, ErrRoomNotFound
	}

	action = strings.ToLower(strings.TrimSpace(action))
	switch action {
	case "pause":
		if room.State != domain.RoomRunning {
			return nil, ErrInvalidTransition
		}
		room.State = domain.RoomPaused
	case "resume":
		if room.State != domain.RoomPaused {
			return nil, ErrInvalidTransition
		}
		room.State = domain.RoomRunning
	case "stop":
		if room.State == domain.RoomStopped {
			return nil, ErrInvalidTransition
		}
		room.State = domain.RoomStopped
	default:
		return nil, ErrInvalidAction
	}

	if err := s.roomRepo.Update(ctx, room); err != nil {
		return nil, err
	}
	return room, nil
}
