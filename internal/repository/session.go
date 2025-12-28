package repository

import (
	"context"
	"database/sql"
	"doce-controle/internal/domain"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type SessionRepository struct {
	db *sql.DB
}

var _ domain.SessionRepository = (*SessionRepository)(nil)

func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{
		db: db,
	}
}

func (r *SessionRepository) CreateSession(ctx context.Context, s *domain.Session) (uuid.UUID, error) {
	query := `
		INSERT INTO sessions (
			user_id, token, expires_at, ip_address, user_agent	
		) VALUES ($1, $2, $3, $4, $5)
		RETURNING id`

	var id uuid.UUID
	err := r.db.QueryRowContext(ctx, query,
		s.UserID, s.Token, s.ExpiresAt, s.IPAddress, s.UserAgent,
	).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to create session: %w", err)
	}

	return id, nil
}

func (r *SessionRepository) GetSessionByToken(ctx context.Context, token string) (*domain.Session, error) {
	query := `
		SELECT id, user_id, token, expires_at, ip_address, user_agent, created_at, updated_at
		FROM sessions
		WHERE token = $1`

	row := r.db.QueryRowContext(ctx, query, token)

	return scanSession(row)
}

func (r *SessionRepository) GetSessionsByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.Session, error) {
	query := `
		SELECT id, user_id, token, expires_at, ip_address, user_agent, created_at, updated_at
		FROM sessions
		WHERE user_id = $1 AND expires_at > $2
		ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, userID, time.Now())
	if err != nil {
		return nil, fmt.Errorf("failed to query sessions: %w", err)
	}
	defer rows.Close()

	var sessions []*domain.Session
	for rows.Next() {
		s, err := scanSession(rows)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}

	return sessions, nil
}

func (r *SessionRepository) DeleteSession(ctx context.Context, token string) error {
	query := `
		UPDATE sessions
		SET expires_at = NOW(), updated_at = NOW()
		WHERE token = $1`

	_, err := r.db.ExecContext(ctx, query, token)

	return err
}

func (r *SessionRepository) DeleteSessionsByUserID(ctx context.Context, userID uuid.UUID) error {
	query := `
		UPDATE sessions
		SET expires_at = NOW(), updated_at = NOW()
		WHERE user_id = $1 AND expires_at > NOW()`

	_, err := r.db.ExecContext(ctx, query, userID)

	return err
}

type scannable interface {
	Scan(dest ...any) error
}

func scanSession(row scannable) (*domain.Session, error) {
	session := &domain.Session{}

	err := row.Scan(&session.ID,
		&session.UserID,
		&session.Token,
		&session.ExpiresAt,
		&session.IPAddress,
		&session.UserAgent,
		&session.CreatedAt,
		&session.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("session not found")
		}
		return nil, fmt.Errorf("scan session failed: %w", err)
	}

	return session, nil
}
