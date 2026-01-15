package agent

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// Config holds agent configuration
type Config struct {
	Command          string
	Args             []string
	CompletionSignal string
	TimeoutSeconds   int
	MaxIterations    int
}

// Result represents the result of an agent run
type Result struct {
	Success            bool
	Output             string
	TimedOut           bool
	ExitCode           int
	CompletionDetected bool
}

// RunOptions controls agent execution
type RunOptions struct {
	Cwd      string
	DryRun   bool
	OnStdout func(line string)
	OnStderr func(line string)
	// OnQuestion is called when the agent asks a question
	OnQuestion func(questionID string)
}

// Runner manages agent process execution
type Runner struct {
	config     Config
	cancel     context.CancelFunc
	mu         sync.Mutex
	completed  bool
	answerChan chan string
	stdin      io.WriteCloser
}

// NewRunner creates a new agent runner
func NewRunner(cfg Config) *Runner {
	return &Runner{
		config: cfg,
	}
}

// Run executes the agent with the given prompt
func (r *Runner) Run(ctx context.Context, prompt string, opts RunOptions) (Result, error) {
	if opts.DryRun {
		return Result{
			Success: true,
			Output:  "[DRY RUN] Would execute: " + r.config.Command,
		}, nil
	}

	// Create context with timeout
	timeout := time.Duration(r.config.TimeoutSeconds) * time.Second
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	r.mu.Lock()
	r.cancel = cancel
	r.answerChan = make(chan string, 10)
	r.mu.Unlock()

	// Build command args
	args := append(r.config.Args, prompt)

	// Create command
	cmd := exec.CommandContext(ctx, r.config.Command, args...)
	if opts.Cwd != "" {
		cmd.Dir = opts.Cwd
	}

	// Setup pipes
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return Result{}, fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	r.mu.Lock()
	r.stdin = stdin
	r.mu.Unlock()

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return Result{}, fmt.Errorf("failed to create stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return Result{}, fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	// Start command
	if err := cmd.Start(); err != nil {
		return Result{}, fmt.Errorf("failed to start command: %w", err)
	}

	// Start goroutine to write answers to stdin
	go func() {
		for answer := range r.answerChan {
			r.mu.Lock()
			if r.stdin != nil {
				if _, err := r.stdin.Write([]byte(answer)); err != nil {
					fmt.Printf("Failed to write answer to stdin: %v\n", err)
				}
			}
			r.mu.Unlock()
		}
	}()

	// Write prompt to stdin
	if _, err := stdin.Write([]byte(prompt)); err != nil {
		return Result{}, fmt.Errorf("failed to write to stdin: %w", err)
	}
	// DON'T close stdin yet - we might need to send answers
	// stdin.Close() will be called when completion signal is detected

	// Read output
	var output strings.Builder
	var completionDetected bool

	// Read stdout line by line
	stdoutScanner := bufio.NewScanner(stdout)
	for stdoutScanner.Scan() {
		line := stdoutScanner.Text()
		output.WriteString(line)
		output.WriteString("\n")

		if opts.OnStdout != nil {
			opts.OnStdout(line)
		}

		// Check for completion signal
		if r.config.CompletionSignal != "" && strings.Contains(line, r.config.CompletionSignal) {
			completionDetected = true
			// Close stdin now that we're done
			r.mu.Lock()
			if r.stdin != nil {
				r.stdin.Close()
				r.stdin = nil
			}
			close(r.answerChan)
			r.mu.Unlock()
		}
	}

	// Read stderr line by line
	stderrScanner := bufio.NewScanner(stderr)
	for stderrScanner.Scan() {
		line := stderrScanner.Text()

		if opts.OnStderr != nil {
			opts.OnStderr(line)
		}
	}

	// Wait for command to finish
	err = cmd.Wait()

	r.mu.Lock()
	r.completed = true
	r.mu.Unlock()

	// Check for timeout
	if ctx.Err() == context.DeadlineExceeded {
		return Result{
			Success:            false,
			Output:             output.String(),
			TimedOut:           true,
			CompletionDetected: completionDetected,
		}, fmt.Errorf("agent timed out after %s", timeout)
	}

	exitCode := 0
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			exitCode = exitError.ExitCode()
		}
	}

	return Result{
		Success:            err == nil,
		Output:             output.String(),
		TimedOut:           false,
		ExitCode:           exitCode,
		CompletionDetected: completionDetected,
	}, nil
}

// Stop stops the agent process
func (r *Runner) Stop() {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.cancel != nil {
		r.cancel()
	}
}

// IsCompleted returns true if the agent has completed
func (r *Runner) IsCompleted() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.completed
}

// SendAnswer sends an answer to the agent via stdin
func (r *Runner) SendAnswer(answer string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.completed {
		return fmt.Errorf("agent already completed")
	}

	if r.answerChan == nil {
		return fmt.Errorf("answer channel not initialized")
	}

	select {
	case r.answerChan <- answer:
		return nil
	default:
		return fmt.Errorf("answer channel full")
	}
}

// MockRunner creates a runner that returns mock output
type MockRunner struct {
	Output     string
	Error      error
	answerChan chan string
}

// Run implements the Runner interface for mocking
func (m *MockRunner) Run(ctx context.Context, prompt string, opts RunOptions) (Result, error) {
	return Result{
		Success:            m.Error == nil,
		Output:             m.Output,
		TimedOut:           false,
		CompletionDetected: strings.Contains(m.Output, "<promise>COMPLETE</promise>"),
	}, m.Error
}

// Stop implements the Runner interface for mocking
func (m *MockRunner) Stop() {
	// No-op for mock
}

// IsCompleted implements the Runner interface for mocking
func (m *MockRunner) IsCompleted() bool {
	return true
}

// SendAnswer implements the Runner interface for mocking
func (m *MockRunner) SendAnswer(answer string) error {
	if m.answerChan == nil {
		m.answerChan = make(chan string, 10)
	}
	select {
	case m.answerChan <- answer:
		return nil
	default:
		return fmt.Errorf("answer channel full")
	}
}
