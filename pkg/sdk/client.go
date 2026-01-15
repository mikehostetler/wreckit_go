package sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/connerohnesorge/claude-agent-sdk-go/pkg/claude"
	"github.com/mikehostetler/wreckit_go/pkg/models"
)

// Client wraps the Claude Agent SDK client
type Client struct {
	inner  *claude.ClaudeSDKClient
	config *models.AgentConfig
	mu     sync.Mutex
}

// NewClient creates a new SDK client
func NewClient(config *models.AgentConfig) (*Client, error) {
	if config.APIKey == "" {
		return nil, fmt.Errorf("API key required for SDK mode")
	}

	opts := &claude.Options{
		Model:             config.Model,
		MaxTurns:          config.MaxTurns,
		MaxThinkingTokens: config.MaxThinkingTokens,
	}

	if opts.Model == "" {
		opts.Model = "claude-sonnet-4-5" // Default
	}
	if opts.MaxTurns == 0 {
		opts.MaxTurns = 10 // Default
	}

	inner, err := claude.NewClient(opts)
	if err != nil {
		return nil, fmt.Errorf("failed to create SDK client: %w", err)
	}

	return &Client{
		inner:  inner,
		config: config,
	}, nil
}

// Close closes the SDK client
func (c *Client) Close() error {
	return c.inner.Close()
}

// SendAnswer sends a user answer to the active query
// This is used to respond to AskUserQuestion tool events
func (c *Client) SendAnswer(ctx context.Context, answer string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// The SDK's Query method automatically calls SendUserMessage
	// if a query is already active, which is exactly what we need
	if err := c.inner.Query(ctx, answer); err != nil {
		return fmt.Errorf("failed to send answer: %w", err)
	}

	return nil
}

// Query executes a one-shot prompt and returns all output
func (c *Client) Query(ctx context.Context, prompt string) (string, error) {
	if err := c.inner.Query(ctx, prompt); err != nil {
		return "", fmt.Errorf("query failed: %w", err)
	}

	var output strings.Builder
	msgChan := c.inner.ReceiveResponse(ctx)

	for msg := range msgChan {
		if msg == nil {
			// Channel closed, query complete
			return output.String(), nil
		}
		if err := c.handleMessage(msg, &output); err != nil {
			return "", err
		}
	}

	return output.String(), nil
}

// QueryWithCallback executes a prompt and calls handlers for different message types
func (c *Client) QueryWithCallback(ctx context.Context, prompt string, onText func(string), onQuestion func(*QuestionEvent)) (string, error) {
	if err := c.inner.Query(ctx, prompt); err != nil {
		return "", fmt.Errorf("query failed: %w", err)
	}

	var output strings.Builder
	msgChan := c.inner.ReceiveResponse(ctx)

	for msg := range msgChan {
		if msg == nil {
			// Channel closed, query complete
			return output.String(), nil
		}

		switch m := msg.(type) {
		case *claude.SDKSystemMessage:
			// Ignore system messages

		case *claude.SDKAssistantMessage:
			// Extract content blocks
			for _, block := range m.Message.Content {
				switch b := block.(type) {
				case *claude.TextBlock:
					text := b.Text
					output.WriteString(text)
					output.WriteString("\n")
					if onText != nil {
						onText(text)
					}

				case *claude.ToolUseContentBlock:
					// Handle tool use events
					if b.Name == "AskUserQuestion" {
						event, err := c.handleToolUseMessage(b)
						if err == nil && onQuestion != nil {
							if questionEvent, ok := event.Input["question"].(*QuestionEvent); ok {
								onQuestion(questionEvent)
							}
						}
					}
				}
			}

		case *claude.SDKResultMessage:
			// Query complete
			return output.String(), nil
		}
	}

	return output.String(), nil
}

// handleMessage processes SDK messages and extracts text output
func (c *Client) handleMessage(msg claude.SDKMessage, output io.Writer) error {
	switch m := msg.(type) {
	case *claude.SDKSystemMessage:
		// Ignore system messages for basic output
		return nil

	case *claude.SDKAssistantMessage:
		// Extract text blocks from Content
		for _, block := range m.Message.Content {
			if textBlock, ok := block.(*claude.TextBlock); ok {
				fmt.Fprintf(output, "%s\n", textBlock.Text)
			}
		}
		return nil

	case *claude.SDKResultMessage:
		// Query complete
		return io.EOF

	default:
		return nil
	}
}

// Session wraps SDK session with metadata
type Session struct {
	ID           string
	CreatedAt    time.Time
	MessageCount int
}

// CreateSession creates a new session for an item
func (c *Client) CreateSession(ctx context.Context, itemID string) (*Session, error) {
	sessionID := fmt.Sprintf("sess-%s-%d", itemID, time.Now().UnixNano())

	session := &Session{
		ID:           sessionID,
		CreatedAt:    time.Now(),
		MessageCount: 0,
	}

	return session, nil
}

// ResumeSession resumes an existing session
func (c *Client) ResumeSession(sessionID string) (*Session, error) {
	// SDK client maintains session state internally
	// Just return session wrapper
	return &Session{
		ID: sessionID,
	}, nil
}

// CloseSession closes a session and saves state
func (c *Client) CloseSession(session *Session) error {
	// SDK client cleanup handled by client.Close()
	return nil
}

// ToolUseEvent represents a tool use event from SDK
type ToolUseEvent struct {
	ToolName string
	Input    map[string]interface{}
}

// QuestionEvent represents an AskUserQuestion tool event
type QuestionEvent struct {
	ID           string
	QuestionText string
	Type         string
	Timeout      int
	Metadata     map[string]interface{}
}

// handleToolUseMessage extracts tool use events from content blocks
func (c *Client) handleToolUseMessage(contentBlock *claude.ToolUseContentBlock) (*ToolUseEvent, error) {
	if contentBlock.Name != "AskUserQuestion" {
		return &ToolUseEvent{
			ToolName: contentBlock.Name,
			Input:    map[string]interface{}{},
		}, nil
	}

	// Parse AskUserQuestion specific fields
	question := &QuestionEvent{
		Type: "text",
	}

	// Parse input JSON
	var input map[string]interface{}
	if err := json.Unmarshal(contentBlock.Input, &input); err != nil {
		return nil, fmt.Errorf("failed to parse tool input: %w", err)
	}

	// Extract question ID
	if id, ok := input["id"].(string); ok {
		question.ID = id
	}

	// Extract question type
	if qType, ok := input["type"].(string); ok {
		question.Type = qType
	}

	// Extract timeout
	if timeout, ok := input["timeout"].(float64); ok {
		question.Timeout = int(timeout)
	}

	// Extract questions array
	if questions, ok := input["questions"].([]interface{}); ok && len(questions) > 0 {
		if qMap, ok := questions[0].(map[string]interface{}); ok {
			if qText, ok := qMap["question"].(string); ok {
				question.QuestionText = qText
			}
			question.Metadata = qMap
		}
	}

	return &ToolUseEvent{
		ToolName: "AskUserQuestion",
		Input:    map[string]interface{}{"question": question},
	}, nil
}
