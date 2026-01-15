# Wrap Claude Code SDK for agent orchestration Implementation Plan

## Overview
Create a Go wrapper around the official Claude Agent SDK for Go that supports bidirectional communication for prompt sessions and clarifying questions. This replaces the current process-based agent execution (`agent.Runner`) with a proper SDK client that maintains session context across workflow phases and enables interactive question/response flow through the AskUserQuestion tool.

## Current State Analysis

### What Exists Now
The codebase currently implements agent execution via **process spawning** in `pkg/agent/runner.go`:

1. **Process-based execution** (lines 82-109): Spawns `claude` CLI as child process via `exec.CommandContext`
2. **Bidirectional pipe infrastructure already in place**:
   - stdin pipe for writing prompts and answers (lines 88-95)
   - `answerChan` (buffered, size 10) for queueing answers (line 48)
   - `SendAnswer()` method for sending responses (lines 221-239)
   - `OnQuestion` callback already exists in `RunOptions` (line 39)

3. **Configuration already supports SDK mode** (`.wreckit/config.json:7`):
   ```json
   "mode": "sdk"
   ```
   But this is currently **ignored** - the code always uses process mode

4. **Question handling infrastructure exists** in `pkg/tui/`:
   - `ParseQuestion()` parses `<QUESTION>...</QUESTION>` format from output
   - `FormatAnswer()` formats answers with `<ANSWER id>...</ANSWER>` pattern
   - TUI modal UI for displaying questions and collecting input
   - Question state machine: Normal → Pending → Answering

5. **No session continuity**: Each workflow phase creates a new Runner instance with independent prompts (`pkg/workflow/phases.go:348-354`)

### What's Missing
1. **SDK client integration**: No implementation uses `connerohnesorge/claude-agent-sdk-go` despite SDK mode being configured
2. **Session management**: No way to maintain conversation context across workflow phases
3. **Tool event handling**: No mechanism to receive AskUserQuestion tool events from SDK
4. **Answer delivery to SDK**: Can't send user answers back through SDK's continuation API
5. **Session persistence**: No storage of session state for resume after interruption

## Desired End State

A working SDK-based agent execution layer that:

1. **Replaces process-based runner** with SDK client while maintaining the same `Runner` interface
2. **Maintains session context** across all workflow phases (research → plan → implement → pr → complete)
3. **Handles AskUserQuestion events** by converting SDK tool events to TUI question format
4. **Delivers answers back** to SDK through proper continuation API
5. **Persists session state** to `.wreckit/items/{id}/session.json` for crash recovery
6. **Maintains backward compatibility** with process mode as fallback

### Verification Criteria
- Can run full workflow with SDK client (no process spawning)
- Agent can ask clarifying questions mid-workflow via AskUserQuestion tool
- Agent receives answers and continues execution with context preserved
- Session survives workflow phase transitions
- Session can be resumed after crash/interruption
- Process mode still works when explicitly configured

## Key Discoveries

### SDK Selection
**connerohnesorge/claude-agent-sdk-go** is the **official** Go SDK for Claude Agent:
- Repository: https://github.com/connerohnesorge/claude-agent-sdk-go
- Requires Go 1.23+ (codebase uses 1.24.0 ✓)
- **Manages Claude Code CLI as subprocess** (architecturally similar to current approach)
- Provides streaming message channels: `client.ReceiveMessages(ctx)` returns `(msgChan, errChan)`
- Supports session continuation for tool responses

### SDK Architecture (from official docs)
```go
// Create client
opts := &claude.Options{
    Model:    "claude-sonnet-4-5",
    MaxTurns: 10,
}
client, _ := claude.NewClient(opts)

// Query (one-shot)
client.Query(ctx, "What is 2+2?")

// Receive streaming messages
msgChan, errChan := client.ReceiveMessages(ctx)
for {
    select {
    case msg := <-msgChan:
        // Handle SDKMessage types:
        // - SDKSystemMessage (init, status)
        // - SDKAssistantMessage (text blocks)
        // - SDKToolUseMessage (tool invocations)
        // - SDKResultMessage (completion)
    case err := <-errChan:
        // Handle errors
    }
}
```

