package google

import (
	"context"
	"doce-controle/config"
	"doce-controle/internal/domain"
	"encoding/json"
	"fmt"
	"net/http"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

var _ domain.GoogleOAuth = (*GoogleOAuth)(nil)

type GoogleOAuth struct {
	config *oauth2.Config
}

func NewGoogleOAuthClient(clientID, clientSecret, redirectURL string, scopes []string) *GoogleOAuth {
	return &GoogleOAuth{
		config: &oauth2.Config{
			ClientID:     config.Envs.GoogleClientID,
			ClientSecret: config.Envs.GoogleClientSecret,
			RedirectURL:  config.Envs.GoogleRedirectURL,
			Scopes:       scopes,
			Endpoint:     google.Endpoint,
		},
	}
}

func (g *GoogleOAuth) GetGoogleUser(ctx context.Context, code string) (*domain.GoogleUser, error) {
	token, err := g.config.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %w", err)
	}

	client := g.config.Client(ctx, token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v3/userinfo")
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get valid response from google")
	}

	var googleData struct {
		Sub     string `json:"sub"`
		Name    string `json:"name"`
		Email   string `json:"email"`
		Picture string `json:"picture"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&googleData); err != nil {
		return nil, fmt.Errorf("failed to decode google user data: %w", err)
	}

	return &domain.GoogleUser{
		Sub:          googleData.Sub,
		Name:         googleData.Name,
		Email:        googleData.Email,
		Picture:      googleData.Picture,
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		Expiry:       token.Expiry,
	}, nil
}

func (g *GoogleOAuth) GetLoginURL(state string) string {
	return g.config.AuthCodeURL(state)
}
