package token

import (
	"doce-controle/config"
	"doce-controle/internal/domain"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token has expired")
)

type JWTGenerator struct {
	secretKey []byte
	issuer    string
}

var _ domain.TokenGenerator = (*JWTGenerator)(nil)

func NewJWTGenerator(secret string, issuer string) *JWTGenerator {
	return &JWTGenerator{
		secretKey: []byte(secret),
		issuer:    issuer,
	}
}

func (j *JWTGenerator) GenerateToken(userID uuid.UUID) (string, error) {
	now := time.Now()
	expiration := now.Add(time.Duration(config.Envs.JWTExpirationInSeconds) * time.Second)

	claims := jwt.MapClaims{
		"sub": userID.String(),
		"iss": j.issuer,
		"exp": jwt.NewNumericDate(expiration),
		"iat": jwt.NewNumericDate(now),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(j.secretKey)
}

func (j *JWTGenerator) ValidateToken(tokenString string) (uuid.UUID, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}

		return j.secretKey, nil
	})
	if err != nil {
		return uuid.Nil, ErrInvalidToken
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		if float64(time.Now().Unix()) > claims["exp"].(float64) {
			return uuid.Nil, ErrExpiredToken
		}

		sub, ok := claims["sub"].(string)
		if !ok {
			return uuid.Nil, ErrInvalidToken
		}

		userID, err := uuid.Parse(sub)
		if err != nil {
			return uuid.Nil, ErrInvalidToken
		}

		return userID, nil
	}

	return uuid.Nil, ErrInvalidToken
}
