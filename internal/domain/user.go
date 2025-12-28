package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID              uuid.UUID  `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Image           *string    `json:"image"`
	Locale          *string    `json:"locale"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at"`
}

type Account struct {
	ID                    uuid.UUID
	UserID                uuid.UUID
	ProviderID            string
	ProviderAccountID     string
	AccessToken           string
	RefreshToken          string
	IDToken               string
	Password              string
	AccessTokenExpiresAt  *time.Time
	RefreshTokenExpiresAt *time.Time
	Scope                 *string
	CreatedAt             time.Time
	UpdatedAt             *time.Time
}

type UserWithAccount struct {
	User    *User
	Account *Account
}

type UserRepository interface {
	CreateUserWithAccount(ctx context.Context, data UserWithAccount) (uuid.UUID, error)
	CreateAccount(ctx context.Context, account *Account) (uuid.UUID, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	UpdateUser(ctx context.Context, user *User) error
	GetAccount(ctx context.Context, userID uuid.UUID, providerID string) (*Account, error)
	UpdatePassword(ctx context.Context, userID uuid.UUID, newPassword string) error
}
