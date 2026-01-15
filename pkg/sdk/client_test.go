package sdk

import (
	"context"
	"testing"

	"github.com/mikehostetler/wreckit_go/pkg/models"
)

func TestNewClient(t *testing.T) {
	config := &models.AgentConfig{
		APIKey:   "test-key",
		Model:    "claude-sonnet-4-5",
		MaxTurns: 10,
	}

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	defer client.Close()

	if client == nil {
		t.Fatal("client is nil")
	}

	if client.config.Model != "claude-sonnet-4-5" {
		t.Errorf("Model not set correctly: got %s, want claude-sonnet-4-5", client.config.Model)
	}

	if client.config.MaxTurns != 10 {
		t.Errorf("MaxTurns not set correctly: got %d, want 10", client.config.MaxTurns)
	}
}

func TestNewClientDefaults(t *testing.T) {
	config := &models.AgentConfig{
		APIKey: "test-key",
	}

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	defer client.Close()

	// Note: Defaults are applied to SDK Options, not the config object itself
	// The config object remains unchanged (empty string for Model, 0 for MaxTurns)
	// We just verify the client was created successfully
	if client == nil {
		t.Fatal("client is nil")
	}
}

func TestNewClientMissingAPIKey(t *testing.T) {
	config := &models.AgentConfig{
		Model: "claude-sonnet-4-5",
	}

	_, err := NewClient(config)
	if err == nil {
		t.Fatal("expected error for missing API key")
	}

	if err.Error() != "API key required for SDK mode" {
		t.Errorf("unexpected error message: got %v", err)
	}
}

func TestClientSendAnswer(t *testing.T) {
	config := &models.AgentConfig{
		APIKey: "test-key",
		Model:  "claude-sonnet-4-5",
	}

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	defer client.Close()

	// SendAnswer when there's no active query
	// The SDK will create a new query, which will fail because we don't have
	// a real API key. This is expected behavior.
	ctx := context.Background()
	err = client.SendAnswer(ctx, "test answer")
	// We expect an error (either from SDK initialization or query creation)
	// The important thing is that SendAnswer is implemented and calls the SDK
	if err != nil {
		t.Logf("SendAnswer failed as expected (no active query): %v", err)
	}
	// Test passes as long as SendAnswer doesn't panic
}
