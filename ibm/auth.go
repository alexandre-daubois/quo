package ibm

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	iamTokenURL = "https://iam.cloud.ibm.com/identity/token"
	// Token refresh buffer: refresh token 5 minutes before expiration
	tokenRefreshBuffer = 5 * time.Minute
)

// tokenManager handles IAM token generation and caching with automatic refresh.
type tokenManager struct {
	apiKey      string
	mu          sync.RWMutex
	accessToken string
	expiresAt   time.Time
}

// iamTokenResponse represents the response from IBM Cloud IAM token endpoint.
type iamTokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"` // Seconds until expiration
	TokenType   string `json:"token_type"`
}

// newTokenManager creates a new token manager for the given API key.
func newTokenManager(apiKey string) *tokenManager {
	return &tokenManager{
		apiKey: apiKey,
	}
}

// getToken returns a valid access token, fetching or refreshing as needed.
func (tm *tokenManager) getToken() (string, error) {
	tm.mu.RLock()
	if tm.accessToken != "" && time.Now().Add(tokenRefreshBuffer).Before(tm.expiresAt) {
		token := tm.accessToken
		tm.mu.RUnlock()
		return token, nil
	}
	tm.mu.RUnlock()

	return tm.refreshToken()
}

// refreshToken fetches a new access token from IBM IAM.
func (tm *tokenManager) refreshToken() (string, error) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if tm.accessToken != "" && time.Now().Add(tokenRefreshBuffer).Before(tm.expiresAt) {
		return tm.accessToken, nil
	}

	data := url.Values{}
	data.Set("grant_type", "urn:ibm:params:oauth:grant-type:apikey")
	data.Set("apikey", tm.apiKey)

	resp, err := http.Post(
		iamTokenURL,
		"application/x-www-form-urlencoded",
		strings.NewReader(data.Encode()),
	)
	if err != nil {
		return "", fmt.Errorf("failed to request IAM token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read IAM response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("IAM token request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var tokenResp iamTokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", fmt.Errorf("failed to parse IAM token response: %w", err)
	}

	if tokenResp.AccessToken == "" {
		return "", errors.New("received empty access token from IAM")
	}

	tm.accessToken = tokenResp.AccessToken
	tm.expiresAt = time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second)

	return tm.accessToken, nil
}

// invalidate clears the cached token, forcing a refresh on next access.
func (tm *tokenManager) invalidate() {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	tm.accessToken = ""
	tm.expiresAt = time.Time{}
}
