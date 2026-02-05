package internal

import (
	"net/url"
	"sync"
	"time"

	"github.com/tunv777/kiotviet-client-sdk/errors"
	"github.com/tunv777/kiotviet-client-sdk/types"
	"github.com/go-resty/resty/v2"
)

const (
	DefaultScope        = "PublicApi.Access"
	TokenBufferSeconds  = 60
)

// TokenManager handles OAuth token management
type TokenManager struct {
	config         *types.ClientConfig
	accessToken    string
	tokenExpiresAt time.Time
	mu             sync.RWMutex
	httpClient     *resty.Client
}

// NewTokenManager creates a new TokenManager instance
func NewTokenManager(config *types.ClientConfig) *TokenManager {
	return &TokenManager{
		config:     config,
		httpClient: resty.New().SetTimeout(time.Duration(config.Timeout) * time.Millisecond),
	}
}

// GetValidToken returns a valid access token, fetching a new one if necessary
func (tm *TokenManager) GetValidToken() (string, error) {
	tm.mu.RLock()
	if tm.accessToken != "" && time.Now().Before(tm.tokenExpiresAt) {
		token := tm.accessToken
		tm.mu.RUnlock()
		return token, nil
	}
	tm.mu.RUnlock()

	return tm.fetchNewToken()
}

// RefreshToken forces a token refresh
func (tm *TokenManager) RefreshToken() (string, error) {
	tm.mu.Lock()
	tm.accessToken = ""
	tm.tokenExpiresAt = time.Time{}
	tm.mu.Unlock()

	return tm.fetchNewToken()
}

// fetchNewToken fetches a new access token from KiotViet
func (tm *TokenManager) fetchNewToken() (string, error) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	// Double-check if token was already fetched by another goroutine
	if tm.accessToken != "" && time.Now().Before(tm.tokenExpiresAt) {
		return tm.accessToken, nil
	}

	data := url.Values{}
	data.Set("grant_type", "client_credentials")
	data.Set("client_id", tm.config.ClientID)
	data.Set("client_secret", tm.config.ClientSecret)
	data.Set("scopes", DefaultScope)

	var tokenResp types.TokenResponse
	var errResp map[string]interface{}

	resp, err := tm.httpClient.R().
		SetHeader("Content-Type", "application/x-www-form-urlencoded").
		SetBody(data.Encode()).
		SetResult(&tokenResp).
		SetError(&errResp).
		Post(tm.config.TokenURL)

	if err != nil {
		return "", errors.NewAuthenticationError(err.Error(), nil)
	}

	if resp.IsError() {
		message := "Failed to fetch access token"
		if desc, ok := errResp["error_description"].(string); ok {
			message = desc
		} else if errMsg, ok := errResp["error"].(string); ok {
			message = errMsg
		}
		return "", errors.NewAuthenticationError(message, errResp)
	}

	tm.accessToken = tokenResp.AccessToken
	// Set expiration with buffer
	tm.tokenExpiresAt = time.Now().Add(time.Duration(tokenResp.ExpiresIn-TokenBufferSeconds) * time.Second)

	return tm.accessToken, nil
}
