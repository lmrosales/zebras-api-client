package webapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"golang.org/x/oauth2"
)

const (
	defaultBaseURL = "https://osu.ppy.sh"
	apiVersion     = "v2"
)

// Client handles osu!web API v2 requests
type Client struct {
	baseURL    string
	oauthToken *oauth2.Token
	httpClient *http.Client
}

// Options configures the web API client
type Option func(*Client)

// WithBaseURL sets a custom base URL (useful for testing)
func WithBaseURL(url string) Option {
	return func(c *Client) {
		c.baseURL = url
	}
}

// WithHTTPClient sets a custom HTTP client
func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) {
		c.httpClient = client
	}
}

// New creates a new osu!web API client
func New(oauthToken *oauth2.Token, opts ...Option) *Client {
	c := &Client{
		baseURL:    defaultBaseURL,
		oauthToken: oauthToken,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

// newRequest creates a new HTTP request with authentication
func (c *Client) newRequest(ctx context.Context, method, path string) (*http.Request, error) {
	url := fmt.Sprintf("%s/api/%s/%s", c.baseURL, apiVersion, path)

	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.oauthToken.AccessToken)
	req.Header.Set("Accept", "application/json")

	return req, nil
}

// do executes the HTTP request and decodes the response
func (c *Client) do(ctx context.Context, req *http.Request, v interface{}) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("api request failed with status %d", resp.StatusCode)
	}

	return json.NewDecoder(resp.Body).Decode(v)
}

// APIError represents a standard API error response
type APIError struct {
	Message string `json:"message"`
}
