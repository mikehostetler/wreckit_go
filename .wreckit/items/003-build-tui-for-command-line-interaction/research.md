# Research: Build TUI for command-line interaction

**Date**: 2026-01-15
**Item**: 003-build-tui-for-command-line-interaction

## Research Question
Need to design and implement an intuitive TUI that supports the workflow orchestration, prompt sessions, and clarifying question interactions.

**Motivation:** TUI provides a better UX than raw CLI for complex workflows, allowing users to see progress, navigate options, and respond to clarifying questions more naturally.

**Success criteria:**
- TUI supports full workflow navigation
- Can display and respond to clarifying questions from the agent
- Shows progress through loop iterations
- Works well on standard terminal emulators

**Technical constraints:**
- Must be built in Go
- Must integrate with data-driven core
- Must support prompt session interactions

**Signals:** priority: medium

## Summary

The Go wreckit implementation already has a **foundational TUI built with Bubble Tea** (`pkg/tui/`), but it currently only supports basic monitoring of items and logs. The TUI needs significant enhancements to match the TypeScript version's capabilities, particularly around:

1. **Interactive prompt sessions** - The agent needs to be able to ask clarifying questions and receive user responses mid-execution (via the `AskUserQuestion` tool in the Claude SDK)
2. **Real-time agent activity visualization** - Display tool execution, assistant thoughts, and progress through implementation stories
3. **Enhanced navigation and UX** - Better layout with multiple panes, scrollable logs, and keyboard shortcuts

The existing TUI infrastructure is solid but limited. It successfully integrates with the orchestrator via message passing (`tea.Msg`), but lacks the interactive features needed for a true prompt-session experience where the agent can ask questions and wait for responses.

## Current State Analysis

### Existing Implementation

The Go version has a working TUI implementation using **Bubble Tea** (v1.3.10) and **Lipgloss** (v1.1.0) for styling:

**File:** `pkg/tui/model.go:12-26`
```go
type Model struct {
    items          []ItemStatus
    currentItemID  string
    logs           []LogEntry
    showLogs       bool
    iterations     int
    currentStory   string
    width          int
    height         int
    quitting       bool
    debugMode      bool
    frameCount     int
    lastActivity   time.Time
}
```

**Current capabilities:**
- ✅ Display list of items with state icons (💡🔍📋🔧🔀✅)
- ✅ Show agent output logs with timestamps
- ✅ Toggle between items view and logs view (press 'l')
- ✅ Display current phase for active item
- ✅ Keyboard shortcuts: 'q' to quit, 'l' to toggle logs
- ✅ Message-based updates from orchestrator
- ✅ Window size handling
- ✅ Debug mode

**Missing capabilities:**
- ❌ **No interactive question/response system** - Agent cannot ask questions mid-execution
- ❌ **No story progress tracking** - `currentStory` field exists but not populated
- ❌ **No iteration counter** - `iterations` field exists but not used
- ❌ **No multi-pane layout** - Single view toggles between items/logs
- ❌ **No scrollable logs** - Shows last N logs but no navigation
- ❌ **No agent activity visualization** - No tool execution display, assistant thoughts
- ❌ **No progress bars** - No visual indication of completion percentage

### Integration Points

**File:** `cmd/wreckit/main.go:58-74`
The TUI is initialized in the main command and passed to the orchestrator:

```go
tuiRunner := tui.NewRunner(tui.Options{
    NoTui:     noTui,
    DebugMode: tuiDebug,
})

if err := tuiRunner.Start(); err != nil {
    return err
}
defer tuiRunner.Quit()
```

**File:** `pkg/orchestrator/orchestrator.go:59-68`
The orchestrator sends messages to update the TUI:

```go
if opts.TuiRunner != nil {
    for _, item := range items {
        opts.TuiRunner.Send(tui.AddItem(tui.ItemStatus{
            ID:    item.ID,
            Title: item.Title,
            State: string(item.State),
        }))
    }
}
```

**File:** `pkg/orchestrator/orchestrator.go:97-103`
Agent output is forwarded to the TUI in real-time:

