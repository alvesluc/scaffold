package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Session struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SessionRepository interface {
	CreateSession(ctx context.Context, session *Session) (uuid.UUID, error)
	GetSessionByToken(ctx context.Context, token string) (*Session, error)
	GetSessionsByUserID(ctx context.Context, userID uuid.UUID) ([]*Session, error)
	DeleteSession(ctx context.Context, token string) error
	DeleteSessionsByUserID(ctx context.Context, userID uuid.UUID) error
}
