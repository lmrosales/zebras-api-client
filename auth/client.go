package auth

import (
	"context"
	"net/http"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

const (
	defaultOAuthBaseURL = "https://osu.ppy.sh"
)

// Scope constants for osu!web OAuth
const (
	ScopePublic            = "public"
	ScopeIdentify          = "identify"
	ScopeChatRead          = "chat.read"
	ScopeChatWrite         = "chat.write"
	ScopeChatWriteManage   = "chat.write_manage"
	ScopeDelegate          = "delegate"
	ScopeMultiplayerManage = "multiplayer.write_manage"
)

// Token is an alias for oauth2.Token from the standard library
type Token = oauth2.Token

// Config holds the OAuth configuration
type Config struct {
	ClientID     string
	ClientSecret string
	Endpoint     oauth2.Endpoint
	Scopes       []string
}

// NewConfig creates a new OAuth2 configuration
func NewConfig(clientID, clientSecret string, scopes ...string) *Config {
	return &Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint: oauth2.Endpoint{
			TokenURL:  defaultOAuthBaseURL + "/oauth/token",
			AuthStyle: oauth2.AuthStyleInHeader,
		},
		Scopes: scopes,
	}
}

// ClientCredentialsConfig creates a client credentials config
func ClientCredentialsConfig(clientID, clientSecret string, scopes ...string) *clientcredentials.Config {
	cfg := NewConfig(clientID, clientSecret, scopes...)
	return &clientcredentials.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		TokenURL:     cfg.Endpoint.TokenURL,
		Scopes:       cfg.Scopes,
	}
}

// Token retrieves a token using client credentials grant
func (c *Config) Token(ctx context.Context) (*Token, error) {
	cfg := ClientCredentialsConfig(c.ClientID, c.ClientSecret, c.Scopes...)
	return cfg.Token(ctx)
}

// TokenSource returns a token source for automatic token refresh
func (c *Config) TokenSource(ctx context.Context) oauth2.TokenSource {
	cfg := ClientCredentialsConfig(c.ClientID, c.ClientSecret, c.Scopes...)
	return cfg.TokenSource(ctx)
}

// Client returns an HTTP client with automatic token refresh
func (c *Config) Client(ctx context.Context) *http.Client {
	cfg := ClientCredentialsConfig(c.ClientID, c.ClientSecret, c.Scopes...)
	return cfg.Client(ctx)
}

// GetAuthorizationURL generates the authorization URL for the OAuth flow
// redirectURI must be the same as registered with your OAuth application
func (c *Config) GetAuthorizationURL(state, redirectURI string) string {
	cfg := oauth2.Config{
		ClientID:     c.ClientID,
		ClientSecret: c.ClientSecret,
		Endpoint: oauth2.Endpoint{
			AuthURL:  defaultOAuthBaseURL + "/oauth/authorize",
			TokenURL: c.Endpoint.TokenURL,
		},
		RedirectURL: redirectURI,
		Scopes:      c.Scopes,
	}
	return cfg.AuthCodeURL(state)
}

// NewTokenRequest creates a token request for authorization code grant
func NewTokenRequest(clientID, clientSecret, code, redirectURI string, scopes ...string) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint: oauth2.Endpoint{
			TokenURL: defaultOAuthBaseURL + "/oauth/token",
		},
		RedirectURL: redirectURI,
		Scopes:      scopes,
	}
}

// ExchangeCodeForToken exchanges an authorization code for a token
func (c *Config) ExchangeCodeForToken(ctx context.Context, code, redirectURI string) (*Token, error) {
	cfg := oauth2.Config{
		ClientID:     c.ClientID,
		ClientSecret: c.ClientSecret,
		Endpoint:     c.Endpoint,
		RedirectURL:  redirectURI,
		Scopes:       c.Scopes,
	}
	return cfg.Exchange(ctx, code)
}

// RefreshToken exchanges a refresh token for a new access token
func (c *Config) RefreshToken(ctx context.Context, refreshToken string) (*Token, error) {
	cfg := oauth2.Config{
		ClientID:     c.ClientID,
		ClientSecret: c.ClientSecret,
		Endpoint:     c.Endpoint,
		Scopes:       c.Scopes,
	}
	return cfg.TokenSource(ctx, &Token{RefreshToken: refreshToken}).Token()
}