```go
OnOutput: func(line string) {
    log.Output(line)
    // Send to TUI
    if opts.TuiRunner != nil {
        opts.TuiRunner.Send(tui.AgentOutput(line, item.ID))
    }
},
```

### Key Files

**TUI Core Implementation:**
- `pkg/tui/tui.go:1-156` - TUI runner, program management, helper styles
- `pkg/tui/model.go:1-381` - Bubble Tea model with Init/Update/View
- `pkg/tui/model_test.go:1-188` - Unit tests for model behavior

**Message Types:**
- `pkg/tui/model.go:44-67` - Message types: `tickMsg`, `agentOutputMsg`, `phaseCompleteMsg`, `storyProgressMsg`, `addItemMsg`, `updateItemMsg`
- `pkg/tui/model.go:349-380` - Message constructors for external use

**Integration Points:**
- `cmd/wreckit/main.go:58-95` - TUI initialization and lifecycle
- `pkg/orchestrator/orchestrator.go:27` - TuiRunner in Options struct
- `pkg/orchestrator/orchestrator.go:59-143` - Message sending throughout orchestration

**Agent Execution:**
- `pkg/agent/runner.go:54-168` - Agent process runner with stdout/stderr callbacks
- `pkg/workflow/phases.go:320-347` - Agent execution wrapper
- `pkg/workflow/phases.go:130-248` - Implementation phase with story loop

**Data Models:**
- `pkg/models/item.go:1-202` - Item, Story, Prd structures
- `pkg/models/config.go:1-56` - Agent and system configuration

## Technical Considerations

### Dependencies

**Already in go.mod:**
- ✅ `github.com/charmbracelet/bubbletea v1.3.10` - TUI framework
- ✅ `github.com/charmbracelet/lipgloss v1.1.0` - Styling
- ✅ `github.com/spf13/cobra v1.10.2` - CLI framework

**Need to add for enhanced features:**
- Consider `github.com/charmbracelet/bubbles` for pre-built components (textarea, textinput, viewport)
- Consider `github.com/charmbracelet/bubbletea` extras for better input handling

### Patterns to Follow

**From existing code:**

1. **Message-based updates** - Already well-established:
   ```go
   // File: pkg/tui/model.go:92-163
   func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
       switch msg := msg.(type) {
       case tea.KeyMsg:
           // Handle keyboard input
       case agentOutputMsg:
           // Handle agent output
       case phaseCompleteMsg:
           // Handle phase completion
       // ...
       }
   }
   ```

2. **Immutable state updates** - Follow Go patterns:
   ```go
   // File: pkg/models/item.go:177-183
   func (i *Item) WithState(state WorkflowState) *Item {
       clone := i.Clone()
       clone.State = state
       clone.UpdatedAt = time.Now().Format(time.RFC3339)
       return clone
   }
   ```

3. **Options pattern for configuration** - Already used:
   ```go
   // File: pkg/tui/tui.go:10-15
   type Options struct {
       NoTui     bool
       DebugMode bool
       Output    io.Writer
   }
   ```

**From TypeScript version (for reference):**

The TypeScript version uses **Ink** (React for CLI) with a sophisticated multi-pane layout:

**File:** `/Users/mhostetler/Source/MikeHostetler/wreckit/src/tui/InkApp.tsx:105-155`
- Split pane: items list (40% width) | active item + agent activity (60% width)
- Scrollable logs with vim-style navigation (j/k, page up/down, g/G)
- Auto-scroll vs manual scroll toggle
- Real-time updates via subscription pattern

**File:** `/Users/mhostetler/Source/MikeHostetler/wreckit/src/tui/runner.ts:140-211`
- `appendAgentEvent()` - Track tool execution and assistant thoughts
- Separate tracking for: thoughts (sanitized assistant text), tools (execution status), errors
- Max limits: 50 thoughts, 20 tools per item

### Clarifying Questions Feature

**Critical requirement:** The agent must be able to ask questions during execution and wait for user responses.

