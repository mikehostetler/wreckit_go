package sdk

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSaveLoadSession(t *testing.T) {
	tmpDir := t.TempDir()

	// Create the expected directory structure
	itemDir := filepath.Join(tmpDir, ".wreckit", "items", "001-test")
	if err := os.MkdirAll(itemDir, 0755); err != nil {
		t.Fatalf("failed to create item directory: %v", err)
	}

	session := &SessionData{
		SessionID:    "sess-test-123",
		ItemID:       "001-test",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
		MessageCount: 5,
	}

	// Save
	err := SaveSession(tmpDir, "001-test", session)
	if err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	// Verify file exists
	sessionPath := filepath.Join(itemDir, "session.json")
	if _, err := os.Stat(sessionPath); os.IsNotExist(err) {
		t.Fatal("session file was not created")
	}

	// Load
	loaded, err := LoadSession(tmpDir, "001-test")
	if err != nil {
		t.Fatalf("LoadSession failed: %v", err)
	}

	if loaded.SessionID != session.SessionID {
		t.Errorf("SessionID mismatch: got %s, want %s", loaded.SessionID, session.SessionID)
	}

	if loaded.ItemID != session.ItemID {
		t.Errorf("ItemID mismatch: got %s, want %s", loaded.ItemID, session.ItemID)
	}

	if loaded.MessageCount != session.MessageCount {
		t.Errorf("MessageCount mismatch: got %d, want %d", loaded.MessageCount, session.MessageCount)
	}

	// Delete
	err = DeleteSession(tmpDir, "001-test")
	if err != nil {
		t.Fatalf("DeleteSession failed: %v", err)
	}

	// Verify deleted - LoadSession returns (nil, nil) for non-existent sessions
	loaded, err = LoadSession(tmpDir, "001-test")
	if err != nil {
		t.Fatalf("LoadSession failed after delete: %v", err)
	}
	if loaded != nil {
		t.Fatal("expected nil for deleted session")
	}

	if _, err := os.Stat(sessionPath); !os.IsNotExist(err) {
		t.Fatal("session file still exists after deletion")
	}
}

func TestLoadNonExistentSession(t *testing.T) {
	tmpDir := t.TempDir()

	// Load session that doesn't exist
	loaded, err := LoadSession(tmpDir, "nonexistent")
	if err != nil {
		t.Fatalf("LoadSession failed: %v", err)
	}

	if loaded != nil {
		t.Fatal("expected nil for non-existent session")
	}
}

func TestDeleteNonExistentSession(t *testing.T) {
	tmpDir := t.TempDir()

	// Delete session that doesn't exist - should not error
	err := DeleteSession(tmpDir, "nonexistent")
	if err != nil {
		t.Fatalf("DeleteSession failed: %v", err)
	}
}
