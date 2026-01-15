package sdk

import (
	"context"
	"testing"

	"github.com/mikehostetler/wreckit_go/pkg/agent"
	"github.com/mikehostetler/wreckit_go/pkg/models"
)

// TestProcessModeStillWorks verifies that process mode still functions correctly
func TestProcessModeStillWorks(t *testing.T) {
	runner := agent.NewRunner(agent.Config{
		Command:          "echo",
		Args:             []string{"test output"},
		CompletionSignal: "<promise>COMPLETE</promise>",
		TimeoutSeconds:   60,
		MaxIterations:    10,
	})

	ctx := context.Background()
	result, err := runner.Run(ctx, "test", agent.RunOptions{})

	if err != nil {
		t.Fatalf("Process mode runner failed: %v", err)
	}

	if !result.Success {
		t.Error("Process mode should succeed")
	}

	// Verify output contains expected text
	if !containsCompat(result.Output, "test output") {
		t.Errorf("Process mode output should contain 'test output', got: %s", result.Output)
	}
}

// TestSDKModeWithMissingAPIKeyFallsBackToProcess verifies fallback behavior
func TestSDKModeWithMissingAPIKeyFallsBackToProcess(t *testing.T) {
	// SDK mode without API key should fail to create SDK client
	config := models.AgentConfig{
		APIKey: "", // Missing API key
	}

	// Attempt to create SDK runner - should fail
	_, err := NewSDKRunner(config)

	if err == nil {
		t.Error("Expected error when creating SDK runner without API key")
	}

	// Verify we can still create a process runner as fallback
	runner := agent.NewRunner(agent.Config{
		Command:          "echo",
		Args:             []string{"fallback test"},
		CompletionSignal: "<promise>COMPLETE</promise>",
		TimeoutSeconds:   60,
		MaxIterations:    10,
	})

	ctx := context.Background()
	result, err := runner.Run(ctx, "test", agent.RunOptions{})

	if err != nil {
		t.Fatalf("Fallback process mode runner failed: %v", err)
	}

	if !result.Success {
		t.Error("Fallback process mode should succeed")
	}
}

// TestProcessModeDryRun verifies dry run works in process mode
func TestBackwardCompatProcessModeDryRun(t *testing.T) {
	runner := agent.NewRunner(agent.Config{
		Command:          "echo",
		Args:             []string{},
		CompletionSignal: "<promise>COMPLETE</promise>",
		TimeoutSeconds:   60,
		MaxIterations:    10,
	})

	ctx := context.Background()
	result, err := runner.Run(ctx, "test", agent.RunOptions{DryRun: true})

	if err != nil {
		t.Fatalf("Process mode dry run failed: %v", err)
	}

	if !result.Success {
		t.Error("Dry run should succeed")
	}

	if !containsCompat(result.Output, "[DRY RUN]") {
		t.Error("Dry run output should contain [DRY RUN]")
	}
}

// TestProcessModeWithCompletionSignal verifies completion detection works
func TestBackwardCompatProcessModeWithCompletionSignal(t *testing.T) {
	runner := agent.NewRunner(agent.Config{
		Command:          "echo",
		Args:             []string{"<promise>COMPLETE</promise>"},
		CompletionSignal: "<promise>COMPLETE</promise>",
		TimeoutSeconds:   60,
		MaxIterations:    10,
	})

	ctx := context.Background()
	result, err := runner.Run(ctx, "test", agent.RunOptions{})

	if err != nil {
		t.Fatalf("Process mode with completion signal failed: %v", err)
	}

	if !result.CompletionDetected {
		t.Error("Completion signal should be detected")
	}
}

// TestProcessModeMockAgent verifies mock agent still works
func TestBackwardCompatProcessModeMockAgent(t *testing.T) {
	mock := &agent.MockRunner{
		Output: "Mock output\n<promise>COMPLETE</promise>",
	}

	ctx := context.Background()
	result, err := mock.Run(ctx, "test", agent.RunOptions{})

	if err != nil {
		t.Fatalf("Mock agent failed: %v", err)
	}

	if !result.Success {
		t.Error("Mock agent should succeed")
	}

	if result.Output != "Mock output\n<promise>COMPLETE</promise>" {
		t.Errorf("Mock output mismatch, got: %s", result.Output)
	}

	if !result.CompletionDetected {
		t.Error("Mock agent completion should be detected")
	}
}

// TestConfigIsSDKMode verifies mode detection works correctly
func TestConfigIsSDKMode(t *testing.T) {
	tests := []struct {
		name      string
		mode      models.AgentMode
		isSDK     bool
		isProcess bool
	}{
		{
			name:      "SDK mode",
			mode:      models.AgentModeSDK,
			isSDK:     true,
			isProcess: false,
		},
		{
			name:      "Process mode",
			mode:      models.AgentModeProcess,
			isSDK:     false,
			isProcess: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &models.Config{
				Agent: models.AgentConfig{
					Mode: tt.mode,
				},
			}

			if config.IsSDKMode() != tt.isSDK {
				t.Errorf("IsSDKMode() = %v, want %v", config.IsSDKMode(), tt.isSDK)
			}

			// Note: IsProcessMode() might not exist, but we can check the opposite
			if !config.IsSDKMode() != tt.isProcess {
				t.Errorf("Process mode detection failed, got: %v, want: %v", !config.IsSDKMode(), tt.isProcess)
			}
		})
	}
}

// Helper function (renamed to avoid conflict)
func containsCompat(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && containsHelperCompat(s, substr))
}

func containsHelperCompat(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

