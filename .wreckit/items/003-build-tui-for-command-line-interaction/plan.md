# Build TUI for command-line interaction Implementation Plan

## Overview
Enhance the existing Bubble Tea-based TUI to support advanced workflow visualization, real-time agent activity tracking, and interactive prompt sessions where the agent can ask clarifying questions. The current TUI provides basic item monitoring and log display but lacks the sophisticated multi-pane layout, scrollable logs, and interactive question/response capabilities needed for a complete prompt-session experience.

## Current State Analysis

### What Exists Now

**Files:**
- `pkg/tui/model.go` (381 lines) - Bubble Tea model with basic state management
- `pkg/tui/tui.go` (156 lines) - TUI runner and styling helpers
- `pkg/tui/model_test.go` (188 lines) - Unit tests for model behavior

**Current Capabilities:**
- Single-view layout toggling between items list and logs (press 'l')
- Display items with state icons (💡🔍📋🔧🔀✅)
- Show agent output logs with timestamps (max 100 entries, truncated to 80 chars)
- Track current item and phase
- Keyboard shortcuts: 'q' to quit, 'l' to toggle views
- Message-based updates from orchestrator via `tea.Msg`
- Debug mode support

**Integration Points:**
- `cmd/wreckit/main.go:58-74` - TUI initialization
- `pkg/orchestrator/orchestrator.go:59-143` - Message sending during orchestration
- `pkg/agent/runner.go:54-168` - Agent subprocess with stdout/stderr callbacks
- `pkg/workflow/phases.go:130-248` - Implementation phase with story loop

### What's Missing

1. **Multi-Pane Layout** - Single view toggles between items/logs, no split pane
2. **Scrollable Logs** - Shows last N logs that fit in screen, no navigation
3. **Story Progress Tracking** - `currentStory` and `iterations` fields exist but never populated
4. **Agent Activity Visualization** - No structured display of tool execution or assistant thoughts
5. **Interactive Questions** - No mechanism for agent to ask questions mid-execution
6. **Progress Indicators** - No visual progress bars or completion percentage
7. **Item Selection** - Cannot select items to view details
8. **Auto-Scroll Toggle** - Logs always show latest, no manual scroll mode

### Key Constraints

**Dependencies:**
- Current: `github.com/charmbracelet/bubbletea v1.3.10`, `lipgloss v1.1.0`
- Need to add: `github.com/charmbracelet/bubbles` for viewport, textinput components

**Technical Constraints:**
- Agent runs as subprocess (`pkg/agent/runner.go:76`) with limited interactivity
- stdin is written to once then closed (`pkg/agent/runner.go:101-104`)
- No Go SDK for Claude (TypeScript version uses SDK's `AskUserQuestion` tool)
- Must maintain backwards compatibility with agents that don't support questions

**Pattern Constraints:**
- Must follow existing message-based update pattern (`tea.Msg`)
- Must use immutable state updates (return new model from `Update()`)
- Must handle window size changes gracefully
- Must work with existing orchestrator integration

## Desired End State

A sophisticated multi-pane TUI with:
1. **Split layout**: Items list (40% width) | Active item + logs (60% width)
2. **Scrollable logs** with vim-style navigation (j/k, page up/down, g/G)
3. **Story progress display** showing "Story US-001: Add validation (3/5 criteria)"
4. **Agent activity pane** tracking tool executions and assistant thoughts
5. **Interactive question modal** for agent clarifying questions
6. **Progress bars** for overall completion and story progress
7. **Auto-scroll toggle** when user manually navigates logs

### Verification

**Automated:**
- All existing tests pass: `go test ./pkg/tui/...`
- New tests for viewport scrolling: `go test ./pkg/tui/... -run TestViewport`
- New tests for question handling: `go test ./pkg/tui/... -run TestQuestion`
- Build succeeds: `go build ./cmd/wreckit`

**Manual:**
- TUI displays split pane layout on terminals ≥ 80x24
- Can scroll logs with j/k keys, auto-scroll disables
- Press '?' shows keyboard shortcuts help
- Story progress shows during implementation phase
- Questions display as modal overlay when detected
- Can select items with arrow keys, press 'enter' for details

### Key Discoveries

1. **Story Progress Infrastructure Exists But Unused**
   - File: `pkg/tui/model.go:133-138` - `storyProgressMsg` handler already implemented
   - File: `pkg/tui/model.go:359-362` - `StoryProgress()` constructor exists
   - **Issue**: Never called from orchestrator or workflow phases

2. **Agent Runner Stdin Can Support Bidirectional Communication**
   - File: `pkg/agent/runner.go:82-104` - stdin pipe created but closed after initial prompt
   - **Opportunity**: Keep stdin open and write answers to support questions

3. **No bubbles Package Dependency**
   - File: `go.mod:1-28` - Only bubbletea and lipgloss, no bubbles
   - **Action Required**: Add `github.com/charmbracelet/bubbles` for viewport/textinput

4. **Current Layout Renders Everything to Single String**
   - File: `pkg/tui/model.go:167-195` - `View()` method builds entire UI as one string
   - **Refactor Needed**: Split into separate render methods for each pane

5. **Log Truncation Loses Information**
   - File: `pkg/tui/model.go:292-296` - Logs truncated to 80 chars
   - **Issue**: Long tool outputs get cut off, viewport will solve this

6. **Window Size Already Tracked**
   - File: `pkg/tui/model.go:157-160` - `tea.WindowSizeMsg` handler stores width/height
   - **Use This**: For responsive layout calculations

7. **TypeScript Version Uses Sophisticated Scroll Management**
   - File: `/Users/mhostetler/Source/MikeHostetler/wreckit/src/tui/InkApp.tsx:43-76`
   - **Pattern**: Auto-scroll toggle, manual offset tracking, max offset calculation

## What We're NOT Doing

1. **Implementing Go SDK for Claude** - Sticking with subprocess approach, enhancing bidirectional stdin communication
2. **Color Theme Support** - Keeping default dark theme, not adding light/dark mode toggle
3. **Multiple Concurrent Items** - Only one active item at a time, not parallel execution visualization
4. **Log Persistence** - Logs stay in memory during session, not saving to disk
5. **Item Filtering/Searching** - No filter by state or search by title
6. **Export/Save TUI State** - No feature to save current view to file
7. **Mouse Interaction** - Keyboard-only interface, no mouse scroll or click support
8. **Rich Text/Markdown Rendering** - Plain text logs, no syntax highlighting or formatted output

## Implementation Approach

### High-Level Strategy

We'll implement enhancements in **four incremental phases**, each independently testable and deployable:

1. **Phase 1: Enhanced Visualization** - Multi-pane layout, scrollable logs, story progress
2. **Phase 2: Agent Activity Tracking** - Parse and display tool executions, assistant thoughts
3. **Phase 3: Interactive Questions** - Question detection, modal UI, bidirectional stdin
4. **Phase 4: Polish and UX Refinement** - Help screen, keyboard shortcuts, progress bars

This approach:
- ✅ Minimizes risk by delivering value incrementally
- ✅ Allows testing each phase independently
- ✅ Enables rollback if a phase introduces issues
- ✅ Follows the existing codebase patterns
- ✅ Addresses highest-value features first

### Technology Choices

**Why Bubbles Viewport?**
- Standard component in Bubble Tea ecosystem
- Handles line wrapping, offset tracking, and scrolling
- Well-tested and maintained
- Similar to TypeScript's manual scroll implementation

**Why XML-like Question Protocol?**
- Easy to parse with regex
- Human-readable in logs for debugging
- Supports structured metadata (question ID, type, timeout)
- Similar to completion signal pattern already used (`<promise>COMPLETE</promise>`)

**Why Keep Agent as Subprocess?**
- No Go SDK exists for Claude
- Subprocess approach works reliably
- Bidirectional stdin is feasible with proper pipe management
- Avoids dependency on external SDK that may not exist

---

## Phase 1: Enhanced Visualization

### Overview
Implement a split-pane layout with scrollable logs using Bubble Tea's viewport component, populate story progress tracking, and add basic navigation controls.

### Success Criteria
- [ ] TUI displays items list on left (40% width), logs on right (60% width)
- [ ] Logs are scrollable with j/k (up/down one line), ctrl+u/d (page up/down), g/G (top/bottom)
- [ ] Auto-scroll disables when user manually scrolls, re-enables when at bottom
- [ ] Story progress displays: "Story: US-001 | Add validation (3/5 done)"
- [ ] Press '?' shows keyboard shortcuts overlay
- [ ] Layout gracefully degrades on small terminals (< 80x24)

### Changes Required

#### 1. Add bubbles/viewport Dependency

**File**: `go.mod`
**Changes**: Add bubbles package for viewport component

```bash
go get github.com/charmbracelet/bubbles/viewport@latest
```

**Verification**: `go mod tidy` succeeds, vendor directory updated

---

#### 2. Create Multi-Pane Layout

**File**: `pkg/tui/model.go`
**Changes**: Add viewport state and split layout rendering

**Add to Model struct** (after line 26):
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

	// Phase 1: Viewport and layout
	viewport       viewport.Model
	logScrollOffset int
	autoScroll     bool
	showHelp       bool
	selectedItemIndex int
}
```

**Update Init()** (lines 84-89):
```go
func (m Model) Init() tea.Cmd {
	// Initialize viewport
	m.viewport = viewport.New(0, 0)
	m.viewport.GotoBottom()

	return tea.Batch(
		tea.SetWindowTitle("wreckit"),
		tickCmd(),
	)
}
```

**Add to Update()** (after line 161):
```go
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Update viewport size
		headerHeight := 5
		footerHeight := 4
		viewportHeight := m.height - headerHeight - footerHeight
		viewportWidth := (m.width * 60) / 100 // 60% width
		m.viewport = viewport.New(viewportWidth, viewportHeight)
		m.viewport.GotoBottom()

		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		case "l":
			m.showLogs = !m.showLogs
			return m, nil
		case "?":
			m.showHelp = !m.showHelp
			return m, nil
		case "j", "down":
			// Scroll down one line
			m.autoScroll = false
			m.viewport.LineDown(1)
			return m, nil
		case "k", "up":
			// Scroll up one line
			m.autoScroll = false
			m.viewport.LineUp(1)
			return m, nil
		case "ctrl+d":
			// Page down
			m.autoScroll = false
			m.viewport.HalfViewDown()
			return m, nil
		case "ctrl+u":
			// Page up
			m.autoScroll = false
			m.viewport.HalfViewUp()
			return m, nil
		case "g":
			// Go to top
			m.autoScroll = false
			m.viewport.GotoTop()
			return m, nil
		case "G":
			// Go to bottom
			m.autoScroll = true
			m.viewport.GotoBottom()
			return m, nil
		}