### Existing Pattern to Follow
The `Runner` interface (`pkg/agent/runner.go:42-50`) is already well-designed:
```go
type Runner struct {
    config     Config
    cancel     context.CancelFunc
    mu         sync.Mutex
    completed  bool
    answerChan chan string
    stdin      io.WriteCloser
}
```

**Keep this pattern** - create `SDKRunner` that implements the same interface but wraps SDK client instead of process.

### Configuration Constraint
Current config (`pkg/models/config.go:19-25`) has `AgentConfig` with:
- `Mode` (process/sdk)
- `Command`, `Args`, `CompletionSignal`

**Missing**: SDK-specific fields (API key, model, max tokens). Need to add these.

## What We're NOT Doing

1. **NOT replacing TUI question handling**: Keep existing `<QUESTION>` marker format and modal UI
2. **NOT changing workflow orchestration**: Keep existing phase structure (research, plan, implement, pr, complete)
3. **NOT implementing custom SDK**: Use official `connerohnesorge/claude-agent-sdk-go`, not a custom wrapper
4. **NOT changing file structure**: Keep session files in `.wreckit/items/{id}/` alongside existing files
5. **NOT implementing multi-session support**: One session per item, no parallel sessions
6. **NOT migrating existing items**: Items created before SDK integration stay process-based unless updated

## Implementation Approach

**High-level strategy**: Create parallel `pkg/sdk` package that implements same `Runner` interface as `pkg/agent`, then update `pkg/workflow` to choose between process and SDK runners based on config. Phase the implementation to minimize risk and maintain backward compatibility.

### Key Design Decisions

1. **SDK choice**: Use `connerohnesorge/claude-agent-sdk-go` (official, maintained, compatible)
2. **Session lifecycle**: Create session at research phase start, persist across phases, close at completion
3. **Question format**: Keep TUI's `<QUESTION>` format, convert SDK tool events to/from this format
4. **Backward compatibility**: Keep process mode as default for existing repos, SDK mode opt-in via config
5. **Error handling**: If SDK client fails, fall back to process mode with warning (configurable)

---

## Phase 1: SDK Package Foundation

### Overview
Create `pkg/sdk` package with basic SDK client wrapper that can execute one-shot prompts (no session management yet). This phase establishes the foundation and proves SDK integration works.

### Changes Required:

#### 1. Add SDK dependency
**File**: `go.mod`
**Changes**: Add official Go SDK dependency

```bash
go get github.com/connerohnesorge/claude-agent-sdk-go@latest
```

#### 2. Extend configuration for SDK
**File**: `pkg/models/config.go`
**Changes**: Add SDK-specific configuration fields to `AgentConfig`

```go
// AgentConfig represents agent configuration
type AgentConfig struct {
	Mode             AgentMode `json:"mode"`
	Command          string    `json:"command"`
	Args             []string  `json:"args"`
	CompletionSignal string    `json:"completion_signal"`

	// SDK mode specific fields
	APIKey           string `json:"api_key,omitempty"`           // ANTHROPIC_API_KEY
	Model            string `json:"model,omitempty"`              // e.g., "claude-sonnet-4-5"
	MaxTurns         int    `json:"max_turns,omitempty"`          // Conversation turns
	MaxThinkingTokens int   `json:"max_thinking_tokens,omitempty"` // Extended thinking
}
```

#### 3. Create SDK package structure
**File**: `pkg/sdk/client.go` (new)
**Changes**: Implement SDK client wrapper with basic Query support

