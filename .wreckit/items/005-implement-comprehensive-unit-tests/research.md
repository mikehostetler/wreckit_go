# Research: Implement comprehensive unit tests

**Date**: 2025-01-15
**Item**: 005-implement-comprehensive-unit-tests

## Research Question
Write full unit tests for all components of the Go Wreckit implementation, covering the data-driven core, SDK wrapper, TUI, and workflow orchestration.

**Motivation:** Comprehensive testing ensures reliability, makes refactoring safer, and provides confidence that the Go port matches TypeScript behavior.

**Success criteria:**
- All core components have unit tests
- Tests cover immutable/idempotent operations
- SDK wrapper behavior is validated
- Workflow loop logic is tested
- TUI interactions are tested

**Technical constraints:**
- Must test in Go
- Should test immutability and idempotency guarantees

**Signals:** priority: medium

## Summary

The Go Wreckit implementation currently has **partial test coverage** across its packages, with significant gaps that need to be addressed. The codebase consists of **23 Go source files** organized into 11 packages under `pkg/`.

**Current test coverage analysis:**
- `pkg/models`: **48.8%** coverage - Good foundation with validation and immutability tests
- `pkg/sdk`: **50.0%** coverage - Client creation and basic operations tested
- `pkg/git`: **17.9%** coverage - Minimal testing, only basic command execution
- `pkg/agent`: **11.8%** coverage - Mock runner tested, but real runner needs coverage
- `pkg/tui`: **22.2%** coverage (with **1 failing test**) - Parser tests exist but incomplete
- `pkg/fs`: **0.0%** coverage - No tests for file system operations
- `pkg/workflow`: **0.0%** coverage - Only placeholder tests, no actual implementation tests
- `pkg/orchestrator`: **0.0%** coverage - No tests for orchestration logic
- `pkg/prompts`: **0.0%** coverage - No tests for template rendering
- `pkg/logger`: **0.0%** coverage - No tests for logging functionality

**Key architectural patterns to test:**
1. **Immutability pattern**: Models use `With*` methods that return cloned instances with updated fields
2. **Idempotency pattern**: Workflow phases check for existing files before executing
3. **Interface-based design**: Agent runners, SDK clients, and TUI components use interfaces for testability
4. **Error handling**: Consistent error wrapping and validation across all packages

**Critical testing gaps:**
1. **File system operations** (`pkg/fs`) - Core to data persistence, needs comprehensive testing
2. **Workflow phases** (`pkg/workflow`) - Business logic for item state transitions
3. **Git operations** (`pkg/git`) - Branch management and PR creation
4. **Orchestration** (`pkg/orchestrator`) - Main workflow loop and decision logic
5. **TUI interactions** (`pkg/tui`) - Question parsing and activity tracking

The implementation follows good testing practices with table-driven tests and clear separation of concerns, but many tests are incomplete placeholders (marked with TODO comments).

## Current State Analysis

### Existing Implementation

The codebase is well-structured for testing with clear separation between business logic and external dependencies:

**Strengths:**
- Interface-based design allows easy mocking (e.g., `agent.Runner` interface)
- Pure functions for validation and data transformation
- Table-driven test patterns where tests exist
- Mock implementations already provided (e.g., `agent.MockRunner`)
- Idempotent operations that check state before acting

**Weaknesses:**
- Many test files contain only TODO placeholders
- No integration tests for end-to-end workflows
- Missing tests for file system operations
- No tests for template rendering
- Failing test in `pkg/tui` (question ID generation)

### Current Test Coverage by Package

#### 1. `pkg/models` (48.8% coverage)

**What's tested** (`pkg/models/item_test.go`):
- `ValidateItem()` - Validates item ID, title, state format (lines 7-57)
- `ValidateStateTransition()` - Ensures valid state progression (lines 59-85)
- `GetNextState()` - Returns next state in workflow (lines 87-109)
- `ValidatePrd()` - Validates PRD structure and stories (lines 111-207)
- `Item.Clone()` - Tests deep copy immutability (lines 209-236)
- `Item.WithState()` - Tests immutable state updates (lines 238-261)

