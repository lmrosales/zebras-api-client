package signalr

import (
	"context"
	"fmt"
	"net/http"

	"github.com/philippseith/signalr"
	"golang.org/x/oauth2"
)

// Client handles connection to the SignalR referee hub
type Client struct {
	baseURL    string
	oauthToken *oauth2.Token
	client     signalr.Client
}

// Options configures the SignalR client
type Option func(*Client)

// WithBaseURL sets a custom base URL for the SignalR server
func WithBaseURL(url string) Option {
	return func(c *Client) {
		c.baseURL = url
	}
}

// New creates a new SignalR client for the referee hub
func New(baseURL string, oauthToken *oauth2.Token, opts ...Option) *Client {
	c := &Client{
		baseURL:    baseURL,
		oauthToken: oauthToken,
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

// Connect establishes a connection to the referee hub
func (c *Client) Connect(ctx context.Context) error {
	address := fmt.Sprintf("%s/referee", c.baseURL)

	// Create a WebSocket connection with OAuth token
	conn, err := signalr.NewHTTPConnection(ctx, address, signalr.WithHTTPHeaders(func() http.Header {
		headers := http.Header{}
		headers.Set("Authorization", "Bearer "+c.oauthToken.AccessToken)
		return headers
	}))
	if err != nil {
		return fmt.Errorf("failed to connect to referee hub: %w", err)
	}

	// Create the client with a receiver for server callbacks
	c.client, err = signalr.NewClient(ctx,
		signalr.WithConnection(conn),
		signalr.WithReceiver(&Receiver{}),
	)
	if err != nil {
		return fmt.Errorf("failed to create SignalR client: %w", err)
	}

	// Start the client (returns no value)
	c.client.Start()

	return nil
}

// Close closes the connection to the referee hub
func (c *Client) Close() error {
	if c.client == nil {
		return nil
	}
	// Stop() returns no value
	c.client.Stop()
	return nil
}

// SendMethod invokes a hub method and waits for response
func (c *Client) SendMethod(ctx context.Context, method string, args ...interface{}) error {
	if c.client == nil {
		return fmt.Errorf("not connected to referee hub")
	}

	// Invoke the hub method - returns a channel
	resultChan := c.client.Invoke(method, args...)

	// Wait for the result with context cancellation
	select {
	case <-ctx.Done():
		return ctx.Err()
	case result := <-resultChan:
		if result.Error != nil {
			return result.Error
		}
		return nil
	}
}

// Receiver handles callbacks from the server
type Receiver struct {
	signalr.Hub
}
