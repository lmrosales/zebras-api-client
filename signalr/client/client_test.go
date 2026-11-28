package signalr

import (
	"context"
	"testing"

	"golang.org/x/oauth2"
)

func TestNewClient(t *testing.T) {
	token := &oauth2.Token{AccessToken: "test_token"}
	client := New("http://localhost:5000", token)

	if client == nil {
		t.Error("client should not be nil")
	}

	if client.baseURL != "http://localhost:5000" {
		t.Errorf("expected baseURL 'http://localhost:5000', got '%s'", client.baseURL)
	}
}

func TestWithBaseURL(t *testing.T) {
	token := &oauth2.Token{AccessToken: "test_token"}
	client := New("http://localhost:5000", token, WithBaseURL("http://localhost:6000"))

	if client.baseURL != "http://localhost:6000" {
		t.Errorf("expected baseURL 'http://localhost:6000', got '%s'", client.baseURL)
	}
}

func TestReceiver(t *testing.T) {
	receiver := &Receiver{}

	_ = receiver
}

func TestOptions(t *testing.T) {
	token := &oauth2.Token{AccessToken: "test_token"}
	opts := []Option{
		WithBaseURL("http://custom-base-url:8080"),
	}

	client := New("http://localhost:5000", token, opts...)

	if client.baseURL != "http://custom-base-url:8080" {
		t.Errorf("expected baseURL 'http://custom-base-url:8080', got '%s'", client.baseURL)
	}
}

func TestSendMethodNotConnected(t *testing.T) {
	token := &oauth2.Token{AccessToken: "test_token"}
	client := New("http://localhost:5000", token)

	err := client.SendMethod(context.Background(), "TestMethod")
	if err == nil {
		t.Error("expected error when not connected")
	}
}

func TestCloseNotConnected(t *testing.T) {
	token := &oauth2.Token{AccessToken: "test_token"}
	client := New("http://localhost:5000", token)

	err := client.Close()
	if err != nil {
		t.Errorf("expected no error when not connected, got %v", err)
	}
}
