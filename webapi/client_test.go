package webapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func TestNewClient(t *testing.T) {
	token := &oauth2.Token{AccessToken: "test_token"}
	client := New(token, WithBaseURL("http://localhost:8080"))

	if client.baseURL != "http://localhost:8080" {
		t.Errorf("expected baseURL 'http://localhost:8080', got '%s'", client.baseURL)
	}

	if client.oauthToken.AccessToken != "test_token" {
		t.Errorf("expected access_token 'test_token', got '%s'", client.oauthToken.AccessToken)
	}
}

func TestGetUser(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test_token" {
			t.Errorf("expected Authorization header with test_token")
		}

		if r.URL.Path != "/api/v2/users/123" {
			t.Errorf("expected path '/api/v2/users/123', got '%s'", r.URL.Path)
		}

		response := User{
			ID:          123,
			Username:    "testuser",
			AvatarURL:   "https://example.com/avatar.png",
			CountryCode: "US",
			IsOnline:    true,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := New(&oauth2.Token{AccessToken: "test_token"}, WithBaseURL(server.URL))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	user, err := client.GetUser(ctx, 123)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if user.ID != 123 {
		t.Errorf("expected user ID 123, got %d", user.ID)
	}

	if user.Username != "testuser" {
		t.Errorf("expected username 'testuser', got '%s'", user.Username)
	}
}

func TestGetUserByUsername(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := User{
			ID:          456,
			Username:    "anotheruser",
			AvatarURL:   "https://example.com/avatar2.png",
			CountryCode: "CA",
			IsOnline:    false,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := New(&oauth2.Token{AccessToken: "test_token"}, WithBaseURL(server.URL))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	user, err := client.GetUserByUsername(ctx, "anotheruser")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if user.Username != "anotheruser" {
		t.Errorf("expected username 'anotheruser', got '%s'", user.Username)
	}
}

func TestLookupBeatmap(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := BeatmapLookup{
			BeatmapID:     789,
			BeatmapsetID:  123,
			Mode:          "osu",
			BeatmapStatus: "ranked",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := New(&oauth2.Token{AccessToken: "test_token"}, WithBaseURL(server.URL))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	opts := map[string]string{"id": "789"}
	beatmap, err := client.LookupBeatmap(ctx, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if beatmap.BeatmapID != 789 {
		t.Errorf("expected beatmap ID 789, got %d", beatmap.BeatmapID)
	}
}

func TestGetBeatmap(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := Beatmap{
			ID:             789,
			BeatmapsetID:   123,
			BeatmapsetName: "Test Set",
			Artist:         "Test Artist",
			DifficultyName: "Hard",
			StarRating:     4.5,
			TotalLength:    120,
			Mode:           0,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := New(&oauth2.Token{AccessToken: "test_token"}, WithBaseURL(server.URL))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	beatmap, err := client.GetBeatmap(ctx, 789)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if beatmap.DifficultyName != "Hard" {
		t.Errorf("expected difficulty 'Hard', got '%s'", beatmap.DifficultyName)
	}
}

func TestGetRooms(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/rooms" && r.URL.Path != "/api/v2/rooms?" {
			t.Errorf("expected path '/api/v2/rooms', got '%s'", r.URL.Path)
		}

		response := []MultiplayerRoom{
			{
				ID:            1,
				Name:          "Test Room",
				HostID:        123,
				HostUsername:  "host",
				Type:          "head_to_head",
				ActivePlayers: 2,
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := New(&oauth2.Token{AccessToken: "test_token"}, WithBaseURL(server.URL))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rooms, err := client.GetRooms(ctx, RoomOptions{Limit: 10, Mode: "active"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(rooms) != 1 {
		t.Errorf("expected 1 room, got %d", len(rooms))
	}
}

func TestGetRoom(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/rooms/1" {
			t.Errorf("expected path '/api/v2/rooms/1', got '%s'", r.URL.Path)
		}

		response := MultiplayerRoom{
			ID:           1,
			Name:         "Test Room",
			HostID:       123,
			HostUsername: "host",
			Type:         "head_to_head",
			Category:     "realtime",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := New(&oauth2.Token{AccessToken: "test_token"}, WithBaseURL(server.URL))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	room, err := client.GetRoom(ctx, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if room.Name != "Test Room" {
		t.Errorf("expected room name 'Test Room', got '%s'", room.Name)
	}
}
