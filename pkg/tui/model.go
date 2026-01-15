package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/lipgloss"
)

// Model represents the TUI state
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
	autoScroll     bool
	showHelp       bool
	selectedItemIndex int

	// Phase 2: Activity tracking
	activity       map[string]*AgentActivity // keyed by itemID
	maxThoughts    int
	maxTools       int

	// Phase 3: Question handling
	questionState   QuestionState
	currentQuestion *Question
	questionHistory []Question
	textinput       textinput.Model
}

// ItemStatus represents the status of a workflow item
type ItemStatus struct {
	ID          string
	Title       string
	State       string
	CurrentPhase string
	Error       string
}

// LogEntry represents a log line with timestamp
type LogEntry struct {
	Timestamp time.Time
	Message   string
	ItemID    string
}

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

// QuestionState represents the state of question handling
type QuestionState int

const (
	QuestionNormal QuestionState = iota
	QuestionPending
	QuestionAnswering
)

// Question represents a question from the agent
type Question struct {
	ID       string
	Type     string
	Text     string
	Timeout  int    // seconds
	Default  string
	Answer   string
	AskedAt  time.Time
}


// tickMsg is sent on each interval
type tickMsg time.Time

// agentOutputMsg is sent when agent produces output
type agentOutputMsg struct {
	output string
	itemID string
}

// phaseCompleteMsg is sent when a phase completes
type phaseCompleteMsg struct {
	itemID  string
	phase   string
	success bool
	item    ItemStatus
}

// storyProgressMsg is sent during implementation story progress
type storyProgressMsg struct {
	itemID     string
	storyID    string
	iteration  int
	maxStories int
}

// NewModel creates a new TUI model
func NewModel() Model {
	vp := viewport.New(0, 0)
	vp.GotoBottom()

	ti := textinput.New()
	ti.Placeholder = "Type your answer..."
	ti.Focus()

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
		viewport:           vp,
		autoScroll:         true,
		showHelp:           false,
		selectedItemIndex:  -1,

		// Phase 2 defaults
		activity:     make(map[string]*AgentActivity),
		maxThoughts:  10,
		maxTools:     5,

		// Phase 3 defaults
		questionState:    QuestionNormal,
		questionHistory:  []Question{},
		textinput:        ti,
	}
}

// Init initializes the TUI
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		tea.SetWindowTitle("wreckit"),
		tickCmd(),
		textinput.Blink,
	)
}

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Handle question answering
		if m.questionState == QuestionPending {
			// First keypress transitions to answering state
			m.questionState = QuestionAnswering
			return m, nil
		}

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

				// Send answer via callback (to be implemented)
				// For now, just clear the question state
				m.questionState = QuestionNormal
				m.currentQuestion = nil
				m.textinput.Reset()

				return m, nil
			case "ctrl+c", "esc":
				// Cancel question
				m.questionState = QuestionNormal
				m.currentQuestion = nil
				m.textinput.Reset()
				return m, nil
			default:
				// Delegate to textinput for answering
				var cmd tea.Cmd
				m.textinput, cmd = m.textinput.Update(msg)
				return m, cmd
			}
		}

		// Close help on any key
		if m.showHelp {
			m.showHelp = false
			return m, nil
		}

		switch msg.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		case "l":
			m.showLogs = !m.showLogs
			return m, nil
		case "?":
			m.showHelp = true
			return m, nil
		case "ctrl+j", "ctrl+down":
			// Move selection down (with ctrl to distinguish from scroll)
			if m.selectedItemIndex < len(m.items)-1 {
				m.selectedItemIndex++
			}
			return m, nil
		case "ctrl+k", "ctrl+up":
			// Move selection up
			if m.selectedItemIndex > 0 {
				m.selectedItemIndex--
			} else if m.selectedItemIndex == -1 && len(m.items) > 0 {
				m.selectedItemIndex = 0
			}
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

	case tickMsg:
		m.frameCount++
		return m, tickCmd()

	case agentOutputMsg:
		// Check for question marker first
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

		// Auto-scroll to bottom if enabled
		if m.autoScroll {
			m.viewport.GotoBottom()
		}
		return m, nil

	case phaseCompleteMsg:
		// Update item status
		for i, item := range m.items {
			if item.ID == msg.itemID {
				m.items[i] = msg.item
				break
			}
		}
		m.lastActivity = time.Now()
		return m, nil

	case storyProgressMsg:
		m.currentItemID = msg.itemID
		m.currentStory = msg.storyID
		m.iterations = msg.iteration
		m.lastActivity = time.Now()
		return m, nil

	case addItemMsg:
		// Add new item
		m.items = append(m.items, ItemStatus(msg))
		m.lastActivity = time.Now()
		return m, nil

	case updateItemMsg:
		// Update existing item
		for i, item := range m.items {
			if item.ID == msg.ID {
				m.items[i] = ItemStatus(msg)
				break
			}
		}
		m.lastActivity = time.Now()
		return m, nil

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Update viewport size
		headerHeight := 6
		footerHeight := 3
		viewportHeight := m.height - headerHeight - footerHeight
		viewportWidth := (m.width * 60) / 100 // 60% width
		if viewportWidth < 20 {
			viewportWidth = 20
		}

		m.viewport = viewport.New(viewportWidth, viewportHeight)
		m.viewport.GotoBottom()
		return m, nil
	}

	return m, nil
}