```go
package sdk

import (
	"context"
	"fmt"
	"io"

	"github.com/connerohnesorge/claude-agent-sdk-go/pkg/claude"
	"github.com/mikehostetler/wreckit_go/pkg/models"
)

// Client wraps the Claude Agent SDK client
type Client struct {
	inner    *claude.Client
	config   *models.AgentConfig
	mu       sync.Mutex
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

// Query executes a one-shot prompt and returns all output
func (c *Client) Query(ctx context.Context, prompt string) (string, error) {
	if err := c.inner.Query(ctx, prompt); err != nil {
		return "", fmt.Errorf("query failed: %w", err)
	}

	var output strings.Builder
	msgChan, errChan := c.inner.ReceiveMessages(ctx)

	for {
		select {
		case msg := <-msgChan:
			if msg == nil {
				// Channel closed, query complete
				return output.String(), nil
			}
			if err := c.handleMessage(msg, &output); err != nil {
				return "", err
			}

		case err := <-errChan:
			if err != nil {
				return output.String(), fmt.Errorf("query error: %w", err)
			}
		}
	}
}

// handleMessage processes SDK messages and extracts text output
func (c *Client) handleMessage(msg claude.SDKMessage, output io.Writer) error {
	switch m := msg.(type) {
	case *claude.SDKSystemMessage:
		// Ignore system messages for basic output
		return nil

	case *claude.SDKAssistantMessage:
		// Extract text blocks
		for _, block := range m.Message.Content {
			switch b := block.(type) {
			case claude.TextBlock:
				fmt.Fprintf(output, "%s\n", b.Text)
			case claude.TextContentBlock:
				fmt.Fprintf(output, "%s\n", b.Text)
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
```

#### 4. Implement SDK runner
**File**: `pkg/sdk/runner.go` (new)
**Changes**: Implement `Runner` interface using SDK client

```go
package sdk

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/mikehostetler/wreckit_go/pkg/agent"
	"github.com/mikehostetler/wreckit_go/pkg/models"
)

// SDKRunner implements agent.Runner interface using SDK client
type SDKRunner struct {
	client     *Client
	config     models.AgentConfig
	cancel     context.CancelFunc
	mu         sync.Mutex
	completed  bool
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

	// TODO: In Phase 3, handle streaming with OnStdout callback
	// For now, just collect all output
	output, err := r.client.Query(ctx, prompt)
	if err != nil {
		return agent.Result{
			Success: false,
			Output:  output,
		}, err
	}

	// Call OnStdout for each line (backward compat)
	if opts.OnStdout != nil {
		for _, line := range strings.Split(output, "\n") {
			opts.OnStdout(line)
		}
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

// SendAnswer sends an answer to the agent
// TODO: Implement in Phase 3 with session continuation
func (r *SDKRunner) SendAnswer(answer string) error {
	return fmt.Errorf("SendAnswer not yet implemented for SDK mode")
}
```

#### 5. Update workflow to use SDK runner
**File**: `pkg/workflow/phases.go`
**Changes**: Modify `runAgent()` to choose SDK or process runner based on config

```go
// runAgent executes the agent with proper configuration
func runAgent(ctx context.Context, prompt string, opts Options) (agent.Result, error) {
	if opts.MockAgent {
		// Use mock agent for testing
		mock := &agent.MockRunner{
			Output: "Mock output\n<promise>COMPLETE</promise>",
		}
		return mock.Run(ctx, prompt, agent.RunOptions{
			Cwd:      opts.Root,
			DryRun:   opts.DryRun,
			OnStdout: opts.OnOutput,
		})
	}

	// Choose runner based on config mode
	if opts.Config.IsSDKMode() {
		// Use SDK runner
		sdkRunner, err := sdk.NewSDKRunner(opts.Config.Agent)
		if err != nil {
			// Fallback to process mode with warning
			fmt.Printf("Failed to create SDK runner: %v, falling back to process mode\n", err)
		} else {
			defer sdkRunner.Stop()
			return sdkRunner.Run(ctx, prompt, agent.RunOptions{
				Cwd:      opts.Root,
				DryRun:   opts.DryRun,
				OnStdout: opts.OnOutput,
			})
		}
	}

	// Use process-based runner (original implementation)
	runner := agent.NewRunner(agent.Config{
		Command:          opts.Config.Agent.Command,
		Args:             opts.Config.Agent.Args,
		CompletionSignal: opts.Config.GetCompletionSignal(),
		TimeoutSeconds:   opts.Config.TimeoutSeconds,
		MaxIterations:    opts.Config.MaxIterations,
	})

	return runner.Run(ctx, prompt, agent.RunOptions{
		Cwd:      opts.Root,
		DryRun:   opts.DryRun,
		OnStdout: opts.OnOutput,
	})
}
```

