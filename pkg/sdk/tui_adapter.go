package sdk

import (
	"encoding/json"
	"fmt"

	"github.com/mikehostetler/wreckit_go/pkg/tui"
)

// FormatQuestionForTUI converts SDK question event to TUI <QUESTION> format
func FormatQuestionForTUI(event *QuestionEvent) string {
	// Build metadata
	meta := tui.QuestionMetadata{
		ID:   event.ID,
		Type: event.Type,
	}

	if event.Timeout > 0 {
		meta.Timeout = event.Timeout
	}

	metaBytes, err := json.Marshal(meta)
	if err != nil {
		// Fallback to basic format if marshaling fails
		return fmt.Sprintf("<QUESTION>\n%s\n</QUESTION>", event.QuestionText)
	}
	metaStr := string(metaBytes)

	// Format: <QUESTION>\n<META>{...}</META>\nQuestion text\n</QUESTION>
	return fmt.Sprintf("<QUESTION>\n<META>%s</META>\n%s\n</QUESTION>",
		metaStr, event.QuestionText)
}

// ParseAnswerFromTUI converts TUI answer format to SDK answer
// This formats the answer for sending back to the SDK
func ParseAnswerFromTUI(answerID, answerText string) string {
	return fmt.Sprintf("<ANSWER %s>\n%s\n</ANSWER>\n", answerID, answerText)
}
