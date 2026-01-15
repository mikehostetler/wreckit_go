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
	functionCallPattern = regexp.MustCompile(`^\w+\(.*\)\s*`)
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
