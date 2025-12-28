package service

import (
	"context"
	"database/sql"
	"doce-controle/config"
	"doce-controle/internal/domain"
	"doce-controle/pkg/hash"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailExists        = errors.New("email already registered")
)

type UserService struct {
	r   domain.UserRepository
	sR  domain.SessionRepository
	pRR domain.PasswordResetRepository
	g   domain.GoogleOAuth
	t   domain.TokenGenerator
	e   domain.EmailSender
}

func NewUserService(
	userRepository domain.UserRepository,
	sessionRepository domain.SessionRepository,
	passwordResetRepository domain.PasswordResetRepository,
	googleOAuth domain.GoogleOAuth,
	tokenGenerator domain.TokenGenerator,
	emailSender domain.EmailSender,
) *UserService {
	return &UserService{
		r:   userRepository,
		sR:  sessionRepository,
		pRR: passwordResetRepository,
		g:   googleOAuth,
		t:   tokenGenerator,
		e:   emailSender,
	}
}

func (s *UserService) RegisterUser(ctx context.Context, name, email, password string) (uuid.UUID, error) {
	existing, err := s.r.GetUserByEmail(ctx, email)
	if err == nil && existing != nil {
		return uuid.Nil, ErrEmailExists
	}

	hashed, err := hash.HashPassword(password)
	if err != nil {
		return uuid.Nil, err
	}

	user := &domain.User{
		Name:  name,
		Email: email,
	}

	account := &domain.Account{
		ProviderID:        "credentials",
		ProviderAccountID: email,
		Password:          hashed,
	}

	return s.r.CreateUserWithAccount(ctx, domain.UserWithAccount{User: user, Account: account})
}

func (s *UserService) AuthenticateUser(ctx context.Context, email, password, ip, userAgent string) (string, error) {
	user, err := s.r.GetUserByEmail(ctx, email)
	if err != nil {
		return "", ErrInvalidCredentials
	}

	account, err := s.r.GetAccount(ctx, user.ID, "credentials")
	if err != nil {
		return "", ErrInvalidCredentials
	}

	if !hash.ComparePassword(account.Password, []byte(password)) {
		return "", ErrInvalidCredentials
	}

	return s.generateSession(ctx, user.ID, ip, userAgent)
}

func (s *UserService) AuthenticateWithGoogle(ctx context.Context, code, ip, userAgent string) (string, error) {
	gUser, err := s.g.GetGoogleUser(ctx, code)
	if err != nil {
		return "", err
	}

	existingUser, err := s.r.GetUserByEmail(ctx, gUser.Email)
	if err == sql.ErrNoRows {
		return s.createNewUserWithGoogle(ctx, gUser, ip, userAgent)
	}

	if err != nil {
		return "", err
	}

	return s.handleExistingUserWithGoogle(ctx, existingUser, gUser, ip, userAgent)
}

func (s *UserService) createNewUserWithGoogle(ctx context.Context, gUser *domain.GoogleUser, ip, userAgent string) (string, error) {
	now := time.Now()

	newUser := &domain.User{
		Name:            gUser.Name,
		Email:           gUser.Email,
		EmailVerifiedAt: &now,
	}

	if gUser.Picture != "" {
		newUser.Image = &gUser.Picture
	}

	scope := config.Envs.GoogleScopes
	newAccount := &domain.Account{
		ProviderID:           "google",
		ProviderAccountID:    gUser.Sub,
		AccessToken:          gUser.AccessToken,
		RefreshToken:         gUser.RefreshToken,
		AccessTokenExpiresAt: &gUser.Expiry,
		Scope:                &scope,
	}

	userID, err := s.r.CreateUserWithAccount(ctx, domain.UserWithAccount{User: newUser, Account: newAccount})
	if err != nil {
		return "", err
	}

	return s.generateSession(ctx, userID, ip, userAgent)
}

