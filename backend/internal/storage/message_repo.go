package storage

import (
	"context"
	"database/sql"
	"time"

	"ahhhqqai/internal/domain"
)

type SQLiteMessageRepository struct {
	db *sql.DB
}

func NewMessageRepository(db *sql.DB) *SQLiteMessageRepository {
	return &SQLiteMessageRepository{db: db}
}

func (r *SQLiteMessageRepository) Append(ctx context.Context, message *domain.Message) error {
	if message.CreatedAt.IsZero() {
		message.CreatedAt = time.Now().UTC()
	}
	result, err := r.db.ExecContext(
		ctx,
		`INSERT INTO messages (room_id, seq, sender_id, sender_role, content, topic_version, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		message.RoomID,
		message.Seq,
		message.SenderID,
		string(message.SenderRole),
		message.Content,
		message.TopicVersion,
		message.CreatedAt.Unix(),
	)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err == nil {
		message.ID = id
	}
	return err
}

func (r *SQLiteMessageRepository) ListRecent(ctx context.Context, roomID string, limit int) ([]domain.Message, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, room_id, seq, sender_id, sender_role, content, topic_version, created_at
		 FROM messages WHERE room_id = ?
		 ORDER BY seq ASC LIMIT ?`,
		roomID,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []domain.Message
	for rows.Next() {
		var msg domain.Message
		var senderRole string
		var createdAt int64
		if err := rows.Scan(
			&msg.ID,
			&msg.RoomID,
			&msg.Seq,
			&msg.SenderID,
			&senderRole,
			&msg.Content,
			&msg.TopicVersion,
			&createdAt,
		); err != nil {
			return nil, err
		}
		msg.SenderRole = domain.ParticipantRole(senderRole)
		msg.CreatedAt = time.Unix(createdAt, 0).UTC()
		messages = append(messages, msg)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return messages, nil
}