```

**Replace View()** (lines 167-195):
```go
func (m Model) View() string {
	if m.quitting {
		return "\n  Goodbye!\n"
	}

	if m.debugMode {
		m.frameCount++
		return fmt.Sprintf("\n  Frame: %d\n", m.frameCount)
	}

	// Show help overlay if active
	if m.showHelp {
		return m.renderHelpOverlay()
	}

	var b strings.Builder

	// Header
	b.WriteString(m.renderHeader())
	b.WriteString("\n")

	// Main content area - split pane
	b.WriteString(m.renderSplitPane())

	// Footer
	b.WriteString("\n")
	b.WriteString(m.renderFooter())

	return b.String()
}
```

**Add new render methods** (after line 307):
```go
func (m Model) renderSplitPane() string {
	if m.width < 80 || m.height < 24 {
		// Fallback to simple layout for small terminals
		return m.renderSimpleLayout()
	}

	itemsWidth := (m.width * 40) / 100
	logsWidth := (m.width * 60) / 100

	// Render items pane
	itemsPane := m.renderItemsPane(itemsWidth)

	// Render logs pane
	logsPane := m.renderLogsPane(logsWidth)

	// Join panes with vertical separator
	return lipgloss.JoinHorizontal(lipgloss.Top, itemsPane, logsPane)
}

func (m Model) renderItemsPane(width int) string {
	style := lipgloss.NewStyle().Width(width).Height(m.height - 10)

	content := m.renderItems()
	return style.Render(content)
}

func (m Model) renderLogsPane(width int) string {
	style := lipgloss.NewStyle().Width(width).Height(m.height - 10)

	// Update viewport content
	logsContent := m.renderLogsContent()
	m.viewport.SetContent(logsContent)

	return style.Render(m.viewport.View())
}

func (m Model) renderLogsContent() string {
	if len(m.logs) == 0 {
		return dimStyle.Render("  No logs yet...")
	}

	var b strings.Builder
	b.WriteString("  Agent Output:\n\n")

	for i, log := range m.logs {
		timestamp := log.Timestamp.Format("15:04:05")
		prefix := dimStyle.Render(fmt.Sprintf("  [%s]", timestamp))

		if log.ItemID != "" {
			prefix += dimStyle.Render(fmt.Sprintf(" [%s]", log.ItemID))
		}

		// Word-wrap long messages to fit pane width
		message := log.Message
		maxWidth := (m.width * 60) / 100 - 20
		if len(message) > maxWidth {
			// Simple word wrap
			for len(message) > maxWidth {
				b.WriteString(fmt.Sprintf("%s %s\n", prefix, message[:maxWidth]))
				message = "  " + message[maxWidth:]
			}
			b.WriteString(fmt.Sprintf("%s %s\n", prefix, message))
		} else {
			b.WriteString(fmt.Sprintf("%s %s\n", prefix, message))
		}
	}

	return b.String()
}

func (m Model) renderSimpleLayout() string {
	// Fallback for small terminals
	if m.showLogs {
		return m.renderLogs()
	}
	return m.renderItems()
}

func (m Model) renderHelpOverlay() string {
	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("cyan")).
		Padding(1, 2)

	content := `Keyboard Shortcuts:

  q          Quit
  l          Toggle between items/logs (small terminals)
  ?          Show/hide this help
  j / ↓      Scroll down one line
  k / ↑      Scroll up one line
  ctrl+d     Scroll down half page
  ctrl+u     Scroll up half page
  g          Go to top of logs
  G          Go to bottom of logs (enable auto-scroll)

Press any key to close
`

	return style.Render(content)
}
```

**Update renderFooter()** (lines 304-307):
```go
func (m Model) renderFooter() string {
	scrollStatus := "auto"
	if !m.autoScroll {
		scrollStatus = "manual"
	}

	helpText := fmt.Sprintf("  q: quit • l: toggle logs • ?: help • scroll: %s", scrollStatus)
	return footerStyle.Render(helpText)
}
```

---

#### 3. Populate Story Progress Tracking

**File**: `pkg/workflow/phases.go`
**Changes**: Send story progress messages during implementation phase

**Update RunPhaseImplement()** (after line 224):
```go
// Log progress
logEntry := fmt.Sprintf("[%s] Completed story %s: %s\n",
	time.Now().Format(time.RFC3339), story.ID, story.Title)
fs.AppendFile(fs.GetProgressLogPath(opts.Root, item.ID), logEntry)