func (s *UserService) handleExistingUserWithGoogle(
	ctx context.Context,
	user *domain.User,
	gUser *domain.GoogleUser,
	ip, userAgent string,
) (string, error) {
	now := time.Now()
	shouldUpdate := false

	if user.EmailVerifiedAt == nil {
		user.EmailVerifiedAt = &now
		shouldUpdate = true
	}

	if user.Image == nil && gUser.Picture != "" {
		user.Image = &gUser.Picture
		shouldUpdate = true
	}

	if shouldUpdate {
		user.UpdatedAt = &now
		if err := s.r.UpdateUser(ctx, user); err != nil {
			return "", err
		}
	}

	_, err := s.r.GetAccount(ctx, user.ID, "google")

	if err == sql.ErrNoRows {
		scope := config.Envs.GoogleScopes

		account := &domain.Account{
			UserID:               user.ID,
			ProviderID:           "google",
			ProviderAccountID:    gUser.Sub,
			AccessToken:          gUser.AccessToken,
			RefreshToken:         gUser.RefreshToken,
			AccessTokenExpiresAt: &gUser.Expiry,
			Scope:                &scope,
		}

		if _, err := s.r.CreateAccount(ctx, account); err != nil {
			return "", err
		}
	} else if err != nil {
		return "", err
	}

	return s.generateSession(ctx, user.ID, ip, userAgent)
}

func (s *UserService) generateSession(ctx context.Context, userID uuid.UUID, ip, userAgent string) (string, error) {
	token, err := s.t.GenerateToken(userID)
	if err != nil {
		return "", err
	}

	now := time.Now()

	session := &domain.Session{
		UserID:    userID,
		Token:     token,
		ExpiresAt: now.Add(time.Duration(config.Envs.JWTExpirationInSeconds) * time.Second),
		IPAddress: ip,
		UserAgent: userAgent,
	}

	_, err = s.sR.CreateSession(ctx, session)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *UserService) Logout(ctx context.Context, token string) error {
	return s.sR.DeleteSession(ctx, token)
}

func (s *UserService) RevokeAllSessions(ctx context.Context, userID uuid.UUID) error {
	return s.sR.DeleteSessionsByUserID(ctx, userID)
}

func (s *UserService) GetActiveSessions(ctx context.Context, userID uuid.UUID) ([]*domain.Session, error) {
	return s.sR.GetSessionsByUserID(ctx, userID)
}

func (s *UserService) ForgotPassword(ctx context.Context, email string) error {
	user, err := s.r.GetUserByEmail(ctx, email)
	if err != nil {
		return err
	}

	token := uuid.New().String()

	reset := &domain.PasswordReset{
		Email:     user.Email,
		Token:     token,
		ExpiresAt: time.Now().Add(1 * time.Hour),
	}

	if err := s.pRR.CreateToken(ctx, reset); err != nil {
		return err
	}

	link := fmt.Sprintf("http://localhost:5173/reset-password?token=%s", token)

	return s.e.Send(domain.EmailData{
		To:      user.Email,
		Subject: "Reset your password",
		Body:    fmt.Sprintf("Click here to reset your password: %s", link),
	})
}

func (s *UserService) ResetPassword(ctx context.Context, token, newPassword string) error {
	resetData, err := s.pRR.GetByToken(ctx, token)
	if err != nil {
		return errors.New("invalid or expired token")
	}

	if time.Now().After(resetData.ExpiresAt) {
		return errors.New("token expired")
	}

	user, err := s.r.GetUserByEmail(ctx, resetData.Email)
	if err != nil {
		return errors.New("user not found")
	}

	hashed, err := hash.HashPassword(newPassword)
	if err != nil {
		return err
	}

	if err := s.r.UpdatePassword(ctx, user.ID, hashed); err != nil {
		return err
	}

	_ = s.pRR.DeleteByEmail(ctx, resetData.Email)
	_ = s.sR.DeleteSessionsByUserID(ctx, user.ID)

	return nil
}
