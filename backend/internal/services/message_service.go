package services

import (
	"context"
	"errors"
	"time"

	"ahhhqqai/internal/domain"
	"ahhhqqai/internal/storage"
)

var ErrRoomNotFound = errors.New("room not found")
var ErrRoomNotRunning = errors.New("room not running")

// TopicMismatchError indicates the client used a stale topic version.
type TopicMismatchError struct {
	Expected int
}

func (e *TopicMismatchError) Error() string {
	return "topic version mismatch"
}

type MessageService struct {
	roomRepo    storage.RoomRepository
	messageRepo storage.MessageRepository
}

func NewMessageService(roomRepo storage.RoomRepository, messageRepo storage.MessageRepository) *MessageService {
	return &MessageService{roomRepo: roomRepo, messageRepo: messageRepo}
}

func (s *MessageService) Append(ctx context.Context, roomID, senderID string, senderRole domain.ParticipantRole, content string, topicVersion int) (*domain.Message, error) {
	room, err := s.roomRepo.Get(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, ErrRoomNotFound
	}
	if room.State != domain.RoomRunning {
		return nil, ErrRoomNotRunning
	}
	if topicVersion != room.TopicVersion {
		return nil, &TopicMismatchError{Expected: room.TopicVersion}
	}

	room.Seq++
	if err := s.roomRepo.Update(ctx, room); err != nil {
		return nil, err
	}

	message := &domain.Message{
		RoomID:       room.ID,
		Seq:          room.Seq,
		SenderID:     senderID,
		SenderRole:   senderRole,
		Content:      content,
		TopicVersion: topicVersion,
		CreatedAt:    time.Now().UTC(),
	}
	if err := s.messageRepo.Append(ctx, message); err != nil {
		return nil, err
	}
	return message, nil
}

func (s *MessageService) ListRecent(ctx context.Context, roomID string, limit int) ([]domain.Message, error) {
	room, err := s.roomRepo.Get(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, ErrRoomNotFound
	}
	return s.messageRepo.ListRecent(ctx, roomID, limit)
}