// Send story progress to TUI if available
if opts.OnEvent != nil {
	maxStories := len(prd.UserStories)
	completedStories := 0
	for i := range prd.UserStories {
		if prd.UserStories[i].Status == models.StoryStatusDone {
			completedStories++
		}
	}

	opts.OnEvent(tui.StoryProgress(item.ID, story.ID, completedStories, maxStories))
}
```

**File**: `pkg/orchestrator/orchestrator.go`
**Changes**: Forward story progress events to TUI

**Update workflow.Options** (line 28):
```go
type Options struct {
	Force     bool
	DryRun    bool
	NoTui     bool
	MockAgent bool
	Cwd       string
	Verbose   bool
	Quiet     bool
	Debug     bool
	TuiRunner *tui.Runner
}
```

**Update orchestration** (after line 103):
```go
workflowOpts := workflow.Options{
	Root:      root,
	Config:    cfg,
	DryRun:    opts.DryRun,
	MockAgent: opts.MockAgent,
	OnOutput: func(line string) {
		log.Output(line)
		// Send to TUI
		if opts.TuiRunner != nil {
			opts.TuiRunner.Send(tui.AgentOutput(line, item.ID))
		}
	},
	OnEvent: func(event interface{}) {
		// Send structured events to TUI
		if opts.TuiRunner != nil {
			opts.TuiRunner.Send(event)
		}
	},
}
```

---

#### 4. Display Story Progress in TUI

**File**: `pkg/tui/model.go`
**Changes**: Show story progress in active item pane

**Update renderItems()** (lines 231-262):
```go
func (m Model) renderItems() string {
	if len(m.items) == 0 {
		return dimStyle.Render("  No items yet...")
	}

	var b strings.Builder
	b.WriteString("  Items:\n\n")

	for i, item := range m.items {
		// Highlight selected item
		prefix := "  "
		if i == m.selectedItemIndex {
			prefix = "▶ "
		}

		icon := getStateIcon(item.State)
		line := fmt.Sprintf("%s%s [%s] %s", prefix, icon, item.ID, item.Title)

		if item.Error != "" {
			line = errorStyle.Render(line)
		} else if item.ID == m.currentItemID {
			line = activeStyle.Render(line)
		} else {
			line = itemStyle.Render(line)
		}

		b.WriteString(line)
		b.WriteString("\n")

		// Show current phase for active item
		if item.ID == m.currentItemID && item.CurrentPhase != "" {
			b.WriteString(dimStyle.Render(fmt.Sprintf("      → %s", item.CurrentPhase)))
			b.WriteString("\n")

			// Show story progress if available
			if item.ID == m.currentItemID && m.currentStory != "" {
				storyText := fmt.Sprintf("      → Story: %s (iteration %d)",
					m.currentStory, m.iterations)
				b.WriteString(Cyan.Render(storyText))
				b.WriteString("\n")
			}
		}
	}

	return b.String()
}
```

---

#### 5. Add Tests for Viewport Scrolling

**File**: `pkg/tui/model_test.go`
**Changes**: Add tests for new viewport behavior

```go
func TestModelUpdate_ViewportScroll(t *testing.T) {
	model := NewModel()
	model.width = 100
	model.height = 30

	// Initialize viewport
	model, _ = model.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

	// Test scroll down
	newModel, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	modelTyped := newModel.(Model)

	if modelTyped.autoScroll {
		t.Error("Auto-scroll should be disabled after manual scroll")
	}

	// Test scroll to bottom enables auto-scroll
	newModel2, _ := modelTyped.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'G'}})
	modelTyped2 := newModel2.(Model)

	if !modelTyped2.autoScroll {
		t.Error("Auto-scroll should be enabled after going to bottom")
	}
}

func TestModelUpdate_HelpToggle(t *testing.T) {
	model := NewModel()

	// Test '?' key toggles help
	newModel, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})

	if !newModel.(Model).showHelp {
		t.Error("Help should be shown after '?' key")
	}

	// Test pressing any key closes help
	newModel2, _ := newModel.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if newModel2.(Model).showHelp {
		t.Error("Help should be closed after pressing enter")
	}
}
```

---

### Verification

#### Automated Verification:
- [ ] Tests pass: `go test ./pkg/tui/... -v`
- [ ] Build succeeds: `go build ./cmd/wreckit`
- [ ] No lint errors: `golangci-lint run ./pkg/tui/...`
- [ ] Dependency added: `grep bubbles/viewport go.mod`

#### Manual Verification:
1. Run `wreckit --tui` on a terminal ≥ 80x24
2. Verify split-pane layout displays correctly
3. Add multiple items and verify items list shows on left
4. Trigger agent activity and verify logs appear on right
5. Press 'j' and 'k' to scroll logs manually
6. Press 'G' to go to bottom, verify auto-scroll re-enables
7. Press '?' to show help overlay
8. Run on small terminal (< 80x24) and verify fallback layout works
9. Run implementation phase and verify story progress displays

**Note**: Complete all automated verification, then pause for manual confirmation before proceeding to Phase 2.

---

## Phase 2: Agent Activity Tracking

### Overview
Parse agent output to detect tool execution, completion, and assistant thoughts. Display structured activity in the TUI with status indicators and real-time updates.

### Success Criteria
- [ ] Tool executions display with status (🔄 running, ✅ completed, ❌ error)
- [ ] Assistant thoughts (non-tool output) shown in dedicated section
- [ ] Activity pane shows last 5 tool executions and last 10 thoughts
- [ ] Status updates in real-time as agent executes tools
- [ ] Activity persists across TUI view toggles

### Changes Required

#### 1. Add Activity Tracking Structures

**File**: `pkg/tui/model.go`
**Changes**: Add activity tracking to model

```go
// Add after Model struct definition

// ToolExecution represents a tool being executed by the agent
type ToolExecution struct {
	ToolName  string
	Input     string
	Status    string // "running", "completed", "error"
	StartedAt time.Time
	Result    string
}

// AgentActivity tracks what the agent is doing
type AgentActivity struct {
	Thoughts []string
	Tools    []ToolExecution
}

// Add to Model struct
type Model struct {
	// ... existing fields ...

	// Phase 2: Activity tracking
	activity      map[string]*AgentActivity // keyed by itemID
	maxThoughts   int
	maxTools      int
}
```

**Update NewModel()** (lines 70-81):
```go
func NewModel() Model {
	return Model{
		items:        []ItemStatus{},
		logs:         []LogEntry{},
		showLogs:     false,
		iterations:   0,
		quitting:     false,
		debugMode:    false,
		frameCount:   0,
		lastActivity: time.Now(),

		// Phase 1 defaults
		autoScroll:   true,
		selectedItemIndex: -1,

		// Phase 2 defaults
		activity:     make(map[string]*AgentActivity),
		maxThoughts:  10,
		maxTools:     5,
	}
}
```

---

#### 2. Parse Agent Output for Activity Events

**File**: `pkg/tui/activity_parser.go` (NEW FILE)
**Changes**: Create new parser for detecting activity events

```go
package tui

import (
	"regexp"
	"strings"
	"time"
)

// ActivityEvent represents a structured activity event
type ActivityEvent struct {
	Type      string // "thought", "tool_start", "tool_complete", "tool_error"
	ItemID    string
	Content   string
	ToolName  string
	Timestamp time.Time
}

// Tool patterns to detect
var (
	// Tool invocation: > tool_name(...)
	toolStartPattern = regexp.MustCompile(`^>\s*(\w+)\(.*\)`)

	// Tool completion: <tool_name> returned: ...
	toolCompletePattern = regexp.MustCompile(`^<(\w+)>\s+returned:`)

	// Tool error: Error in tool_name
	toolErrorPattern = regexp.MustCompile(`(?i)error in (\w+)`)

	// Function call pattern: function_name(...)
	functionCallPattern = regexp.MustCompile(`^\w+\(.*\)\s*$`)
)

// ParseAgentOutput parses agent output line for activity events
func ParseAgentOutput(line, itemID string) *ActivityEvent {
	event := &ActivityEvent{
		ItemID:    itemID,
		Timestamp: time.Now(),
	}

	// Check for tool start
	if matches := toolStartPattern.FindStringSubmatch(line); matches != nil {
		event.Type = "tool_start"
		event.ToolName = matches[1]
		event.Content = line
		return event
	}

	// Check for tool completion
	if matches := toolCompletePattern.FindStringSubmatch(line); matches != nil {
		event.Type = "tool_complete"
		event.ToolName = matches[1]
		event.Content = line
		return event
	}

	// Check for tool error
	if matches := toolErrorPattern.FindStringSubmatch(line); matches != nil {
		event.Type = "tool_error"
		event.ToolName = matches[1]
		event.Content = line
		return event
	}

	// Check if it's a function call (likely tool invocation)
	if functionCallPattern.MatchString(line) {
		event.Type = "tool_start"
		event.ToolName = extractToolName(line)
		event.Content = line
		return event
	}

	// Default: treat as thought
	event.Type = "thought"
	event.Content = line
	return event
}

// extractToolName extracts the tool name from a function call
func extractToolName(line string) string {
	idx := strings.Index(line, "(")
	if idx == -1 {
		return line
	}
	return line[:idx]
}

