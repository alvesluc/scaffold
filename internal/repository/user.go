package repository

import (
	"context"
	"database/sql"
	"doce-controle/internal/domain"
	"fmt"

	"github.com/google/uuid"
)

type UserRepository struct {
	db *sql.DB
}

var _ domain.UserRepository = (*UserRepository)(nil)

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) CreateUserWithAccount(ctx context.Context, data domain.UserWithAccount) (uuid.UUID, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return uuid.Nil, err
	}
	defer tx.Rollback()

	userQuery := `
		INSERT INTO users (
			name, email, image, email_verified_at, locale
		)
		VALUES ($1, $2, $3, $4, COALESCE($5, 'pt_BR'))
		RETURNING id`

	err = tx.QueryRowContext(ctx, userQuery,
		data.User.Name, data.User.Email, data.User.Image,
		data.User.EmailVerifiedAt, data.User.Locale,
	).Scan(&data.User.ID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to insert user: %w", err)
	}

	accQuery := `
		INSERT INTO accounts (
			user_id, provider_id, provider_account_id, 
			access_token, refresh_token, password, 
			access_token_expires_at, scope
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id`

	_, err = tx.ExecContext(ctx, accQuery,
		data.User.ID, data.Account.ProviderID, data.Account.ProviderAccountID,
		data.Account.AccessToken, data.Account.RefreshToken, data.Account.Password,
		data.Account.AccessTokenExpiresAt, data.Account.Scope,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to insert account: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return uuid.Nil, err
	}

	return data.User.ID, nil
}

func (r *UserRepository) CreateAccount(ctx context.Context, acc *domain.Account) (uuid.UUID, error) {
	query := `
		INSERT INTO accounts (
			user_id, provider_id, provider_account_id, access_token,
			refresh_token, access_token_expires_at, scope
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id`

	var newAccountID uuid.UUID
	err := r.db.QueryRowContext(ctx, query,
		acc.UserID, acc.ProviderID, acc.ProviderAccountID,
		acc.AccessToken, acc.RefreshToken, acc.AccessTokenExpiresAt, acc.Scope,
	).Scan(&newAccountID)
	if err != nil {
		return uuid.Nil, err
	}

	return newAccountID, nil
}

func (r *UserRepository) UpdateUser(ctx context.Context, u *domain.User) error {
	query := `
		UPDATE users
		SET image = $1, email_verified_at = $2, updated_at = NOW(), locale = COALESCE($3, 'pt_BR')
		WHERE id = $3`
	_, err := r.db.ExecContext(ctx, query, u.Image, u.EmailVerifiedAt, u.ID)

	return err
}

func (r *UserRepository) GetAccount(ctx context.Context, userID uuid.UUID, providerID string) (*domain.Account, error) {
	query := `
		SELECT id, user_id, provider_id, password, provider_account_id 
		FROM accounts 
		WHERE user_id = $1 AND provider_id = $2`

	row := r.db.QueryRowContext(ctx, query, userID, providerID)

	acc := &domain.Account{}

	err := row.Scan(&acc.ID, &acc.UserID, &acc.ProviderID, &acc.Password, &acc.ProviderAccountID)
	if err != nil {
		return nil, err
	}

	return acc, nil
}

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := "SELECT * FROM users WHERE email = $1"
	row := r.db.QueryRowContext(ctx, query, email)

	user, err := scanUser(row)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *UserRepository) UpdatePassword(ctx context.Context, userID uuid.UUID, hashedNewPassword string) error {
	query := `
		UPDATE accounts
		SET password = $1, updated_at = NOW()
		WHERE user_id = $2 AND provider_id = 'credentials'`

	res, err := r.db.ExecContext(ctx, query, hashedNewPassword, userID)
	if err != nil {
		return err
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("user does not have a credentials account")
	}

	return nil
}

func scanUser(row *sql.Row) (*domain.User, error) {
	user := new(domain.User)

	if err := row.Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.EmailVerifiedAt,
		&user.Image,
		&user.Locale,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		return nil, err
	}

	return user, nil
}
