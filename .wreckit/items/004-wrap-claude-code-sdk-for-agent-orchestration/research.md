# Research: Wrap Claude Code SDK for agent orchestration

**Date**: 2026-01-15
**Item**: 004-wrap-claude-code-sdk-for-agent-orchestration

## Research Question
Need to create Go bindings or wrapper around the Claude Code SDK that supports bidirectional communication for prompt sessions and clarifying questions.

**Motivation:** The SDK wrapping is essential for the agent to request clarifying questions and get better results during the workflow iterations.

**Success criteria:**
- Can initiate prompt sessions through Go wrapper
- Agent can ask clarifying questions
- Can receive and process responses
- Maintains context across workflow steps

**Technical constraints:**
- Must use Claude Code SDK
- Must support question/response flow
- Must integrate with workflow orchestration

**Signals:** priority: high

## Summary

The research reveals that **Wreckit Go currently uses a process-based approach** (spawning `claude` CLI as child process) but has **infrastructure already in place for bidirectional communication** via stdin/stdout pipes. The task requires integrating one of the available **Claude Agent SDK Go ports** to replace the current process-based `agent.Runner` with a proper SDK client that supports:

1. **Session-based communication** instead of one-shot prompts
2. **AskUserQuestion tool support** for interactive clarifying questions
3. **Stateful context management** across workflow phases
4. **Bidirectional streaming** for real-time question/response flow

