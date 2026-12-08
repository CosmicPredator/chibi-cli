// Package anilist sends rate-limited GraphQL requests to AniList.
package anilist

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// GraphQLEndpoint is AniList's public GraphQL API URL.
const GraphQLEndpoint = "https://graphql.anilist.co"

// minimumRequestGap keeps successive requests below AniList's reduced rate.
const minimumRequestGap = 2100 * time.Millisecond

// Client performs authenticated or public AniList GraphQL requests.
type Client struct {
	Token       string       // Token is the optional AniList bearer token.
	HTTP        *http.Client // HTTP is the transport used for API requests.
	mu          sync.Mutex
	lastRequest time.Time
}

// payload is the JSON envelope sent to the GraphQL endpoint.
type payload struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables,omitempty"`
}

// result is the GraphQL response envelope returned by AniList.
type result struct {
	Data   json.RawMessage `json:"data"`
	Errors []struct {
		Message string `json:"message"`
		Status  int    `json:"status"`
	} `json:"errors"`
}

// New creates a client that uses token for authenticated API calls when present.
func New(token string) *Client {
	return &Client{Token: token, HTTP: &http.Client{Timeout: 30 * time.Second}}
}

// Query executes a GraphQL document after waiting for the client's request slot.
func (c *Client) Query(query string, variables map[string]any) (json.RawMessage, error) {
	if strings.TrimSpace(query) == "" {
		return nil, errors.New("GraphQL document is empty")
	}
	c.waitForSlot()
	body, err := json.Marshal(payload{Query: query, Variables: variables})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, GraphQLEndpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, rateLimitError(resp)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("AniList HTTP %s: %s", resp.Status, strings.TrimSpace(string(responseBody)))
	}
	var decoded result
	if err := json.Unmarshal(responseBody, &decoded); err != nil {
		return nil, err
	}
	if len(decoded.Errors) > 0 {
		messages := make([]string, len(decoded.Errors))
		for i, item := range decoded.Errors {
			messages[i] = item.Message
		}
		return nil, errors.New(strings.Join(messages, "; "))
	}
	return decoded.Data, nil
}

// waitForSlot spaces requests from this client by the configured minimum gap.
func (c *Client) waitForSlot() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if wait := time.Until(c.lastRequest.Add(minimumRequestGap)); wait > 0 {
		time.Sleep(wait)
	}
	c.lastRequest = time.Now()
}

// rateLimitError formats AniList's retry delay, defaulting to 60 seconds.
func rateLimitError(resp *http.Response) error {
	seconds, _ := strconv.Atoi(resp.Header.Get("Retry-After"))
	if seconds < 1 {
		seconds = 60
	}
	return fmt.Errorf("AniList rate limit reached; retry after %d seconds", seconds)
}