// IsToolLine checks if a line looks like tool execution
func IsToolLine(line string) bool {
	return toolStartPattern.MatchString(line) ||
		toolCompletePattern.MatchString(line) ||
		functionCallPattern.MatchString(line)
}
```

---

#### 3. Update Agent Output Handling

**File**: `pkg/tui/model.go`
**Changes**: Parse activity events in agentOutputMsg handler

**Update Update() method** (lines 108-120):
```go
	case agentOutputMsg:
		// Parse activity event
		event := ParseAgentOutput(msg.output, msg.itemID)

		// Add log entry
		m.logs = append(m.logs, LogEntry{
			Timestamp: time.Now(),
			Message:   msg.output,
			ItemID:    msg.itemID,
		})
		m.lastActivity = time.Now()

		// Keep only last 100 logs
		if len(m.logs) > 100 {
			m.logs = m.logs[1:]
		}

		// Update activity tracking
		m.updateActivity(event)

		return m, nil
```

**Add updateActivity() method**:
```go
func (m *Model) updateActivity(event *ActivityEvent) {
	// Get or create activity for this item
	activity, exists := m.activity[event.ItemID]
	if !exists {
		activity = &AgentActivity{
			Thoughts: []string{},
			Tools:    []ToolExecution{},
		}
		m.activity[event.ItemID] = activity
	}

	switch event.Type {
	case "thought":
		// Add thought, keep only last N
		activity.Thoughts = append(activity.Thoughts, event.Content)
		if len(activity.Thoughts) > m.maxThoughts {
			activity.Thoughts = activity.Thoughts[1:]
		}

	case "tool_start":
		// Add new tool execution
		tool := ToolExecution{
			ToolName:  event.ToolName,
			Input:     event.Content,
			Status:    "running",
			StartedAt: event.Timestamp,
		}
		activity.Tools = append(activity.Tools, tool)
		if len(activity.Tools) > m.maxTools {
			activity.Tools = activity.Tools[1:]
		}

	case "tool_complete":
		// Update last running tool with this name
		for i := len(activity.Tools) - 1; i >= 0; i-- {
			if activity.Tools[i].ToolName == event.ToolName &&
				activity.Tools[i].Status == "running" {
				activity.Tools[i].Status = "completed"
				activity.Tools[i].Result = event.Content
				break
			}
		}

	case "tool_error":
		// Update last running tool with this name
		for i := len(activity.Tools) - 1; i >= 0; i-- {
			if activity.Tools[i].ToolName == event.ToolName &&
				activity.Tools[i].Status == "running" {
				activity.Tools[i].Status = "error"
				activity.Tools[i].Result = event.Content
				break
			}
		}
	}
}
```

---

#### 4. Render Activity Pane

**File**: `pkg/tui/model.go`
**Changes**: Add activity rendering to logs pane

**Update renderLogsPane()**:
```go
func (m Model) renderLogsPane(width int) string {
	style := lipgloss.NewStyle().Width(width).Height(m.height - 10)

	// Combine logs and activity
	content := m.renderLogsContent()
	activityContent := m.renderActivityContent()

	// Show logs on top, activity on bottom
	combined := content + "\n\n" + activityContent

	m.viewport.SetContent(combined)
	return style.Render(m.viewport.View())
}
```

**Add renderActivityContent()**:
```go
func (m Model) renderActivityContent() string {
	// Get activity for current item
	activity, exists := m.activity[m.currentItemID]
	if !exists || len(activity.Tools) == 0 {
		return "" // No activity to show
	}

	var b strings.Builder
	b.WriteString(dimStyle.Render("  Recent Activity:"))
	b.WriteString("\n\n")

	// Show tool executions
	for _, tool := range activity.Tools {
		icon := "🔄"
		color := Yellow

		switch tool.Status {
		case "completed":
			icon = "✅"
			color = Green
		case "error":
			icon = "❌"
			color = Red
		}

		line := fmt.Sprintf("  %s %s", icon, tool.ToolName)
		b.WriteString(color.Render(line))
		b.WriteString("\n")

		// Show result if truncated
		if tool.Result != "" && len(tool.Result) > 0 {
			resultPreview := tool.Result
			if len(resultPreview) > 60 {
				resultPreview = resultPreview[:57] + "..."
			}
			b.WriteString(dimStyle.Render(fmt.Sprintf("    %s", resultPreview)))
			b.WriteString("\n")
		}
	}

	// Show recent thoughts if any
	if len(activity.Thoughts) > 0 {
		b.WriteString("\n")
		b.WriteString(dimStyle.Render("  Assistant Thoughts:"))
		b.WriteString("\n")

		// Show last 3 thoughts
		start := len(activity.Thoughts) - 3
		if start < 0 {
			start = 0
		}

		for i := start; i < len(activity.Thoughts); i++ {
			thought := activity.Thoughts[i]
			if len(thought) > 70 {
				thought = thought[:67] + "..."
			}
			b.WriteString(dimStyle.Render(fmt.Sprintf("  • %s", thought)))
			b.WriteString("\n")
		}
	}

	return b.String()
}
```

---

#### 5. Add Activity Parser Tests

**File**: `pkg/tui/activity_parser_test.go` (NEW FILE)
**Changes**: Test activity event parsing

```go
package tui

import (
	"testing"
	"time"
)

func TestParseAgentOutput_ToolStart(t *testing.T) {
	line := "> Read(file_path)"
	event := ParseAgentOutput(line, "item-1")

	if event.Type != "tool_start" {
		t.Errorf("Expected type 'tool_start', got '%s'", event.Type)
	}

	if event.ToolName != "Read" {
		t.Errorf("Expected tool 'Read', got '%s'", event.ToolName)
	}
}

func TestParseAgentOutput_ToolComplete(t *testing.T) {
	line := "<Read> returned: success"
	event := ParseAgentOutput(line, "item-1")

	if event.Type != "tool_complete" {
		t.Errorf("Expected type 'tool_complete', got '%s'", event.Type)
	}
}

func TestParseAgentOutput_Thought(t *testing.T) {
	line := "I need to read the file first"
	event := ParseAgentOutput(line, "item-1")

	if event.Type != "thought" {
		t.Errorf("Expected type 'thought', got '%s'", event.Type)
	}

	if event.Content != line {
		t.Errorf("Expected content '%s', got '%s'", line, event.Content)
	}
}

func TestUpdateActivity_ToolLifecycle(t *testing.T) {
	model := NewModel()

	// Start tool
	startEvent := &ActivityEvent{
		Type:      "tool_start",
		ItemID:    "item-1",
		ToolName:  "Read",
		Timestamp: time.Now(),
	}
	model.updateActivity(startEvent)

	activity := model.activity["item-1"]
	if len(activity.Tools) != 1 {
		t.Fatalf("Expected 1 tool, got %d", len(activity.Tools))
	}

	if activity.Tools[0].Status != "running" {
		t.Errorf("Expected status 'running', got '%s'", activity.Tools[0].Status)
	}

	// Complete tool
	completeEvent := &ActivityEvent{
		Type:      "tool_complete",
		ItemID:    "item-1",
		ToolName:  "Read",
		Content:   "Success",
		Timestamp: time.Now(),
	}
	model.updateActivity(completeEvent)

	activity = model.activity["item-1"]
	if activity.Tools[0].Status != "completed" {
		t.Errorf("Expected status 'completed', got '%s'", activity.Tools[0].Status)
	}

	if activity.Tools[0].Result != "Success" {
		t.Errorf("Expected result 'Success', got '%s'", activity.Tools[0].Result)
	}
}
```

---

### Verification

#### Automated Verification:
- [ ] Tests pass: `go test ./pkg/tui/... -v -run TestActivity`
- [ ] Build succeeds: `go build ./cmd/wreckit`
- [ ] Coverage: `go test ./pkg/tui/... -cover -run TestActivity`

#### Manual Verification:
1. Run `wreckit --tui` and trigger agent activity
2. Verify tool executions appear with 🔄 icon while running
3. Verify tool executions update to ✅ when complete
4. Verify assistant thoughts appear below tool executions
5. Verify only last 5 tools and 10 thoughts are displayed
6. Verify activity clears when switching between items

**Note**: Complete all automated verification, then pause for manual confirmation before proceeding to Phase 3.

---

## Phase 3: Interactive Questions

### Overview
Enable the agent to ask clarifying questions mid-execution by detecting question markers in output, pausing execution, displaying a modal input field, and sending answers back via stdin.

### Success Criteria
- [ ] Agent can signal it needs input using `<QUESTION>...</QUESTION>` marker
- [ ] TUI pauses execution and displays question modal
- [ ] User can type answer and press enter to submit
- [ ] Answer is sent to agent via stdin
- [ ] Agent resumes execution after receiving answer
- [ ] Timeout countdown shows in modal (optional extension)
- [ ] Question history persists (previous Q&A shown in modal)

### Changes Required

#### 1. Design Question Protocol

**Protocol Specification**:
```
Agent → TUI: <QUESTION>
<META>{"id":"q1","type":"text","timeout":300}</META>
What is the timeout duration for this operation?
</QUESTION>