### Success Criteria:

#### Automated Verification:
- [ ] Tests pass: `go test ./pkg/sdk/...`
- [ ] Build succeeds: `go build ./...`
- [ ] No import errors in `pkg/workflow/phases.go`

#### Manual Verification:
- [ ] Can run workflow with SDK mode enabled in config
- [ ] Agent executes prompts and returns output
- [ ] Fallback to process mode works when SDK client creation fails
- [ ] No regressions in process mode (existing behavior unchanged)

**Note**: Complete all automated verification, then pause for manual confirmation before proceeding to Phase 2.

---

## Phase 2: Session Management

### Overview
Implement session lifecycle management to maintain conversation context across workflow phases. Sessions are created at research phase start, persisted to disk, resumed in subsequent phases, and closed at completion.

### Changes Required:

#### 1. Add session fields to Item model
**File**: `pkg/models/item.go`
**Changes**: Add session tracking fields to Item struct

```go
// Item represents a work item in the workflow
type Item struct {
	SchemaVersion int `json:"schema_version"`
	ID            string `json:"id"`
	Title         string `json:"title"`
	// ... existing fields ...

	// Session fields
	SessionID        *string `json:"session_id,omitempty"`        // SDK session ID
	SessionCreatedAt *string `json:"session_created_at,omitempty"` // When session was created
}
```

#### 2. Add session helper methods to Item
**File**: `pkg/models/item.go`
**Changes**: Add methods for session state management

```go
// WithSessionID returns a new item with session ID set
func (i *Item) WithSessionID(sessionID string) *Item {
	clone := i.Clone()
	clone.SessionID = &sessionID
	now := time.Now().Format(time.RFC3339)
	clone.SessionCreatedAt = &now
	clone.UpdatedAt = now
	return clone
}

// ClearSession returns a new item with session cleared
func (i *Item) ClearSession() *Item {
	clone := i.Clone()
	clone.SessionID = nil
	clone.SessionCreatedAt = nil
	clone.UpdatedAt = time.Now().Format(time.RFC3339)
	return clone
}
```

#### 3. Create session persistence
**File**: `pkg/sdk/session.go` (new)
**Changes**: Implement session save/load functionality

```go
package sdk

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/mikehostetler/wreckit_go/pkg/fs"
)

// SessionData represents persisted session state
type SessionData struct {
	SessionID   string    `json:"session_id"`
	ItemID      string    `json:"item_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	MessageCount int      `json:"message_count"`
}

// SaveSession saves session state to disk
func SaveSession(root, itemID string, session *SessionData) error {
	itemDir := fs.GetItemDir(root, itemID)
	sessionPath := filepath.Join(itemDir, "session.json")

	data, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal session: %w", err)
	}

	if err := os.WriteFile(sessionPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write session file: %w", err)
	}

	return nil
}

// LoadSession loads session state from disk
func LoadSession(root, itemID string) (*SessionData, error) {
	itemDir := fs.GetItemDir(root, itemID)
	sessionPath := filepath.Join(itemDir, "session.json")

	data, err := os.ReadFile(sessionPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil // No session exists
		}
		return nil, fmt.Errorf("failed to read session file: %w", err)
	}

	var session SessionData
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, fmt.Errorf("failed to unmarshal session: %w", err)
	}

	return &session, nil
}

// DeleteSession removes session file from disk
func DeleteSession(root, itemID string) error {
	itemDir := fs.GetItemDir(root, itemID)
	sessionPath := filepath.Join(itemDir, "session.json")

	if err := os.Remove(sessionPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete session file: %w", err)
	}

	return nil
}
```

#### 4. Extend SDK client for session management
**File**: `pkg/sdk/client.go`
**Changes**: Add session creation, resumption, and closing methods

```go
// Session wraps SDK session with metadata
type Session struct {
	ID        string
	CreatedAt time.Time
	MessageCount int
	inner     *claude.Client // SDK client maintains session state
}

