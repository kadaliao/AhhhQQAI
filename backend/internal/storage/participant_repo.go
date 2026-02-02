package storage

import (
	"context"
	"database/sql"
	"time"

	"ahhhqqai/internal/domain"
)

type SQLiteParticipantRepository struct {
	db *sql.DB
}

func NewParticipantRepository(db *sql.DB) *SQLiteParticipantRepository {
	return &SQLiteParticipantRepository{db: db}
}

func (r *SQLiteParticipantRepository) Upsert(ctx context.Context, participant *domain.Participant) error {
	if participant.LastSeenAt.IsZero() {
		participant.LastSeenAt = time.Now().UTC()
	}
	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO participants (room_id, id, role, display_name, status, last_seen_at)
		 VALUES (?, ?, ?, ?, ?, ?)
		 ON CONFLICT(room_id, id) DO UPDATE SET
		 role = excluded.role,
		 display_name = excluded.display_name,
		 status = excluded.status,
		 last_seen_at = excluded.last_seen_at`,
		participant.RoomID,
		participant.ID,
		string(participant.Role),
		participant.DisplayName,
		string(participant.Status),
		participant.LastSeenAt.Unix(),
	)
	return err
}

func (r *SQLiteParticipantRepository) ListByRoom(ctx context.Context, roomID string) ([]domain.Participant, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT room_id, id, role, display_name, status, last_seen_at
		 FROM participants WHERE room_id = ?`,
		roomID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var participants []domain.Participant
	for rows.Next() {
		var p domain.Participant
		var role string
		var status string
		var lastSeen int64
		if err := rows.Scan(&p.RoomID, &p.ID, &role, &p.DisplayName, &status, &lastSeen); err != nil {
			return nil, err
		}
		p.Role = domain.ParticipantRole(role)
		p.Status = domain.ParticipantStatus(status)
		p.LastSeenAt = time.Unix(lastSeen, 0).UTC()
		participants = append(participants, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return participants, nil
}