**From TypeScript prompt:**
**File:** `/Users/mhostetler/Source/MikeHostetler/wreckit/src/prompts/interview.md:1-85`
The interview agent asks clarifying questions to understand:
- What (core idea/problem)
- Why (motivation and value)
- Success (how we'll know it's working)
- Constraints (technical limitations)
- Scope (in vs out)

**From SDK:**
The TypeScript version uses the `AskUserQuestion` tool from the Claude Agent SDK. The Go version currently uses the agent as a **subprocess** (`pkg/agent/runner.go:76`), not via SDK.

**Challenge:** The Go implementation runs the agent as a subprocess (`exec.CommandContext`) with only stdout/stderr pipes. There's no mechanism for:
1. Agent to signal "I need user input"
2. TUI to pause execution and display the question
3. User to respond and resume execution

**Potential solutions:**
1. **Signal-based approach** - Agent prints special marker (e.g., `<QUESTION>...</QUESTION>`), TUI parses and pauses, waits for response, sends it via stdin
2. **Status file approach** - Agent writes question to a file, polls for response file
3. **SDK integration** - Switch from subprocess to Go SDK (if available)
4. **Interrupt-driven** - TUI sends SIGTSTP to pause agent, handles input, SIGCONT to resume

**File:** `pkg/agent/runner.go:54-168`
Current agent runner creates stdin pipe but only writes the initial prompt:
```go
// Write prompt to stdin
if _, err := stdin.Write([]byte(prompt)); err != nil {
    return Result{}, fmt.Errorf("failed to write to stdin: %w", err)
}
stdin.Close()
```

This needs enhancement to support bidirectional communication.

## Risks and Mitigations

| Risk | Impact | Mitigation |
|------|--------|------------|
| **No Go SDK for Claude** | High | Current subprocess approach limits interactive features. Mitigation: Implement signal-based question protocol or explore SDK alternatives |
| **Terminal compatibility** | Medium | Bubble Tea works on most terminals, but complex layouts may break on old/limited terminals. Mitigation: Keep fallback to simple log mode, test on various terminals |
| **State synchronization** | Medium | Multiple concurrent items could cause race conditions in TUI state. Mitigation: Use mutex for state updates (already done in agent.Runner), ensure message ordering |
| **Performance with large logs** | Low | TUI could slow with thousands of log entries. Mitigation: Already limiting to 100 logs (model.go:117), add scroll virtualization |
| **Blocking on user input** | High | If agent waits for question, it could timeout. Mitigation: Extend timeout when question pending, implement user-visible countdown |
| **stdin/stdout corruption** | Medium | Mixing TUI output with agent subprocess output could cause display corruption. Mitigation: Careful pipe management, separate agent output streams |
| **Question parsing complexity** | Medium | Parsing questions from agent output is fragile. Mitigation: Use strict format (XML tags like `<question>`), validate before displaying |

## Recommended Approach

Based on the research, here's a phased approach to implementing the TUI enhancements:

### Phase 1: Enhanced Visualization (High Value, Low Risk)

**Goal:** Improve the existing TUI to show more detailed progress.

**Tasks:**
1. **Add multi-pane layout** using Bubble Tea viewport:
   - Left pane: Item list (40% width)
   - Right pane top: Active item details (current phase, story)
   - Right pane bottom: Agent activity log

2. **Populate story progress tracking**:
   - Modify `pkg/workflow/phases.go:223-225` to send `storyProgressMsg` with current story
   - Update TUI model to display: "Story: US-001 | Add validation (3/5 acceptance criteria)"

3. **Add scrollable logs**:
   - Integrate `bubbles/viewport` for log pane
   - Add keyboard navigation: j/k (up/down), ctrl+u/d (page up/down), g/G (top/bottom)
   - Auto-scroll toggle when user manually scrolls

4. **Add progress indicators**:
   - Progress bar: [████████░░] 80% (8/10 items done)
   - Story progress: [Story 3/5] during implementation

**Files to modify:**
- `pkg/tui/model.go` - Add viewport state, scroll position, layout logic
- `pkg/tui/tui.go` - Add viewport styling helpers
- `pkg/tui/model_test.go` - Add tests for scroll behavior