// CreateSession creates a new session for an item
func (c *Client) CreateSession(ctx context.Context, itemID string) (*Session, error) {
	sessionID := fmt.Sprintf("sess-%s-%d", itemID, time.Now().UnixNano())

	session := &Session{
		ID:        sessionID,
		CreatedAt: time.Now(),
		MessageCount: 0,
		inner:     c.inner, // SDK client maintains session
	}

	return session, nil
}

// ResumeSession resumes an existing session
func (c *Client) ResumeSession(sessionID string) (*Session, error) {
	// SDK client maintains session state internally
	// Just return session wrapper
	return &Session{
		ID: sessionID,
		inner: c.inner,
	}, nil
}

// CloseSession closes a session and saves state
func (c *Client) CloseSession(session *Session) error {
	// SDK client cleanup handled by client.Close()
	return nil
}
```

#### 5. Update workflow phases to manage sessions
**File**: `pkg/workflow/phases.go`
**Changes**: Add session lifecycle to research, complete phases

```go
// RunPhaseResearch executes the research phase
func RunPhaseResearch(ctx context.Context, item *models.Item, opts Options) (PhaseResult, error) {
	researchPath := fs.GetResearchPath(opts.Root, item.ID)

	// Check idempotency
	if fs.FileExists(researchPath) {
		newItem := item.WithState(models.StateResearched)
		return PhaseResult{Success: true, Item: newItem}, nil
	}

	// Create session if in SDK mode
	var session *sdk.Session
	var err error
	if opts.Config.IsSDKMode() && item.SessionID == nil {
		sdkClient, createErr := createSDKClient(opts.Config)
		if createErr == nil {
			session, err = sdkClient.CreateSession(ctx, item.ID)
			if err == nil {
				item = item.WithSessionID(session.ID)
				// Save updated item
				saveItem(opts.Root, item)
			}
		}
	}

	// ... rest of research phase implementation ...
}

// RunPhaseComplete executes the completion phase
func RunPhaseComplete(ctx context.Context, item *models.Item, opts Options) (PhaseResult, error) {
	// ... existing completion logic ...

	// Close session if in SDK mode
	if opts.Config.IsSDKMode() && item.SessionID != nil {
		if err := closeSDKSession(opts.Root, item); err != nil {
			// Log error but don't fail phase
			fmt.Printf("Warning: failed to close session: %v\n", err)
		}
	}

	return PhaseResult{Success: true, Item: newItem}, nil
}

// Helper functions
func createSDKClient(config *models.Config) (*sdk.Client, error) {
	return sdk.NewClient(&config.Agent)
}

func closeSDKSession(root string, item *models.Item) error {
	// Load and delete session file
	if err := sdk.DeleteSession(root, item.ID); err != nil {
		return err
	}
	// Clear session ID from item
	return nil // Caller should update item with ClearSession()
}
```

### Success Criteria:

#### Automated Verification:
- [ ] Tests pass: `go test ./pkg/sdk/...`
- [ ] Session file created at research phase: `test -f .wreckit/items/{id}/session.json`
- [ ] Session file deleted at completion phase

#### Manual Verification:
- [ ] Run full workflow with SDK mode
- [ ] Verify session.json created in item directory
- [ ] Check that session ID persists across phase transitions
- [ ] Verify session closed and file deleted at completion
- [ ] Can resume workflow after crash (session restored)

**Note**: Complete all automated verification, then pause for manual confirmation before proceeding to Phase 3.

---

## Phase 3: Question/Response Flow

### Overview
Implement bidirectional question/response flow using the SDK's AskUserQuestion tool handling. Detect tool events, convert to TUI format, collect user answers, and send back through SDK continuation API.

### Changes Required:

#### 1. Add tool event handling to SDK client
**File**: `pkg/sdk/client.go`
**Changes**: Extend message handling to detect and extract AskUserQuestion events

```go
import (
	"github.com/connerohnesorge/claude-agent-sdk-go/pkg/claude"
)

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

