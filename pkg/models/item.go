package models

import "time"

// WorkflowState represents the 6 states in the workflow
type WorkflowState string

const (
	StateIdea         WorkflowState = "idea"
	StateResearched   WorkflowState = "researched"
	StatePlanned      WorkflowState = "planned"
	StateImplementing WorkflowState = "implementing"
	StateInPr         WorkflowState = "in_pr"
	StateDone         WorkflowState = "done"
)

// StoryStatus represents the status of a PRD user story
type StoryStatus string

const (
	StoryStatusPending StoryStatus = "pending"
	StoryStatusDone    StoryStatus = "done"
)

// PriorityHint represents priority level
type PriorityHint string

const (
	PriorityLow      PriorityHint = "low"
	PriorityMedium   PriorityHint = "medium"
	PriorityHigh     PriorityHint = "high"
	PriorityCritical PriorityHint = "critical"
)

// Item represents a work item in the workflow
type Item struct {
	SchemaVersion int `json:"schema_version"`
	ID            string `json:"id"`
	Title         string `json:"title"`
	Section       string `json:"section,omitempty"`
	State         WorkflowState `json:"state"`
	Overview      string `json:"overview"`
	Branch        *string `json:"branch,omitempty"`
	PrURL         *string `json:"pr_url,omitempty"`
	PrNumber      *int    `json:"pr_number,omitempty"`
	LastError     *string `json:"last_error,omitempty"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`

	// Structured context fields
	ProblemStatement     string        `json:"problem_statement,omitempty"`
	Motivation           string        `json:"motivation,omitempty"`
	SuccessCriteria      []string      `json:"success_criteria,omitempty"`
	TechnicalConstraints []string      `json:"technical_constraints,omitempty"`
	ScopeInScope         []string      `json:"scope_in_scope,omitempty"`
	ScopeOutOfScope      []string      `json:"scope_out_of_scope,omitempty"`
	PriorityHint         *PriorityHint `json:"priority_hint,omitempty"`
	UrgencyHint          *string       `json:"urgency_hint,omitempty"`

	// Session fields (for SDK mode)
	SessionID        *string `json:"session_id,omitempty"`        // SDK session ID
	SessionCreatedAt *string `json:"session_created_at,omitempty"` // When session was created
}

// Story represents a user story in the PRD
type Story struct {
	ID                 string       `json:"id"`
	Title              string       `json:"title"`
	AcceptanceCriteria []string     `json:"acceptance_criteria"`
	Priority           int          `json:"priority"`
	Status             StoryStatus  `json:"status"`
	Notes              string       `json:"notes"`
}

// Prd represents the product requirements document
type Prd struct {
	SchemaVersion int     `json:"schema_version"`
	ID            string  `json:"id"`
	BranchName    string  `json:"branch_name"`
	UserStories   []Story `json:"user_stories"`
}

// IndexItem represents an item in the index
type IndexItem struct {
	ID    string       `json:"id"`
	State WorkflowState `json:"state"`
	Title string       `json:"title"`
}

// Index represents the item index
type Index struct {
	SchemaVersion int         `json:"schema_version"`
	Items         []IndexItem `json:"items"`
	GeneratedAt   string      `json:"generated_at"`
}

// GetWorkflowStates returns the canonical ordered list of workflow states
func GetWorkflowStates() []WorkflowState {
	return []WorkflowState{
		StateIdea,
		StateResearched,
		StatePlanned,
		StateImplementing,
		StateInPr,
		StateDone,
	}
}

// GetNextState returns the next state in the workflow, or empty string if done
func GetNextState(current WorkflowState) WorkflowState {
	states := GetWorkflowStates()
	for i, s := range states {
		if s == current && i < len(states)-1 {
			return states[i+1]
		}
	}
	return ""
}

// IsInProgress checks if an item is currently being worked on
func (i *Item) IsInProgress() bool {
	return i.State == StateImplementing || i.State == StateInPr
}

// IsComplete checks if an item is done
func (i *Item) IsComplete() bool {
	return i.State == StateDone
}

// GetBranch returns the branch name, or a default based on ID
func (i *Item) GetBranch(prefix string) string {
	if i.Branch != nil {
		return *i.Branch
	}
	return prefix + i.ID
}

// Clone creates a deep copy of the item
func (i *Item) Clone() *Item {
	clone := *i
	if i.Branch != nil {
		branch := *i.Branch
		clone.Branch = &branch
	}
	if i.PrURL != nil {
		url := *i.PrURL
		clone.PrURL = &url
	}
	if i.PrNumber != nil {
		num := *i.PrNumber
		clone.PrNumber = &num
	}
	if i.LastError != nil {
		err := *i.LastError
		clone.LastError = &err
	}
	if i.PriorityHint != nil {
		hint := *i.PriorityHint
		clone.PriorityHint = &hint
	}
	if i.UrgencyHint != nil {
		hint := *i.UrgencyHint
		clone.UrgencyHint = &hint
	}
	if i.SessionID != nil {
		sessionID := *i.SessionID
		clone.SessionID = &sessionID
	}
	if i.SessionCreatedAt != nil {
		sessionCreatedAt := *i.SessionCreatedAt
		clone.SessionCreatedAt = &sessionCreatedAt
	}
	// Copy slices
	if i.SuccessCriteria != nil {
		clone.SuccessCriteria = append([]string{}, i.SuccessCriteria...)
	}
	if i.TechnicalConstraints != nil {
		clone.TechnicalConstraints = append([]string{}, i.TechnicalConstraints...)
	}
	if i.ScopeInScope != nil {
		clone.ScopeInScope = append([]string{}, i.ScopeInScope...)
	}
	if i.ScopeOutOfScope != nil {
		clone.ScopeOutOfScope = append([]string{}, i.ScopeOutOfScope...)
	}
	return &clone
}

// WithState returns a new item with the state updated
func (i *Item) WithState(state WorkflowState) *Item {
	clone := i.Clone()
	clone.State = state
	clone.UpdatedAt = time.Now().Format(time.RFC3339)
	return clone
}

// WithError returns a new item with an error message set
func (i *Item) WithError(err error) *Item {
	clone := i.Clone()
	errMsg := err.Error()
	clone.LastError = &errMsg
	clone.UpdatedAt = time.Now().Format(time.RFC3339)
	return clone
}

// WithPrInfo returns a new item with PR information set
func (i *Item) WithPrInfo(prNumber int, prURL string) *Item {
	clone := i.Clone()
	clone.PrNumber = &prNumber
	clone.PrURL = &prURL
	clone.UpdatedAt = time.Now().Format(time.RFC3339)
	return clone
}

// WithSessionID returns a new item with session ID set
func (i *Item) WithSessionID(sessionID string) *Item {
	clone := i.Clone()
	clone.SessionID = &sessionID
	now := time.Now().Format(time.RFC3339)
	clone.SessionCreatedAt = &now
	clone.UpdatedAt = now
	return clone
}

// ClearSession returns a new item with session cleared
func (i *Item) ClearSession() *Item {
	clone := i.Clone()
	clone.SessionID = nil
	clone.SessionCreatedAt = nil
	clone.UpdatedAt = time.Now().Format(time.RFC3339)
	return clone
}
