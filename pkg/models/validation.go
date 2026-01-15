package models

import (
	"fmt"
	"regexp"
)

var (
	// ErrInvalidState is returned when state transition is invalid
	ErrInvalidState = fmt.Errorf("invalid state transition")
	// ErrInvalidID is returned when item ID is malformed
	ErrInvalidID = fmt.Errorf("invalid item ID")
)

// ValidateItem validates an item's fields
func ValidateItem(item *Item) error {
	if item.ID == "" {
		return fmt.Errorf("item ID cannot be empty")
	}
	if item.Title == "" {
		return fmt.Errorf("item title cannot be empty")
	}
	if item.State == "" {
		return fmt.Errorf("item state cannot be empty")
	}

	// Validate ID format (should be alphanumeric with hyphens)
	idRegex := regexp.MustCompile(`^[a-z0-9\-]+$`)
	if !idRegex.MatchString(item.ID) {
		return fmt.Errorf("item ID %q is invalid: must contain only lowercase letters, numbers, and hyphens", item.ID)
	}

	return nil
}

// ValidatePrd validates a PRD structure
func ValidatePrd(prd *Prd) error {
	if prd.ID == "" {
		return fmt.Errorf("PRD ID cannot be empty")
	}
	if prd.BranchName == "" {
		return fmt.Errorf("PRD branch name cannot be empty")
	}
	for i, story := range prd.UserStories {
		if story.ID == "" {
			return fmt.Errorf("story %d: ID cannot be empty", i)
		}
		if story.Title == "" {
			return fmt.Errorf("story %s: title cannot be empty", story.ID)
		}
		if len(story.AcceptanceCriteria) == 0 {
			return fmt.Errorf("story %s: must have at least one acceptance criterion", story.ID)
		}
	}
	return nil
}

// ValidateStateTransition checks if a state transition is valid
func ValidateStateTransition(current, next WorkflowState) error {
	states := GetWorkflowStates()

	currentIndex := -1
	nextIndex := -1

	for i, s := range states {
		if s == current {
			currentIndex = i
		}
		if s == next {
			nextIndex = i
		}
	}

	if currentIndex == -1 || nextIndex == -1 {
		return ErrInvalidState
	}

	// Only allow forward progression by one state
	if nextIndex != currentIndex+1 {
		return ErrInvalidState
	}

	return nil
}

// ValidateConfig validates the configuration
func ValidateConfig(cfg *Config) error {
	if cfg.BaseBranch == "" {
		return fmt.Errorf("base branch cannot be empty")
	}
	if cfg.BranchPrefix == "" {
		return fmt.Errorf("branch prefix cannot be empty")
	}
	if cfg.Agent.Command == "" {
		return fmt.Errorf("agent command cannot be empty")
	}
	if cfg.TimeoutSeconds <= 0 {
		return fmt.Errorf("timeout must be positive")
	}
	if cfg.MaxIterations <= 0 {
		return fmt.Errorf("max iterations must be positive")
	}
	return nil
}
