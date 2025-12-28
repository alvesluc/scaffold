package repository

import (
	"context"
	"database/sql"
	"doce-controle/internal/domain"
)

type PasswordResetRepository struct {
	db *sql.DB
}

var _ domain.PasswordResetRepository = (*PasswordResetRepository)(nil)

func NewPasswordResetRepository(db *sql.DB) *PasswordResetRepository {
	return &PasswordResetRepository{db: db}
}

func (r *PasswordResetRepository) CreateToken(ctx context.Context, reset *domain.PasswordReset) error {
	query := `
		INSERT INTO password_resets (email, token, expires_at)
		VALUES ($1, $2, $3)
		ON CONFLICT(email)
		DO UPDATE SET token = EXCLUDED.token, expires_at = EXCLUDED.expires_at, created_at = NOW()`

	_, err := r.db.ExecContext(ctx, query, reset.Email, reset.Token, reset.ExpiresAt)

	return err
}

func (r *PasswordResetRepository) GetByToken(ctx context.Context, token string) (*domain.PasswordReset, error) {
	query := `
		SELECT email, token, expires_at
		FROM password_resets
		WHERE token = $1`

	var p domain.PasswordReset
	err := r.db.QueryRowContext(ctx, query, token).Scan(&p.Email, &p.Token, &p.ExpiresAt)
	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (r *PasswordResetRepository) DeleteByEmail(ctx context.Context, email string) error {
	query := `DELETE FROM password_resets WHERE email = $1`

	_, err := r.db.ExecContext(ctx, query, email)

	return err
}
