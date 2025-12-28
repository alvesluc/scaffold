package domain

import "github.com/google/uuid"

type TokenGenerator interface {
	GenerateToken(userID uuid.UUID) (string, error)
	ValidateToken(tokenString string) (uuid.UUID, error)
}
