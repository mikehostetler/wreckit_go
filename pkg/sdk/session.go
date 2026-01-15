package sdk

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/mikehostetler/wreckit_go/pkg/fs"
)

// SessionData represents persisted session state
type SessionData struct {
	SessionID    string    `json:"session_id"`
	ItemID       string    `json:"item_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	MessageCount int       `json:"message_count"`
}

// SaveSession saves session state to disk
func SaveSession(root, itemID string, session *SessionData) error {
	itemDir := fs.GetItemDir(root, itemID)
	sessionPath := filepath.Join(itemDir, "session.json")

	data, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal session: %w", err)
	}

	if err := os.WriteFile(sessionPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write session file: %w", err)
	}

	return nil
}

// LoadSession loads session state from disk
func LoadSession(root, itemID string) (*SessionData, error) {
	itemDir := fs.GetItemDir(root, itemID)
	sessionPath := filepath.Join(itemDir, "session.json")

	data, err := os.ReadFile(sessionPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil // No session exists
		}
		return nil, fmt.Errorf("failed to read session file: %w", err)
	}

	var session SessionData
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, fmt.Errorf("failed to unmarshal session: %w", err)
	}

	return &session, nil
}

// DeleteSession removes session file from disk
func DeleteSession(root, itemID string) error {
	itemDir := fs.GetItemDir(root, itemID)
	sessionPath := filepath.Join(itemDir, "session.json")

	if err := os.Remove(sessionPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete session file: %w", err)
	}

	return nil
}