// handleToolUseMessage extracts tool use events
func (c *Client) handleToolUseMessage(msg *claude.SDKToolUseMessage) (*ToolUseEvent, error) {
	if msg.ToolName != "AskUserQuestion" {
		return &ToolUseEvent{
			ToolName: msg.ToolName,
			Input:    msg.ToolInput,
		}, nil
	}

	// Parse AskUserQuestion specific fields
	question := &QuestionEvent{
		ID:   extractString(msg.ToolInput, "id"),
		Type: extractString(msg.ToolInput, "type"),
	}

	// Extract questions array
	if questions, ok := msg.ToolInput["questions"].([]interface{}); ok && len(questions) > 0 {
		if qMap, ok := questions[0].(map[string]interface{}); ok {
			question.QuestionText = extractString(qMap, "question")
			question.Metadata = qMap
		}
	}

	return &ToolUseEvent{
		ToolName: "AskUserQuestion",
		Input:    map[string]interface{}{"question": question},
	}, nil
}

func extractString(m map[string]interface{}, key string) string {
	if val, ok := m[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}
```

#### 2. Convert SDK questions to TUI format
**File**: `pkg/sdk/tui_adapter.go` (new)
**Changes**: Adapter layer to convert between SDK and TUI formats

```go
package sdk

import (
	"encoding/json"
	"fmt"

	"github.com/mikehostetler/wreckit_go/pkg/tui"
)

// FormatQuestionForTUI converts SDK question event to TUI <QUESTION> format
func FormatQuestionForTUI(event *QuestionEvent) string {
	// Build metadata
	meta := tui.QuestionMetadata{
		ID:   event.ID,
		Type: event.Type,
	}

	metaBytes, _ := json.Marshal(meta)
	metaStr := string(metaBytes)

	// Format: <QUESTION>\n<META>{...}</META>\nQuestion text\n</QUESTION>
	return fmt.Sprintf("<QUESTION>\n<META>%s</META>\n%s\n</QUESTION>",
		metaStr, event.QuestionText)
}

// ParseAnswerFromTUI converts TUI answer format to SDK answer
func ParseAnswerFromTUI(answerID, answerText string) map[string]interface{} {
	return map[string]interface{}{
		"question_id": answerID,
		"answer":      answerText,
	}
}
```

#### 3. Implement streaming with callbacks in SDK runner
**File**: `pkg/sdk/runner.go`
**Changes**: Update Run() method to stream messages and handle questions

```go
// Run executes the agent with the given prompt
func (r *SDKRunner) Run(ctx context.Context, prompt string, opts agent.RunOptions) (agent.Result, error) {
	if opts.DryRun {
		return agent.Result{
			Success: true,
			Output:  "[DRY RUN] Would execute SDK agent",
		}, nil
	}

	// Start query
	if err := r.client.inner.Query(ctx, prompt); err != nil {
		return agent.Result{}, fmt.Errorf("query failed: %w", err)
	}

	var output strings.Builder
	msgChan, errChan := r.client.inner.ReceiveMessages(ctx)

	for {
		select {
		case msg := <-msgChan:
			if msg == nil {
				// Complete
				r.mu.Lock()
				r.completed = true
				r.mu.Unlock()
				return agent.Result{Success: true, Output: output.String()}, nil
			}

			// Handle different message types
			switch m := msg.(type) {
			case *claude.SDKSystemMessage:
				// Ignore or log

			case *claude.SDKAssistantMessage:
				// Extract text
				for _, block := range m.Message.Content {
					if textBlock, ok := block.(claude.TextBlock); ok {
						line := textBlock.Text
						output.WriteString(line)
						output.WriteString("\n")
						if opts.OnStdout != nil {
							opts.OnStdout(line)
						}
					}
				}

			case *claude.SDKToolUseMessage:
				// Check if this is AskUserQuestion
				if m.ToolName == "AskUserQuestion" {
					// Convert to TUI format and trigger callback
					event, _ := r.client.handleToolUseMessage(m)
					if questionEvent, ok := event.Input["question"].(*QuestionEvent); ok {
						questionText := FormatQuestionForTUI(questionEvent)
						output.WriteString(questionText)
						output.WriteString("\n")
						if opts.OnStdout != nil {
							opts.OnStdout(questionText)
						}
						if opts.OnQuestion != nil {
							opts.OnQuestion(questionEvent.ID)
						}
					}
				}

			case *claude.SDKResultMessage:
				// Query complete
				r.mu.Lock()
				r.completed = true
				r.mu.Unlock()
				return agent.Result{
					Success:            true,
					Output:             output.String(),
					CompletionDetected: true,
				}, nil
			}

		case err := <-errChan:
			if err != nil {
				r.mu.Lock()
				r.completed = true
				r.mu.Unlock()
				return agent.Result{
					Success: false,
					Output:  output.String(),
				}, err
			}
		}
	}
}
```

#### 4. Implement SendAnswer for SDK continuation
**File**: `pkg/sdk/runner.go`
**Changes**: Implement answer delivery to SDK

```go
// SendAnswer sends an answer to the agent via SDK continuation
func (r *SDKRunner) SendAnswer(answer string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.completed {
		return fmt.Errorf("agent already completed")
	}

	// TODO: Implement SDK continuation API
	// The SDK needs a way to send answers back to ongoing queries
	// This may require extending the connerohnesorge SDK or using
	// a different approach (e.g., custom input stream)

	return fmt.Errorf("SDK continuation not yet supported by underlying SDK")
}
```

**Note**: The `connerohnesorge/claude-agent-sdk-go` SDK may not yet support continuation for sending answers mid-query. This is a **research dependency** - we may need to:
- Contribute continuation API to the SDK
- Use a different SDK port that supports it
- Implement custom stdin/stdout pipe handling similar to process mode

### Success Criteria:

#### Automated Verification:
- [ ] Tool use events detected in SDK messages
- [ ] Question format conversion produces valid `<QUESTION>` output
- [ ] OnQuestion callback triggered when AskUserQuestion detected

#### Manual Verification:
- [ ] Agent can ask clarifying questions during workflow
- [ ] TUI displays question modal correctly
- [ ] User can submit answer
- [ ] Agent receives answer and continues execution
- [ ] Context preserved across question/response

**Note**: If underlying SDK doesn't support continuation, document as blocker and defer to future work.

---

## Phase 4: Testing & Migration

### Overview
Comprehensive testing suite and migration tooling to ensure SDK mode works reliably and process mode remains functional.

### Changes Required:

#### 1. Add SDK client unit tests
**File**: `pkg/sdk/client_test.go` (new)
**Changes**: Unit tests for SDK client methods

```go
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
}