**What's missing**:
- `GetWorkflowStates()` - Not tested
- `Item.IsInProgress()` - Not tested
- `Item.IsComplete()` - Not tested
- `Item.GetBranch()` - Not tested
- `Item.WithError()` - Not tested
- `Item.WithPrInfo()` - Not tested
- `Item.WithSessionID()` - Not tested
- `Item.ClearSession()` - Not tested
- `Config` methods - Not tested
- `ValidateConfig()` - Not tested

**Key files:**
- `pkg/models/item.go:139-187` - Clone implementation for immutability testing
- `pkg/models/item.go:189-233` - With* methods for immutable updates
- `pkg/models/validation.go:15-34` - Item validation logic

#### 2. `pkg/sdk` (50.0% coverage)

**What's tested** (`pkg/sdk/client_test.go`):
- `NewClient()` - Client creation with config (lines 10-34)
- `NewClientDefaults()` - Default model and max turns (lines 36-53)
- `NewClientMissingAPIKey()` - Error handling for missing API key (lines 55-68)
- `ClientSendAnswer()` - Basic send answer test (lines 70-93)

**What's missing**:
- `Client.Query()` - Query execution not tested
- `Client.QueryWithCallback()` - Streaming output not tested
- `Client.CreateSession()` - Session creation not tested
- `Client.ResumeSession()` - Session resumption not tested
- `Client.CloseSession()` - Session cleanup not tested
- `SessionData` persistence - Not tested
- `SDKRunner` implementation - Not tested

**Key files:**
- `pkg/sdk/client.go:23-51` - Client creation
- `pkg/sdk/client.go:74-93` - Query execution
- `pkg/sdk/session.go:22-37` - Session persistence
- `pkg/sdk/runner.go:36-81` - SDK runner implementation

#### 3. `pkg/agent` (11.8% coverage)

**What's tested** (`pkg/agent/runner_test.go`):
- `MockRunner.Run()` - Basic mock runner (lines 9-28)
- `MockRunner` with errors - Error handling (lines 30-45)
- Completion signal detection - Signal parsing (lines 47-78)
- Dry run mode - Dry run behavior (lines 129-150)
- Result fields validation (lines 152-180)

**What's missing**:
- **Real process runner** - `Runner.Run()` with actual command execution
- Timeout handling - Context cancellation not tested
- Stdin/stdout streaming - Output callbacks not tested
- Answer sending - `SendAnswer()` not tested
- Completion signal detection in real runner - Not tested
- Concurrent execution - Thread safety not tested

**Key files:**
- `pkg/agent/runner.go:59-201` - Main run implementation
- `pkg/agent/runner.go:203-211` - Stop method
- `pkg/agent/runner.go:221-239` - SendAnswer method

#### 4. `pkg/git` (17.9% coverage)

**What's tested** (`pkg/git/git_test.go`):
- Basic command execution structure (minimal tests)

**What's missing**:
- `EnsureBranch()` - Branch creation/checkout logic (lines 82-102)
- `CommitAll()` - Staging and committing (lines 104-126)
- `PushBranch()` - Pushing to remote (lines 128-135)
- `GetCurrentBranch()` - Getting current branch (lines 137-144)
- `IsCleanWorkingTree()` - Working tree status (lines 146-153)
- `GetRepoRoot()` - Finding repo root (lines 155-162)
- `HasUncommittedChanges()` - Check for uncommitted changes (lines 164-168)
- **PR operations** - Entire `pkg/git/gh.go` file is untested:
  - `CreateOrUpdatePr()` - PR creation/update (lines 32-86)
  - `IsPrMerged()` - PR merge status (lines 88-103)
  - `GetPrState()` - PR state retrieval (lines 105-124)
  - `MergePr()`, `ClosePr()` - PR lifecycle (lines 126-141)

**Key files:**
- `pkg/git/git.go:24-79` - Command execution
- `pkg/git/git.go:82-102` - Branch management
- `pkg/git/gh.go:32-86` - PR creation/update logic

#### 5. `pkg/tui` (22.2% coverage, 1 failing test)

**What's tested** (`pkg/tui/activity_parser_test.go`, `pkg/tui/question_parser_test.go`):
- Activity parser - Tool execution detection
- Question parser - Question block extraction

**What's failing:**
- `TestGenerateQuestionID` - ID collision due to timing (line 186 in question_parser_test.go)

