package models

// AgentMode represents the agent execution mode
type AgentMode string

const (
	AgentModeProcess AgentMode = "process"
	AgentModeSDK     AgentMode = "sdk"
)

// MergeMode represents the merge strategy
type MergeMode string

const (
	MergeModePR     MergeMode = "pr"
	MergeModeDirect MergeMode = "direct"
)

// AgentConfig represents agent configuration
type AgentConfig struct {
	Mode             AgentMode `json:"mode"`
	Command          string    `json:"command"`
	Args             []string  `json:"args"`
	CompletionSignal string    `json:"completion_signal"`

	// SDK mode specific fields
	APIKey            string `json:"api_key,omitempty"`             // ANTHROPIC_API_KEY
	Model             string `json:"model,omitempty"`                // e.g., "claude-sonnet-4-5"
	MaxTurns          int    `json:"max_turns,omitempty"`            // Conversation turns
	MaxThinkingTokens int    `json:"max_thinking_tokens,omitempty"` // Extended thinking
}

// Config represents the wreckit configuration
type Config struct {
	SchemaVersion  int         `json:"schema_version"`
	BaseBranch     string      `json:"base_branch"`
	BranchPrefix   string      `json:"branch_prefix"`
	MergeMode      MergeMode   `json:"merge_mode"`
	Agent          AgentConfig `json:"agent"`
	MaxIterations  int         `json:"max_iterations"`
	TimeoutSeconds int         `json:"timeout_seconds"`
}

// GetCompletionSignal returns the completion signal to use
func (c *Config) GetCompletionSignal() string {
	if c.Agent.CompletionSignal != "" {
		return c.Agent.CompletionSignal
	}
	return "<promise>COMPLETE</promise>"
}

// IsSDKMode returns true if SDK mode is enabled
func (c *Config) IsSDKMode() bool {
	return c.Agent.Mode == AgentModeSDK
}

// IsDryRun returns true if operations should be simulated
func (c *Config) IsDryRun() bool {
	// This will be overridden by CLI flag
	return false
}
