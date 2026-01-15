package tui

import (
	"strings"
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

func TestParseQuestion_WithTimeout(t *testing.T) {
	output := `<QUESTION>
<META>{"id":"q2","type":"text","timeout":300,"default":"30s"}</META>
What is the timeout duration?
</QUESTION>`

	question := ParseQuestion(output, "item-1")

	if question == nil {
		t.Fatal("Expected question to be parsed")
	}

	if question.Timeout != 300 {
		t.Errorf("Expected timeout 300, got %d", question.Timeout)
	}

	if question.Default != "30s" {
		t.Errorf("Expected default '30s', got '%s'", question.Default)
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

	// Should have generated ID
	if question.ID == "" {
		t.Error("Expected generated ID, got empty string")
	}

	// Should default to "text" type
	if question.Type != "text" {
		t.Errorf("Expected default type 'text', got '%s'", question.Type)
	}

	if question.Text != "What is the timeout?" {
		t.Errorf("Expected text 'What is the timeout?', got '%s'", question.Text)
	}
}

func TestParseQuestion_NoMarker(t *testing.T) {
	output := "Just regular output"

	question := ParseQuestion(output, "item-1")

	if question != nil {
		t.Error("Expected nil when no question marker")
	}
}

func TestParseQuestion_PartialQuestion(t *testing.T) {
	// Missing end tag
	output := `<QUESTION>
<META>{"id":"q1","type":"text"}</META>
What is the timeout?
`

	question := ParseQuestion(output, "item-1")

	if question != nil {
		t.Error("Expected nil for partial question without end tag")
	}
}

func TestParseQuestion_MultiLineText(t *testing.T) {
	output := `<QUESTION>
<META>{"id":"q1","type":"text"}</META>
What is the timeout duration?
Please provide a value in seconds.
</QUESTION>`

	question := ParseQuestion(output, "item-1")

	if question == nil {
		t.Fatal("Expected question to be parsed")
	}

	expectedText := "What is the timeout duration?\nPlease provide a value in seconds."
	if question.Text != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, question.Text)
	}
}

func TestFormatAnswer(t *testing.T) {
	answer := FormatAnswer("q1", "30 seconds")

	expected := "<ANSWER q1>\n30 seconds\n</ANSWER>\n"

	if answer != expected {
		t.Errorf("Expected '%s', got '%s'", expected, answer)
	}
}

func TestFormatAnswer_MultiLine(t *testing.T) {
	answer := FormatAnswer("q1", "Line 1\nLine 2\nLine 3")

	expected := "<ANSWER q1>\nLine 1\nLine 2\nLine 3\n</ANSWER>\n"

	if answer != expected {
		t.Errorf("Expected '%s', got '%s'", expected, answer)
	}
}

func TestIsQuestionLine(t *testing.T) {
	tests := []struct {
		name     string
		line     string
		expected bool
	}{
		{
			name:     "question start",
			line:     "<QUESTION>",
			expected: true,
		},
		{
			name:     "question with content",
			line:     "<QUESTION>\n<META>{...}</META>\nText?\n</QUESTION>",
			expected: true,
		},
		{
			name:     "regular output",
			line:     "Processing file...",
			expected: false,
		},
		{
			name:     "tool execution",
			line:     "> Read(file_path)",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsQuestionLine(tt.line)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestGenerateQuestionID(t *testing.T) {
	// Generate multiple IDs and verify they're unique
	ids := make(map[string]bool)
	for i := 0; i < 100; i++ {
		id := generateQuestionID()
		if ids[id] {
			t.Errorf("Duplicate ID generated: %s", id)
		}
		ids[id] = true

		if !strings.HasPrefix(id, "q-") {
			t.Errorf("Expected ID to start with 'q-', got '%s'", id)
		}
	}

	// Verify we generated 100 unique IDs
	if len(ids) != 100 {
		t.Errorf("Expected 100 unique IDs, got %d", len(ids))
	}
}

func TestParseQuestion_InvalidMeta(t *testing.T) {
	output := `<QUESTION>
<META>invalid json</META>
What is the timeout?
</QUESTION>`

	question := ParseQuestion(output, "item-1")

	if question == nil {
		t.Fatal("Expected question to be parsed even with invalid meta")
	}

	// Should still have text
	if question.Text != "What is the timeout?" {
		t.Errorf("Expected text 'What is the timeout?', got '%s'", question.Text)
	}

	// Should have generated ID since meta parsing failed
	if !strings.HasPrefix(question.ID, "q-") {
		t.Errorf("Expected generated ID, got '%s'", question.ID)
	}
}

func TestParseQuestion_WithItemID(t *testing.T) {
	output := `<QUESTION>
<META>{"id":"q1","type":"text"}</META>
What is the timeout?
</QUESTION>`

	// ItemID is passed but not currently used
	question := ParseQuestion(output, "item-123")

	if question == nil {
		t.Fatal("Expected question to be parsed")
	}

	// Question should be parsed regardless of itemID
	if question.ID != "q1" {
		t.Errorf("Expected ID 'q1', got '%s'", question.ID)
	}
}

func TestParseQuestion_EmptyText(t *testing.T) {
	output := `<QUESTION>
<META>{"id":"q1","type":"text"}</META>

</QUESTION>`

	question := ParseQuestion(output, "item-1")

	if question == nil {
		t.Fatal("Expected question to be parsed")
	}

	if question.Text != "" {
		t.Errorf("Expected empty text, got '%s'", question.Text)
	}
}

func TestParseQuestion_WithSpecialChars(t *testing.T) {
	output := `<QUESTION>
<META>{"id":"q1","type":"text"}</META>
What's the timeout? Use format: <value>s
</QUESTION>`

	question := ParseQuestion(output, "item-1")

	if question == nil {
		t.Fatal("Expected question to be parsed")
	}

	expectedText := "What's the timeout? Use format: <value>s"
	if question.Text != expectedText {
		t.Errorf("Expected text '%s', got '%s'", expectedText, question.Text)
	}
}