**What's missing**:
- `Model.Update()` - Message handling logic (lines 171-367)
- `Model.renderHeader()` - Header rendering
- `Model.renderItems()` - Item list rendering
- `Model.renderLogs()` - Log rendering
- `Model.renderSplitPane()` - Split-pane layout
- `Model.renderQuestionModal()` - Question modal
- `Model.updateActivity()` - Activity tracking
- Progress calculation - (lines 516-530)
- Story progress messages - Not tested
- Agent output messages - Not tested

**Key files:**
- `pkg/tui/model.go:125-159` - Model initialization
- `pkg/tui/model.go:171-367` - Update logic
- `pkg/tui/model.go:369-424` - Activity tracking
- `pkg/tui/activity_parser.go:34-76` - Activity parsing
- `pkg/tui/question_parser.go:26-81` - Question parsing

#### 6. `pkg/workflow` (0.0% coverage - only placeholders)

**What exists** (`pkg/workflow/phases_test.go`):
- Placeholder tests with TODO comments (lines 9-42)

**What's missing** (ALL implementation is untested):
- `RunPhaseResearch()` - Research phase execution (lines 35-100)
  - Idempotency check when `research.md` exists
  - Session creation in SDK mode
  - Prompt building
  - Agent execution
- `RunPhasePlan()` - Plan phase execution (lines 103-157)
  - Idempotency check for `plan.md` and `prd.json`
  - PRD validation
- `RunPhaseImplement()` - Implementation phase (lines 160-290)
  - Story iteration logic
  - Story status updates
  - Progress logging
  - State transitions
- `RunPhasePr()` - PR creation (lines 293-342)
  - Branch management
  - Git operations
  - PR info updates
- `RunPhaseComplete()` - Completion check (lines 345-374)
  - PR merge detection
  - Session cleanup

**Key files:**
- `pkg/workflow/phases.go:35-100` - Research phase
- `pkg/workflow/phases.go:103-157` - Plan phase
- `pkg/workflow/phases.go:160-290` - Implement phase
- `pkg/workflow/phases.go:293-342` - PR phase

#### 7. `pkg/fs` (0.0% coverage - NO tests)

**What's missing** (ALL functions need tests):
- `ReadJSON()` - JSON file reading (lines 11-22)
- `WriteJSON()` - Atomic JSON writing (lines 25-46)
- `ReadFile()` - Text file reading (lines 49-55)
- `WriteFile()` - Text file writing (lines 58-66)
- `AppendFile()` - Text file appending (lines 69-84)
- Path management functions - All functions in `pkg/fs/paths.go`

**Key files:**
- `pkg/fs/json.go:11-22` - ReadJSON implementation
- `pkg/fs/json.go:25-46` - WriteJSON with atomic rename
- `pkg/fs/paths.go` - Path construction utilities

#### 8. `pkg/orchestrator` (0.0% coverage - NO tests)

**What's missing** (ALL functions need tests):
- `OrchestrateAll()` - Full workflow orchestration (lines 38-158)
  - Item loading and filtering
  - TUI integration
  - Phase execution
  - Error handling
  - Index rebuilding
- `OrchestrateNext()` - Next item selection (lines 161-236)
  - Priority-based selection
  - Creation time fallback
- `runNextPhase()` - Phase routing (lines 238-261)
- `shouldPrefer()` - Priority comparison (lines 336-356)

**Key files:**
- `pkg/orchestrator/orchestrator.go:38-158` - Main orchestration loop
- `pkg/orchestrator/orchestrator.go:161-236` - Next item orchestration
- `pkg/orchestrator/orchestrator.go:336-356` - Priority comparison logic

#### 9. `pkg/prompts` (0.0% coverage - NO tests)

**What's missing** (ALL functions need tests):
- `Render()` - Template variable substitution (lines 26-106)
  - Conditional rendering (`{{#if}}`, `{{#ifnot}}`)
  - Variable substitution
  - Empty section removal
- `GetTemplate()` - Template retrieval (lines 145-158)
- Template constants - All 5 templates need validation

**Key files:**
- `pkg/prompts/template.go:26-106` - Render implementation
- `pkg/prompts/template.go:160-317` - Template definitions

### Key Files