Several community Go SDK ports exist ([musaprg/claude-code-sdk-go](https://github.com/musaprg/claude-code-sdk-go), [schlunsen/claude-agent-sdk-go](https://github.com/schlunsen/claude-agent-sdk-go), [M1n9X/claude-agent-sdk-go](https://pkg.go.dev/github.com/M1n9X/claude-agent-sdk-go)), as Anthropic's official SDK only supports Python and TypeScript. The implementation should create a new `pkg/sdk` package that wraps one of these libraries and integrates with the existing workflow orchestration, TUI question handling, and agent runner interfaces.

## Current State Analysis

### Existing Implementation

**Process-based agent execution** (`pkg/agent/runner.go:1-280`):
- Current implementation spawns `claude` CLI as a child process via `exec.CommandContext`
- Uses stdin/stdout pipes for communication with the agent
- **Already has bidirectional infrastructure:**
  - `stdin` pipe for writing prompts and answers (`runner.go:88-95`)
  - `answerChan` (buffered channel, size 10) for queueing answers (`runner.go:48, 75-76`)
  - `SendAnswer()` method for sending responses to agent (`runner.go:221-239`)
  - `OnQuestion` callback in `RunOptions` for question detection (`runner.go:39`)
- **Completion signal detection** via `<promise>COMPLETE</promise>` marker (`runner.go:147-158`)
- **Timeout and cancellation support** via context.Context (`runner.go:69-71`)
- **MockRunner** for testing without actual agent (`runner.go:241-279`)

**Agent mode configuration** (`pkg/models/config.go:1-56`):
- Config supports both `"process"` and `"sdk"` modes (`config.go:6-9`)
- Current config is set to `"sdk"` mode in `.wreckit/config.json:7`
- Agent command defaults to `claude` with `--dangerously-skip-permissions --print` args (`config.json:8-9`)
- Completion signal configurable (`config.go:39-44`)

**TUI question handling** (`pkg/tui/`):
- **Question parsing** via `ParseQuestion()` with `<QUESTION>...</QUESTION>` markers (`question_parser.go:26-81`)
- **Question metadata** support: ID, type, timeout, default values (`question_parser.go:17-23`)
- **Answer formatting** via `FormatAnswer()` with `<ANSWER id>...</ANSWER>` pattern (`question_parser.go:88-90`)
- **Modal UI** for displaying questions and collecting input (`model.go:869-963`)
- **Question state machine**: Normal → Pending → Answering (`model.go:78-85`)
- **Question history** tracking for context (`model.go:43, 156`)

**Workflow orchestration** (`pkg/workflow/phases.go:1-362`):
- All phases (research, plan, implement, pr, complete) use `runAgent()` helper (`phases.go:335-361`)
- `runAgent()` creates new `Runner` instance for each phase (`phases.go:348-354`)
- **No session continuity** between phases - each is independent prompt execution
- OnStdout callback for streaming output to TUI (`phases.go:358`)

### Key Files

- **`pkg/agent/runner.go`** - Core agent execution with stdin/stdout pipes, answer channel, question callback
  - Lines 14-40: Config, Result, RunOptions structs (note `OnQuestion` callback already exists)
  - Lines 59-201: `Run()` method with bidirectional pipe setup
  - Lines 221-239: `SendAnswer()` for writing responses to stdin
  - Lines 241-279: MockRunner for testing

- **`pkg/models/config.go`** - Agent configuration with mode selection
  - Lines 3-9: AgentMode constants (process, sdk)
  - Lines 19-25: AgentConfig struct
  - Lines 46-49: `IsSDKMode()` helper

- **`pkg/tui/question_parser.go`** - Question parsing and formatting
  - Lines 12-15: Regex patterns for `<QUESTION>`, `<META>`, `</QUESTION>`
  - Lines 26-81: `ParseQuestion()` extracts question metadata from output
  - Lines 88-90: `FormatAnswer()` formats answers for agent

- **`pkg/tui/model.go`** - TUI question modal and state management
  - Lines 40-44: Question state fields
  - Lines 78-96: QuestionState enum and Question struct
  - Lines 174-212: Question handling in Update()
  - Lines 869-963: `renderQuestionModal()` UI

- **`pkg/workflow/phases.go`** - Workflow phase implementations
  - Lines 335-361: `runAgent()` helper that creates Runner instances
  - Lines 34-72: Research phase example (prompt → agent → transition state)

- **`.wreckit/config.json`** - Current configuration
  - Line 7: `"mode": "sdk"` - SDK mode already enabled
  - Lines 8-9: Claude CLI command with `--print` flag for streaming output

## Technical Considerations

### Dependencies

**External dependencies needed:**
1. **Claude Agent SDK Go port** - Choose from community implementations:
   - [github.com/musaprg/claude-code-sdk-go](https://github.com/musaprg/claude-code-sdk-go) - Clean API, Query/Client patterns
   - [github.com/schlunsen/claude-agent-sdk-go](https://github.com/schlunsen/claude-agent-sdk-go) - Port of official SDK, requires Go 1.24+
   - [github.com/M1n9X/claude-agent-sdk-go](https://pkg.go.dev/github.com/M1n9X/claude-agent-sdk-go) - Alternative implementation

2. **Anthropic API key** - SDK will need API authentication (vs CLI's inherited auth)

**Internal modules to integrate with:**
- `pkg/agent/runner.go` - Replace or augment process-based Runner
- `pkg/tui/question_parser.go` - May need updates for SDK's question format
- `pkg/tui/model.go` - Connect SDK callbacks to TUI question modal
- `pkg/workflow/phases.go` - Update to use SDK client instead of process runner
- `pkg/models/config.go` - Add SDK-specific config (API key, model, etc.)

### Patterns to Follow

**Existing patterns to maintain consistency:**

1. **Runner interface** (`pkg/agent/runner.go:42-50`):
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
   - Keep mutex-protected state
   - Use context for cancellation
   - Maintain answer channel pattern

2. **RunOptions callback pattern** (`runner.go:33-40`):
   ```go
   type RunOptions struct {
       Cwd        string
       DryRun     bool
       OnStdout   func(line string)
       OnStderr   func(line string)
       OnQuestion func(questionID string)  // Already exists!
   }
   ```

3. **Result structure** (`runner.go:24-30`):
   ```go
   type Result struct {
       Success            bool
       Output             string
       TimedOut           bool
       ExitCode           int
       CompletionDetected bool
   }
   ```

4. **MockRunner for testing** (`runner.go:241-279`) - Essential for testability

5. **TUI event messaging** (`pkg/tui/model.go:100-126`) - Use tea.Msg pattern for SDK events

**Conventions observed in the codebase:**
- Context-first methods: `func (r *Runner) Run(ctx context.Context, ...)`
- Error wrapping with fmt.Errorf: `fmt.Errorf("failed: %w", err)`
- Immutable item updates: `item.WithState()`, `item.WithError()`
- Idempotency checks at phase start
- File paths via `pkg/fs` package helpers

## Risks and Mitigations

| Risk | Impact | Mitigation |
|------|--------|------------|
| **No official Go SDK** - Anthropic only supports Python/TypeScript | High | Use well-maintained community port; document SDK version lock; implement abstraction layer to allow switching implementations |
| **Breaking changes in community SDKs** - Less stable than official SDK | Medium | Pin specific version in go.mod; implement SDK interface wrapper; monitor upstream for updates |
| **API key management** - Process mode uses CLI auth, SDK mode needs explicit key | Medium | Add `agent.api_key` to config; support environment variable; provide setup documentation |
| **Question format incompatibility** - TUI expects `<QUESTION>` markers, SDK may use different format | Medium | Write adapter layer to transform SDK events to TUI format; extend parser to handle both formats |
| **Session state complexity** - Must maintain context across phases | Medium | Implement session manager with persistence; add session ID to item metadata; support session resume |
| **Backward compatibility** - Existing repos use process mode | Low | Keep process mode as fallback; detect mode from config; allow per-item mode override |
| **Streaming overhead** - SDK WebSocket may have different latency characteristics | Low | Benchmark vs process mode; implement buffering if needed; keep completion signal as fallback |
| **TUI integration complexity** - Current TUI expects line-based stdout | Low | Extend TUI to handle structured SDK events; maintain compatibility with line-based mode |

## Recommended Approach

### Phase 1: SDK Integration Foundation
1. **Choose SDK port** - Evaluate [musaprg/claude-code-sdk-go](https://github.com/musaprg/claude-code-sdk-go) vs [schlunsen/claude-agent-sdk-go](https://github.com/schlunsen/claude-agent-sdk-go)
   - Criteria: API maturity, documentation, maintenance activity, Go version compatibility
   - Start with musaprg as it has cleaner API design

2. **Create `pkg/sdk` package** with:
   - `Client` struct wrapping SDK client
   - `Session` struct for maintaining conversation context
   - Implement `Runner` interface to match `pkg/agent` contract
   - Support both Query (one-shot) and Client (session) modes

3. **Configuration updates** (`pkg/models/config.go`):
   ```go
   type AgentConfig struct {
       Mode             AgentMode `json:"mode"`
       Command          string    `json:"command"`
       Args             []string  `json:"args"`
       CompletionSignal string    `json:"completion_signal"`
       // New fields for SDK mode:
       APIKey           string    `json:"api_key,omitempty"`
       Model            string    `json:"model,omitempty"`
       MaxTokens        int       `json:"max_tokens,omitempty"`
   }
   ```

4. **Implement SDK runner** (`pkg/sdk/runner.go`):
   - Maintain same `Run(ctx, prompt, opts) (Result, error)` signature
   - Translate SDK callbacks to `OnStdout`, `OnQuestion` callbacks
   - Handle SDK's AskUserQuestion events → TUI question format
   - Map SDK streaming chunks to line-based output
   - Support `SendAnswer()` for responses

### Phase 2: Session Management
1. **Create session per item** - Store session ID in item metadata:
   ```go
   type Item struct {
       // ... existing fields
       SessionID *string `json:"session_id,omitempty"`
   }
   ```

2. **Session persistence** - Save session state to `.wreckit/items/{id}/session.json`:
   ```json
   {
     "session_id": "sess_abc123",
     "created_at": "2026-01-15T20:00:00Z",
     "last_activity": "2026-01-15T20:30:00Z",
     "message_count": 15
   }
   ```

3. **Context continuity** - Pass session to each phase:
   - Research phase creates session
   - Plan, implement phases resume existing session
   - Completion phase closes session

### Phase 3: Question/Response Flow
1. **Detect AskUserQuestion** - SDK provides tool use events:
   ```go
   func (c *Client) handleToolUse(event ToolUseEvent) {
       if event.ToolName == "AskUserQuestion" {
           question := parseQuestion(event)
           opts.OnQuestion(question.ID)
       }
   }
   ```

2. **Transform to TUI format** - Convert SDK question to `<QUESTION>` format:
   ```go
   func formatQuestionForTUI(q SDKQuestion) string {
       meta := fmt.Sprintf(`<META>{"id":"%s","type":"%s","timeout":%d}</META>`,
           q.ID, q.Type, q.Timeout)
       return fmt.Sprintf("<QUESTION>\n%s\n%s\n</QUESTION>", meta, q.Text)
   }
   ```

3. **Send answer via SDK** - Use SDK's continuation API:
   ```go
   func (r *SDKRunner) SendAnswer(answer string) error {
       return r.client.SendAnswer(r.sessionID, answer)
   }
   ```

4. **Update TUI integration** - Wire up question callbacks:
   ```go
   // In workflow/phases.go
   result, err := runAgent(ctx, prompt, agent.RunOptions{
       Cwd:      opts.Root,
       DryRun:   opts.DryRun,
       OnStdout: opts.OnOutput,
       OnQuestion: func(questionID string) {
           opts.TuiRunner.Send(tui.QuestionPrompt(questionID))
       },
   })
   ```

### Phase 4: Testing & Migration
1. **Unit tests** - Mock SDK client:
   ```go
   type MockSDKClient struct {
       Questions []SDKQuestion
       Answers   map[string]string
   }
   ```

2. **Integration tests** - Use test API key or local Claude CLI proxy

3. **Migration path**:
   - Keep process mode as default for existing repos
   - Add `--sdk-mode` flag to opt-in
   - Document migration steps
   - Provide SDK setup instructions

## Open Questions

1. **Which Go SDK port to use?** Need to evaluate:
   - API surface and feature parity with official SDK
   - Maintenance status and community activity
   - License compatibility
   - Go version requirements (current codebase uses 1.24)

2. **API key security model?**
   - Store in config.json (convenient but less secure)?
   - Environment variable (more secure)?
   - System keychain (most secure but complex)?
   - Support multiple options?

3. **Session lifecycle management?**
   - When to create sessions? (item start, repo init?)
   - When to close sessions? (item done, timeout?)
   - How to handle abandoned sessions?
   - Session cleanup strategy?

4. **Backward compatibility strategy?**
   - Auto-detect mode from existing config?
   - Support mixed-mode repos (some items SDK, some process)?
   - Migration tool for converting process→SDK?

5. **Error handling for SDK failures?**
   - Fallback to process mode on SDK errors?
   - Retry logic for transient failures?
   - Graceful degradation if API unavailable?

6. **Performance considerations?**
   - SDK WebSocket overhead vs process spawning?
   - Memory footprint of long-running sessions?
   - Concurrent session limits?

## Implementation Checklist

- [ ] Evaluate and select Go SDK port
- [ ] Create `pkg/sdk` package structure
- [ ] Implement SDK client with Runner interface
- [ ] Add SDK configuration to AgentConfig
- [ ] Implement session management (create/resume/close)
- [ ] Add AskUserQuestion event handling
- [ ] Integrate with TUI question modal
- [ ] Update workflow phases to use SDK sessions
- [ ] Add session persistence to item.json
- [ ] Write unit tests with mock SDK
- [ ] Write integration tests
- [ ] Update documentation (README, prompts)
- [ ] Add setup instructions for API keys
- [ ] Test backward compatibility with process mode
- [ ] Benchmark SDK vs process mode performance

## References

### Official Documentation
- [Agent SDK Overview - Claude Docs](https://platform.claude.com/docs/en/agent-sdk/overview)
- [Building agents with the Claude Agent SDK](https://www.anthropic.com/engineering/building-agents-with-the-claude-agent-sdk)
- [AskUserQuestion Tool Guide](https://www.atcyrus.com/stories/claude-code-ask-user-question-tool-guide)

### Go SDK Ports
- [musaprg/claude-code-sdk-go](https://github.com/musaprg/claude-code-sdk-go) - Clean API, Query/Client patterns
- [schlunsen/claude-agent-sdk-go](https://github.com/schlunsen/claude-agent-sdk-go) - Port of official SDK
- [M1n9X/claude-agent-sdk-go](https://pkg.go.dev/github.com/M1n9X/claude-agent-sdk-go) - Alternative implementation

### Articles & Resources
- [Claude Agent SDK (Python) Learning Guide](https://redreamality.com/blog/claude-agent-sdk-python-/)
- [When Claude Can't Ask: Building Interactive Tools](https://medium.com/@oneryalcin/when-claude-cant-ask-building-interactive-tools-for-the-agent-sdk-64ccc89558fa)
- [From Assistant to Autonomous Engineer](https://alirezarezvani.medium.com/from-assistant-to-autonomous-engineer-the-9-month-technical-evolution-of-claude-code-1671362d6902)
