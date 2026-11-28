package webapi

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// MultiplayerRoom represents a multiplayer room from the osu!web API
type MultiplayerRoom struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	HostID        int    `json:"host_id"`
	HostUsername  string `json:"host_username"`
	Type          string `json:"type"`
	Category      string `json:"category"`
	StartTime     string `json:"start_time"`
	EndTime       string `json:"end_time"`
	ActivePlayers int    `json:"active_players"`
}

// RoomOptions for filtering rooms
type RoomOptions struct {
	Limit  int
	Mode   string // "active", "all", "ended", "participated", "owned"
	Sort   string // "ended", "created"
	Type   string // "playlists", "realtime"
}

// GetRooms retrieves a list of multiplayer rooms
func (c *Client) GetRooms(ctx context.Context, opts RoomOptions) ([]MultiplayerRoom, error) {
	query := url.Values{}
	if opts.Limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", opts.Limit))
	}
	if opts.Mode != "" {
		query.Set("mode", opts.Mode)
	}
	if opts.Sort != "" {
		query.Set("sort", opts.Sort)
	}
	if opts.Type != "" {
		query.Set("type_group", opts.Type)
	}

	path := "rooms"
	if query.Encode() != "" {
		path += "?" + query.Encode()
	}

	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, err
	}

	var rooms []MultiplayerRoom
	if err := c.do(ctx, req, &rooms); err != nil {
		return nil, err
	}

	return rooms, nil
}

// GetRoom retrieves a specific multiplayer room by ID
func (c *Client) GetRoom(ctx context.Context, roomID int) (*MultiplayerRoom, error) {
	path := fmt.Sprintf("rooms/%d", roomID)
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, err
	}

	var room MultiplayerRoom
	if err := c.do(ctx, req, &room); err != nil {
		return nil, err
	}

	return &room, nil
}

// RoomEvents represents room event data
type RoomEvents struct {
	Events []Event `json:"events"`
}

// Event represents a room event
type Event struct {
	ID            int    `json:"id"`
	UserID        int    `json:"user_id"`
	UserName      string `json:"user_name"`
	Timestamp     string `json:"timestamp"`
	Event         string `json:"event"`
	PlaylistItemID int   `json:"playlist_item_id"`
	Parameters    map[string]interface{} `json:"parameters"`
}

// GetRoomEvents retrieves events for a room
func (c *Client) GetRoomEvents(ctx context.Context, roomID int, opts map[string]interface{}) ([]Event, error) {
	path := fmt.Sprintf("rooms/%d/events", roomID)

	query := url.Values{}
	if limit, ok := opts["limit"].(int); ok && limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	if after, ok := opts["after"].(int); ok {
		query.Set("after", fmt.Sprintf("%d", after))
	}

	if query.Encode() != "" {
		path += "?" + query.Encode()
	}

	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, err
	}

	var result RoomEvents
	if err := c.do(ctx, req, &result); err != nil {
		return nil, err
	}

	return result.Events, nil
}