// updateActivity updates the activity tracking based on events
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


// View renders the TUI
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

	// Main content area - split pane or simple layout
	if m.width >= 80 && m.height >= 24 && !m.showLogs {
		b.WriteString(m.renderSplitPane())
	} else {
		// Fallback to simple layout
		if m.showLogs {
			b.WriteString(m.renderLogs())
		} else {
			b.WriteString(m.renderItems())
		}
	}

	// Footer
	b.WriteString("\n")
	b.WriteString(m.renderFooter())

	return b.String()
}

// Styles
var (
	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("cyan"))

	itemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("white"))

	activeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("yellow"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("red"))

	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("green"))

	dimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("242"))

	footerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("242"))
)

func (m Model) renderHeader() string {
	var b strings.Builder

	// Status line
	statusText := fmt.Sprintf(" Items: %d | Logs: %d | Last activity: %s ",
		len(m.items),
		len(m.logs),
		formatDuration(time.Since(m.lastActivity)),
	)
	b.WriteString(headerStyle.Render(statusText))
	b.WriteString("\n")

	// Progress bar
	b.WriteString(m.renderProgressBar())

	return b.String()
}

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

	return fmt.Sprintf("Progress: [%s] %d%% (%d/%d items)\n",
		Green.Render(bar), percentage, completed, total)
}


func (m Model) renderItems() string {
	if len(m.items) == 0 {
		return dimStyle.Render("  No items yet...")
	}

	var b strings.Builder
	b.WriteString("  Items:\n\n")

	// Paginate items: show selected ± 5
	start := 0
	end := len(m.items)

	if m.selectedItemIndex >= 0 {
		// Show window around selection
		start = m.selectedItemIndex - 5
		if start < 0 {
			start = 0
		}

		end = m.selectedItemIndex + 6
		if end > len(m.items) {
			end = len(m.items)
		}
	}

	if start > 0 {
		b.WriteString(dimStyle.Render("  ..."))
		b.WriteString("\n")
	}

	for i := start; i < end; i++ {
		item := m.items[i]

		// Selection indicator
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
		} else if i == m.selectedItemIndex {
			line = Cyan.Render(line)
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
			if item.ID == m.currentItemID && m.currentStory != "" && m.iterations > 0 {
				storyText := fmt.Sprintf("      → Story: %s (iteration %d)",
					m.currentStory, m.iterations)
				b.WriteString(Cyan.Render(storyText))
				b.WriteString("\n")
			}
		}
	}

	if end < len(m.items) {
		b.WriteString(dimStyle.Render("  ..."))
		b.WriteString("\n")
	}

	return b.String()
}


func (m Model) renderLogs() string {
	if len(m.logs) == 0 {
		return dimStyle.Render("  No logs yet...")
	}

	var b strings.Builder
	b.WriteString("  Logs (press 'l' to toggle):\n\n")

	// Show last logs that fit in screen
	maxLogs := m.height - 10
	if maxLogs < 5 {
		maxLogs = 5
	}

	start := len(m.logs) - maxLogs
	if start < 0 {
		start = 0
	}

	for i := start; i < len(m.logs); i++ {
		log := m.logs[i]
		timestamp := log.Timestamp.Format("15:04:05")
		prefix := dimStyle.Render(fmt.Sprintf("  [%s]", timestamp))

		if log.ItemID != "" {
			prefix += dimStyle.Render(fmt.Sprintf(" [%s]", log.ItemID))
		}

		// Truncate long messages
		message := log.Message
		if len(message) > 80 {
			message = message[:77] + "..."
		}

		b.WriteString(fmt.Sprintf("%s %s\n", prefix, message))
	}

	return b.String()
}

func (m Model) renderFooter() string {
	scrollStatus := "auto"
	if !m.autoScroll {
		scrollStatus = "manual"
	}

	helpText := fmt.Sprintf("  q: quit • l: toggle logs • ?: help • scroll: %s", scrollStatus)
	return footerStyle.Render(helpText)
}

func (m Model) renderSplitPane() string {
	itemsWidth := (m.width * 40) / 100
	logsWidth := (m.width * 60) / 100

	// Render items pane
	itemsPane := m.renderItemsPane(itemsWidth)

	// Render logs pane with viewport
	logsPane := m.renderLogsPane(logsWidth)

	// Join panes with vertical separator
	separator := lipgloss.NewStyle().Foreground(lipgloss.Color("242")).Render("│")
	return lipgloss.JoinHorizontal(lipgloss.Top, itemsPane, separator, logsPane)
}

func (m Model) renderItemsPane(width int) string {
	style := lipgloss.NewStyle().Width(width).Height(m.height - 10)
	content := m.renderItems()
	return style.Render(content)
}

