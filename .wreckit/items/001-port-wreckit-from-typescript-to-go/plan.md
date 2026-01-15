# Port Wreckit from TypeScript to Go Implementation Plan

## Overview
Port the Wreckit CLI tool from TypeScript to Go while maintaining full feature parity. Wreckit is an autonomous agent orchestration system that follows a deterministic workflow: idea → research → plan → implement → PR → done. The system uses the Claude Code SDK/CLI to execute workflows, stores state in JSON files within a `.wreckit/` folder, and integrates with Git/GitHub for branch management and PR creation.

## Current State Analysis

### Existing Implementation
The TypeScript codebase at `/Users/mhostetler/Source/MikeHostetler/wreckit` consists of:
- **39 TypeScript source files** (~8,200 lines of code)
- **55 test files** with comprehensive coverage including property-based tests
- **15+ modules** with clear separation of concerns
- **Production-ready** CLI tool used in real workflows

**Core Components:**
1. **CLI Entry Point** (`src/index.ts`): Commander.js-based interface with 14 commands
2. **Workflow Engine** (`src/workflow/itemWorkflow.ts`): 868-line state machine with 6 phases
3. **Agent Abstraction** (`src/agent/runner.ts`): Dual-mode execution (SDK/process)
4. **Git Integration** (`src/git/index.ts`): 516-line Git operations wrapper
5. **Data Models** (`src/schemas.ts`): Zod schemas for all entities
6. **File System Layer** (`src/fs/paths.ts`): Centralized path management
7. **Prompt Templates** (`src/prompts.ts`): Template engine with variable substitution
8. **Orchestrator** (`src/commands/orchestrator.ts`): Main execution loop
9. **TUI** (`src/tui/`): React/Ink-based terminal UI
10. **MCP Server** (`src/agent/mcp/wreckitMcpServer.ts`): Structured tool callbacks

**Data Structures:**
- `.wreckit/config.json`: Configuration (agent mode, Git settings, timeouts)
- `.wreckit/index.json`: Item registry
- `.wreckit/items/{id}/item.json`: Item metadata
- `.wreckit/items/{id}/research.md`: Research phase output
- `.wreckit/items/{id}/plan.md`: Plan phase output
- `.wreckit/items/{id}/prd.json`: Product requirements with user stories
- `.wreckit/items/{id}/progress.log`: Implementation progress log

**Key Constraints:**
- Must maintain exact JSON schema compatibility with TypeScript version
- Must preserve `.wreckit/` folder structure
- Must support both SDK and process modes (though Go will only use process mode initially)
- Must maintain deterministic 6-state workflow progression
- Must integrate with external tools: `git`, `gh`, `claude` CLI

### What's Missing
No Go implementation exists yet. The repository at `/Users/mhostetler/Source/MikeHostetler/wreckit_go` is empty except for `.wreckit/` folder structure.

## Desired End State

A fully functional Go CLI tool that:
1. **Replicates all TypeScript features**: All 14 commands, 6 workflow phases, state transitions
2. **Maintains data compatibility**: Existing `.wreckit/` folders work unchanged
3. **Uses process mode**: Spawns `claude` CLI since no Go SDK exists
4. **Provides TUI**: Bubbletea-based terminal UI matching TypeScript functionality
5. **Passes all tests**: Comprehensive test coverage for workflow phases, Git operations, state management

### Key Discoveries

**From `src/schemas.ts:1-145`:**
- All data structures use Zod validation with explicit schemas
- Discriminated union for `AgentConfigUnion` supports multiple agent backends
- Structured fields in `Item` schema (problem_statement, motivation, success_criteria, etc.) enable rich context
- Schema versioning (`schema_version: 1`) allows for future migrations

**From `src/fs/paths.ts:1-91`:**
- Path resolution is centralized with dedicated getter functions
- `findRepoRoot()` walks up directory tree looking for both `.git` and `.wreckit`
- All item-specific paths use pattern: `.wreckit/items/{id}/{filename}`

**From `src/domain/states.ts:12-19`:**
- `WORKFLOW_STATES` array is the canonical source of truth for state ordering
- Strict linear progression: idea → researched → planned → implementing → in_pr → done
- `getNextState()` function enforces transitions

**From `src/prompts.ts:55-95`:**
- Custom template engine supports `{{var}}` substitution and `{{#if}}/{{#ifnot}}` conditionals
- Custom templates in `.wreckit/prompts/` override bundled defaults
- Prompt variables include: id, title, section, overview, item_path, branch_name, base_branch, completion_signal, sdk_mode, research, plan, prd, progress

**From `src/workflow/itemWorkflow.ts:1-868`:**
- Each phase function checks for idempotency (e.g., skips if research.md exists)
- Phase functions return `PhaseResult` with success status and potentially updated item
- `buildValidationContext()` gathers file existence checks for transition validation
- Agent prompts are built from templates plus phase-specific context

**From `src/agent/runner.ts:1-435`:**
- Registry pattern tracks active agents for cleanup on SIGINT/SIGTERM
- Process mode uses `spawn()` with stdin/stdout piping
- Completion signal detected by scanning stdout for `<promise>COMPLETE</promise>` string
- Timeout handling via `AbortSignal.timeout()`

**From `src/git/index.ts:1-516`:**
- All Git operations use CLI commands (not a Git library)
- Preflight checks validate repo state before operations
- PR creation uses `gh` CLI with `--json` flag for parsing output
- Supports both PR mode and direct merge mode

**From `src/index.ts:22-93`:**
- Default action (no subcommand) calls `orchestrateAll()`
- Global flags: --verbose, --quiet, --debug, --no-tui, --tui-debug, --dry-run, --mock-agent, --cwd
- All commands execute via `executeCommand()` wrapper for error handling

**From `src/agent/mcp/wreckitMcpServer.ts:1-180`:**
- Defines 4 MCP tools: `save_interview_ideas`, `save_parsed_ideas`, `save_prd`, `update_story_status`
- Uses `@anthropic-ai/claude-agent-sdk` for server creation
- Tools use Zod schemas for validation

**From `.wreckit/config.json`:**
- Default agent mode is `sdk` with fallback to `process`
- Default completion signal: `<promise>COMPLETE</promise>`
- Default timeout: 3600 seconds (1 hour)
- Default max iterations: 100

## What We're NOT Doing

- **Creating new features**: Only porting existing functionality
- **Supporting SDK mode in Go**: No official Go SDK exists, using process mode only
- **Changing data schemas**: Exact compatibility with TypeScript version required
- **Windows support initially**: Focusing on macOS/Linux first
- **Rewriting test infrastructure**: Porting test concepts but using Go idioms
- **Implementing MCP server in Go**: Relying on `claude` CLI's built-in MCP support
- **Optimizing for performance**: Feature parity is the priority, not performance improvements