TUI → Agent: <ANSWER q1>
30 seconds
</ANSWER>
```

**Metadata JSON Schema**:
```json
{
  "id": "unique_question_id",
  "type": "text|choice|number",
  "timeout": 300,          // seconds (optional)
  "default": "default_answer" // optional
}
```

---

#### 2. Add Question State to TUI

**File**: `pkg/tui/model.go`
**Changes**: Add question state machine

```go
// Add after ActivityEvent struct

// QuestionState represents the state of question handling
type QuestionState int

const (
	QuestionNormal QuestionState = iota
	QuestionPending
	QuestionAnswering
)

// Question represents a question from the agent
type Question struct {
	ID          string
	Type        string
	Text        string
	Timeout     int    // seconds
	Default     string
	Answer      string
	AskedAt     time.Time
}

// Add to Model struct
type Model struct {
	// ... existing fields ...

	// Phase 3: Question handling
	questionState QuestionState
	currentQuestion *Question
	questionHistory []Question
	textinput       textinput.Model // From bubbles/textinput
}
```

**Update NewModel()**:
```go
func NewModel() Model {
	ti := textinput.New()
	ti.Placeholder = "Type your answer..."
	ti.Focus()

	return Model{
		// ... existing fields ...

		// Phase 3 defaults
		questionState:   QuestionNormal,
		questionHistory: []Question{},
		textinput:       ti,
	}
}
```

**Update Init()**:
```go
func (m Model) Init() tea.Cmd {
	// Initialize viewport
	m.viewport = viewport.New(0, 0)
	m.viewport.GotoBottom()

	// Initialize textinput
	m.textinput.Focus()

	return tea.Batch(
		tea.SetWindowTitle("wreckit"),
		tickCmd(),
		textinput.Blink,
	)
}
```

---

#### 3. Detect Question Markers in Agent Output

**File**: `pkg/tui/question_parser.go` (NEW FILE)
**Changes**: Parse question markers from output

```go
package tui

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"
)

var (
	questionStartPattern = regexp.MustCompile(`<QUESTION>`)
	questionEndPattern   = regexp.MustCompile(`</QUESTION>`)
	metaPattern          = regexp.MustCompile(`<META>(.*?)</META>`)
)

// ParseQuestion attempts to parse a question from agent output
func ParseQuestion(output, itemID string) *Question {
	// Check if output contains question markers
	if !questionStartPattern.MatchString(output) {
		return nil
	}

	// Extract question block
	startIdx := questionStartPattern.FindStringIndex(output)[0]
	endIdx := -1

	if matches := questionEndPattern.FindStringIndex(output); matches != nil {
		endIdx = matches[1]
	} else {
		// No end tag yet, might be partial output
		return nil
	}

	questionBlock := output[startIdx:endIdx]
	questionBlock = questionStartPattern.ReplaceAllString(questionBlock, "")
	questionBlock = questionEndPattern.ReplaceAllString(questionBlock, "")

	// Extract metadata
	var meta struct {
		ID      string `json:"id"`
		Type    string `json:"type"`
		Timeout int    `json:"timeout"`
		Default string `json:"default"`
	}

	metaMatches := metaPattern.FindStringSubmatch(questionBlock)
	if len(metaMatches) > 1 {
		if err := json.Unmarshal([]byte(metaMatches[1]), &meta); err == nil {
			questionBlock = metaPattern.ReplaceAllString(questionBlock, "")
		}
	}

	// Clean up question text
	questionText := strings.TrimSpace(questionBlock)

	// Generate ID if not provided
	if meta.ID == "" {
		meta.ID = generateQuestionID()
	}

	// Set defaults
	if meta.Type == "" {
		meta.Type = "text"
	}

	return &Question{
		ID:      meta.ID,
		Type:    meta.Type,
		Text:    questionText,
		Timeout: meta.Timeout,
		Default: meta.Default,
		AskedAt: time.Now(),
	}
}

func generateQuestionID() string {
	return fmt.Sprintf("q-%d", time.Now().UnixNano())
}

// FormatAnswer formats an answer for sending to the agent
func FormatAnswer(questionID, answer string) string {
	return fmt.Sprintf("<ANSWER %s>\n%s\n</ANSWER>\n", questionID, answer)
}
```

---

#### 4. Update Agent Output Handler for Questions

**File**: `pkg/tui/model.go`
**Changes**: Detect and handle questions in agentOutputMsg

**Update Update() method**:
```go
case agentOutputMsg:
	// Check for question marker
	if question := ParseQuestion(msg.output, msg.itemID); question != nil {
		m.questionState = QuestionPending
		m.currentQuestion = question
		m.lastActivity = time.Now()
		return m, nil
	}

	// Parse activity event
	event := ParseAgentOutput(msg.output, msg.itemID)

	// Add log entry
	m.logs = append(m.logs, LogEntry{
		Timestamp: time.Now(),
		Message:   msg.output,
		ItemID:    msg.itemID,
	})
	m.lastActivity = time.Now()

	// Keep only last 100 logs
	if len(m.logs) > 100 {
		m.logs = m.logs[1:]
	}

	// Update activity tracking
	m.updateActivity(event)

	return m, nil
```

**Update KeyMsg handling**:
```go
case tea.KeyMsg:
	// If we're answering a question, handle input
	if m.questionState == QuestionAnswering {
		switch msg.String() {
		case "enter":
			// Submit answer
			answer := m.textinput.Value()
			if answer == "" && m.currentQuestion.Default != "" {
				answer = m.currentQuestion.Default
			}

			m.currentQuestion.Answer = answer
			m.questionHistory = append(m.questionHistory, *m.currentQuestion)

			// Send answer to agent via callback
			// This will be handled by a new message type

			m.questionState = QuestionNormal
			m.currentQuestion = nil
			m.textinput.Reset()
			return m, tea.Quit // Return to normal execution
		case "ctrl+c", "esc":
			// Cancel question
			m.questionState = QuestionNormal
			m.currentQuestion = nil
			m.textinput.Reset()
			return m, nil
		default:
			// Delegate to textinput
			var cmd tea.Cmd
			m.textinput, cmd = m.textinput.Update(msg)
			return m, cmd
		}
	}

	// Normal key handling
	switch msg.String() {
	// ... existing key handlers ...
	}
