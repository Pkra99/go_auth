package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Google OAuth endpoints:
// - Auth URL:     https://accounts.google.com/o/oauth2/v2/auth
// - Token URL:    https://oauth2.googleapis.com/token
// - UserInfo URL: https://www.googleapis.com/oauth2/v2/userinfo

type GoogleConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

// STEP 2: Define GoogleProvider struct
// - config GoogleConfig

type GoogleProvider struct {
	config GoogleConfig
}

// STEP 3: Implement NewGoogleProvider(cfg GoogleConfig) *GoogleProvider
// - Return new instance with config

func NewGoogleProvider(cfg GoogleConfig) *GoogleConfig {
	return &GoogleConfig{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  cfg.RedirectURL,
	}
}

// STEP 4: Implement GetProviderName() string
// - Return "google"

func GetProviderName() string {
	return "Google"
}

// STEP 5: Implement GetAuthURL(state string) string
// - Build URL with params:
//   - client_id
//   - redirect_uri
//   - response_type=code
//   - scope=email profile
//   - state
//   - access_type=offline
// - Return: googleAuthURL + "?" + params.Encode()

const googleAuthURL = "https://accounts.google.com/o/oauth2/v2/auth"

func (g *GoogleProvider) GetAuthURL(state string) string {
	params := url.Values{}
	params.Set("client_id", g.config.ClientID)
	params.Set("redirect_uri", g.config.RedirectURL)
	params.Set("response_type", "code")
	params.Set("scope", "email profile")
	params.Set("state", state)
	params.Set("access_type", "offline")

	return googleAuthURL + "?" + params.Encode()
}

// STEP 6: Implement ExchangeCode(ctx, code) (*UserInfo, error)
// - Call exchangeCodeForToken() to get access token
// - Call getUserInfo() to get user profile
// - Return UserInfo

func (g *GoogleProvider) ExchangeCode(ctx context.Context, code string) (*UserInfo, error) {
	// Get access token from Google
	accessToken, err := g.exchangeCodeForToken(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %w", err)
	}

	// Get user info using access token
	userInfo, err := g.getUserInfo(ctx, accessToken)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}

	return userInfo, nil
}

// STEP 7: Implement exchangeCodeForToken(ctx, code) (string, error)
// - POST to googleTokenURL with:
//   - code, client_id, client_secret, redirect_uri, grant_type=authorization_code
// - Parse JSON response to get access_token
// - Return access token

const googleTokenURL = "https://oauth2.googleapis.com/token"

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

func (g *GoogleProvider) exchangeCodeForToken(ctx context.Context, code string) (string, error) {
	// Build form data
	data := url.Values{}
	data.Set("code", code)
	data.Set("client_id", g.config.ClientID)
	data.Set("client_secret", g.config.ClientSecret)
	data.Set("redirect_uri", g.config.RedirectURL)
	data.Set("grant_type", "authorization_code")

	// Create POST request
	req, err := http.NewRequestWithContext(ctx, "POST", googleTokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Send request
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// Check status
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("token exchange failed: %s", string(body))
	}

	// Parse response
	var tokenResp tokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", err
	}

	return tokenResp.AccessToken, nil
}

// STEP 8: Implement getUserInfo(ctx, accessToken) (*UserInfo, error)
// - GET googleUserInfoURL with Authorization: Bearer header
// - Parse JSON response (id, email, name, picture)
// - Return UserInfo with Provider="google"

const googleUserInfoURL = "https://www.googleapis.com/oauth2/v2/userinfo"

type googleUserResponse struct {
	ID      string `json:"id"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	Picture string `json:"picture"`
}

func (g *GoogleProvider) getUserInfo(ctx context.Context, accessToken string) (*UserInfo, error) {
	// Create GET request
	req, err := http.NewRequestWithContext(ctx, "GET", googleUserInfoURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	// Send request
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Check status
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get user info: %s", string(body))
	}

	// Parse response
	var gUser googleUserResponse
	if err := json.NewDecoder(resp.Body).Decode(&gUser); err != nil {
		return nil, err
	}

	return &UserInfo{
		ID:       gUser.ID,
		Email:    gUser.Email,
		Name:     gUser.Name,
		Picture:  gUser.Picture,
		Provider: "google",
	}, nil
}
