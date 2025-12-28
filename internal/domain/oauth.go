package domain

import (
	"context"
	"time"
)

type GoogleUser struct {
	Sub          string
	Email        string
	Name         string
	Picture      string
	AccessToken  string
	RefreshToken string
	Expiry       time.Time
}

type GoogleOAuth interface {
	GetGoogleUser(ctx context.Context, code string) (*GoogleUser, error)
	GetLoginURL(state string) string
}