```

---

#### 5. Render Question Modal

**File**: `pkg/tui/model.go`
**Changes**: Add question modal rendering

**Update View()**:
```go
func (m Model) View() string {
	if m.quitting {
		return "\n  Goodbye!\n"
	}

	if m.debugMode {
		m.frameCount++
		return fmt.Sprintf("\n  Frame: %d\n", m.frameCount)
	}

	// Show question modal if active
	if m.questionState == QuestionPending || m.questionState == QuestionAnswering {
		return m.renderQuestionModal()
	}

	// Show help overlay if active
	if m.showHelp {
		return m.renderHelpOverlay()
	}

	var b strings.Builder

	// Header
	b.WriteString(m.renderHeader())
	b.WriteString("\n")

	// Main content area - split pane
	b.WriteString(m.renderSplitPane())

	// Footer
	b.WriteString("\n")
	b.WriteString(m.renderFooter())

	return b.String()
}
```

**Add renderQuestionModal()**:
```go
func (m Model) renderQuestionModal() string {
	if m.currentQuestion == nil {
		return ""
	}

	// Calculate modal dimensions
	modalWidth := 70
	if m.width < modalWidth {
		modalWidth = m.width - 4
	}

	modalHeight := 15
	if m.height < modalHeight {
		modalHeight = m.height - 4
	}

	// Build modal style
	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("cyan")).
		Padding(1, 2).
		Width(modalWidth).
		Height(modalHeight)

	// Build content
	var b strings.Builder

	// Title
	b.WriteString(headerStyle.Render("🤔 Agent Question"))
	b.WriteString("\n\n")

	// Question text
	b.WriteString(itemStyle.Render(m.currentQuestion.Text))
	b.WriteString("\n\n")

	// Question metadata
	if m.currentQuestion.Timeout > 0 {
		elapsed := int(time.Since(m.currentQuestion.AskedAt).Seconds())
		remaining := m.currentQuestion.Timeout - elapsed
		if remaining > 0 {
			timeoutText := fmt.Sprintf("⏱️  Timeout: %ds", remaining)
			b.WriteString(dimStyle.Render(timeoutText))
		} else {
			b.WriteString(errorStyle.Render("⏱️  Timeout exceeded!"))
		}
		b.WriteString("\n\n")
	}

	if m.currentQuestion.Default != "" {
		defaultText := fmt.Sprintf("Default: %s", m.currentQuestion.Default)
		b.WriteString(dimStyle.Render(defaultText))
		b.WriteString("\n\n")
	}

	// Input field (only when answering)
	if m.questionState == QuestionAnswering {
		b.WriteString(Cyan.Render("Your answer:"))
		b.WriteString("\n")
		b.WriteString(m.textinput.View())
		b.WriteString("\n\n")
	}

	// Instructions
	b.WriteString(dimStyle.Render("Press enter to submit, esc to cancel"))

	// Show question history if available
	if len(m.questionHistory) > 0 {
		b.WriteString("\n\n")
		b.WriteString(dimStyle.Render("Previous Q&A:"))
		b.WriteString("\n")

		for i, q := range m.questionHistory {
			if i >= 3 {
				break // Show last 3
			}
			historyText := fmt.Sprintf("  Q: %s\n  A: %s",
				truncateString(q.Text, 50), truncateString(q.Answer, 50))
			b.WriteString(dimStyle.Render(historyText))
			b.WriteString("\n")
		}
	}

	return modalStyle.Render(b.String())
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
```

---

#### 6. Implement Bidirectional Stdin Communication

**File**: `pkg/agent/runner.go`
**Changes**: Keep stdin open for writing answers

**Update Run() method** (lines 100-104):
```go
// Write prompt to stdin
if _, err := stdin.Write([]byte(prompt)); err != nil {
	return Result{}, fmt.Errorf("failed to write to stdin: %w", err)
}
// DON'T close stdin yet - we might need to send answers
// stdin.Close() will be called when we detect completion signal
```

**Add method to write answers**:
```go
// WriteAnswer writes an answer to the agent's stdin
func (r *Runner) WriteAnswer(answer string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.completed {
		return fmt.Errorf("agent already completed")
	}

	// This requires keeping stdin reference
	// We'll need to restructure to store stdin in Runner
	return nil
}
```

**Better approach**: Use a channel for answers and separate goroutine for stdin writing

**Refactored Runner struct**:
```go
type Runner struct {
	config       Config
	cancel       context.CancelFunc
	mu           sync.Mutex
	completed    bool
	answerChan   chan string
	stdin        io.WriteCloser
}
```

**Updated Run() method**:
```go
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
	r.stdin = stdin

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
			if _, err := stdin.Write([]byte(answer)); err != nil {
				log.Printf("Failed to write answer to stdin: %v", err)
				break
			}
		}
	}()

	// Write prompt to stdin
	if _, err := stdin.Write([]byte(prompt)); err != nil {
		return Result{}, fmt.Errorf("failed to write to stdin: %w", err)
	}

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
			stdin.Close()
			close(r.answerChan)
		}
	}

	// ... rest of method remains the same
}
```

**Add SendAnswer() method**:
```go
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
```

---

#### 7. Integrate Question Answering with Orchestrator

**File**: `pkg/orchestrator/orchestrator.go`
**Changes**: Add callback for handling question answers

**Update workflow.Options** (add field):
```go
type Options struct {
	// ... existing fields ...
	TuiRunner *tui.Runner
}
```

**File**: `pkg/workflow/phases.go`
**Changes**: Pass answer callback through to agent runner

**Add callback type**:
```go
// AnswerCallback is called when the agent asks a question
type AnswerCallback func(questionID, answer string) error
```

**Update runAgent()**:
```go
func runAgent(ctx context.Context, prompt string, opts Options) (agent.Result, error) {
	if opts.MockAgent {
		mock := &agent.MockRunner{
			Output: "Mock output\n<promise>COMPLETE</promise>",
		}
		return mock.Run(ctx, prompt, agent.RunOptions{
			Cwd:      opts.Root,
			DryRun:   opts.DryRun,
			OnStdout: opts.OnOutput,
		})
	}

	runner := agent.NewRunner(agent.Config{
		Command:          opts.Config.Agent.Command,
		Args:             opts.Config.Agent.Args,
		CompletionSignal: opts.Config.GetCompletionSignal(),
		TimeoutSeconds:   opts.Config.TimeoutSeconds,
		MaxIterations:    opts.Config.MaxIterations,
	})

	// Create a wrapper for stdout that detects questions
	onStdout := opts.OnOutput
	if onStdout == nil {
		onStdout = func(line string) {}
	}

	wrappedOnStdout := func(line string) {
		onStdout(line)

		// Check for question marker
		if question := tui.ParseQuestion(line, ""); question != nil {
			// Send question event to TUI
			if opts.OnEvent != nil {
				opts.OnEvent(tui.QuestionAsked(question))
			}
		}
	}

	return runner.Run(ctx, prompt, agent.RunOptions{
		Cwd:      opts.Root,
		DryRun:   opts.DryRun,
		OnStdout: wrappedOnStdout,
	})
}
```

**This approach has limitations** - better to use a channel for answers:

**Alternative**: Create a message type for submitting answers

**File**: `pkg/tui/model.go`
**Add new message type**:
```go
// questionAnswerMsg is sent when user answers a question
type questionAnswerMsg struct {
	questionID string
	answer     string
}
```

**Add constructor**:
```go
// QuestionAnswer creates a message for submitting an answer
func QuestionAnswer(questionID, answer string) tea.Cmd {
	return func() tea.Msg {
		return questionAnswerMsg{
			questionID: questionID,
			answer:     answer,
		}
	}
}
```

**Handle in Update()**:
```go
case questionAnswerMsg:
	// Forward answer to orchestrator/agent via callback
	// This requires storing a callback in the model
	return m, nil
```

---

#### 8. Add Question Parser Tests

**File**: `pkg/tui/question_parser_test.go` (NEW FILE)

```go
package tui

import (
	"testing"
)

func TestParseQuestion_Valid(t *testing.T) {
	output := `<QUESTION>
<META>{"id":"q1","type":"text"}</META>
What is the timeout?
</QUESTION>`

	question := ParseQuestion(output, "item-1")

	if question == nil {
		t.Fatal("Expected question to be parsed")
	}

	if question.ID != "q1" {
		t.Errorf("Expected ID 'q1', got '%s'", question.ID)
	}

	if question.Type != "text" {
		t.Errorf("Expected type 'text', got '%s'", question.Type)
	}

	if question.Text != "What is the timeout?" {
		t.Errorf("Expected text 'What is the timeout?', got '%s'", question.Text)
	}
}

func TestParseQuestion_NoMeta(t *testing.T) {
	output := `<QUESTION>
What is the timeout?
</QUESTION>`

	question := ParseQuestion(output, "item-1")

	if question == nil {
		t.Fatal("Expected question to be parsed")
	}

	if question.Type != "text" {
		t.Errorf("Expected default type 'text', got '%s'", question.Type)
	}
}

func TestParseQuestion_NoMarker(t *testing.T) {
	output := "Just regular output"

	question := ParseQuestion(output, "item-1")

	if question != nil {
		t.Error("Expected nil when no question marker")
	}
}

