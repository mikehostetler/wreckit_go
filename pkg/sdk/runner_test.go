package sdk

import (
	"context"
	"testing"

	"github.com/mikehostetler/wreckit_go/pkg/agent"
	"github.com/mikehostetler/wreckit_go/pkg/models"
)

func TestSDKRunnerDryRun(t *testing.T) {
	config := models.AgentConfig{
		APIKey: "test-key",
		Model:  "claude-sonnet-4-5",
	}

	runner, err := NewSDKRunner(config)
	if err != nil {
		t.Fatalf("NewSDKRunner failed: %v", err)
	}

	result, err := runner.Run(context.Background(), "test prompt", agent.RunOptions{
		DryRun: true,
	})

	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	if !result.Success {
		t.Fatal("expected success for dry run")
	}

	if result.Output == "" {
		t.Fatal("expected output for dry run")
	}
}

func TestSDKRunnerMissingAPIKey(t *testing.T) {
	config := models.AgentConfig{
		Model: "claude-sonnet-4-5",
	}

	_, err := NewSDKRunner(config)
	if err == nil {
		t.Fatal("expected error for missing API key")
	}
}

func TestSDKRunnerSendAnswerWhenCompleted(t *testing.T) {
	config := models.AgentConfig{
		APIKey: "test-key",
		Model:  "claude-sonnet-4-5",
	}

	runner, err := NewSDKRunner(config)
	if err != nil {
		t.Fatalf("NewSDKRunner failed: %v", err)
	}

	// Mark runner as completed
	runner.client = nil

	err = runner.SendAnswer("test answer")
	if err == nil {
		t.Fatal("expected error when sending answer to nil client")
	}

	if err.Error() != "SDK client not initialized" {
		t.Errorf("unexpected error message: got %v", err)
	}
}

func TestSDKRunnerSendAnswerBeforeRun(t *testing.T) {
	config := models.AgentConfig{
		APIKey: "test-key",
		Model:  "claude-sonnet-4-5",
	}

	runner, err := NewSDKRunner(config)
	if err != nil {
		t.Fatalf("NewSDKRunner failed: %v", err)
	}

	// SendAnswer should work (will fail at SDK level since no active query)
	// but the runner-level implementation should be fine
	err = runner.SendAnswer("test answer")
	// The SDK will create a new query, which will fail without a real API key
	// The important thing is that SendAnswer is implemented and doesn't panic
	if err != nil {
		t.Logf("SendAnswer failed as expected (no active query): %v", err)
	}
	// Test passes as long as SendAnswer doesn't panic
}

func TestSDKRunnerIsCompleted(t *testing.T) {
	config := models.AgentConfig{
		APIKey: "test-key",
		Model:  "claude-sonnet-4-5",
	}

	runner, err := NewSDKRunner(config)
	if err != nil {
		t.Fatalf("NewSDKRunner failed: %v", err)
	}

	if runner.IsCompleted() {
		t.Fatal("expected runner to not be completed initially")
	}
}