**Core data structures requiring immutability tests:**
- `pkg/models/item.go:139-187` - Clone method
- `pkg/models/item.go:189-233` - With* methods
- `pkg/models/config.go:44-61` - Config methods

**Business logic requiring comprehensive tests:**
- `pkg/workflow/phases.go:35-422` - All phase implementations
- `pkg/orchestrator/orchestrator.go:38-356` - Orchestration logic
- `pkg/git/git.go:82-168` - Git operations
- `pkg/git/gh.go:32-148` - GitHub CLI operations

**Parsers requiring edge case tests:**
- `pkg/tui/activity_parser.go:34-92` - Activity event parsing
- `pkg/tui/question_parser.go:26-96` - Question parsing

**File operations requiring robustness tests:**
- `pkg/fs/json.go:11-84` - JSON I/O operations
- `pkg/fs/paths.go` - Path construction

## Technical Considerations

### Dependencies

**External dependencies:**
- `github.com/charmbracelet/bubbletea` - TUI framework (needs table-driven tests)
- `github.com/charmbracelet/bubbles` - TUI components
- `github.com/connerohnesorge/claude-agent-sdk-go` - Claude SDK (needs interface-based mocking)
- `github.com/spf13/cobra` - CLI framework (command-level tests only)

**Internal dependencies:**
- `pkg/models` - Foundation for all packages
- `pkg/fs` - Used by workflow, orchestrator, SDK
- `pkg/git` - Used by workflow phases
- `pkg/agent` - Used by workflow, SDK runner
- `pkg/prompts` - Used by workflow phases
- `pkg/tui` - Used by orchestrator

### Patterns to Follow

**1. Table-driven tests:**
```go
// From pkg/models/item_test.go:7-57
func TestValidateItem(t *testing.T) {
    tests := []struct {
        name    string
        item    *Item
        wantErr bool
    }{
        // ... test cases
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
```

**2. Immutability testing:**
```go
// From pkg/models/item_test.go:209-236
func TestItemClone(t *testing.T) {
    original := &Item{...}
    clone := original.Clone()
    // Verify slices are independent
    clone.SuccessCriteria[0] = "modified"
    if original.SuccessCriteria[0] == "modified" {
        t.Error("Modifying clone affected original")
    }
}
```

**3. Interface-based mocking:**
```go
// From pkg/agent/runner.go:242-256
type MockRunner struct {
    Output string
    Error  error
}
func (m *MockRunner) Run(ctx context.Context, prompt string, opts RunOptions) (Result, error) {
    return Result{Success: m.Error == nil, Output: m.Output}, m.Error
}
```

**4. Idempotency testing:**
Test that operations can be run multiple times safely:
```go
// Expected pattern for workflow phases
func TestRunPhaseResearch_Idempotent(t *testing.T) {
    // Create item with existing research.md
    // Verify phase skips without running agent
}
```

**5. Test helpers and fixtures:**
- Use `t.TempDir()` for file system tests
- Use `t.Parallel()` for independent tests
- Create reusable test fixtures in `testdata/` directories

### Go Testing Best Practices to Apply

1. **Subtests for organization** - Use `t.Run()` for grouping related test cases
2. **Table-driven tests** - For multiple similar test cases
3. **Golden file tests** - For template rendering and output formatting
4. **Race detection** - Run tests with `-race` flag to catch concurrency issues
5. **Coverage targets** - Aim for 80%+ coverage per package
6. **Benchmark tests** - For performance-critical code (e.g., JSON parsing)

## Risks and Mitigations

| Risk | Impact | Mitigation |
|------|--------|------------|
| **External dependencies hard to test** | High | Use interface-based design with mock implementations. Already well-implemented in agent package. |
| **File system operations are side-effects** | High | Use `t.TempDir()` for isolated test environments. Test error conditions (permissions, disk full, etc.). |
| **Git operations require git repo** | Medium | Create temporary git repos in tests. Use `git init` in setup. Mock git commands for error cases. |
| **SDK requires API keys** | High | SDK client already handles missing API keys gracefully. Use mock SDK client for most tests. |
| **TUI tests may be flaky** | Medium | Decouple rendering logic from state management. Test state updates separately from view rendering. |
| **Question ID generation collision** | Low | Already identified as failing test. Fix by using deterministic IDs in tests or mocking time. |
| **Time-dependent tests** | Medium | Mock time using interfaces or fixed timestamps. Use deterministic ID generation. |
| **Concurrent code race conditions** | Medium | Run tests with `-race` flag. Test concurrent access to shared state (e.g., agent runners). |