func TestFormatAnswer(t *testing.T) {
	answer := FormatAnswer("q1", "30 seconds")

	expected := "<ANSWER q1>\n30 seconds\n</ANSWER>\n"

	if answer != expected {
		t.Errorf("Expected '%s', got '%s'", expected, answer)
	}
}
```

---

### Verification

#### Automated Verification:
- [ ] Tests pass: `go test ./pkg/tui/... -v -run TestQuestion`
- [ ] Build succeeds: `go build ./cmd/wreckit`
- [ ] Agent runner tests pass: `go test ./pkg/agent/...`

#### Manual Verification:
1. Create a test agent that emits `<QUESTION>` marker
2. Run `wreckit --tui` and trigger the question
3. Verify modal appears with question text
4. Type answer and press enter
5. Verify answer is sent to agent and execution continues
6. Test cancel with esc key
7. Test default answer (press enter without typing)
8. Verify question history shows in modal

**Note**: Complete all automated verification, then pause for manual confirmation before proceeding to Phase 4.

---

## Phase 4: Polish and UX Refinement

### Overview
Add final polish including progress bars, enhanced keyboard shortcuts, better item selection, and improved visual design.

### Success Criteria
- [ ] Progress bar shows overall completion: `[████░░] 50% (5/10 items)`
- [ ] Arrow keys select items in items list
- [ ] Press 'enter' on selected item shows details modal
- [ ] Press 'i' to filter items by state (toggle through states)
- [ ] Color-coded status indicators in logs
- [ ] Improved responsive layout for terminals 40-80 columns wide
- [ ] Better error handling and display
- [ ] Performance optimizations for large logs/items

### Changes Required

#### 1. Add Progress Bar

**File**: `pkg/tui/model.go`
**Changes**: Calculate and display progress

**Add progress calculation method**:
```go
func (m Model) calculateProgress() (int, int) {
	total := len(m.items)
	if total == 0 {
		return 0, 0
	}

	completed := 0
	for _, item := range m.items {
		if item.State == "done" {
			completed++
		}
	}

	return completed, total
}

func (m Model) renderProgressBar() string {
	completed, total := m.calculateProgress()
	if total == 0 {
		return dimStyle.Render("Progress: No items")
	}

	percentage := (completed * 100) / total

	// Build bar
	barWidth := 20
	filled := (completed * barWidth) / total

	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)

	return fmt.Sprintf("Progress: [%s] %d%% (%d/%d items)",
		Green.Render(bar), percentage, completed, total)
}
```

**Update renderHeader()**:
```go
func (m Model) renderHeader() string {
	statusText := fmt.Sprintf(" Items: %d | Logs: %d | Last activity: %s ",
		len(m.items),
		len(m.logs),
		formatDuration(time.Since(m.lastActivity)),
	)

	progressText := m.renderProgressBar()

	return headerStyle.Render(statusText + "\n" + progressText)
}
```

---

#### 2. Add Item Selection and Details

**File**: `pkg/tui/model.go`
**Changes**: Add item selection and details modal

**Update KeyMsg handling**:
```go
case tea.KeyMsg:
	// Handle key input based on state
	if m.questionState == QuestionAnswering {
		// ... existing question handling ...
	}

	// Handle key input for item selection
	switch msg.String() {
	case "q", "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "l":
		m.showLogs = !m.showLogs
		return m, nil
	case "?":
		m.showHelp = !m.showHelp
		return m, nil
	case "up", "k":
		// Select previous item
		if m.selectedItemIndex > 0 {
			m.selectedItemIndex--
		}
		return m, nil
	case "down", "j":
		// Select next item
		if m.selectedItemIndex < len(m.items)-1 {
			m.selectedItemIndex++
		}
		return m, nil
	case "enter":
		// Show item details if selected
		if m.selectedItemIndex >= 0 && m.selectedItemIndex < len(m.items) {
			return m, nil // Could show details modal
		}
		return m, nil
	case "i":
		// Toggle item filter
		return m, nil // Could cycle through state filters
	// ... existing scroll handlers ...
	}
```

---

#### 3. Add Color-Coded Logs

**File**: `pkg/tui/model.go`
**Changes**: Colorize log entries based on content

**Add log colorization method**:
```go
func colorizeLog(message string) string {
	switch {
	case strings.Contains(strings.ToLower(message), "error"):
		return errorStyle.Render(message)
	case strings.Contains(strings.ToLower(message), "warning"):
		return Yellow.Render(message)
	case strings.Contains(strings.ToLower(message), "success"):
		return successStyle.Render(message)
	case strings.Contains(message, ">"):
		// Tool invocation
		return Cyan.Render(message)
	case strings.Contains(message, "<"):
		// Tool completion
		return Green.Render(message)
	default:
		return message
	}
}
```

**Update renderLogsContent()**:
```go
// Word-wrap long messages to fit pane width
message := colorizeLog(log.Message)
```

---

#### 4. Improved Responsive Layout

**File**: `pkg/tui/model.go`
**Changes**: Handle various terminal sizes better

**Update renderSplitPane()**:
```go
func (m Model) renderSplitPane() string {
	if m.width < 50 {
		// Very small terminal - single column
		return m.renderSingleColumn()
	}

	if m.width < 80 {
		// Medium terminal - stacked layout
		return m.renderStackedLayout()
	}

	// Large terminal - split pane
	return m.renderDualPane()
}
```

**Add new layout methods**:
```go
func (m Model) renderSingleColumn() string {
	// Show only items with basic status
	return m.renderItems()
}

