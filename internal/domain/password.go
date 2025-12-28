package domain

import (
	"context"
	"time"
)

type PasswordReset struct {
	Email     string
	Token     string
	ExpiresAt time.Time
}

type PasswordResetRepository interface {
	CreateToken(ctx context.Context, reset *PasswordReset) error
	GetByToken(ctx context.Context, token string) (*PasswordReset, error)
	DeleteByEmail(ctx context.Context, email string) error
}
