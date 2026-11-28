package webapi

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// User represents a user from the osu!web API
type User struct {
	ID           int    `json:"id"`
	Username     string `json:"username"`
	AvatarURL    string `json:"avatar_url"`
	CountryCode  string `json:"country_code"`
	IsOnline     bool   `json:"is_online"`
	IsRestricted bool   `json:"is_restricted"`
}

// UserCompact represents a compact user object
type UserCompact struct {
	ID          int    `json:"id"`
	Username    string `json:"username"`
	AvatarURL   string `json:"avatar_url"`
	CountryCode string `json:"country_code"`
}

// Beatmap represents a beatmap from the osu!web API
type Beatmap struct {
	ID              int     `json:"id"`
	BeatmapsetID    int     `json:"beatmapset_id"`
	BeatmapsetName  string  `json:"beatmapset_title"`
	Artist          string  `json:"artist"`
	DifficultyName  string  `json:"version"`
	StarRating      float64 `json:"difficulty_rating"`
	TotalLength     int     `json:"total_length"`
	Mode            int     `json:"mode"`
}

// BeatmapLookup represents a beatmap lookup response
type BeatmapLookup struct {
	BeatmapID     int    `json:"beatmap_id"`
	BeatmapsetID  int    `json:"beatmapset_id"`
	Mode          string `json:"mode"`
	BeatmapStatus string `json:"status"`
}

// Beatmap represents a beatmap from the osu!web API
func (c *Client) GetUser(ctx context.Context, userID int) (*User, error) {
	path := fmt.Sprintf("users/%d", userID)
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, err
	}

	var user User
	if err := c.do(ctx, req, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

// GetUserByUsername retrieves a user by username
func (c *Client) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	// osu!web API uses @ prefix for username lookup
	path := fmt.Sprintf("users/@%s", url.PathEscape(username))
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, err
	}

	var user User
	if err := c.do(ctx, req, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

// LookupBeatmap looks up a beatmap by ID, checksum, or filename
func (c *Client) LookupBeatmap(ctx context.Context, opts map[string]string) (*BeatmapLookup, error) {
	query := url.Values{}
	for k, v := range opts {
		query.Set(k, v)
	}

	path := "beatmaps/lookup" + "?" + query.Encode()
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, err
	}

	var beatmap BeatmapLookup
	if err := c.do(ctx, req, &beatmap); err != nil {
		return nil, err
	}

	return &beatmap, nil
}

// GetBeatmap retrieves a beatmap by ID
func (c *Client) GetBeatmap(ctx context.Context, beatmapID int) (*Beatmap, error) {
	path := fmt.Sprintf("beatmaps/%d", beatmapID)
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, err
	}

	var beatmap Beatmap
	if err := c.do(ctx, req, &beatmap); err != nil {
		return nil, err
	}

	return &beatmap, nil
}
