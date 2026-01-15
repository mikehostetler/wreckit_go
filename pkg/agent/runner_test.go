package agent

import (
	"context"
	"strings"
	"testing"
)

func TestMockRunner(t *testing.T) {
	mock := &MockRunner{
		Output: "test output",
		Error:  nil,
	}

	result, err := mock.Run(context.Background(), "test prompt", RunOptions{})

	if err != nil {
		t.Errorf("MockRunner.Run() error = %v", err)
	}

	if result.Output != "test output" {
		t.Errorf("MockRunner.Run() output = %v, want %v", result.Output, "test output")
	}

	if !result.Success {
		t.Error("MockRunner.Run() success = false, want true")
	}
}

func TestMockRunner_WithError(t *testing.T) {
	mock := &MockRunner{
		Output: "error output",
		Error:  context.DeadlineExceeded,
	}

	result, err := mock.Run(context.Background(), "test prompt", RunOptions{})

	if err == nil {
		t.Error("MockRunner.Run() expected error, got nil")
	}

	if result.Success {
		t.Error("MockRunner.Run() success = true, want false")
	}
}

func TestMockRunner_CompletionSignal(t *testing.T) {
	tests := []struct {
		name     string
		output   string
		expected bool
	}{
		{
			name:     "with completion signal",
			output:   "some output\n<promise>COMPLETE</promise>\nmore output",
			expected: true,
		},
		{
			name:     "without completion signal",
			output:   "some output\nmore output",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &MockRunner{
				Output: tt.output,
			}

			result, _ := mock.Run(context.Background(), "test prompt", RunOptions{})

			if result.CompletionDetected != tt.expected {
				t.Errorf("CompletionDetected = %v, want %v", result.CompletionDetected, tt.expected)
			}
		})
	}
}

func TestRunnerConfigDefaults(t *testing.T) {
	cfg := Config{
		Command:          "echo",
		Args:             []string{},
		CompletionSignal: "<promise>COMPLETE</promise>",
		TimeoutSeconds:   60,
		MaxIterations:    10,
	}

	runner := NewRunner(cfg)

	if runner.config.Command != "echo" {
		t.Errorf("Runner config command = %v, want %v", runner.config.Command, "echo")
	}

	if runner.config.TimeoutSeconds != 60 {
		t.Errorf("Runner config timeout = %v, want %v", runner.config.TimeoutSeconds, 60)
	}
}

func TestRunner_IsCompleted(t *testing.T) {
	runner := NewRunner(Config{
		Command:        "echo",
		TimeoutSeconds: 60,
		MaxIterations:  10,
	})

	if runner.IsCompleted() {
		t.Error("New runner should not be completed")
	}

	// Mock runner should always be completed
	mock := &MockRunner{}
	if !mock.IsCompleted() {
		t.Error("Mock runner should always be completed")
	}
}

func TestRunner_Stop(t *testing.T) {
	runner := NewRunner(Config{
		Command:        "echo",
		TimeoutSeconds: 60,
		MaxIterations:  10,
	})

	// Should not panic
	runner.Stop()
}

func TestRunOptions_DryRun(t *testing.T) {
	runner := NewRunner(Config{
		Command:        "echo",
		TimeoutSeconds: 60,
		MaxIterations:  10,
	})

	ctx := context.Background()
	result, err := runner.Run(ctx, "test", RunOptions{DryRun: true})

	if err != nil {
		t.Errorf("Dry run error = %v", err)
	}

	if !result.Success {
		t.Error("Dry run should succeed")
	}

	if !strings.Contains(result.Output, "[DRY RUN]") {
		t.Error("Dry run output should contain [DRY RUN]")
	}
}

func TestResultFields(t *testing.T) {
	result := Result{
		Success:            true,
		Output:             "test output",
		TimedOut:           false,
		ExitCode:           0,
		CompletionDetected: true,
	}

	if !result.Success {
		t.Error("Expected Success to be true")
	}

	if result.Output != "test output" {
		t.Errorf("Output = %v, want %v", result.Output, "test output")
	}

	if result.TimedOut {
		t.Error("Expected TimedOut to be false")
	}

	if result.ExitCode != 0 {
		t.Errorf("ExitCode = %v, want %v", result.ExitCode, 0)
	}

	if !result.CompletionDetected {
		t.Error("Expected CompletionDetected to be true")
	}
}
