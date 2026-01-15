package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbletea"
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
	return Model{
		items:        []ItemStatus{},
		logs:         []LogEntry{},
		showLogs:     false,
		iterations:   0,
		quitting:     false,
		debugMode:    false,
		frameCount:   0,
		lastActivity: time.Now(),
	}
}

// Init initializes the TUI
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		tea.SetWindowTitle("wreckit"),
		tickCmd(),
	)
}

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		case "l":
			m.showLogs = !m.showLogs
			return m, nil
		}

	case tickMsg:
		m.frameCount++
		return m, tickCmd()

	case agentOutputMsg:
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
		return m, nil
	}

	return m, nil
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

	var b strings.Builder

	// Header
	b.WriteString(m.renderHeader())
	b.WriteString("\n")

	// Items grid or logs
	if m.showLogs {
		b.WriteString(m.renderLogs())
	} else {
		b.WriteString(m.renderItems())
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
	statusText := fmt.Sprintf(" Items: %d | Logs: %d | Last activity: %s ",
		len(m.items),
		len(m.logs),
		formatDuration(time.Since(m.lastActivity)),
	)
	return headerStyle.Render(statusText)
}

func (m Model) renderItems() string {
	if len(m.items) == 0 {
		return dimStyle.Render("  No items yet...")
	}

	var b strings.Builder
	b.WriteString("  Items:\n\n")

	for _, item := range m.items {
		icon := getStateIcon(item.State)
		line := fmt.Sprintf("    %s [%s] %s", icon, item.ID, item.Title)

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
		}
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
	helpText := "  q: quit • l: toggle logs"
	return footerStyle.Render(helpText)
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