### Phase 2: Agent Activity Tracking (Medium Value, Low Risk)

**Goal:** Show what the agent is doing in real-time.

**Tasks:**
1. **Parse agent output for structured events**:
   - Detect tool usage: patterns like `> tool_name(args)`
   - Detect tool completion: return values or errors
   - Extract assistant thoughts (non-tool text)

2. **Add activity tracking to model**:
   ```go
   type ToolExecution struct {
       ToolName  string
       Input     string
       Status    string // "running", "completed", "error"
       StartedAt time.Time
       Result    string
   }

   type AgentActivity struct {
       Thoughts []string
       Tools    []ToolExecution
   }
   ```

3. **Create activity viewer component**:
   - Show recent tool executions with status indicators
   - Display assistant thoughts (limited to last 5-10)
   - Auto-scroll to latest activity

**Files to modify:**
- `pkg/tui/model.go` - Add activity tracking structures
- `pkg/workflow/phases.go` - Enhance OnOutput to parse events
- `pkg/agent/runner.go` - Add structured event callbacks

### Phase 3: Interactive Questions (High Value, High Risk)

**Goal:** Enable agent to ask clarifying questions mid-execution.

**Tasks:**
1. **Design question protocol**:
   ```
   Agent → TUI: <QUESTION>
   <META>{"id": "q1", "type": "text"}</META>
   What is the timeout duration?

   TUI → Agent: <ANSWER q1>
   30 seconds
   </ANSWER>
   ```

2. **Implement question state machine**:
   - State: `Normal` → `QuestionPending` → `Answering` → `Normal`
   - When question detected, pause agent (don't close stdin)
   - Display question in focused modal
   - Capture user input
   - Send answer via stdin
   - Resume agent execution

3. **Add question UI component**:
   - Modal overlay with question text
   - Text input field for answer
   - Submit/cancel buttons
   - Question history (previous Q&A)

4. **Handle timeouts**:
   - Show countdown timer in question modal
   - Allow user to extend timeout
   - Auto-fail with default answer if timeout

**Files to modify:**
- `pkg/agent/runner.go` - Keep stdin open for bidirectional communication
- `pkg/tui/model.go` - Add question state, input field, modal
- `pkg/tui/tui.go` - Add modal styling
- `pkg/workflow/phases.go` - Detect question markers in output

**Dependencies to add:**
- `github.com/charmbracelet/bubbles/textinput` - For answer input field

### Phase 4: Polish and UX Refinement (Medium Value, Low Risk)

**Tasks:**
1. **Add keyboard shortcuts help screen** (press '?' to toggle)
2. **Color themes** (support light/dark mode)
3. **Item selection** - arrow keys to select item, press 'enter' for details
4. **Item filtering** - show only items in certain state
5. **Export logs** - save current TUI state to file

## Open Questions

1. **SDK vs Subprocess**: Should we investigate integrating a Go SDK for Claude (if one exists), or enhance the subprocess approach? The subprocess approach limits interactive capabilities.

2. **Question Protocol**: What's the best way for the agent to signal it needs input? Options:
   - XML-like tags: `<QUESTION>...</QUESTION>`
   - Special prefix: `>> NEED INPUT: ...`
   - Side-channel: Write to `.wreckit/question.json`, poll for response

3. **Backwards Compatibility**: How should the TUI handle agents that don't support questions? Should the feature be opt-in via config?

4. **Multiple Concurrent Items**: If multiple agents are running (future feature), how should the TUI handle multiple simultaneous questions?

5. **Terminal Size Constraints**: What's the minimum terminal size to support? Should we detect and show warning if too small?

6. **Story Progress Detail**: How detailed should story progress be? Options:
   - Just current story ID and title
   - Include acceptance criteria checklist
   - Show which criteria passed/failed

7. **Log Retention**: Should logs persist across TUI sessions? Currently they're only in memory during execution.

8. **Performance**: At what point does the TUI become slow with many items/logs? Should we add pagination for items list?
