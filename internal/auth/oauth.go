// Package auth implements AniList's authorization-code OAuth flow.
package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// authorizeEndpoint is AniList's browser authorization URL.
	authorizeEndpoint = "https://anilist.co/api/v2/oauth/authorize"
	// tokenEndpoint exchanges authorization codes for access tokens.
	tokenEndpoint = "https://anilist.co/api/v2/oauth/token"
)

// tokenResponse contains the fields used from AniList's token endpoint.
type tokenResponse struct {
	AccessToken string `json:"access_token"`
	Error       string `json:"error"`
	Message     string `json:"message"`
	Hint        string `json:"hint"`
}

// AuthorizationURL builds the browser URL used to authorize the configured app.
func AuthorizationURL(clientID, redirectURI string) string {
	values := url.Values{}
	values.Set("client_id", clientID)
	values.Set("redirect_uri", redirectURI)
	values.Set("response_type", "code")
	return authorizeEndpoint + "?" + values.Encode()
}

// ParseCode accepts either a pasted authorization code or its redirected URL.
func ParseCode(input string) string {
	input = strings.TrimSpace(input)
	if parsed, err := url.Parse(input); err == nil && parsed.IsAbs() {
		if code := parsed.Query().Get("code"); code != "" {
			return code
		}
	}
	if strings.HasPrefix(input, "code=") {
		input = strings.TrimPrefix(input, "code=")
	}
	if i := strings.IndexAny(input, "&# "); i >= 0 {
		input = input[:i]
	}
	return strings.TrimSpace(input)
}

// ExchangeCode sends AniList's authorization_code grant and returns its token.
func ExchangeCode(clientID, clientSecret, redirectURI, code string) (string, error) {
	if clientID == "" {
		return "", errors.New("AniList client_id is empty; set it in config.toml or internal/config/config.go")
	}
	if clientSecret == "" {
		return "", errors.New("AniList client_secret is empty; set it in config.toml or internal/config/config.go before exchanging the authorization code")
	}
	if code == "" {
		return "", errors.New("authorization code is empty")
	}
	body, err := json.Marshal(map[string]string{
		"grant_type": "authorization_code", "client_id": clientID,
		"client_secret": clientSecret, "redirect_uri": redirectURI, "code": code,
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, tokenEndpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	var decoded tokenResponse
	if err := json.Unmarshal(responseBody, &decoded); err != nil {
		return "", fmt.Errorf("decode AniList token response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		parts := []string{fmt.Sprintf("AniList token exchange failed (HTTP %s)", resp.Status)}
		if decoded.Error != "" {
			parts = append(parts, decoded.Error)
		}
		if decoded.Message != "" {
			parts = append(parts, decoded.Message)
		}
		if decoded.Hint != "" {
			parts = append(parts, decoded.Hint)
		}
		return "", errors.New(strings.Join(parts, ": "))
	}
	if decoded.AccessToken == "" {
		return "", errors.New("AniList token response did not include access_token")
	}
	return decoded.AccessToken, nil
}