func (m Model) renderLogsPane(width int) string {
	style := lipgloss.NewStyle().Width(width).Height(m.height - 10)

	// Combine logs and activity
	content := m.renderLogsContent()
	activityContent := m.renderActivityContent()

	// Show logs on top, activity on bottom
	if activityContent != "" {
		content = content + "\n\n" + activityContent
	}

	m.viewport.SetContent(content)
	return style.Render(m.viewport.View())
}


func (m Model) renderLogsContent() string {
	if len(m.logs) == 0 {
		return dimStyle.Render("  No logs yet...")
	}

	var b strings.Builder
	b.WriteString("  Agent Output:\n\n")

	for _, log := range m.logs {
		timestamp := log.Timestamp.Format("15:04:05")
		prefix := dimStyle.Render(fmt.Sprintf("  [%s]", timestamp))

		if log.ItemID != "" {
			prefix += dimStyle.Render(fmt.Sprintf(" [%s]", log.ItemID))
		}

		// Colorize the message
		message := m.colorizeLog(log.Message)

		// Word-wrap long messages to fit pane width
		maxWidth := (m.width * 60) / 100 - 20
		if len(message) > maxWidth && maxWidth > 20 {
			// Simple word wrap (note: color codes might break wrapping)
			plainMessage := log.Message
			for len(plainMessage) > maxWidth {
				b.WriteString(fmt.Sprintf("%s %s\n", prefix, m.colorizeLog(plainMessage[:maxWidth])))
				plainMessage = "  " + plainMessage[maxWidth:]
			}
			b.WriteString(fmt.Sprintf("%s %s\n", prefix, m.colorizeLog(plainMessage)))
		} else {
			b.WriteString(fmt.Sprintf("%s %s\n", prefix, message))
		}
	}

	return b.String()
}

func (m Model) colorizeLog(message string) string {
	messageLower := strings.ToLower(message)

	switch {
	case strings.Contains(messageLower, "error"):
		return errorStyle.Render(message)
	case strings.Contains(messageLower, "warning"):
		return Yellow.Render(message)
	case strings.Contains(messageLower, "success"):
		return successStyle.Render(message)
	case strings.HasPrefix(message, ">"):
		// Tool invocation
		return Cyan.Render(message)
	case strings.HasPrefix(message, "<"):
		// Tool completion
		return Green.Render(message)
	default:
		return message
	}
}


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

func (m Model) renderHelpOverlay() string {
	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("cyan")).
		Padding(1, 2).
		Width(60)

	content := `Keyboard Shortcuts:

  q             Quit
  l             Toggle between items/logs (small terminals)
  ?             Show/hide this help
  j / ↓         Scroll down one line
  k / ↑         Scroll up one line
  ctrl+j / ctrl+↓  Select next item
  ctrl+k / ctrl+↑  Select previous item
  ctrl+d        Scroll down half page
  ctrl+u        Scroll up half page
  g             Go to top of logs
  G             Go to bottom of logs (enable auto-scroll)

Press any key to close
`

	return style.Render(content)
}

// renderQuestionModal renders the question modal overlay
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

	// Input field (show when answering)
	if m.questionState == QuestionPending {
		// Transition to answering state
		// This will happen on next render
		b.WriteString(Cyan.Render("Your answer:"))
		b.WriteString("\n")
		b.WriteString(m.textinput.View())
		b.WriteString("\n\n")
	} else if m.questionState == QuestionAnswering {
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

		start := len(m.questionHistory) - 3
		if start < 0 {
			start = 0
		}

		for i := start; i < len(m.questionHistory); i++ {
			q := m.questionHistory[i]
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


func getStateIcon(state string) string {
	switch state {
	case "idea":
		return "💡"
	case "researched":
		return "🔍"
	case "planned":
		return "📋"
	case "implementing":
		return "🔧"
	case "in_pr":
		return "🔀"
	case "done":
		return "✅"
	default:
		return "❓"
	}
}

func formatDuration(d time.Duration) string {
	if d < time.Second {
		return "just now"
	}
	if d < time.Minute {
		return fmt.Sprintf("%ds ago", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	}
	return fmt.Sprintf("%dh ago", int(d.Hours()))
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// Messages for updating the model from outside

// AgentOutput sends agent output to the TUI
func AgentOutput(output, itemID string) tea.Msg {
	return agentOutputMsg{output: output, itemID: itemID}
}

// PhaseComplete notifies that a phase completed
func PhaseComplete(itemID, phase string, success bool, item ItemStatus) tea.Msg {
	return phaseCompleteMsg{itemID: itemID, phase: phase, success: success, item: item}
}

// StoryProgress notifies story implementation progress
func StoryProgress(itemID, storyID string, iteration, maxStories int) tea.Msg {
	return storyProgressMsg{itemID: itemID, storyID: storyID, iteration: iteration, maxStories: maxStories}
}

// AddItem adds an item to the TUI
func AddItem(item ItemStatus) tea.Cmd {
	return func() tea.Msg {
		return addItemMsg(item)
	}
}

type addItemMsg ItemStatus

// UpdateItem updates an item in the TUI
func UpdateItem(item ItemStatus) tea.Cmd {
	return func() tea.Msg {
		return updateItemMsg(item)
	}
}

type updateItemMsg ItemStatus
