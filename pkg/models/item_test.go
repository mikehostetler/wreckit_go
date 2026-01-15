package models

import (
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