## Implementation Approach

**Strategy**: Incremental, testable phases mirroring the TypeScript architecture. Each phase is independently verifiable and can be rolled back if needed.

**Package Structure**: Mirror TypeScript module structure
```
wreckit_go/
├── cmd/
│   └── wreckit/          # CLI entry point
├── pkg/
│   ├── models/           # Data structures (Item, Prd, Config, etc.)
│   ├── fs/               # File system operations, paths
│   ├── git/              # Git operations wrapper
│   ├── agent/            # Agent process runner
│   ├── prompts/          # Template engine
│   ├── workflow/         # Phase implementations
│   ├── orchestrator/     # Main execution loop
│   ├── tui/              # Terminal UI
│   └── logger/           # Structured logging
└── internal/
    ├── errors/           # Sentinel errors
    └── config/           # Configuration loading
```

**Design Decisions**:
1. **Process Mode Only**: Use `os/exec` to spawn `claude` CLI, communicate via stdin/stdout
2. **Zero-Dependency MCP**: Let `claude` CLI handle MCP servers via its config system
3. **Simple Template Engine**: Port the custom `{{var}}` and `{{#if}}` logic (not Go's `text/template`)
4. **Bubbletea TUI**: Elm-architecture TUI framework matching React/Ink patterns
5. **Structured Logging**: `zerolog` for JSON output capability
6. **Context Throughout**: Use `context.Context` for cancellation and timeouts
7. **Explicit Validation**: Manual validation functions after JSON unmarshaling (no Zod equivalent)

---

## Phase 1: Foundation - Data Structures and File System

### Overview
Define all data structures as Go structs with JSON tags, implement file system utilities, and create configuration loading logic. This is the foundation that all other phases depend on.

### Changes Required:

#### 1. Package `pkg/models`
**File**: `pkg/models/item.go`
**Changes**: Define core data structures with JSON tags

```go
package models

import "time"

// WorkflowState represents the 6 states in the workflow
type WorkflowState string

const (
    StateIdea        WorkflowState = "idea"
    StateResearched  WorkflowState = "researched"
    StatePlanned     WorkflowState = "planned"
    StateImplementing WorkflowState = "implementing"
    StateInPr        WorkflowState = "in_pr"
    StateDone        WorkflowState = "done"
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
    SchemaVersion    int             `json:"schema_version"`
    ID               string          `json:"id"`
    Title            string          `json:"title"`
    Section          string          `json:"section,omitempty"`
    State            WorkflowState   `json:"state"`
    Overview         string          `json:"overview"`
    Branch           *string         `json:"branch,omitempty"`
    PrURL            *string         `json:"pr_url,omitempty"`
    PrNumber         *int            `json:"pr_number,omitempty"`
    LastError        *string         `json:"last_error,omitempty"`
    CreatedAt        string          `json:"created_at"`
    UpdatedAt        string          `json:"updated_at"`

    // Structured context fields
    ProblemStatement    string        `json:"problem_statement,omitempty"`
    Motivation          string        `json:"motivation,omitempty"`
    SuccessCriteria     []string      `json:"success_criteria,omitempty"`
    TechnicalConstraints []string     `json:"technical_constraints,omitempty"`
    ScopeInScope        []string      `json:"scope_in_scope,omitempty"`
    ScopeOutOfScope     []string      `json:"scope_out_of_scope,omitempty"`
    PriorityHint        *PriorityHint `json:"priority_hint,omitempty"`
    UrgencyHint         *string       `json:"urgency_hint,omitempty"`
}

// Story represents a user story in the PRD
type Story struct {
    ID                string       `json:"id"`
    Title             string       `json:"title"`
    AcceptanceCriteria []string    `json:"acceptance_criteria"`
    Priority          int          `json:"priority"`
    Status            StoryStatus  `json:"status"`
    Notes             string       `json:"notes"`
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
```

**File**: `pkg/models/config.go`
**Changes**: Define configuration structures

```go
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
}

// Config represents the wreckit configuration
type Config struct {
    SchemaVersion  int          `json:"schema_version"`
    BaseBranch     string       `json:"base_branch"`
    BranchPrefix   string       `json:"branch_prefix"`
    MergeMode      MergeMode    `json:"merge_mode"`
    Agent          AgentConfig  `json:"agent"`
    MaxIterations  int          `json:"max_iterations"`
    TimeoutSeconds int          `json:"timeout_seconds"`
}
```

**File**: `pkg/models/validation.go`
**Changes**: Implement validation functions

```go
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
    }
    return nil
}

// ValidateStateTransition checks if a state transition is valid
func ValidateStateTransition(current, next WorkflowState) error {
    states := []WorkflowState{
        StateIdea, StateResearched, StatePlanned,
        StateImplementing, StateInPr, StateDone,
    }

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
```

#### 2. Package `pkg/fs`
**File**: `pkg/fs/paths.go`
**Changes**: Port path resolution functions from `src/fs/paths.ts`

```go
package fs

import (
    "fmt"
    "os"
    "path/filepath"
)

var (
    // ErrRepoNotFound is returned when .git or .wreckit directory not found
    ErrRepoNotFound = fmt.Errorf("repository root not found")
)

// FindRepoRoot walks up the directory tree looking for .git and .wreckit
func FindRepoRoot(startCwd string) (string, error) {
    current, err := filepath.Abs(startCwd)
    if err != nil {
        return "", err
    }

    for {
        parent := filepath.Dir(current)
        if parent == current {
            // Reached root
            return "", ErrRepoNotFound
        }

        gitDir := filepath.Join(current, ".git")
        wreckitDir := filepath.Join(current, ".wreckit")

        hasGit, _ := pathExists(gitDir)
        hasWreckit, _ := pathExists(wreckitDir)

        if hasGit && hasWreckit {
            return current, nil
        }

        if hasWreckit && !hasGit {
            return "", fmt.Errorf("found .wreckit at %s but no .git directory", current)
        }

        current = parent
    }
}

func pathExists(path string) (bool, error) {
    _, err := os.Stat(path)
    if err == nil {
        return true, nil
    }
    if os.IsNotExist(err) {
        return false, nil
    }
    return false, err
}

// GetWreckitDir returns the .wreckit directory path
func GetWreckitDir(root string) string {
    return filepath.Join(root, ".wreckit")
}

// GetConfigPath returns the config.json path
func GetConfigPath(root string) string {
    return filepath.Join(GetWreckitDir(root), "config.json")
}

// GetIndexPath returns the index.json path
func GetIndexPath(root string) string {
    return filepath.Join(GetWreckitDir(root), "index.json")
}

// GetItemsDir returns the items directory path
func GetItemsDir(root string) string {
    return filepath.Join(GetWreckitDir(root), "items")
}

// GetItemDir returns the directory for a specific item
func GetItemDir(root string, id string) string {
    return filepath.Join(GetItemsDir(root), id)
}

// GetItemJsonPath returns the item.json path for a specific item
func GetItemJsonPath(root string, id string) string {
    return filepath.Join(GetItemDir(root, id), "item.json")
}

// GetPrdPath returns the prd.json path for a specific item
func GetPrdPath(root string, id string) string {
    return filepath.Join(GetItemDir(root, id), "prd.json")
}

// GetResearchPath returns the research.md path for a specific item
func GetResearchPath(root string, id string) string {
    return filepath.Join(GetItemDir(root, id), "research.md")
}

// GetPlanPath returns the plan.md path for a specific item
func GetPlanPath(root string, id string) string {
    return filepath.Join(GetItemDir(root, id), "plan.md")
}

// GetProgressLogPath returns the progress.log path for a specific item
func GetProgressLogPath(root string, id string) string {
    return filepath.Join(GetItemDir(root, id), "progress.log")
}
```

**File**: `pkg/fs/json.go`
**Changes**: Implement JSON read/write operations

```go
package fs

import (
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
)

// ReadJSON reads and unmarshals a JSON file
func ReadJSON(path string, v interface{}) error {
    data, err := os.ReadFile(path)
    if err != nil {
        return err
    }

    if err := json.Unmarshal(data, v); err != nil {
        return fmt.Errorf("failed to parse %s: %w", filepath.Base(path), err)
    }

    return nil
}

// WriteJSON marshals and writes a JSON file atomically
func WriteJSON(path string, v interface{}) error {
    // Marshal with indentation
    data, err := json.MarshalIndent(v, "", "  ")
    if err != nil {
        return err
    }

    // Create parent directory if needed
    dir := filepath.Dir(path)
    if err := os.MkdirAll(dir, 0755); err != nil {
        return err
    }

    // Write to temporary file
    tmpPath := path + ".tmp"
    if err := os.WriteFile(tmpPath, data, 0644); err != nil {
        return err
    }

    // Rename for atomicity
    return os.Rename(tmpPath, path)
}
```

#### 3. Package `internal/config`
**File**: `internal/config/loader.go`
**Changes**: Implement configuration loading with defaults

```go
package config

import (
    "wreckit/pkg/fs"
    "wreckit/pkg/models"
)

var (
    // DefaultConfig is the default configuration
    DefaultConfig = &models.Config{
        SchemaVersion:  1,
        BaseBranch:     "main",
        BranchPrefix:   "wreckit/",
        MergeMode:      models.MergeModePR,
        Agent: models.AgentConfig{
            Mode:             models.AgentModeSDK,
            Command:          "claude",
            Args:             []string{},
            CompletionSignal: "<promise>COMPLETE</promise>",
        },
        MaxIterations:  100,
        TimeoutSeconds: 3600,
    }
)

// LoadConfig loads the configuration from .wreckit/config.json
// If the file doesn't exist, returns default config
func LoadConfig(root string) (*models.Config, error) {
    configPath := fs.GetConfigPath(root)

    var cfg models.Config
    if err := fs.ReadJSON(configPath, &cfg); err != nil {
        if os.IsNotExist(err) {
            return DefaultConfig, nil
        }
        return nil, err
    }

    return &cfg, nil
}

// SaveConfig saves the configuration to .wreckit/config.json
func SaveConfig(root string, cfg *models.Config) error {
    configPath := fs.GetConfigPath(root)
    return fs.WriteJSON(configPath, cfg)
}
```

#### 4. Package `internal/errors`
**File**: `internal/errors/errors.go`
**Changes**: Define sentinel errors

```go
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
)
```

### Success Criteria:

#### Automated Verification:
- [ ] `go build ./pkg/...` compiles without errors
- [ ] `go test ./pkg/... -v` passes all unit tests
- [ ] `go vet ./pkg/...` finds no issues
- [ ] Can successfully load config from JSON file
- [ ] Path resolution finds repo root correctly
- [ ] JSON marshaling/unmarshaling preserves all fields

#### Manual Verification:
- [ ] Create a test `.wreckit/config.json` file and load it
- [ ] Verify path resolution from various directories in a repo
- [ ] Test JSON read/write with all model types
- [ ] Confirm validation catches invalid state transitions
- [ ] Check that default config matches TypeScript version exactly

**Note**: Complete all automated verification, then pause for manual confirmation before proceeding to next phase.

---

## Phase 2: Infrastructure - Git and Agent Process Spawning

### Overview
Implement Git operations wrapper and agent process runner. These are the infrastructure components that enable the workflow engine to interact with Git and spawn the Claude CLI.

### Changes Required:

#### 1. Package `pkg/git`
**File**: `pkg/git/git.go`
**Changes**: Port Git operations from `src/git/index.ts`

```go
package git

import (
    "bufio"
    "fmt"
    "os"
    "os/exec"
    "strings"
)

type Options struct {
    Cwd    string
    DryRun bool
}

type CommandResult struct {
    Stdout   string
    ExitCode int
}

func RunCommand(args []string, opts Options) (CommandResult, error) {
    if opts.DryRun {
        return CommandResult{}, nil
    }

    cmd := exec.Command("git", args...)
    cmd.Dir = opts.Cwd

    stdout, err := cmd.Output()
    if err != nil {
        exitCode := 0
        if exitError, ok := err.(*exec.ExitError); ok {
            exitCode = exitError.ExitCode()
        }
        return CommandResult{ExitCode: exitCode}, err
    }

    return CommandResult{
        Stdout:   string(stdout),
        ExitCode: 0,
    }, nil
}

func EnsureBranch(branchName string, opts Options) error {
    // Check if branch exists
    result, _ := RunCommand([]string{"rev-parse", "--verify", branchName}, opts)
    if result.ExitCode == 0 {
        // Branch exists, checkout
        _, err := RunCommand([]string{"checkout", branchName}, opts)
        return err
    }

    // Create new branch
    _, err := RunCommand([]string{"checkout", "-b", branchName}, opts)
    return err
}

func CommitAll(message string, opts Options) error {
    _, err := RunCommand([]string{"add", "-A"}, opts)
    if err != nil {
        return err
    }

    _, err = RunCommand([]string{"commit", "-m", message}, opts)
    return err
}

func PushBranch(branchName string, opts Options) error {
    _, err := RunCommand([]string{"push", "-u", "origin", branchName}, opts)
    return err
}
```

**File**: `pkg/git/gh.go`
**Changes**: Implement GitHub CLI operations

```go
package git

import (
    "encoding/json"
    "fmt"
)

type PrResult struct {
    URL     string
    Number  int
    Created bool
}

func CreateOrUpdatePr(baseBranch, branchName, body string, opts Options) (PrResult, error) {
    // Check if PR already exists
    listResult, _ := RunCommand([]string{
        "pr", "list",
        "--head", branchName,
        "--json", "number,url,state",
    }, opts)

    // Parse JSON output to check for existing PR
    var prs []struct {
        Number int    `json:"number"`
        URL    string `json:"url"`
        State  string `json:"state"`
    }
    json.Unmarshal([]byte(listResult.Stdout), &prs)

    if len(prs) > 0 {
        // Update existing PR
        RunCommand([]string{
            "pr", "edit", fmt.Sprint(prs[0].Number),
            "--body", body,
        }, opts)
        return PrResult{
            URL:     prs[0].URL,
            Number:  prs[0].Number,
            Created: false,
        }, nil
    }

    // Create new PR
    createResult, err := RunCommand([]string{
        "pr", "create",
        "--base", baseBranch,
        "--head", branchName,
        "--body", body,
        "--json", "number,url",
    }, opts)

    var newPr struct {
        Number int    `json:"number"`
        URL    string `json:"url"`
    }
    json.Unmarshal([]byte(createResult.Stdout), &newPr)

    return PrResult{
        URL:     newPr.URL,
        Number:  newPr.Number,
        Created: true,
    }, err
}

func IsPrMerged(prNumber int, opts Options) bool {
    result, _ := RunCommand([]string{
        "pr", "view", fmt.Sprint(prNumber),
        "--json", "merged",
    }, opts)

    var view struct {
        Merged bool `json:"merged"`
    }
    json.Unmarshal([]byte(result.Stdout), &view)

    return view.Merged
}
```

#### 2. Package `pkg/agent`
**File**: `pkg/agent/runner.go`
**Changes**: Implement agent process runner

```go
package agent

import (
    "bufio"
    "context"
    "fmt"
    "os"
    "os/exec"
    "strings"
    "sync"
    "time"
)

type Config struct {
    Command          string
    Args             []string
    CompletionSignal string
    TimeoutSeconds   int
    MaxIterations    int
}

type Result struct {
    Success           bool
    Output            string
    TimedOut          bool
    ExitCode          int
    CompletionDetected bool
}

type Runner struct {
    config    Config
    cancel    context.CancelFunc
    mu        sync.Mutex
    completed bool
}

func NewRunner(cfg Config) *Runner {
    return &Runner{
        config: cfg,
    }
}

func (r *Runner) Run(ctx context.Context, prompt string, opts RunOptions) (Result, error) {
    args := append(r.config.Args, prompt)

    cmd := exec.CommandContext(ctx, r.config.Command, args...)
    cmd.Dir = opts.Cwd

    stdin, _ := cmd.StdinPipe()
    stdout, _ := cmd.StdoutPipe()
    stderr, _ := cmd.StderrPipe()

    if err := cmd.Start(); err != nil {
        return Result{}, err
    }

    // Write prompt to stdin
    stdin.Write([]byte(prompt))
    stdin.Close()

    // Read output
    var output strings.Builder
    var completionDetected bool

    scanner := bufio.NewScanner(stdout)
    for scanner.Scan() {
        line := scanner.Text()
        output.WriteString(line)
        output.WriteString("\n")

        if opts.OnStdout != nil {
            opts.OnStdout(line)
        }

        if strings.Contains(line, r.config.CompletionSignal) {
            completionDetected = true
        }
    }

    // Wait for command to finish
    err := cmd.Wait()

    return Result{
        Success:           err == nil,
        Output:            output.String(),
        TimedOut:          ctx.Err() == context.DeadlineExceeded,
        ExitCode:          cmd.ProcessState.ExitCode(),
        CompletionDetected: completionDetected,
    }, nil
}

type RunOptions struct {
    Cwd       string
    DryRun    bool
    OnStdout  func(line string)
    OnStderr  func(line string)
}

func (r *Runner) Stop() {
    r.mu.Lock()
    defer r.mu.Unlock()

    if r.cancel != nil {
        r.cancel()
    }
}
```

### Success Criteria:

#### Automated Verification:
- [ ] `go build ./pkg/git/... ./pkg/agent/...` compiles
- [ ] Unit tests for Git operations pass
- [ ] Unit tests for agent runner pass
- [ ] Agent runner spawns `claude` process successfully
- [ ] Git operations execute without errors in test repo

#### Manual Verification:
- [ ] Create a test Git repo and run branch operations
- [ ] Test agent runner with a simple command (e.g., `echo`)
- [ ] Verify completion signal detection in agent output
- [ ] Test agent timeout/cancellation
- [ ] Confirm PR creation works with `gh` CLI

**Note**: Complete automated verification, then manually test Git and agent operations in a real repository.

---

## Phase 3: Core Logic - Workflow Engine

### Overview
Port the 5 phase functions and state machine logic from `src/workflow/itemWorkflow.ts`. This is the heart of the system.

### Changes Required:

#### 1. Package `pkg/prompts`
**File**: `pkg/prompts/template.go`
**Changes**: Port template engine

```go
package prompts

import (
    "regexp"
    "strings"
)

type Variables struct {
    ID               string
    Title            string
    Section          string
    Overview         string
    ItemPath         string
    BranchName       string
    BaseBranch       string
    CompletionSignal string
    SDKMode          bool
    Research         string
    Plan             string
    Prd              string
    Progress         string
}

func Render(template string, vars Variables) string {
    result := template

    // Handle {{#if}} conditionals
    reIf := regexp.MustCompile(`\{\{#if (\w+)\}\}([\s\S]*?)\{\{\/if\}\}`)
    result = reIf.ReplaceAllStringFunc(result, func(match string) string {
        parts := reIf.FindStringSubmatch(match)
        varName := parts[1]
        content := parts[2]

        value := getVarValue(vars, varName)
        if value != "" {
            return content
        }
        return ""
    })

    // Handle {{#ifnot}} conditionals
    reIfNot := regexp.MustCompile(`\{\{#ifnot (\w+)\}\}([\s\S]*?)\{\{\/ifnot\}\}`)
    result = reIfNot.ReplaceAllStringFunc(result, func(match string) string {
        parts := reIfNot.FindStringSubmatch(match)
        varName := parts[1]
        content := parts[2]

        value := getVarValue(vars, varName)
        if value == "" {
            return content
        }
        return ""
    })

    // Handle variable substitution
    result = strings.ReplaceAll(result, "{{id}}", vars.ID)
    result = strings.ReplaceAll(result, "{{title}}", vars.Title)
    result = strings.ReplaceAll(result, "{{section}}", vars.Section)
    result = strings.ReplaceAll(result, "{{overview}}", vars.Overview)
    result = strings.ReplaceAll(result, "{{item_path}}", vars.ItemPath)
    result = strings.ReplaceAll(result, "{{branch_name}}", vars.BranchName)
    result = strings.ReplaceAll(result, "{{base_branch}}", vars.BaseBranch)
    result = strings.ReplaceAll(result, "{{completion_signal}}", vars.CompletionSignal)

    if vars.SDKMode {
        result = strings.ReplaceAll(result, "{{sdk_mode}}", "true")
    } else {
        result = strings.ReplaceAll(result, "{{sdk_mode}}", "")
    }

    if vars.Research != "" {
        result = strings.ReplaceAll(result, "{{research}}", vars.Research)
    }
    if vars.Plan != "" {
        result = strings.ReplaceAll(result, "{{plan}}", vars.Plan)
    }
    if vars.Prd != "" {
        result = strings.ReplaceAll(result, "{{prd}}", vars.Prd)
    }
    if vars.Progress != "" {
        result = strings.ReplaceAll(result, "{{progress}}", vars.Progress)
    }

    return result
}

func getVarValue(vars Variables, name string) string {
    switch name {
    case "id":
        return vars.ID
    case "title":
        return vars.Title
    case "section":
        return vars.Section
    case "overview":
        return vars.Overview
    case "item_path":
        return vars.ItemPath
    case "branch_name":
        return vars.BranchName
    case "base_branch":
        return vars.BaseBranch
    case "completion_signal":
        return vars.CompletionSignal
    case "research":
        return vars.Research
    case "plan":
        return vars.Plan
    case "prd":
        return vars.Prd
    case "progress":
        return vars.Progress
    default:
        return ""
    }
}
```

#### 2. Package `pkg/workflow`
**File**: `pkg/workflow/phases.go`
**Changes**: Implement the 5 phase functions

```go
package workflow

import (
    "context"
    "fmt"
    "os"
    "wreckit/pkg/agent"
    "wreckit/pkg/fs"
    "wreckit/pkg/git"
    "wreckit/pkg/models"
    "wreckit/pkg/prompts"
)

type PhaseResult struct {
    Success bool
    Item    *models.Item
    Error   string
}

type Options struct {
    Root       string
    Config     *models.Config
    DryRun     bool
    MockAgent  bool
    OnOutput   func(line string)
    OnEvent    func(event interface{})
}

// RunPhaseResearch executes the research phase
func RunPhaseResearch(ctx context.Context, item *models.Item, opts Options) (PhaseResult, error) {
    researchPath := fs.GetResearchPath(opts.Root, item.ID)

    // Check idempotency
    if _, err := os.Stat(researchPath); err == nil {
        return PhaseResult{Success: true, Item: item}, nil
    }

    // Build prompt
    itemPath := fs.GetItemDir(opts.Root, item.ID)
    template := loadPromptTemplate("research")
    prompt := prompts.Render(template, prompts.Variables{
        ID:               item.ID,
        Title:            item.Title,
        Section:          item.Section,
        Overview:         item.Overview,
        ItemPath:         itemPath,
        BranchName:       fmt.Sprintf("%s%s", opts.Config.BranchPrefix, item.ID),
        BaseBranch:       opts.Config.BaseBranch,
        CompletionSignal: opts.Config.Agent.CompletionSignal,
    })

    // Run agent
    runner := agent.NewRunner(agent.Config{
        Command:          opts.Config.Agent.Command,
        Args:             opts.Config.Agent.Args,
        CompletionSignal: opts.Config.Agent.CompletionSignal,
        TimeoutSeconds:   opts.Config.TimeoutSeconds,
        MaxIterations:    opts.Config.MaxIterations,
    })

    result, err := runner.Run(ctx, prompt, agent.RunOptions{
        Cwd:      opts.Root,
        DryRun:   opts.DryRun,
        OnStdout: opts.OnOutput,
    })

    if err != nil || !result.Success {
        return PhaseResult{
            Success: false,
            Item:    item,
            Error:   fmt.Sprintf("agent failed: %v", err),
        }, err
    }

    // Transition state
    newItem := *item
    newItem.State = models.StateResearched
    now := time.Now().Format(time.RFC3339)
    newItem.UpdatedAt = now

    return PhaseResult{Success: true, Item: &newItem}, nil
}

// RunPhasePlan executes the plan phase
func RunPhasePlan(ctx context.Context, item *models.Item, opts Options) (PhaseResult, error) {
    planPath := fs.GetPlanPath(opts.Root, item.ID)
    prdPath := fs.GetPrdPath(opts.Root, item.ID)

    // Check idempotency
    hasPlan, _ := os.Stat(planPath)
    hasPrd, _ := os.Stat(prdPath)
    if hasPlan == nil && hasPrd == nil {
        return PhaseResult{Success: true, Item: item}, nil
    }

    // Load research
    researchContent, _ := os.ReadFile(fs.GetResearchPath(opts.Root, item.ID))

    // Build prompt
    template := loadPromptTemplate("plan")
    prompt := prompts.Render(template, prompts.Variables{
        ID:               item.ID,
        Title:            item.Title,
        Overview:         item.Overview,
        ItemPath:         fs.GetItemDir(opts.Root, item.ID),
        BranchName:       fmt.Sprintf("%s%s", opts.Config.BranchPrefix, item.ID),
        BaseBranch:       opts.Config.BaseBranch,
        CompletionSignal: opts.Config.Agent.CompletionSignal,
        Research:         string(researchContent),
    })

    // Run agent
    runner := agent.NewRunner(agent.Config{
        Command:          opts.Config.Agent.Command,
        Args:             opts.Config.Agent.Args,
        CompletionSignal: opts.Config.Agent.CompletionSignal,
        TimeoutSeconds:   opts.Config.TimeoutSeconds,
        MaxIterations:    opts.Config.MaxIterations,
    })

    result, err := runner.Run(ctx, prompt, agent.RunOptions{
        Cwd:      opts.Root,
        DryRun:   opts.DryRun,
        OnStdout: opts.OnOutput,
    })

    if err != nil || !result.Success {
        return PhaseResult{Success: false, Item: item, Error: err.Error()}, err
    }

    // Transition state
    newItem := *item
    newItem.State = models.StatePlanned
    newItem.UpdatedAt = time.Now().Format(time.RFC3339)

    return PhaseResult{Success: true, Item: &newItem}, nil
}

// RunPhaseImplement executes the implement phase
func RunPhaseImplement(ctx context.Context, item *models.Item, opts Options) (PhaseResult, error) {
    // Load PRD
    var prd models.Prd
    if err := fs.ReadJSON(fs.GetPrdPath(opts.Root, item.ID), &prd); err != nil {
        return PhaseResult{Success: false, Item: item, Error: err.Error()}, err
    }

    // Find next pending story
    var nextStory *models.Story
    for i := range prd.UserStories {
        if prd.UserStories[i].Status == models.StoryStatusPending {
            nextStory = &prd.UserStories[i]
            break
        }
    }

    if nextStory == nil {
        // All stories done
        newItem := *item
        newItem.State = models.StateInPr
        newItem.UpdatedAt = time.Now().Format(time.RFC3339)
        return PhaseResult{Success: true, Item: &newItem}, nil
    }

    // Build prompt for this story
    // ... (load plan, PRD, build prompt, run agent)

    return PhaseResult{Success: true, Item: item}, nil
}

// RunPhasePr executes the PR phase
func RunPhasePr(ctx context.Context, item *models.Item, opts Options) (PhaseResult, error) {
    branchName := fmt.Sprintf("%s%s", opts.Config.BranchPrefix, item.ID)

    // Ensure branch
    if err := git.EnsureBranch(branchName, git.Options{Cwd: opts.Root, DryRun: opts.DryRun}); err != nil {
        return PhaseResult{Success: false, Item: item, Error: err.Error()}, err
    }

    // Commit all changes
    if err := git.CommitAll(fmt.Sprintf("Implement %s", item.ID), git.Options{Cwd: opts.Root, DryRun: opts.DryRun}); err != nil {
        return PhaseResult{Success: false, Item: item, Error: err.Error()}, err
    }

    // Push branch
    if err := git.PushBranch(branchName, git.Options{Cwd: opts.Root, DryRun: opts.DryRun}); err != nil {
        return PhaseResult{Success: false, Item: item, Error: err.Error()}, err
    }

    // Create or update PR
    prResult, err := git.CreateOrUpdatePr(opts.Config.BaseBranch, branchName, fmt.Sprintf("Implement %s\n\n%s", item.Title, item.Overview), git.Options{Cwd: opts.Root, DryRun: opts.DryRun})
    if err != nil {
        return PhaseResult{Success: false, Item: item, Error: err.Error()}, err
    }

    // Update item with PR info
    newItem := *item
    newItem.Branch = &branchName
    newItem.PrURL = &prResult.URL
    newItem.PrNumber = &prResult.Number
    newItem.UpdatedAt = time.Now().Format(time.RFC3339)

    return PhaseResult{Success: true, Item: &newItem}, nil
}

// RunPhaseComplete checks if PR is merged
func RunPhaseComplete(ctx context.Context, item *models.Item, opts Options) (PhaseResult, error) {
    if item.PrNumber == nil {
        return PhaseResult{Success: false, Item: item, Error: "no PR number"}, fmt.Errorf("no PR number")
    }

    merged := git.IsPrMerged(*item.PrNumber, git.Options{Cwd: opts.Root, DryRun: opts.DryRun})
    if !merged {
        return PhaseResult{Success: true, Item: item}, nil
    }

    // Transition to done
    newItem := *item
    newItem.State = models.StateDone
    newItem.UpdatedAt = time.Now().Format(time.RFC3339)

    return PhaseResult{Success: true, Item: &newItem}, nil
}

func loadPromptTemplate(name string) string {
    // Load from .wreckit/prompts/ or use bundled template
    // For now, return empty string (will be implemented with template loading)
    return ""
}
```

### Success Criteria:

#### Automated Verification:
- [ ] `go build ./pkg/workflow/... ./pkg/prompts/...` compiles
- [ ] Unit tests for each phase function pass
- [ ] Template engine correctly substitutes variables
- [ ] State transitions are validated
- [ ] Idempotency checks work (skip if artifacts exist)

#### Manual Verification:
- [ ] Run research phase on a test item
- [ ] Verify research.md is created
- [ ] Run plan phase and verify plan.md + prd.json creation
- [ ] Test implement phase with a simple PRD
- [ ] Verify PR phase creates branch and PR

**Note**: Complete automated verification, then manually test each phase end-to-end.

---

## Phase 4: User Interaction - CLI Interface

### Overview
Build the CLI using `cobra` with all subcommands matching the TypeScript version.

### Changes Required:

#### 1. Package `cmd/wreckit`
**File**: `cmd/wreckit/main.go`
**Changes**: Set up cobra CLI

```go
package main

import (
    "os"
    "github.com/spf13/cobra"
    "wreckit/internal/logger"
    "wreckit/pkg/orchestrator"
)

var (
    verbose   bool
    quiet     bool
    debug     bool
    noTui     bool
    tuiDebug  bool
    dryRun    bool
    mockAgent bool
    cwd       string
)

func main() {
    rootCmd := &cobra.Command{
        Use:   "wreckit",
        Short: "Autonomous agent orchestration for turning ideas into PRs",
        RunE:  runOrchestrateAll,
    }

    rootCmd.Flags().BoolVar(&verbose, "verbose", false, "Enable verbose output")
    rootCmd.Flags().BoolVar(&quiet, "quiet", false, "Suppress non-essential output")
    rootCmd.Flags().BoolVar(&debug, "debug", false, "Output structured JSON logs")
    rootCmd.Flags().BoolVar(&noTui, "no-tui", false, "Disable terminal UI")
    rootCmd.Flags().BoolVar(&tuiDebug, "tui-debug", false, "Enable TUI debug mode")
    rootCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Show what would be done")
    rootCmd.Flags().BoolVar(&mockAgent, "mock-agent", false, "Simulate agent responses")
    rootCmd.Flags().StringVar(&cwd, "cwd", "", "Override working directory")

    // Add subcommands
    rootCmd.AddCommand(statusCmd())
    rootCmd.AddCommand(listCmd())
    rootCmd.AddCommand(showCmd())
    rootCmd.AddCommand(researchCmd())
    rootCmd.AddCommand(planCmd())
    rootCmd.AddCommand(implementCmd())
    rootCmd.AddCommand(prCmd())
    rootCmd.AddCommand(completeCmd())
    rootCmd.AddCommand(nextCmd())

    if err := rootCmd.Execute(); err != nil {
        os.Exit(1)
    }
}

func runOrchestrateAll(cmd *cobra.Command, args []string) error {
    log := logger.New(verbose, quiet, debug)

    result, err := orchestrator.OrchestrateAll(orchestrator.Options{
        Force:    false,
        DryRun:   dryRun,
        NoTui:    noTui,
        MockAgent: mockAgent,
        Cwd:      cwd,
    }, log)

    if err != nil {
        return err
    }

    if len(result.Completed) > 0 {
        log.Info("Completed %d items", len(result.Completed))
    }
    if len(result.Failed) > 0 {
        log.Warn("Failed %d items", len(result.Failed))
        for _, id := range result.Failed {
            log.Warn("  - %s", id)
        }
    }

    return nil
}
```

**File**: `cmd/wreckit/commands.go`
**Changes**: Implement subcommands

```go
package main

import (
    "github.com/spf13/cobra"
    "wreckit/pkg/workflow"
)

func statusCmd() *cobra.Command {
    return &cobra.Command{
        Use:   "status",
        Short: "Show current status",
        RunE: func(cmd *cobra.Command, args []string) error {
            // Load and display item status
            return nil
        },
    }
}

func listCmd() *cobra.Command {
    return &cobra.Command{
        Use:   "list",
        Short: "List all items",
        RunE: func(cmd *cobra.Command, args []string) error {
            // List all items
            return nil
        },
    }
}

func showCmd() *cobra.Command {
    return &cobra.Command{
        Use:   "show <id>",
        Short: "Show item details",
        Args:  cobra.ExactArgs(1),
        RunE: func(cmd *cobra.Command, args []string) error {
            // Show item details
            return nil
        },
    }
}

func researchCmd() *cobra.Command {
    return &cobra.Command{
        Use:   "research <id>",
        Short: "Run research phase",
        Args:  cobra.ExactArgs(1),
        RunE: func(cmd *cobra.Command, args []string) error {
            // Run research phase
            return nil
        },
    }
}

// ... (implement other subcommands similarly)
```

#### 2. Package `pkg/orchestrator`
**File**: `pkg/orchestrator/orchestrator.go`
**Changes**: Implement main orchestration loop

```go
package orchestrator

import (
    "context"
    "wreckit/internal/config"
    "wreckit/internal/logger"
    "wreckit/pkg/fs"
    "wreckit/pkg/models"
    "wreckit/pkg/workflow"
)

type Options struct {
    Force     bool
    DryRun    bool
    NoTui     bool
    MockAgent bool
    Cwd       string
}

type Result struct {
    Completed []string
    Failed    []string
    Remaining []string
}

func OrchestrateAll(opts Options, log *logger.Logger) (Result, error) {
    // Find repo root
    root, err := fs.FindRepoRoot(opts.Cwd)
    if err != nil {
        return Result{}, err
    }

    // Load config
    cfg, err := config.LoadConfig(root)
    if err != nil {
        return Result{}, err
    }

    // Load all items
    itemsDir := fs.GetItemsDir(root)
    items, err := loadAllItems(itemsDir)
    if err != nil {
        return Result{}, err
    }

    var result Result

    for _, item := range items {
        if item.State == models.StateDone {
            continue
        }

        // Run workflow for this item
        ctx := context.Background()
        phaseResult, err := runNextPhase(ctx, &item, workflow.Options{
            Root:      root,
            Config:    cfg,
            DryRun:    opts.DryRun,
            MockAgent: opts.MockAgent,
        }, log)

        if err != nil || !phaseResult.Success {
            result.Failed = append(result.Failed, item.ID)
        } else {
            result.Completed = append(result.Completed, item.ID)
        }
    }

    return result, nil
}

func runNextPhase(ctx context.Context, item *models.Item, opts workflow.Options, log *logger.Logger) (workflow.PhaseResult, error) {
    switch item.State {
    case models.StateIdea:
        return workflow.RunPhaseResearch(ctx, item, opts)
    case models.StateResearched:
        return workflow.RunPhasePlan(ctx, item, opts)
    case models.StatePlanned:
        return workflow.RunPhaseImplement(ctx, item, opts)
    case models.StateImplementing:
        return workflow.RunPhaseImplement(ctx, item, opts)
    case models.StateInPr:
        return workflow.RunPhaseComplete(ctx, item, opts)
    default:
        return workflow.PhaseResult{}, fmt.Errorf("unexpected state: %s", item.State)
    }
}
```

### Success Criteria:

#### Automated Verification:
- [ ] `go build ./cmd/wreckit` compiles
- [ ] `wreckit --help` shows all commands
- [ ] `wreckit status` runs without errors
- [ ] `wreckit list` displays items
- [ ] All subcommands execute

#### Manual Verification:
- [ ] Run `wreckit` (default orchestrate-all command)
- [ ] Test `wreckit status` shows item states
- [ ] Verify `wreckit research <id>` runs research phase
- [ ] Test all global flags (--verbose, --dry-run, etc.)
- [ ] Confirm error messages are helpful

**Note**: Complete automated verification, then manually test each command.

---

## Phase 5: Visual Feedback - Terminal UI

### Overview
Implement bubbletea-based TUI matching the TypeScript version's features.

### Changes Required:

#### 1. Package `pkg/tui`
**File**: `pkg/tui/model.go`
**Changes**: Define TUI model

```go
package tui

import (
    "github.com/charmbracelet/bubbletea"
)

type Model struct {
    items       []ItemStatus
    currentItem string
    logs        []string
    showLogs    bool
    width       int
    height      int
    quitting    bool
}

type ItemStatus struct {
    ID    string
    Title string
    State string
}

type TickMsg time.Time
type AgentOutputMsg string
type PhaseCompleteMsg struct {
    ItemID string
    Success bool
}

func NewModel() Model {
    return Model{
        showLogs: false,
    }
}

func (m Model) Init() tea.Cmd {
    return tea.Batch(
        tea.SetWindowTitle("wreckit"),
        tickCmd(),
    )
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.KeyMsg:
        switch msg.String() {
        case "q", "ctrl+c":
            m.quitting = true
            return m, tea.Quit
        case "l":
            m.showLogs = !m.showLogs
            return m, nil
        }
    case TickMsg:
        return m, tickCmd()
    case AgentOutputMsg:
        m.logs = append(m.logs, string(msg))
        return m, nil
    case PhaseCompleteMsg:
        // Update item status
        return m, nil
    case teaWindowSizeMsg:
        m.width = msg.Width
        m.height = msg.Height
        return m, nil
    }
    return m, nil
}

func (m Model) View() string {
    if m.quitting {
        return "Goodbye!\n"
    }

    // Build UI
    var s string

    // Item grid
    s += "Items:\n"
    for _, item := range m.items {
        s += fmt.Sprintf("  [%s] %s: %s\n", getStateIcon(item.State), item.ID, item.Title)
    }
    s += "\n"

    // Logs
    if m.showLogs {
        s += "Logs (press 'l' to toggle):\n"
        for _, log := range m.logs {
            s += "  " + log + "\n"
        }
    }

    s += "\nPress 'q' to quit"

    return s
}

func tickCmd() tea.Cmd {
    return tea.Tick(time.Second, func(t time.Time) tea.Msg {
        return TickMsg(t)
    })
}

func getStateIcon(state string) string {
    switch state {
    case "idea":
        return "💡"
    case "researched":
        return "🔍"
    case "planned":
        return "📋"
    case "implementing":
        return "🔧"
    case "in_pr":
        return "🔀"
    case "done":
        return "✅"
    default:
        return "❓"
    }
}
```

**File**: `pkg/tui/tui.go`
**Changes**: TUI runner

```go
package tui

import (
    "tea"
    "os"
)

func Run(opts Options) error {
    p := tea.NewProgram(
        NewModel(),
        tea.WithAltScreen(),
        tea.WithMouseCellMotion(),
    )

    if _, err := p.Run(); err != nil {
        return err
    }

    return nil
}

type Options struct {
    NoTui bool
}
```

### Success Criteria:

#### Automated Verification:
- [ ] `go build ./pkg/tui/...` compiles
- [ ] TUI starts without errors
- [ ] Key bindings work (q to quit, l to toggle logs)

#### Manual Verification:
- [ ] Run TUI and verify item display
- [ ] Test key bindings
- [ ] Verify logs appear when toggled
- [ ] Confirm TUI handles terminal resize
- [ ] Test with multiple items

**Note**: Complete automated verification, then manually test TUI functionality.

---

## Phase 6: Quality Assurance - Testing and Polish

### Overview
Write comprehensive tests and polish the implementation.

### Changes Required:

#### 1. Package Tests
**Files**: `*_test.go` for each package
**Changes**: Add unit and integration tests

```go
// pkg/models/item_test.go
package models_test

import (
    "testing"
    "wreckit/pkg/models"
)

func TestValidateStateTransition(t *testing.T) {
    tests := []struct {
        name    string
        current models.WorkflowState
        next    models.WorkflowState
        wantErr bool
    }{
        {"idea to researched", models.StateIdea, models.StateResearched, false},
        {"researched to planned", models.StateResearched, models.StatePlanned, false},
        {"invalid jump", models.StateIdea, models.StateImplementing, true},
        {"backwards", models.StatePlanned, models.StateIdea, true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := models.ValidateStateTransition(tt.current, tt.next)
            if (err != nil) != tt.wantErr {
                t.Errorf("ValidateStateTransition() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

```go
// pkg/workflow/phases_test.go
package workflow_test

import (
    "context"
    "testing"
    "wreckit/pkg/models"
    "wreckit/pkg/workflow"
)

func TestRunPhaseResearch_Idempotent(t *testing.T) {
    // Create test item with existing research.md
    // Run phase twice, verify it skips on second run
}

func TestRunPhasePlan_CreatesPrd(t *testing.T) {
    // Create test item with research.md
    // Run plan phase
    // Verify plan.md and prd.json are created
}
```

#### 2. Integration Tests
**File**: `tests/integration_test.go`
**Changes**: Add end-to-end workflow tests

```go
package tests

import (
    "testing"
    "os/exec"
)

func TestFullWorkflow(t *testing.T) {
    // Create test Git repo
    // Initialize wreckit
    // Create test item
    // Run full workflow: idea -> research -> plan -> implement -> pr -> done
    // Verify each phase produces correct artifacts
}
```

#### 3. Documentation
**File**: `README.md`
**Changes**: Document Go version

```markdown
# Wreckit Go

Autonomous agent orchestration for turning ideas into PRs.

## Installation

```bash
go install github.com/mikehostetler/wreckit_go/cmd/wreckit@latest
```

## Usage

```bash
# Run all items
wreckit

# Check status
wreckit status

# Run specific phase
wreckit research 001-my-item
```
```

### Success Criteria:

#### Automated Verification:
- [ ] All unit tests pass: `go test ./...`
- [ ] Integration tests pass
- [ ] Test coverage > 80%
- [ ] `go vet ./...` finds no issues
- [ ] `golangci-lint run` passes

#### Manual Verification:
- [ ] Run full workflow on test item
- [ ] Verify all artifacts created correctly
- [ ] Test error recovery paths
- [ ] Benchmark performance vs TypeScript version
- [ ] Confirm documentation is complete

**Note**: Complete all tests and documentation, then run final end-to-end verification.

---

## Testing Strategy

### Unit Tests:
- **Data Models**: Validate all structs, JSON marshaling, state transitions
- **File System**: Path resolution, JSON read/write operations
- **Git Operations**: Branch creation, commits, PR creation (mocked)
- **Agent Runner**: Process spawning, output parsing, completion detection
- **Workflow Phases**: Each phase function with various item states
- **Template Engine**: Variable substitution, conditionals

### Integration Tests:
- **Full Workflow**: Run complete workflow from idea to done
- **Git Integration**: Real Git operations in test repo
- **Agent Integration**: Spawn actual `claude` CLI process
- **CLI Commands**: Execute all commands and verify output

### Manual Testing Steps:
1. Initialize wreckit in a test repository
2. Create a test item via `wreckit ideas`
3. Run research phase and verify research.md
4. Run plan phase and verify plan.md + prd.json
5. Run implement phase and verify code changes
6. Run PR phase and verify branch/PR creation
7. Merge PR and run complete phase
8. Verify final state is "done"

## Migration Notes

**For existing TypeScript users:**
1. The Go version uses the exact same `.wreckit/` folder structure
2. Existing `config.json` files are 100% compatible
3. No migration needed - just install Go binary and run
4. Both versions can coexist (use TypeScript version via npm, Go version via binary)

**Data compatibility:**
- JSON schemas are identical
- State enums match exactly
- All artifact filenames match

## References

**Research Document:**
- `/Users/mhostetler/Source/MikeHostetler/wreckit_go/.wreckit/items/001-port-wreckit-from-typescript-to-go/research.md`

**TypeScript Source Code:**
- `src/schemas.ts:1-145` - Data models
- `src/fs/paths.ts:1-91` - Path resolution
- `src/domain/states.ts:12-19` - State machine
- `src/prompts.ts:55-95` - Template engine
- `src/workflow/itemWorkflow.ts:1-868` - Phase implementations
- `src/agent/runner.ts:1-435` - Agent abstraction
- `src/git/index.ts:1-516` - Git operations
- `src/index.ts:1-546` - CLI entry point
- `src/commands/orchestrator.ts:1-218` - Main loop
- `src/tui/` - Terminal UI (React/Ink)

**Key Patterns:**
- Idempotency: Check for artifacts before running phases
- State validation: Enforce linear progression
- Error aggregation: Continue through all items, report failures at end
- Immutable updates: Return new item instances rather than mutating
- Structured logging: JSON output for machine parsing
- Template overrides: `.wreckit/prompts/` overrides bundled templates

**Completion Signal:**
- `<promise>COMPLETE</promise>` - Scanned in agent stdout to detect phase completion
