package webapi

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// ChatChannel represents a chat channel
type ChatChannel struct {
	ChannelID   int    `json:"channel_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Moderated   bool   `json:"moderated"`
}

// ChatMessage represents a chat message
type ChatMessage struct {
	MessageID int    `json:"message_id"`
	SenderID  int    `json:"sender_id"`
	ChannelID int    `json:"channel_id"`
	Timestamp string `json:"timestamp"`
	Content   string `json:"content"`
	IsAction  bool   `json:"is_action"`
}

// GetChannels retrieves available chat channels
func (c *Client) GetChannels(ctx context.Context) ([]ChatChannel, error) {
	path := "chat/channels"
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, err
	}

	var channels []ChatChannel
	if err := c.do(ctx, req, &channels); err != nil {
		return nil, err
	}

	return channels, nil
}

// GetChannel retrieves a specific chat channel by ID
func (c *Client) GetChannel(ctx context.Context, channelID int) (*ChatChannel, error) {
	path := fmt.Sprintf("chat/channels/%d", channelID)
	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, err
	}

	var channel ChatChannel
	if err := c.do(ctx, req, &channel); err != nil {
		return nil, err
	}

	return &channel, nil
}

// GetChannelMessages retrieves messages from a chat channel
func (c *Client) GetChannelMessages(ctx context.Context, channelID int, limit int, since int) ([]ChatMessage, error) {
	path := fmt.Sprintf("chat/channels/%d/messages", channelID)

	query := url.Values{}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	if since > 0 {
		query.Set("since", fmt.Sprintf("%d", since))
	}

	if query.Encode() != "" {
		path += "?" + query.Encode()
	}

	req, err := c.newRequest(ctx, http.MethodGet, path)
	if err != nil {
		return nil, err
	}

	var messages []ChatMessage
	if err := c.do(ctx, req, &messages); err != nil {
		return nil, err
	}

	return messages, nil
}
