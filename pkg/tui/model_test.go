package tui

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func TestModelInit(t *testing.T) {
	model := NewModel()
	if model.quitting {
		t.Error("New model should not be quitting")
	}
	if model.showLogs {
		t.Error("New model should not show logs by default")
	}
	if len(model.items) != 0 {
		t.Error("New model should have no items")
	}
}

func TestModelUpdate_KeyMsg(t *testing.T) {
	model := NewModel()

	// Test 'q' key
	newModel, cmd := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if newModel.(Model).quitting {
		// Should quit
	}
	if cmd == nil {
		t.Error("Quit command should be returned")
	}

	// Test 'l' key toggles logs
	model2 := NewModel()
	newModel2, _ := model2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'l'}})
	if !newModel2.(Model).showLogs {
		t.Error("Logs should be shown after 'l' key")
	}
}

func TestModelUpdate_AddItemMsg(t *testing.T) {
	model := NewModel()

	item := ItemStatus{
		ID:    "test-id",
		Title: "Test Item",
		State: "idea",
	}

	newModel, _ := model.Update(addItemMsg(item))

	modelTyped := newModel.(Model)
	if len(modelTyped.items) != 1 {
		t.Errorf("Expected 1 item, got %d", len(modelTyped.items))
	}

	if modelTyped.items[0].ID != "test-id" {
		t.Error("Item ID not set correctly")
	}
}

func TestModelUpdate_UpdateItemMsg(t *testing.T) {
	model := NewModel()

	// Add initial item
	item := ItemStatus{
		ID:    "test-id",
		Title: "Test Item",
		State: "idea",
	}
	var m tea.Model = model
	m, _ = m.Update(addItemMsg(item))

	// Update item
	updatedItem := ItemStatus{
		ID:    "test-id",
		Title: "Updated Title",
		State: "done",
	}
	newModel, _ := m.Update(updateItemMsg(updatedItem))

	modelTyped := newModel.(Model)
	if len(modelTyped.items) != 1 {
		t.Errorf("Expected 1 item, got %d", len(modelTyped.items))
	}

	if modelTyped.items[0].Title != "Updated Title" {
		t.Error("Item title not updated")
	}

	if modelTyped.items[0].State != "done" {
		t.Error("Item state not updated")
	}
}

func TestModelUpdate_AgentOutputMsg(t *testing.T) {
	model := NewModel()

	msg := agentOutputMsg{
		output: "test output",
		itemID: "item-1",
	}

	newModel, _ := model.Update(msg)

	logs := newModel.(Model).logs
	if len(logs) != 1 {
		t.Errorf("Expected 1 log entry, got %d", len(logs))
	}

	if logs[0].Message != "test output" {
		t.Error("Log message not set correctly")
	}

	if logs[0].ItemID != "item-1" {
		t.Error("Log item ID not set correctly")
	}
}

func TestModelUpdate_TickMsg(t *testing.T) {
	model := NewModel()
	initialFrameCount := model.frameCount

	newModel, _ := model.Update(tickMsg(time.Now()))
	modelTyped := newModel.(Model)

	if modelTyped.frameCount != initialFrameCount+1 {
		t.Error("Frame count not incremented")
	}
}

func TestGetStateIcon(t *testing.T) {
	tests := []struct {
		state string
		want  string
	}{
		{"idea", "💡"},
		{"researched", "🔍"},
		{"planned", "📋"},
		{"implementing", "🔧"},
		{"in_pr", "🔀"},
		{"done", "✅"},
		{"unknown", "❓"},
	}

	for _, tt := range tests {
		t.Run(tt.state, func(t *testing.T) {
			if got := getStateIcon(tt.state); got != tt.want {
				t.Errorf("getStateIcon(%q) = %v, want %v", tt.state, got, tt.want)
			}
		})
	}
}

func TestNewRunner(t *testing.T) {
	opts := Options{
		NoTui: true,
	}

	runner := NewRunner(opts)

	if runner == nil {
		t.Error("Expected non-nil runner")
	}

	if runner.options.NoTui != true {
		t.Error("Runner options not set correctly")
	}
}

func TestRunner_IsNoTui(t *testing.T) {
	t.Run("NoTui true", func(t *testing.T) {
		runner := NewRunner(Options{NoTui: true})
		if !runner.IsNoTui() {
			t.Error("Expected IsNoTui to return true")
		}
	})

	t.Run("NoTui false", func(t *testing.T) {
		runner := NewRunner(Options{NoTui: false})
		if runner.IsNoTui() {
			t.Error("Expected IsNoTui to return false")
		}
	})
}
