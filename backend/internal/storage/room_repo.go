package storage

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"ahhhqqai/internal/domain"
)

type SQLiteRoomRepository struct {
	db *sql.DB
}

func NewRoomRepository(db *sql.DB) *SQLiteRoomRepository {
	return &SQLiteRoomRepository{db: db}
}

func (r *SQLiteRoomRepository) Create(ctx context.Context, room *domain.Room) error {
	if room.CreatedAt.IsZero() {
		now := time.Now().UTC()
		room.CreatedAt = now
		room.UpdatedAt = now
	}
	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO rooms (id, topic, topic_version, state, seq, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		room.ID,
		room.Topic,
		room.TopicVersion,
		string(room.State),
		room.Seq,
		room.CreatedAt.Unix(),
		room.UpdatedAt.Unix(),
	)
	return err
}

func (r *SQLiteRoomRepository) Get(ctx context.Context, roomID string) (*domain.Room, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT id, topic, topic_version, state, seq, created_at, updated_at
		 FROM rooms WHERE id = ?`,
		roomID,
	)
	var room domain.Room
	var state string
	var createdAt int64
	var updatedAt int64
	if err := row.Scan(&room.ID, &room.Topic, &room.TopicVersion, &state, &room.Seq, &createdAt, &updatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	room.State = domain.RoomState(state)
	room.CreatedAt = time.Unix(createdAt, 0).UTC()
	room.UpdatedAt = time.Unix(updatedAt, 0).UTC()
	return &room, nil
}

func (r *SQLiteRoomRepository) Update(ctx context.Context, room *domain.Room) error {
	room.UpdatedAt = time.Now().UTC()
	_, err := r.db.ExecContext(
		ctx,
		`UPDATE rooms
		 SET topic = ?, topic_version = ?, state = ?, seq = ?, updated_at = ?
		 WHERE id = ?`,
		room.Topic,
		room.TopicVersion,
		string(room.State),
		room.Seq,
		room.UpdatedAt.Unix(),
		room.ID,
	)
	return err
}

func (r *SQLiteRoomRepository) ListByState(ctx context.Context, state domain.RoomState, limit int) ([]domain.Room, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, topic, topic_version, state, seq, created_at, updated_at
		 FROM rooms WHERE state = ? ORDER BY updated_at DESC LIMIT ?`,
		string(state),
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []domain.Room
	for rows.Next() {
		var room domain.Room
		var state string
		var createdAt int64
		var updatedAt int64
		if err := rows.Scan(&room.ID, &room.Topic, &room.TopicVersion, &state, &room.Seq, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		room.State = domain.RoomState(state)
		room.CreatedAt = time.Unix(createdAt, 0).UTC()
		room.UpdatedAt = time.Unix(updatedAt, 0).UTC()
		rooms = append(rooms, room)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return rooms, nil
}
