package sdk

import (
	"context"
	"fmt"
	"sync"

	"github.com/mikehostetler/wreckit_go/pkg/agent"
	"github.com/mikehostetler/wreckit_go/pkg/models"
)

// SDKRunner implements agent.Runner interface using SDK client
type SDKRunner struct {
	client    *Client
	config    models.AgentConfig
	cancel    context.CancelFunc
	mu        sync.Mutex
	completed bool
	answerChan chan string
}

// NewSDKRunner creates a new SDK-based runner
func NewSDKRunner(config models.AgentConfig) (*SDKRunner, error) {
	client, err := NewClient(&config)
	if err != nil {
		return nil, err
	}

	return &SDKRunner{
		client:     client,
		config:     config,
		answerChan: make(chan string, 10),
	}, nil
}

// Run executes the agent with the given prompt
func (r *SDKRunner) Run(ctx context.Context, prompt string, opts agent.RunOptions) (agent.Result, error) {
	if opts.DryRun {
		return agent.Result{
			Success: true,
			Output:  "[DRY RUN] Would execute SDK agent with prompt: " + prompt,
		}, nil
	}

	// Execute query with callbacks for streaming output and questions
	output, err := r.client.QueryWithCallback(ctx, prompt,
		func(text string) {
			// Text callback - send to OnStdout
			if opts.OnStdout != nil {
				opts.OnStdout(text)
			}
		},
		func(question *QuestionEvent) {
			// Question callback - format for TUI and trigger callbacks
			questionText := FormatQuestionForTUI(question)
			if opts.OnStdout != nil {
				opts.OnStdout(questionText)
			}
			if opts.OnQuestion != nil && question.ID != "" {
				opts.OnQuestion(question.ID)
			}
		},
	)

	if err != nil {
		return agent.Result{
			Success: false,
			Output:  output,
		}, err
	}

	r.mu.Lock()
	r.completed = true
	r.mu.Unlock()

	return agent.Result{
		Success:            true,
		Output:             output,
		CompletionDetected: true, // SDK handles completion internally
	}, nil
}

// Stop stops the agent
func (r *SDKRunner) Stop() {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.cancel != nil {
		r.cancel()
	}

	if r.client != nil {
		r.client.Close()
	}
}

// IsCompleted returns true if the agent has completed
func (r *SDKRunner) IsCompleted() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.completed
}

// SendAnswer sends an answer to the agent via SDK continuation
func (r *SDKRunner) SendAnswer(answer string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.completed {
		return fmt.Errorf("agent already completed")
	}

	if r.client == nil {
		return fmt.Errorf("SDK client not initialized")
	}

	// Send answer to the active query
	ctx := context.Background()
	if err := r.client.SendAnswer(ctx, answer); err != nil {
		return fmt.Errorf("failed to send answer to SDK: %w", err)
	}

	return nil
}
