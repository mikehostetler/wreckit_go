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

	if event.ItemID != "item-1" {
		t.Errorf("Expected ItemID 'item-1', got '%s'", event.ItemID)
	}
}

func TestParseAgentOutput_ToolComplete(t *testing.T) {
	line := "<Read> returned: success"
	event := ParseAgentOutput(line, "item-1")

	if event.Type != "tool_complete" {
		t.Errorf("Expected type 'tool_complete', got '%s'", event.Type)
	}

	if event.ToolName != "Read" {
		t.Errorf("Expected tool 'Read', got '%s'", event.ToolName)
	}
}

func TestParseAgentOutput_ToolError(t *testing.T) {
	line := "Error in Write: permission denied"
	event := ParseAgentOutput(line, "item-1")

	if event.Type != "tool_error" {
		t.Errorf("Expected type 'tool_error', got '%s'", event.Type)
	}

	if event.ToolName != "Write" {
		t.Errorf("Expected tool 'Write', got '%s'", event.ToolName)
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

	if event.ToolName != "" {
		t.Errorf("Expected empty tool name for thought, got '%s'", event.ToolName)
	}
}

func TestIsToolLine(t *testing.T) {
	tests := []struct {
		name string
		line string
		want bool
	}{
		{"tool start", "> Read(file)", true},
		{"tool complete", "<Read> returned:", true},
		{"function call", "WriteFile(path, content)", true},
		{"thought", "I need to do something", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsToolLine(tt.line); got != tt.want {
				t.Errorf("IsToolLine() = %v, want %v", got, tt.want)
			}
		})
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
	if activity == nil {
		t.Fatal("Expected activity to be created")
	}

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

func TestUpdateActivity_MaxTools(t *testing.T) {
	model := NewModel()
	model.maxTools = 3 // Set low limit for testing

	// Add more tools than maxTools
	for i := 0; i < 5; i++ {
		event := &ActivityEvent{
			Type:      "tool_start",
			ItemID:    "item-1",
			ToolName:  "Tool",
			Timestamp: time.Now(),
		}
		model.updateActivity(event)
	}

	activity := model.activity["item-1"]
	if len(activity.Tools) != model.maxTools {
		t.Errorf("Expected %d tools (max limit), got %d", model.maxTools, len(activity.Tools))
	}
}

func TestUpdateActivity_MaxThoughts(t *testing.T) {
	model := NewModel()
	model.maxThoughts = 3 // Set low limit for testing

	// Add more thoughts than maxThoughts
	for i := 0; i < 5; i++ {
		event := &ActivityEvent{
			Type:      "thought",
			ItemID:    "item-1",
			Content:   "A thought",
			Timestamp: time.Now(),
		}
		model.updateActivity(event)
	}

	activity := model.activity["item-1"]
	if len(activity.Thoughts) != model.maxThoughts {
		t.Errorf("Expected %d thoughts (max limit), got %d", model.maxThoughts, len(activity.Thoughts))
	}
}
