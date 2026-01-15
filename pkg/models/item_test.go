package models

import (
	"fmt"
	"testing"
)

func TestValidateItem(t *testing.T) {
	tests := []struct {
		name    string
		item    *Item
		wantErr bool
	}{
		{
			name: "valid item",
			item: &Item{
				ID:    "001-test-item",
				Title: "Test Item",
				State: StateIdea,
			},
			wantErr: false,
		},
		{
			name:    "empty ID",
			item:    &Item{ID: "", Title: "Test", State: StateIdea},
			wantErr: true,
		},
		{
			name:    "empty title",
			item:    &Item{ID: "001-test", Title: "", State: StateIdea},
			wantErr: true,
		},
		{
			name:    "empty state",
			item:    &Item{ID: "001-test", Title: "Test", State: ""},
			wantErr: true,
		},
		{
			name:    "invalid ID with uppercase",
			item:    &Item{ID: "001-TEST", Title: "Test", State: StateIdea},
			wantErr: true,
		},
		{
			name:    "invalid ID with special chars",
			item:    &Item{ID: "001_test!", Title: "Test", State: StateIdea},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateItem(tt.item)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateItem() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateStateTransition(t *testing.T) {
	tests := []struct {
		name    string
		current WorkflowState
		next    WorkflowState
		wantErr bool
	}{
		{"idea to researched", StateIdea, StateResearched, false},
		{"researched to planned", StateResearched, StatePlanned, false},
		{"planned to implementing", StatePlanned, StateImplementing, false},
		{"implementing to in_pr", StateImplementing, StateInPr, false},
		{"in_pr to done", StateInPr, StateDone, false},
		{"invalid jump - idea to implementing", StateIdea, StateImplementing, true},
		{"invalid jump - idea to done", StateIdea, StateDone, true},
		{"backwards - planned to idea", StatePlanned, StateIdea, true},
		{"same state", StatePlanned, StatePlanned, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateStateTransition(tt.current, tt.next)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateStateTransition() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGetNextState(t *testing.T) {
	tests := []struct {
		name     string
		current  WorkflowState
		expected WorkflowState
	}{
		{"idea", StateIdea, StateResearched},
		{"researched", StateResearched, StatePlanned},
		{"planned", StatePlanned, StateImplementing},
		{"implementing", StateImplementing, StateInPr},
		{"in_pr", StateInPr, StateDone},
		{"done", StateDone, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetNextState(tt.current)
			if result != tt.expected {
				t.Errorf("GetNextState(%v) = %v, want %v", tt.current, result, tt.expected)
			}
		})
	}
}

func TestValidatePrd(t *testing.T) {
	tests := []struct {
		name    string
		prd     *Prd
		wantErr bool
	}{
		{
			name: "valid PRD",
			prd: &Prd{
				ID:         "001-test",
				BranchName: "wreckit/001-test",
				UserStories: []Story{
					{
						ID:                 "US-001",
						Title:              "Test Story",
						AcceptanceCriteria: []string{"criteria 1"},
						Priority:           1,
						Status:             StoryStatusPending,
					},
				},
			},
			wantErr: false,
		},
		{
			name: "empty ID",
			prd: &Prd{
				ID:         "",
				BranchName: "wreckit/001-test",
				UserStories: []Story{},
			},
			wantErr: true,
		},
		{
			name: "empty branch name",
			prd: &Prd{
				ID:         "001-test",
				BranchName: "",
				UserStories: []Story{},
			},
			wantErr: true,
		},
		{
			name: "story with empty ID",
			prd: &Prd{
				ID:         "001-test",
				BranchName: "wreckit/001-test",
				UserStories: []Story{
					{
						ID:                 "",
						Title:              "Test",
						AcceptanceCriteria: []string{"criteria 1"},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "story with empty title",
			prd: &Prd{
				ID:         "001-test",
				BranchName: "wreckit/001-test",
				UserStories: []Story{
					{
						ID:                 "US-001",
						Title:              "",
						AcceptanceCriteria: []string{"criteria 1"},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "story with no acceptance criteria",
			prd: &Prd{
				ID:         "001-test",
				BranchName: "wreckit/001-test",
				UserStories: []Story{
					{
						ID:                 "US-001",
						Title:              "Test",
						AcceptanceCriteria: []string{},
					},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePrd(tt.prd)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePrd() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestItemClone(t *testing.T) {
	original := &Item{
		ID:       "001-test",
		Title:    "Test Item",
		State:    StateIdea,
		Overview: "Test overview",
		SuccessCriteria: []string{
			"criteria 1",
			"criteria 2",
		},
	}

	clone := original.Clone()

	// Verify clone has same values
	if clone.ID != original.ID {
		t.Errorf("Clone().ID = %v, want %v", clone.ID, original.ID)
	}
	if clone.Title != original.Title {
		t.Errorf("Clone().Title = %v, want %v", clone.Title, original.Title)
	}

	// Verify slices are independent
	clone.SuccessCriteria[0] = "modified"
	if original.SuccessCriteria[0] == "modified" {
		t.Error("Modifying clone affected original")
	}
}

func TestItemWithState(t *testing.T) {
	item := &Item{
		ID:       "001-test",
		Title:    "Test",
		State:    StateIdea,
		UpdatedAt: "2024-01-01T00:00:00Z",
	}

	updated := item.WithState(StateResearched)

	if updated.State != StateResearched {
		t.Errorf("WithState() state = %v, want %v", updated.State, StateResearched)
	}

	// Original should be unchanged
	if item.State != StateIdea {
		t.Errorf("Original state was modified")
	}

	// UpdatedAt should have changed
	if updated.UpdatedAt == item.UpdatedAt {
		t.Error("UpdatedAt was not updated")
	}
}

func TestItemIsInProgress(t *testing.T) {
	tests := []struct {
		name     string
		state    WorkflowState
		expected bool
	}{
		{"idea", StateIdea, false},
		{"researched", StateResearched, false},
		{"planned", StatePlanned, false},
		{"implementing", StateImplementing, true},
		{"in_pr", StateInPr, true},
		{"done", StateDone, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item := &Item{State: tt.state}
			if item.IsInProgress() != tt.expected {
				t.Errorf("IsInProgress() = %v, want %v", item.IsInProgress(), tt.expected)
			}
		})
	}
}

func TestItemIsComplete(t *testing.T) {
	tests := []struct {
		name     string
		state    WorkflowState
		expected bool
	}{
		{"idea", StateIdea, false},
		{"implementing", StateImplementing, false},
		{"done", StateDone, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item := &Item{State: tt.state}
			if item.IsComplete() != tt.expected {
				t.Errorf("IsComplete() = %v, want %v", item.IsComplete(), tt.expected)
			}
		})
	}
}

func TestItemGetBranch(t *testing.T) {
	t.Run("custom branch", func(t *testing.T) {
		branch := "custom-branch"
		item := &Item{Branch: &branch}
		if item.GetBranch("prefix-") != "custom-branch" {
			t.Error("Expected custom branch")
		}
	})

	t.Run("default branch", func(t *testing.T) {
		item := &Item{ID: "001", Branch: nil}
		if item.GetBranch("prefix-") != "prefix-001" {
			t.Errorf("Expected 'prefix-001', got '%s'", item.GetBranch("prefix-"))
		}
	})
}

func TestItemWithError(t *testing.T) {
	item := &Item{ID: "001", State: StateIdea}
	err := fmt.Errorf("test error")
	updated := item.WithError(err)

	if updated.LastError == nil {
		t.Fatal("Expected error to be set")
	}
	if *updated.LastError != "test error" {
		t.Errorf("Expected 'test error', got '%s'", *updated.LastError)
	}

	// Verify original unchanged
	if item.LastError != nil {
		t.Error("Original should be unchanged")
	}

	// State should change to idea (error state)
	if updated.State != StateIdea {
		t.Errorf("Expected state to remain '%s', got '%s'", StateIdea, updated.State)
	}
}

func TestItemWithPrInfo(t *testing.T) {
	item := &Item{ID: "001"}
	updated := item.WithPrInfo(123, "https://github.com/test/pr/123")

	if updated.PrNumber == nil || *updated.PrNumber != 123 {
		t.Error("Expected PR number to be set")
	}
	if updated.PrURL == nil || *updated.PrURL != "https://github.com/test/pr/123" {
		t.Error("Expected PR URL to be set")
	}

	// Verify original unchanged
	if item.PrNumber != nil || item.PrURL != nil {
		t.Error("Original should be unchanged")
	}
}

func TestItemWithSessionID(t *testing.T) {
	item := &Item{ID: "001"}
	updated := item.WithSessionID("session-123")

	if updated.SessionID == nil || *updated.SessionID != "session-123" {
		t.Error("Expected session ID to be set")
	}
	if updated.SessionCreatedAt == nil {
		t.Error("Expected session created at to be set")
	}

	// Verify original unchanged
	if item.SessionID != nil {
		t.Error("Original should be unchanged")
	}
}

func TestItemClearSession(t *testing.T) {
	sessionID := "session-123"
	sessionCreatedAt := "2024-01-01T00:00:00Z"
	item := &Item{
		ID:               "001",
		SessionID:        &sessionID,
		SessionCreatedAt: &sessionCreatedAt,
	}

	updated := item.ClearSession()

	if updated.SessionID != nil {
		t.Error("Expected session ID to be cleared")
	}
	if updated.SessionCreatedAt != nil {
		t.Error("Expected session created at to be cleared")
	}

	// Verify original unchanged
	if item.SessionID == nil || item.SessionCreatedAt == nil {
		t.Error("Original should be unchanged")
	}
}

func TestConfigGetCompletionSignal(t *testing.T) {
	t.Run("custom completion signal", func(t *testing.T) {
		cfg := &Config{
			Agent: AgentConfig{
				CompletionSignal: "<DONE>",
			},
		}
		if cfg.GetCompletionSignal() != "<DONE>" {
			t.Errorf("Expected '<DONE>', got '%s'", cfg.GetCompletionSignal())
		}
	})

	t.Run("default completion signal", func(t *testing.T) {
		cfg := &Config{
			Agent: AgentConfig{
				CompletionSignal: "",
			},
		}
		if cfg.GetCompletionSignal() != "<promise>COMPLETE</promise>" {
			t.Errorf("Expected '<promise>COMPLETE</promise>', got '%s'", cfg.GetCompletionSignal())
		}
	})
}

func TestConfigIsSDKMode(t *testing.T) {
	t.Run("SDK mode", func(t *testing.T) {
		cfg := &Config{
			Agent: AgentConfig{
				Mode: AgentModeSDK,
			},
		}
		if !cfg.IsSDKMode() {
			t.Error("Expected SDK mode to be true")
		}
	})

	t.Run("process mode", func(t *testing.T) {
		cfg := &Config{
			Agent: AgentConfig{
				Mode: AgentModeProcess,
			},
		}
		if cfg.IsSDKMode() {
			t.Error("Expected SDK mode to be false")
		}
	})
}

func TestGetWorkflowStates(t *testing.T) {
	states := GetWorkflowStates()

	if len(states) != 6 {
		t.Errorf("Expected 6 states, got %d", len(states))
	}

	expectedStates := []WorkflowState{
		StateIdea, StateResearched, StatePlanned,
		StateImplementing, StateInPr, StateDone,
	}

	for i, state := range states {
		if state != expectedStates[i] {
			t.Errorf("State %d: expected '%s', got '%s'", i, expectedStates[i], state)
		}
	}
}

func TestValidateConfig(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *Config
		wantErr bool
	}{
		{
			name: "valid config",
			cfg: &Config{
				BaseBranch:     "main",
				BranchPrefix:   "wreckit/",
				Agent:          AgentConfig{Command: "claude"},
				TimeoutSeconds: 300,
				MaxIterations:  10,
			},
			wantErr: false,
		},
		{
			name: "empty base branch",
			cfg: &Config{
				BaseBranch:     "",
				BranchPrefix:   "wreckit/",
				Agent:          AgentConfig{Command: "claude"},
				TimeoutSeconds: 300,
				MaxIterations:  10,
			},
			wantErr: true,
		},
		{
			name: "empty branch prefix",
			cfg: &Config{
				BaseBranch:     "main",
				BranchPrefix:   "",
				Agent:          AgentConfig{Command: "claude"},
				TimeoutSeconds: 300,
				MaxIterations:  10,
			},
			wantErr: true,
		},
		{
			name: "empty agent command",
			cfg: &Config{
				BaseBranch:     "main",
				BranchPrefix:   "wreckit/",
				Agent:          AgentConfig{Command: ""},
				TimeoutSeconds: 300,
				MaxIterations:  10,
			},
			wantErr: true,
		},
		{
			name: "invalid timeout",
			cfg: &Config{
				BaseBranch:     "main",
				BranchPrefix:   "wreckit/",
				Agent:          AgentConfig{Command: "claude"},
				TimeoutSeconds: 0,
				MaxIterations:  10,
			},
			wantErr: true,
		},
		{
			name: "invalid max iterations",
			cfg: &Config{
				BaseBranch:     "main",
				BranchPrefix:   "wreckit/",
				Agent:          AgentConfig{Command: "claude"},
				TimeoutSeconds: 300,
				MaxIterations:  0,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateConfig(tt.cfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestItemClone_Comprehensive(t *testing.T) {
	// Test with all fields populated
	prNumber := 123
	prURL := "https://github.com/test/pr/123"
	sessionID := "session-123"
	sessionCreatedAt := "2024-01-01T00:00:00Z"
	lastError := "test error"
	priorityHint := PriorityHigh

	original := &Item{
		ID:               "001-test",
		Title:            "Test Item",
		Section:          "testing",
		Overview:         "Test overview",
		State:            StateImplementing,
		Branch:           &prURL,
		PrNumber:         &prNumber,
		PrURL:            &prURL,
		SessionID:        &sessionID,
		SessionCreatedAt: &sessionCreatedAt,
		LastError:        &lastError,
		PriorityHint:     &priorityHint,
		SuccessCriteria:  []string{"criteria 1", "criteria 2"},
		TechnicalConstraints: []string{"constraint 1"},
		CreatedAt:        "2024-01-01T00:00:00Z",
		UpdatedAt:        "2024-01-02T00:00:00Z",
	}

	clone := original.Clone()

	// Verify all fields are copied
	if clone.ID != original.ID {
		t.Errorf("ID not copied")
	}
	if clone.Title != original.Title {
		t.Errorf("Title not copied")
	}
	if clone.State != original.State {
		t.Errorf("State not copied")
	}

	// Verify slices are independent
	clone.SuccessCriteria[0] = "modified"
	if original.SuccessCriteria[0] == "modified" {
		t.Error("SuccessCriteria slice is not independent")
	}

	clone.TechnicalConstraints[0] = "modified"
	if original.TechnicalConstraints[0] == "modified" {
		t.Error("TechnicalConstraints slice is not independent")
	}

	// Verify pointers are independent (new values allocated)
	if clone.Branch == original.Branch {
		t.Error("Branch pointer should be independent")
	}
	if clone.PrNumber == original.PrNumber {
		t.Error("PrNumber pointer should be independent")
	}
}