func (m Model) renderStackedLayout() string {
	// Show items on top half, logs on bottom half
	itemsHeight := (m.height - 10) / 2
	logsHeight := m.height - 10 - itemsHeight

	// ... render each section with calculated heights
}
```

---

#### 5. Performance Optimizations

**File**: `pkg/tui/model.go`
**Changes**: Optimize for large datasets

**Add pagination to items**:
```go
func (m Model) renderItems() string {
	if len(m.items) == 0 {
		return dimStyle.Render("  No items yet...")
	}

	var b strings.Builder
	b.WriteString("  Items:\n\n")

	// Show only visible items based on selection
	start := m.selectedItemIndex - 5
	if start < 0 {
		start = 0
	}

	end := start + 11
	if end > len(m.items) {
		end = len(m.items)
	}

	if start > 0 {
		b.WriteString(dimStyle.Render("  ..."))
		b.WriteString("\n")
	}

	for i := start; i < end; i++ {
		item := m.items[i]
		// ... render item ...
	}

	if end < len(m.items) {
		b.WriteString(dimStyle.Render("  ..."))
		b.WriteString("\n")
	}

	return b.String()
}
```

**Limit viewport content**:
```go
func (m Model) renderLogsContent() string {
	// Only render visible portion of logs
	visibleLines := m.height - 10
	start := len(m.logs) - visibleLines
	if start < 0 {
		start = 0
	}

	// ... render only visible lines
}
```

---

### Verification

#### Automated Verification:
- [ ] Tests pass: `go test ./pkg/tui/... -v`
- [ ] Build succeeds: `go build ./cmd/wreckit`
- [ ] Benchmark performance: `go test ./pkg/tui/... -bench=. -benchmem`

#### Manual Verification:
1. Run with 100+ items, verify TUI remains responsive
2. Test on various terminal sizes (40x15, 80x24, 120x40, 200x60)
3. Navigate items with arrow keys
4. Verify progress bar updates as items complete
5. Verify color-coded logs are readable
6. Test all keyboard shortcuts listed in help

**Note**: Complete all automated verification, then pause for manual confirmation.

---

## Testing Strategy

### Unit Tests

**Existing Coverage**:
- `pkg/tui/model_test.go` - Model initialization, updates, state transitions
- 188 lines of tests

**New Tests Required**:
1. **Viewport Tests** (`model_test.go`):
   - Test viewport initialization on window resize
   - Test scroll commands (j/k, ctrl+u/d, g/G)
   - Test auto-scroll toggle behavior
   - Test viewport boundaries

2. **Activity Parser Tests** (`activity_parser_test.go`):
   - Test tool start detection
   - Test tool completion detection
   - Test thought categorization
   - Test activity lifecycle (start → complete/error)
   - Test max limits (maxThoughts, maxTools)

3. **Question Parser Tests** (`question_parser_test.go`):
   - Test valid question parsing
   - Test missing metadata handling
   - Test invalid/malformed questions
   - Test answer formatting
   - Test timeout calculation

4. **Layout Tests** (`layout_test.go`):
   - Test split pane layout calculation
   - Test small terminal fallback
   - Test stacked layout (medium terminals)
   - Test single column layout (tiny terminals)

5. **Integration Tests** (`integration_test.go`):
   - Test full message flow (agent output → activity → display)
   - Test question answer flow (parse → display → answer → send)
   - Test item selection and filtering
   - Test progress calculation

### Integration Tests

**End-to-End Scenarios**:

1. **Basic Workflow**:
   - Start TUI with 3 items in different states
   - Verify all items display correctly
   - Trigger agent output
   - Verify logs appear and scroll
   - Complete an item
   - Verify progress bar updates

2. **Interactive Question**:
   - Start agent that asks question
   - Verify modal appears
   - Submit answer
   - Verify agent resumes
   - Verify execution completes

3. **Large Dataset**:
   - Load 100 items
   - Verify pagination works
   - Verify scroll performance
   - Verify memory usage reasonable

4. **Terminal Resize**:
   - Start TUI at 80x24
   - Resize to 40x15
   - Verify fallback layout activates
   - Resize to 120x40
   - Verify split-pane returns

5. **Error Handling**:
   - Agent fails mid-execution
   - Verify error state displays
   - Agent times out
   - Verify timeout shown
   - Question timeout exceeded
   - Verify timeout countdown

### Manual Testing Steps

**Pre-Flight Checklist**:
1. [ ] Terminal is at least 80x24
2. [ ] Go 1.24.0 installed
3. [ ] All dependencies installed (`go mod download`)
4. [ ] No other TUI apps running (to avoid conflicts)

**Test Cases**:

1. **Basic Navigation**:
   - Run: `wreckit --tui`
   - Expected: Split pane displays with items on left, logs on right
   - Press 'j' repeatedly
   - Expected: Logs scroll down, auto-scroll indicator shows "manual"
   - Press 'G'
   - Expected: Jumps to bottom, indicator shows "auto"

2. **Help Screen**:
   - Press '?'
   - Expected: Help overlay shows keyboard shortcuts
   - Press any key
   - Expected: Help closes, returns to main view

3. **Story Progress**:
   - Run implementation phase
   - Expected: "Story: US-001 | Add validation (3/5)" displays below active item

4. **Agent Activity**:
   - Trigger agent that uses tools
   - Expected: Tool executions show with 🔄 while running
   - Wait for completion
   - Expected: Tools update to ✅ when complete
   - Expected: Assistant thoughts appear below tools

5. **Interactive Question** (if supported by agent):
   - Trigger agent that asks question
   - Expected: Modal appears with question text
   - Type answer and press enter
   - Expected: Modal closes, answer sent to agent
   - Expected: Agent resumes execution

6. **Item Selection**:
   - Press up/down arrows
   - Expected: Selection highlight moves through items
   - Press 'i' to filter
   - Expected: Items filter by state (if implemented)

7. **Progress Bar**:
   - Complete an item
   - Expected: Progress bar updates: `[████░░] 50% (5/10 items)`

8. **Terminal Resize**:
   - Resize terminal to 40x15
   - Expected: Layout switches to stacked/single-column
   - Resize back to 80x24
   - Expected: Split-pane layout returns

9. **Quit**:
   - Press 'q'
   - Expected: TUI exits cleanly with "Goodbye!" message

---

## Migration Notes

### Backwards Compatibility

**No Breaking Changes**:
- Existing TUI behavior preserved (toggle with 'l' still works)
- Message protocol unchanged (all existing messages still work)
- Agent runner interface unchanged (still uses subprocess)
- Orchestrator integration unchanged (still sends messages via TuiRunner)

**New Features Opt-In**:
- Questions require agent support (gracefully degrades)
- Activity tracking works with any agent output
- Split-pane layout activates on capable terminals

**Rollback Strategy**:
- Each phase independently testable
- Can revert individual phases if issues arise
- Feature flags available via model state

### Data Migration

**No Data Migration Required**:
- No schema changes to item.json or prd.json
- No new persistent state
- All new state is in-memory only

**Question History** (future enhancement):
- Currently stored in-memory during session
- Future: Could persist to `.wreckit/question_history.json`
- Not in scope for this implementation

### Configuration Changes

**No Config Changes Required**:
- Existing config.yml works without modification
- Agent config (command, args, timeout) unchanged

**Optional Future Config** (not in scope):
```yaml
tui:
  layout: split-pane | stacked | simple
  autoScroll: true
  maxLogs: 100
  maxThoughts: 10
  maxTools: 5
```

---

## References

### Research
- Research: `/Users/mhostetler/Source/MikeHostetler/wreckit_go/.wreckit/items/003-build-tui-for-command-line-interaction/research.md`

### TypeScript Implementation (for reference)
- TUI Layout: `/Users/mhostetler/Source/MikeHostetler/wreckit/src/tui/InkApp.tsx:1-300`
- Scroll Logic: `/Users/mhostetler/Source/MikeHostetler/wreckit/src/tui/InkApp.tsx:43-76`
- Activity Tracking: `/Users/mhostetler/Source/MikeHostetler/wreckit/src/tui/runner.ts:140-211`
- Dashboard State: `/Users/mhostetler/Source/MikeHostetler/wreckit/src/tui/dashboard.ts:1-100`

### Go Implementation Files
- TUI Model: `pkg/tui/model.go:1-381`
- TUI Runner: `pkg/tui/tui.go:1-156`
- TUI Tests: `pkg/tui/model_test.go:1-188`
- Orchestrator: `pkg/orchestrator/orchestrator.go:1-351`
- Agent Runner: `pkg/agent/runner.go:1-212`
- Workflow Phases: `pkg/workflow/phases.go:1-348`
- Models: `pkg/models/item.go:1-202`

### Key Dependencies
- Bubble Tea: https://github.com/charmbracelet/bubbletea
- Lipgloss: https://github.com/charmbracelet/lipgloss
- Bubbles: https://github.com/charmbracelet/bubbles
- Documentation: https://charm.sh/

### Question Protocol Specification
```
<QUESTION>
<META>{"id":"q1","type":"text","timeout":300,"default":"default_answer"}</META>
Question text here?
</QUESTION>
```

### Completion Signal (existing)
```
<promise>COMPLETE</promise>
```

---

## Appendix

### Bubble Tea Patterns Used

**Message-Based Updates**:
```go
// External system sends message
tuiRunner.Send(tui.AgentOutput(line, itemID))

// Model handles message
case agentOutputMsg:
    // Update state
    return m, nil
```

**Immutable State Updates**:
```go
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    // Never modify m directly, return new model
    newModel := m
    newModel.someField = newValue
    return newModel, nil
}
```

**Command Batching**:
```go
return tea.Batch(
    tea.SetWindowTitle("wreckit"),
    tickCmd(),
    textinput.Blink,
)
```

### Lipgloss Styling Patterns

**Composable Styles**:
```go
style := lipgloss.NewStyle().
    Bold(true).
    Foreground(lipgloss.Color("cyan")).
    Padding(1, 2).
    Width(80)

styledText := style.Render("content")
```

**Layout Composition**:
```go
// Horizontal join
joined := lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)

// Vertical join
joined := lipgloss.JoinVertical(lipgloss.Left, topPane, bottomPane)
```

### Performance Considerations

**Viewport Rendering**:
- Only render visible lines
- Use `GotoBottom()` for auto-scroll
- Limit content length (truncate very long logs)

**State Updates**:
- Minimize allocations in hot paths (agent output)
- Use fixed-size buffers where possible (max 100 logs, 10 thoughts)
- Avoid string concatenation in loops (use strings.Builder)

**Event Parsing**:
- Compile regex patterns once (package-level vars)
- Avoid re-compiling regex on each line
- Use simple string checks before regex (optimization)

### Known Limitations

1. **Terminal Compatibility**:
   - Requires ANSI color support
   - May not work on very old terminals (< 40 columns)
   - Windows Terminal support via Windows 10+ console

2. **Agent Limitations**:
   - Questions require agent support (not all agents will emit markers)
   - No timeout handling in agent subprocess (agent must manage its own timeout)
   - Bidirectional stdin requires agent to not exit immediately

3. **Performance**:
   - Large logs (> 1000 entries) may slow viewport scrolling
   - Many items (> 100) may slow item list rendering
   - Rapid agent output may flood TUI message queue

4. **Accessibility**:
   - No screen reader support (Bubble Tea limitation)
   - No high-contrast mode (uses fixed colors)
   - Keyboard-only (no mouse interaction)