## Recommended Approach

### Phase 1: Foundation Tests (Priority: HIGH)

**Goal:** Test core data structures and utilities that other packages depend on.

1. **Complete `pkg/models` tests** (target: 80%+ coverage)
   - Test remaining `Item` methods (`IsInProgress`, `IsComplete`, `GetBranch`, etc.)
   - Test `With*` methods for immutability guarantees
   - Test `Config` validation and helper methods
   - Test state transition edge cases

2. **Add `pkg/fs` tests** (target: 80%+ coverage)
   - Test `ReadJSON`/`WriteJSON` with various JSON structures
   - Test atomic write guarantees (temp file + rename)
   - Test error conditions (invalid JSON, permission errors, etc.)
   - Test path construction utilities
   - Use `t.TempDir()` for file system isolation

3. **Add `pkg/prompts` tests** (target: 80%+ coverage)
   - Test variable substitution
   - Test conditional rendering (`{{#if}}`, `{{#ifnot}}`)
   - Test empty section removal
   - Use golden files for template output validation

### Phase 2: Business Logic Tests (Priority: HIGH)

**Goal:** Test workflow orchestration and phase execution.

4. **Complete `pkg/workflow` tests** (target: 70%+ coverage)
   - Implement TODO placeholders in `phases_test.go`
   - Test each phase's idempotency (skip if files exist)
   - Test state transitions
   - Test error handling
   - Mock agent runner, git operations, and file system
   - Test edge cases (missing files, invalid PRD, etc.)

5. **Add `pkg/orchestrator` tests** (target: 70%+ coverage)
   - Test `OrchestrateAll()` with mock dependencies
   - Test `OrchestrateNext()` priority selection logic
   - Test `shouldPrefer()` comparison function
   - Test index rebuilding
   - Test error recovery (continue on individual item failure)

### Phase 3: Integration Tests (Priority: MEDIUM)

**Goal:** Test external service integrations and complex interactions.

6. **Complete `pkg/git` tests** (target: 70%+ coverage)
   - Create temporary git repos for testing
   - Test branch operations (`EnsureBranch`, `GetCurrentBranch`)
   - Test commit operations (`CommitAll`, `HasUncommittedChanges`)
   - Test PR operations (`CreateOrUpdatePr`, `IsPrMerged`)
   - Test error conditions (no git repo, network failures)

7. **Complete `pkg/agent` tests** (target: 70%+ coverage)
   - Test real `Runner` with mock commands
   - Test timeout and cancellation
   - Test stdout/stderr streaming
   - Test completion signal detection
   - Test concurrent answer sending

8. **Complete `pkg/sdk` tests** (target: 70%+ coverage)
   - Test `Query()` execution
   - Test `QueryWithCallback()` streaming
   - Test session lifecycle (create, resume, close, delete)
   - Test `SDKRunner` implementation
   - Mock Claude SDK client to avoid API calls

### Phase 4: UI Tests (Priority: MEDIUM)

**Goal:** Test TUI parsing and rendering logic.

9. **Fix and complete `pkg/tui` tests** (target: 60%+ coverage)
   - Fix failing `TestGenerateQuestionID` (use deterministic IDs)
   - Test `Model.Update()` with all message types
   - Test rendering methods (use golden files for output)
   - Test activity tracking
   - Test question parsing with edge cases
   - Test progress calculation

### Phase 5: Cross-Cutting Concerns (Priority: LOW)

**Goal:** Test concerns that span multiple packages.

10. **Add integration tests**
    - Test end-to-end workflow with mock agent
    - Test item lifecycle from idea to done
    - Test error recovery across phases
    - Test concurrent item processing

11. **Add benchmark tests**
    - Benchmark JSON parsing for large items
    - Benchmark template rendering
    - Benchmark file I/O operations

### Testing Strategy Details

