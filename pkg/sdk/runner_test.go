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

func TestSDKRunnerSendAnswerNotImplemented(t *testing.T) {
	config := models.AgentConfig{
		APIKey: "test-key",
		Model:  "claude-sonnet-4-5",
	}

	runner, err := NewSDKRunner(config)
	if err != nil {
		t.Fatalf("NewSDKRunner failed: %v", err)
	}

	err = runner.SendAnswer("test answer")
	if err == nil {
		t.Fatal("expected error for SendAnswer (not yet implemented)")
	}

	if err.Error() != "SendAnswer not yet implemented for SDK mode" {
		t.Errorf("unexpected error message: got %v", err)
	}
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
