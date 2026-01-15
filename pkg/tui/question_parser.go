package tui

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
)

var (
	questionStartPattern = regexp.MustCompile(`<QUESTION>`)
	questionEndPattern   = regexp.MustCompile(`</QUESTION>`)
	metaPattern          = regexp.MustCompile(`<META>(.*?)</META>`)

	// questionIDCounter ensures unique question IDs
	questionIDCounter int64
	questionIDMutex   sync.Mutex
)

// QuestionMetadata represents the metadata for a question
type QuestionMetadata struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Timeout int    `json:"timeout"`
	Default string `json:"default"`
}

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
	var meta QuestionMetadata
	metaMatches := metaPattern.FindStringSubmatch(questionBlock)
	if len(metaMatches) > 1 {
		if err := json.Unmarshal([]byte(metaMatches[1]), &meta); err == nil {
			// Successfully parsed meta, remove it from text
			questionBlock = metaPattern.ReplaceAllString(questionBlock, "")
		} else {
			// Invalid meta, try to remove the pattern anyway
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
	questionIDMutex.Lock()
	defer questionIDMutex.Unlock()

	questionIDCounter++
	return fmt.Sprintf("q-%d-%d", time.Now().UnixNano(), questionIDCounter)
}

// FormatAnswer formats an answer for sending to the agent
func FormatAnswer(questionID, answer string) string {
	return fmt.Sprintf("<ANSWER %s>\n%s\n</ANSWER>\n", questionID, answer)
}

// IsQuestionLine checks if a line contains question markers
func IsQuestionLine(line string) bool {
	return questionStartPattern.MatchString(line)
}
