package middleware

import (
	"context"
	"doce-controle/internal/domain"
	"doce-controle/pkg/jsonutil"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type ContextKey string

const UserIDKey ContextKey = "user_id"

type AuthMiddleware struct {
	tokenService domain.TokenGenerator
	sessionR     domain.SessionRepository
}

func NewAuthMiddleware(t domain.TokenGenerator, s domain.SessionRepository) *AuthMiddleware {
	return &AuthMiddleware{
		tokenService: t,
		sessionR:     s,
	}
}

func (m *AuthMiddleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := ""

		authHeader := r.Header.Get("Authorization")
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			token = authHeader[7:]
		}

		if token == "" {
			token = r.URL.Query().Get("token")
		}

		if token == "" {
			jsonutil.WriteError(w, http.StatusUnauthorized, fmt.Errorf("missing token"))
			return
		}

		userID, err := m.tokenService.ValidateToken(token)
		if err != nil {
			jsonutil.WriteError(w, http.StatusUnauthorized, err)
			return
		}

		session, err := m.sessionR.GetSessionByToken(r.Context(), token)
		if err != nil {
			jsonutil.WriteError(w, http.StatusUnauthorized, err)
			return
		}

		if time.Now().After(session.ExpiresAt) {
			jsonutil.WriteError(w, http.StatusUnauthorized, fmt.Errorf("session invalid or expired"))
			return
		}

		ctx := context.WithValue(r.Context(), UserIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetUserID(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(UserIDKey).(uuid.UUID)
	return id, ok
}
