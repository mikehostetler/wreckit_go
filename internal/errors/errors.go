package errors

import "fmt"

var (
	// ErrNotFound is returned when a resource is not found
	ErrNotFound = fmt.Errorf("not found")
	// ErrInvalidState is returned when state transition is invalid
	ErrInvalidState = fmt.Errorf("invalid state transition")
	// ErrAgentFailed is returned when agent execution fails
	ErrAgentFailed = fmt.Errorf("agent failed")
	// ErrGitOperation is returned when git operation fails
	ErrGitOperation = fmt.Errorf("git operation failed")
	// ErrInvalidConfig is returned when config is invalid
	ErrInvalidConfig = fmt.Errorf("invalid config")
	// ErrInvalidJSON is returned when JSON parsing fails
	ErrInvalidJSON = fmt.Errorf("invalid JSON")
)
