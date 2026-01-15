package sdk

import (
	"encoding/json"
	"testing"

	"github.com/connerohnesorge/claude-agent-sdk-go/pkg/claude"
	"github.com/mikehostetler/wreckit_go/pkg/models"
	"github.com/mikehostetler/wreckit_go/pkg/tui"
)

func TestFormatQuestionForTUI(t *testing.T) {
	tests := []struct {
		name     string
		event    *QuestionEvent
		contains []string // substrings that should be in output
	}{
		{
			name: "basic question",
			event: &QuestionEvent{
				ID:           "q-123",
				QuestionText: "What is your name?",
				Type:         "text",
			},
			contains: []string{"<QUESTION>", "</QUESTION>", "What is your name?", `<META>`, `"id":"q-123"`, `"type":"text"`},
		},
		{
			name: "question with timeout",
			event: &QuestionEvent{
				ID:           "q-456",
				QuestionText: "Continue?",
				Type:         "confirm",
				Timeout:      30,
			},
			contains: []string{`"timeout":30`, "Continue?", "q-456"},
		},
		{
			name: "question with empty ID",
			event: &QuestionEvent{
				QuestionText: "Test question",
				Type:         "text",
			},
			contains: []string{"<QUESTION>", "Test question"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatQuestionForTUI(tt.event)

			for _, substr := range tt.contains {
				if !contains(result, substr) {
					t.Errorf("FormatQuestionForTUI() result does not contain %q\nGot: %s", substr, result)
				}
			}

			// Verify it can be parsed by TUI parser
			question := tui.ParseQuestion(result, "test-item")
			if question == nil {
				t.Errorf("TUI parser failed to parse formatted question")
			} else {
				if tt.event.ID != "" && question.ID != tt.event.ID {
					t.Errorf("Question ID mismatch: got %s, want %s", question.ID, tt.event.ID)
				}
				if question.Text != tt.event.QuestionText {
					t.Errorf("Question text mismatch: got %s, want %s", question.Text, tt.event.QuestionText)
				}
			}
		})
	}
}

func TestParseAnswerFromTUI(t *testing.T) {
	answerID := "q-123"
	answerText := "My answer"

	result := ParseAnswerFromTUI(answerID, answerText)

	expectedContains := []string{
		"<ANSWER q-123>",
		"My answer",
		"</ANSWER>",
	}

	for _, substr := range expectedContains {
		if !contains(result, substr) {
			t.Errorf("ParseAnswerFromTUI() result does not contain %q\nGot: %s", substr, result)
		}
	}
}

func TestHandleToolUseMessage_AskUserQuestion(t *testing.T) {
	// Create a mock tool use content block for AskUserQuestion
	questions := []map[string]interface{}{
		{
			"question": "What is your favorite color?",
			"type":     "text",
		},
	}
	questionsJSON, _ := json.Marshal(questions)

	inputMap := map[string]interface{}{
		"id":       "q-test-123",
		"type":     "text",
		"timeout":  60.0,
		"questions": json.RawMessage(questionsJSON),
	}
	inputJSON, _ := json.Marshal(inputMap)

	// Create a real client with test config
	config := &models.AgentConfig{
		APIKey:   "test-key",
		Model:    "claude-sonnet-4-5",
		MaxTurns: 10,
	}
	client, _ := NewClient(config)

	event, err := client.handleToolUseMessage(&claude.ToolUseContentBlock{
		Name:  "AskUserQuestion",
		Input: claude.JSONValue(inputJSON),
	})

	if err != nil {
		t.Fatalf("handleToolUseMessage() failed: %v", err)
	}

	if event.ToolName != "AskUserQuestion" {
		t.Errorf("ToolName = %s, want AskUserQuestion", event.ToolName)
	}

	question, ok := event.Input["question"].(*QuestionEvent)
	if !ok {
		t.Fatal("Question event not found in tool input")
	}

	if question.ID != "q-test-123" {
		t.Errorf("Question ID = %s, want q-test-123", question.ID)
	}

	if question.QuestionText != "What is your favorite color?" {
		t.Errorf("Question text = %s, want 'What is your favorite color?'", question.QuestionText)
	}

	if question.Type != "text" {
		t.Errorf("Question type = %s, want text", question.Type)
	}

	if question.Timeout != 60 {
		t.Errorf("Question timeout = %d, want 60", question.Timeout)
	}
}

func TestHandleToolUseMessage_OtherTool(t *testing.T) {
	config := &models.AgentConfig{
		APIKey:   "test-key",
		Model:    "claude-sonnet-4-5",
		MaxTurns: 10,
	}
	client, _ := NewClient(config)

	event, err := client.handleToolUseMessage(&claude.ToolUseContentBlock{
		Name:  "Bash",
		Input: []byte(`{"command":"ls"}`),
	})

	if err != nil {
		t.Fatalf("handleToolUseMessage() failed: %v", err)
	}

	if event.ToolName != "Bash" {
		t.Errorf("ToolName = %s, want Bash", event.ToolName)
	}

	// Should not have question for non-AskUserQuestion tools
	if _, ok := event.Input["question"]; ok {
		t.Error("Unexpected question event for non-AskUserQuestion tool")
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
