package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func TestConfig_NewConfig(t *testing.T) {
	scopes := []string{"multiplayer.write_manage", "chat.read"}
	cfg := NewConfig("test_id", "test_secret", scopes...)

	if cfg.ClientID != "test_id" {
		t.Errorf("expected ClientID 'test_id', got '%s'", cfg.ClientID)
	}

	if cfg.ClientSecret != "test_secret" {
		t.Errorf("expected ClientSecret 'test_secret', got '%s'", cfg.ClientSecret)
	}

	if cfg.Endpoint.TokenURL != defaultOAuthBaseURL+"/oauth/token" {
		t.Errorf("expected TokenURL '%s/oauth/token', got '%s'", defaultOAuthBaseURL, cfg.Endpoint.TokenURL)
	}

	if len(cfg.Scopes) != 2 {
		t.Errorf("expected 2 scopes, got %d", len(cfg.Scopes))
	}
}

func TestConfig_GetAuthorizationURL(t *testing.T) {
	cfg := NewConfig("test_id", "test_secret", "multiplayer.write_manage")
	url := cfg.GetAuthorizationURL("test_state", "http://localhost/callback")

	if url == "" {
		t.Error("authorization URL should not be empty")
	}

	if !contains(url, "client_id=test_id") {
		t.Errorf("URL should contain client_id: %s", url)
	}

	if !contains(url, "state=test_state") {
		t.Errorf("URL should contain state: %s", url)
	}

	if !contains(url, "response_type=code") {
		t.Errorf("URL should contain response_type=code: %s", url)
	}

	if !contains(url, "redirect_uri=") {
		t.Errorf("URL should contain redirect_uri: %s", url)
	}
}

func TestConfig_ExchangeCodeForToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("grant_type") != "authorization_code" {
			t.Errorf("expected grant_type 'authorization_code', got '%s'", r.FormValue("grant_type"))
		}

		response := Token{
			AccessToken: "test_token",
			Expiry:      time.Now().Add(1 * time.Hour),
			RefreshToken: "test_refresh",
			TokenType:   "Bearer",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	cfg := &Config{
		ClientID:     "test_id",
		ClientSecret: "test_secret",
		Endpoint: oauth2.Endpoint{
			TokenURL: server.URL + "/oauth/token",
		},
		Scopes: []string{"multiplayer.write_manage"},
	}

	token, err := cfg.ExchangeCodeForToken(context.Background(), "test_code", "http://localhost/callback")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if token.AccessToken != "test_token" {
		t.Errorf("expected access_token 'test_token', got '%s'", token.AccessToken)
	}
}

func TestConfig_RefreshToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("grant_type") != "refresh_token" {
			t.Errorf("expected grant_type 'refresh_token', got '%s'", r.FormValue("grant_type"))
		}

		response := Token{
			AccessToken: "new_token",
			Expiry:      time.Now().Add(1 * time.Hour),
			TokenType:   "Bearer",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	cfg := &Config{
		ClientID:     "test_id",
		ClientSecret: "test_secret",
		Endpoint: oauth2.Endpoint{
			TokenURL: server.URL + "/oauth/token",
		},
		Scopes: []string{"multiplayer.write_manage"},
	}

	token, err := cfg.RefreshToken(context.Background(), "test_refresh_token")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if token.AccessToken != "new_token" {
		t.Errorf("expected access_token 'new_token', got '%s'", token.AccessToken)
	}
}

func TestClientCredentialsConfig(t *testing.T) {
	scopes := []string{"multiplayer.write_manage", "chat.read"}
	cfg := ClientCredentialsConfig("test_id", "test_secret", scopes...)

	if cfg.ClientID != "test_id" {
		t.Errorf("expected ClientID 'test_id', got '%s'", cfg.ClientID)
	}

	if cfg.ClientSecret != "test_secret" {
		t.Errorf("expected ClientSecret 'test_secret', got '%s'", cfg.ClientSecret)
	}

	if len(cfg.Scopes) != 2 {
		t.Errorf("expected 2 scopes, got %d", len(cfg.Scopes))
	}
}

func TestScopeConstants(t *testing.T) {
	scopes := []string{
		ScopePublic,
		ScopeIdentify,
		ScopeChatRead,
		ScopeChatWrite,
		ScopeChatWriteManage,
		ScopeDelegate,
		ScopeMultiplayerManage,
	}

	for _, scope := range scopes {
		if scope == "" {
			t.Error("scope constant is empty")
		}
	}
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || containsInternal(s, substr)))
}

func containsInternal(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