func TestNewClientMissingAPIKey(t *testing.T) {
	config := &models.AgentConfig{
		Model: "claude-sonnet-4-5",
	}

	_, err := NewClient(config)
	if err == nil {
		t.Fatal("expected error for missing API key")
	}
}

// TODO: Add integration tests with mock SDK
```

#### 2. Add SDK runner tests
**File**: `pkg/sdk/runner_test.go` (new)
**Changes**: Unit tests for SDK runner

```go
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
}
```

#### 3. Add session persistence tests
**File**: `pkg/sdk/session_test.go` (new)
**Changes**: Tests for session save/load/delete

```go
package sdk

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSaveLoadSession(t *testing.T) {
	tmpDir := t.TempDir()

	session := &SessionData{
		SessionID:     "sess-test-123",
		ItemID:        "001-test",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
		MessageCount:  5,
	}

	// Save
	err := SaveSession(tmpDir, "001-test", session)
	if err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	// Load
	loaded, err := LoadSession(tmpDir, "001-test")
	if err != nil {
		t.Fatalf("LoadSession failed: %v", err)
	}

	if loaded.SessionID != session.SessionID {
		t.Errorf("SessionID mismatch: got %s, want %s", loaded.SessionID, session.SessionID)
	}

	// Delete
	err = DeleteSession(tmpDir, "001-test")
	if err != nil {
		t.Fatalf("DeleteSession failed: %v", err)
	}

	// Verify deleted
	_, err = LoadSession(tmpDir, "001-test")
	if err == nil {
		t.Fatal("expected error loading deleted session")
	}
}
```

#### 4. Add migration documentation
**File**: `docs/SDK_MIGRATION.md` (new)
**Changes**: Documentation for migrating from process to SDK mode

```markdown
# SDK Mode Migration Guide

## Prerequisites

1. Install Claude Code CLI 2.0.0+
2. Set `ANTHROPIC_API_KEY` environment variable
3. Update wreckit Go to latest version