**File system testing:**
```go
func TestWriteJSON(t *testing.T) {
    dir := t.TempDir()
    path := filepath.Join(dir, "test.json")

    data := map[string]string{"key": "value"}
    err := WriteJSON(path, data)

    if err != nil {
        t.Fatalf("WriteJSON failed: %v", err)
    }

    // Verify file exists and has correct content
    content, _ := os.ReadFile(path)
    // ... assertions
}
```

**Git operations testing:**
```go
func TestEnsureBranch(t *testing.T) {
    repo := t.TempDir()
    // Initialize git repo
    exec.Command("git", "-C", repo, "init").Run()
    exec.Command("git", "-C", repo, "config", "user.name", "Test").Run()
    exec.Command("git", "-C", repo, "config", "user.email", "test@test.com").Run()

    // Test branch creation
    err := EnsureBranch("test-branch", Options{Cwd: repo})
    if err != nil {
        t.Fatalf("EnsureBranch failed: %v", err)
    }

    // Verify branch exists
    // ... assertions
}
```

**Mocking for workflow tests:**
```go
func TestRunPhaseResearch(t *testing.T) {
    // Create temporary directory structure
    root := t.TempDir()
    item := &models.Item{ID: "001-test", Title: "Test", State: models.StateIdea}

    // Mock agent runner
    mockAgent := &agent.MockRunner{
        Output: "Research complete\n<promise>COMPLETE</promise>",
    }

    // Run phase with mocks
    // ... test implementation
}
```

**TUI testing with golden files:**
```go
func TestModelView(t *testing.T) {
    model := NewModel()
    // Setup model state

    got := model.View()

    // Compare with golden file
    golden := filepath.Join("testdata", "view.golden")
    if *updateGolden {
        os.WriteFile(golden, []byte(got), 0644)
    }

    want, _ := os.ReadFile(golden)
    if got != string(want) {
        t.Errorf("View() mismatch\nGot:\n%s\nWant:\n%s", got, want)
    }
}
```

## Open Questions

1. **Should we add integration tests that run actual git commands?**
   - Yes, but use temporary directories and clean up thoroughly
   - Mock git for error condition tests

2. **How to handle SDK tests that require API keys?**
   - Use mock SDK client for most tests
   - Add integration tests that can be skipped if no API key is present
   - Use build tags to separate unit tests from integration tests

3. **Should we add property-based testing (e.g., using `quick` package)?**
   - Could be valuable for immutability properties
   - Consider for validation functions

4. **What's the target coverage percentage?**
   - Aim for 80%+ coverage per package
   - 100% coverage for critical paths (state transitions, file operations)
   - Accept lower coverage for UI rendering code (harder to test)

5. **How to test concurrent code safely?**
   - Run tests with `-race` flag
   - Add explicit concurrency tests for agent runners
   - Use `sync.WaitGroup` to coordinate goroutines in tests

6. **Should we add fuzzing tests?**
   - Consider for parser functions (activity, question)
   - Consider for JSON unmarshaling
   - Use Go 1.18+ fuzzing support

7. **How to organize test files?**
   - Keep `*_test.go` files next to implementation
   - Add `testdata/` directories for golden files and fixtures
   - Consider adding `pkg/testing/` package for shared test utilities

8. **Should we test error messages for correctness?**
   - Test that errors are returned, not necessarily exact messages
   - Test error types (e.g., `ErrInvalidState`)
   - Document expected error behaviors in code comments

## Implementation Checklist

- [ ] Fix failing `TestGenerateQuestionID` in `pkg/tui`
- [ ] Complete `pkg/models` tests (add missing method tests)
- [ ] Add `pkg/fs` tests (all functions)
- [ ] Add `pkg/prompts` tests (rendering and templates)
- [ ] Implement `pkg/workflow` tests (replace TODOs)
- [ ] Add `pkg/orchestrator` tests (orchestration logic)
- [ ] Complete `pkg/git` tests (branch and PR operations)
- [ ] Complete `pkg/agent` tests (real runner, timeouts)
- [ ] Complete `pkg/sdk` tests (query, sessions, SDK runner)
- [ ] Complete `pkg/tui` tests (model updates, rendering)
- [ ] Add integration tests (end-to-end workflows)
- [ ] Add benchmark tests (performance-critical code)
- [ ] Set up CI/CD to run tests with coverage reporting
- [ ] Add race detection to test suite
- [ ] Document testing guidelines in project README