## Configuration

Update `.wreckit/config.json`:

```json
{
  "agent": {
    "mode": "sdk",
    "api_key": "${ANTHROPIC_API_KEY}",
    "model": "claude-sonnet-4-5",
    "max_turns": 10
  }
}
```

## Benefits of SDK Mode

- **Session continuity**: Context maintained across workflow phases
- **Interactive questions**: Agent can ask clarifying questions
- **Better error handling**: Structured error messages
- **Streaming responses**: Real-time output

## Rollback

To rollback to process mode:

```json
{
  "agent": {
    "mode": "process"
  }
}
```

## Troubleshooting

### SDK client creation fails
- Check ANTHROPIC_API_KEY is set
- Verify Claude Code CLI version: `claude --version`
- Check SDK mode config fields

### Questions not appearing
- Verify OnQuestion callback is wired in workflow
- Check TUI question parsing
- Review SDK tool event logs

### Session not persisting
- Check file permissions in `.wreckit/items/{id}/`
- Verify session.json is being written
- Review session lifecycle in phases
```

### Success Criteria:

#### Automated Verification:
- [ ] All unit tests pass: `go test ./pkg/sdk/...`
- [ ] Integration tests pass: `go test -tags=integration ./...`
- [ ] Code coverage > 80% for pkg/sdk

#### Manual Verification:
- [ ] Can migrate existing repo from process to SDK mode
- [ ] Rollback to process mode works correctly
- [ ] Migration guide is clear and complete
- [ ] No data loss during migration

**Note**: Complete all testing and documentation before marking implementation complete.

---

## Testing Strategy

### Unit Tests
- **pkg/sdk/client**: Client creation, Query, message handling
- **pkg/sdk/runner**: Runner interface implementation, DryRun mode
- **pkg/sdk/session**: Save, load, delete session files
- **pkg/sdk/tui_adapter**: Question format conversion

### Integration Tests
- **End-to-end workflow**: Run full workflow with SDK mode
- **Session lifecycle**: Create, resume, close sessions
- **Question flow**: Ask question → user answers → agent continues
- **Migration**: Process → SDK mode migration

### Manual Testing Steps
1. **Setup SDK mode**: Configure API key and SDK mode in config
2. **Run simple item**: Create and execute a basic work item
3. **Verify session**: Check session.json created in item directory
4. **Test questions**: Create item that requires clarifying questions
5. **Test resume**: Interrupt workflow, verify session resume works
6. **Test rollback**: Switch back to process mode, verify it still works

## Migration Notes

### Data Migration
No data migration required - existing items work with process mode. SDK mode is opt-in per-repo via config.

### Breaking Changes
None - process mode remains default and functional.

### Rollback Strategy
To rollback from SDK to process mode:
1. Update `.wreckit/config.json`: `"mode": "process"`
2. Delete any `session.json` files (optional)
3. Restart workflow

## References

### Research
- Research summary: `/Users/mhostetler/Source/MikeHostetler/wreckit_go/.wreckit/items/004-wrap-claude-code-sdk-for-agent-orchestration/research.md`

### Code References
- Current process runner: `pkg/agent/runner.go:1-280`
- Configuration: `pkg/models/config.go:19-25`
- Question parser: `pkg/tui/question_parser.go:26-81`
- Workflow phases: `pkg/workflow/phases.go:335-361`
- Item model: `pkg/models/item.go:36-59`

### SDK Documentation
- Official Go SDK: https://github.com/connerohnesorge/claude-agent-sdk-go
- Claude Agent SDK Overview: https://platform.claude.com/docs/en/agent-sdk/overview
- Building agents with Claude Agent SDK: https://www.anthropic.com/engineering/building-agents-with-the-claude-agent-sdk

### Sources
- [Claude Agent SDK for Go (Official)](https://github.com/connerohnesorge/claude-agent-sdk-go)
- [Agent SDK overview - Claude Docs](https://platform.claude.com/docs/en/agent-sdk/overview)
- [Building agents with the Claude Agent SDK](https://www.anthropic.com/engineering/building-agents-with-the-claude-agent-sdk)
