# Implement comprehensive unit tests Implementation Plan

## Overview

This plan implements comprehensive unit tests for the Go Wreckit implementation to ensure reliability, enable safe refactoring, and provide confidence that the Go port matches TypeScript behavior. The current codebase has **partial test coverage** ranging from 0% to 50% across 12 packages, with several critical gaps in file system operations, workflow orchestration, and Git operations.

**Current test coverage:**
- `pkg/models`: 48.8% - Good foundation
- `pkg/sdk`: 50.0% - Basic operations tested
- `pkg/agent`: 11.8% - Mock runner only
- `pkg/git`: 17.9% - Minimal testing
- `pkg/tui`: 22.2% - 1 failing test
- `pkg/fs`, `pkg/workflow`, `pkg/orchestrator`, `pkg/prompts`, `pkg/logger`: 0.0% - No tests

## Current State Analysis

The Go Wreckit implementation consists of **20 Go source files** across 12 packages. The codebase is well-structured for testing with:

**Strengths:**
- Interface-based design allows easy mocking (e.g., `agent.Runner` interface)
- Pure functions for validation and data transformation
- Table-driven test patterns where tests exist
- Mock implementations already provided (e.g., `agent.MockRunner`)
- Idempotent operations that check state before acting

**Critical gaps:**
1. **File system operations** (`pkg/fs`) - 0% coverage, core to data persistence
2. **Workflow phases** (`pkg/workflow`) - 0% coverage, only TODO placeholders
3. **Git operations** (`pkg/git`) - 17.9% coverage, PR operations untested
4. **Orchestration** (`pkg/orchestrator`) - 0% coverage, main workflow loop untested
5. **TUI interactions** (`pkg/tui`) - 22.2% coverage with 1 failing test
6. **Prompts** (`pkg/prompts`) - 0% coverage, template rendering untested

### Key Discoveries

**Immutability pattern** - `pkg/models/item.go:139-232`
- All `With*` methods return cloned instances with updated fields
- `Clone()` method performs deep copy of slices and pointer fields
- Must test that modifying clones doesn't affect originals

**Idempotency pattern** - `pkg/workflow/phases.go:35-100`
- Research phase checks if `research.md` exists before running agent
- Plan phase checks if `plan.md` and `prd.json` exist
- Implement phase checks story status before running
- Must test that phases skip safely when files exist

**Interface-based design** - `pkg/agent/runner.go:42-50`
- `Runner` interface with `Run()` and `Stop()` methods
- `MockRunner` implementation for testing
- Real runner executes commands via `exec.Command`
- Must test both mock and real runners

**Error handling pattern** - throughout codebase
- Consistent error wrapping with `fmt.Errorf("...: %w", err)`
- ValidationError types for validation failures
- Must test error conditions and error wrapping

### Specific Files Requiring Tests

**Critical path files (must have 80%+ coverage):**
- `pkg/fs/json.go` - All JSON I/O operations
- `pkg/workflow/phases.go` - All 5 workflow phases
- `pkg/orchestrator/orchestrator.go` - Main orchestration loop
- `pkg/git/git.go` - Branch and commit operations
- `pkg/git/gh.go` - PR operations

**Supporting files (target 70%+ coverage):**
- `pkg/agent/runner.go` - Real process runner
- `pkg/sdk/client.go` - SDK client operations
- `pkg/tui/model.go` - TUI state management
- `pkg/prompts/template.go` - Template rendering

**Utility files (target 60%+ coverage):**
- `pkg/models/item.go` - Remaining Item methods
- `pkg/models/validation.go` - Validation functions
- `pkg/tui/activity_parser.go` - Activity parsing
- `pkg/tui/question_parser.go` - Question parsing

## Desired End State

After implementation, the project will have:

1. **Comprehensive test coverage** - 80%+ coverage for all packages except TUI (60%+)
2. **All tests passing** - Fix the failing `TestGenerateQuestionID` test
3. **Idempotency verified** - All workflow phases tested for idempotent behavior
4. **Immutability verified** - All `With*` and `Clone()` methods tested
5. **Error paths tested** - Error conditions and edge cases covered
6. **Race-free code** - All tests pass with `-race` flag
7. **Documented testing patterns** - Examples for future contributors

### Verification

Run tests with coverage:
```bash
go test ./... -cover -race
```

Expected coverage targets:
- `pkg/models`: 80%+
- `pkg/fs`: 80%+
- `pkg/prompts`: 80%+
- `pkg/workflow`: 70%+
- `pkg/orchestrator`: 70%+
- `pkg/git`: 70%+
- `pkg/agent`: 70%+
- `pkg/sdk`: 70%+
- `pkg/tui`: 60%+

## What We're NOT Doing

To prevent scope creep, this plan explicitly excludes:

- **End-to-end integration tests** - Testing with real Claude SDK API calls
- **Performance benchmarks** - Not in scope (can be added later)
- **Property-based testing** - Using `quick` or similar packages
- **Fuzzing tests** - Go 1.18+ fuzzing support (future enhancement)
- **CLI command tests** - `cmd/wreckit/main.go` is out of scope
- **Manual testing procedures** - Only automated unit tests
- **Test documentation** - No separate testing guide (code comments only)

## Implementation Approach

The implementation follows a **layered testing strategy**, starting with foundation packages that others depend on, then moving to business logic, and finally integration concerns. This approach allows incremental validation and minimizes risk.

### Testing Patterns to Follow

**1. Table-driven tests** (from `pkg/models/item_test.go:7-57`):
```go
func TestValidateItem(t *testing.T) {
    tests := []struct {
        name    string
        item    *Item
        wantErr bool
    }{
        {"valid item", &Item{...}, false},
        {"empty ID", &Item{...}, true},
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

**2. Immutability testing** (from `pkg/models/item_test.go:209-236`):
```go
func TestItemClone(t *testing.T) {
    original := &Item{...}
    clone := original.Clone()
    // Modify clone
    clone.SuccessCriteria[0] = "modified"
    // Verify original unchanged
    if original.SuccessCriteria[0] == "modified" {
        t.Error("Modifying clone affected original")
    }
}
```

**3. Idempotency testing**:
```go
func TestRunPhaseResearch_Idempotent(t *testing.T) {
    // Create item with existing research.md
    // Verify phase skips without running agent
    dir := t.TempDir()
    item := &Item{ID: "001", State: StateIdea}
    // Create existing research file
    researchPath := filepath.Join(dir, ".wreckit/items/001/research.md")
    os.WriteFile(researchPath, []byte("existing research"), 0644)

    result, err := RunPhaseResearch(ctx, item, Options{Root: dir})
    // Should skip and return researched state
    if result.Item.State != StateResearched {
        t.Error("Expected researched state")
    }
}
```

**4. File system testing** (using `t.TempDir()`):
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
}
```

**5. Git operations testing** (with temporary repos):
```go
func TestEnsureBranch(t *testing.T) {
    repo := t.TempDir()
    // Initialize git repo
    exec.Command("git", "-C", repo, "init").Run()
    exec.Command("git", "-C", repo, "config", "user.name", "Test").Run()
    exec.Command("git", "-C", repo, "config", "user.email", "test@test.com").Run()

    err := EnsureBranch("test-branch", Options{Cwd: repo})
    if err != nil {
        t.Fatalf("EnsureBranch failed: %v", err)
    }
    // Verify branch exists
}
```

---

## Phase 1: Foundation Tests (Priority: HIGH)

**Goal:** Test core data structures and utilities that other packages depend on.

### 1.1 Complete `pkg/models` tests

**File**: `pkg/models/item_test.go`
**Current coverage**: 48.8%
**Target coverage**: 80%+

**Changes Required**:

Add tests for missing `Item` methods:

```go
// Test Item.IsInProgress()
func TestItemIsInProgress(t *testing.T) {
    tests := []struct {
        name     string
        state    WorkflowState
        expected bool
    }{
        {"implementing", StateImplementing, true},
        {"in_pr", StateInPr, true},
        {"idea", StateIdea, false},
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

// Test Item.IsComplete()
func TestItemIsComplete(t *testing.T) {
    tests := []struct {
        name     string
        state    WorkflowState
        expected bool
    }{
        {"done", StateDone, true},
        {"implementing", StateImplementing, false},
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

// Test Item.GetBranch()
func TestItemGetBranch(t *testing.T) {
    branch := "custom-branch"
    item := &Item{Branch: &branch}
    if item.GetBranch("prefix-") != "custom-branch" {
        t.Error("Expected custom branch")
    }

    item2 := &Item{ID: "001", Branch: nil}
    if item2.GetBranch("prefix-") != "prefix-001" {
        t.Error("Expected default branch")
    }
}

// Test Item.WithError()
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
}

// Test Item.WithPrInfo()
func TestItemWithPrInfo(t *testing.T) {
    item := &Item{ID: "001"}
    updated := item.WithPrInfo(123, "https://github.com/test/pr/123")

    if updated.PrNumber == nil || *updated.PrNumber != 123 {
        t.Error("Expected PR number to be set")
    }
    if updated.PrURL == nil || *updated.PrURL != "https://github.com/test/pr/123" {
        t.Error("Expected PR URL to be set")
    }
}

// Test Item.WithSessionID()
func TestItemWithSessionID(t *testing.T) {
    item := &Item{ID: "001"}
    updated := item.WithSessionID("session-123")

    if updated.SessionID == nil || *updated.SessionID != "session-123" {
        t.Error("Expected session ID to be set")
    }
    if updated.SessionCreatedAt == nil {
        t.Error("Expected session created at to be set")
    }
}

// Test Item.ClearSession()
func TestItemClearSession(t *testing.T) {
    sessionID := "session-123"
    item := &Item{ID: "001", SessionID: &sessionID}
    updated := item.ClearSession()

    if updated.SessionID != nil {
        t.Error("Expected session ID to be cleared")
    }
    if updated.SessionCreatedAt != nil {
        t.Error("Expected session created at to be cleared")
    }
}
```

**Success Criteria:**
- [ ] Tests pass: `go test ./pkg/models -v`
- [ ] Coverage increases to 80%+
- [ ] All `With*` methods tested for immutability
- [ ] All helper methods tested with edge cases

### 1.2 Add `pkg/fs` tests

**File**: `pkg/fs/json_test.go` (NEW)
**Current coverage**: 0.0%
**Target coverage**: 80%+

**Changes Required**:

Create comprehensive tests for file system operations:

```go
package fs

import (
    "encoding/json"
    "os"
    "path/filepath"
    "testing"
)

func TestReadJSON(t *testing.T) {
    t.Run("valid JSON", func(t *testing.T) {
        dir := t.TempDir()
        path := filepath.Join(dir, "test.json")
        data := map[string]string{"key": "value"}
        jsonBytes, _ := json.Marshal(data)
        os.WriteFile(path, jsonBytes, 0644)

        var result map[string]string
        err := ReadJSON(path, &result)
        if err != nil {
            t.Fatalf("ReadJSON failed: %v", err)
        }
        if result["key"] != "value" {
            t.Errorf("Expected 'value', got '%s'", result["key"])
        }
    })

    t.Run("file not found", func(t *testing.T) {
        var result map[string]string
        err := ReadJSON("/nonexistent/file.json", &result)
        if err == nil {
            t.Error("Expected error for nonexistent file")
        }
    })

    t.Run("invalid JSON", func(t *testing.T) {
        dir := t.TempDir()
        path := filepath.Join(dir, "invalid.json")
        os.WriteFile(path, []byte("not json"), 0644)

        var result map[string]string
        err := ReadJSON(path, &result)
        if err == nil {
            t.Error("Expected error for invalid JSON")
        }
    })
}

func TestWriteJSON(t *testing.T) {
    t.Run("successful write", func(t *testing.T) {
        dir := t.TempDir()
        path := filepath.Join(dir, "test.json")
        data := map[string]string{"key": "value"}

        err := WriteJSON(path, data)
        if err != nil {
            t.Fatalf("WriteJSON failed: %v", err)
        }

        // Verify file exists
        if _, err := os.Stat(path); os.IsNotExist(err) {
            t.Error("File was not created")
        }

        // Verify content
        content, _ := os.ReadFile(path)
        var result map[string]string
        json.Unmarshal(content, &result)
        if result["key"] != "value" {
            t.Errorf("Expected 'value', got '%s'", result["key"])
        }
    })

    t.Run("creates directory", func(t *testing.T) {
        dir := t.TempDir()
        path := filepath.Join(dir, "subdir", "test.json")
        data := map[string]string{"key": "value"}

        err := WriteJSON(path, data)
        if err != nil {
            t.Fatalf("WriteJSON failed: %v", err)
        }

        // Verify directory was created
        if _, err := os.Stat(filepath.Dir(path)); os.IsNotExist(err) {
            t.Error("Directory was not created")
        }
    })

    t.Run("atomic write", func(t *testing.T) {
        dir := t.TempDir()
        path := filepath.Join(dir, "test.json")
        data := map[string]string{"key": "value"}

        err := WriteJSON(path, data)
        if err != nil {
            t.Fatalf("WriteJSON failed: %v", err)
        }

        // Verify no .tmp file left behind
        tmpPath := path + ".tmp"
        if _, err := os.Stat(tmpPath); !os.IsNotExist(err) {
            t.Error("Temporary file was not cleaned up")
        }
    })
}

func TestReadFile(t *testing.T) {
    t.Run("existing file", func(t *testing.T) {
        dir := t.TempDir()
        path := filepath.Join(dir, "test.txt")
        os.WriteFile(path, []byte("test content"), 0644)

        content, err := ReadFile(path)
        if err != nil {
            t.Fatalf("ReadFile failed: %v", err)
        }
        if content != "test content" {
            t.Errorf("Expected 'test content', got '%s'", content)
        }
    })

    t.Run("file not found", func(t *testing.T) {
        _, err := ReadFile("/nonexistent/file.txt")
        if err == nil {
            t.Error("Expected error for nonexistent file")
        }
    })
}

func TestWriteFile(t *testing.T) {
    t.Run("successful write", func(t *testing.T) {
        dir := t.TempDir()
        path := filepath.Join(dir, "test.txt")

        err := WriteFile(path, "test content")
        if err != nil {
            t.Fatalf("WriteFile failed: %v", err)
        }

        content, _ := os.ReadFile(path)
        if string(content) != "test content" {
            t.Errorf("Expected 'test content', got '%s'", string(content))
        }
    })

    t.Run("creates directory", func(t *testing.T) {
        dir := t.TempDir()
        path := filepath.Join(dir, "subdir", "test.txt")

        err := WriteFile(path, "test content")
        if err != nil {
            t.Fatalf("WriteFile failed: %v", err)
        }

        if _, err := os.Stat(filepath.Dir(path)); os.IsNotExist(err) {
            t.Error("Directory was not created")
        }
    })
}

func TestAppendFile(t *testing.T) {
    t.Run("append to existing", func(t *testing.T) {
        dir := t.TempDir()
        path := filepath.Join(dir, "test.txt")
        os.WriteFile(path, []byte("line 1\n"), 0644)

        err := AppendFile(path, "line 2\n")
        if err != nil {
            t.Fatalf("AppendFile failed: %v", err)
        }

        content, _ := os.ReadFile(path)
        expected := "line 1\nline 2\n"
        if string(content) != expected {
            t.Errorf("Expected '%s', got '%s'", expected, string(content))
        }
    })

    t.Run("append to new file", func(t *testing.T) {
        dir := t.TempDir()
        path := filepath.Join(dir, "test.txt")

        err := AppendFile(path, "first line\n")
        if err != nil {
            t.Fatalf("AppendFile failed: %v", err)
        }

        content, _ := os.ReadFile(path)
        if string(content) != "first line\n" {
            t.Errorf("Expected 'first line\\n', got '%s'", string(content))
        }
    })
}
```

**Success Criteria:**
- [ ] Tests pass: `go test ./pkg/fs -v`
- [ ] Coverage reaches 80%+
- [ ] All error conditions tested (file not found, invalid JSON, etc.)
- [ ] Atomic write behavior verified
- [ ] Directory creation tested

### 1.3 Add `pkg/prompts` tests

**File**: `pkg/prompts/template_test.go` (NEW)
**Current coverage**: 0.0%
**Target coverage**: 80%+

**Changes Required**:

Test template rendering with all variable types and conditionals:

```go
package prompts

import (
    "testing"
)

func TestRender(t *testing.T) {
    t.Run("basic variable substitution", func(t *testing.T) {
        template := "ID: {{id}}, Title: {{title}}"
        vars := Variables{ID: "001", Title: "Test"}

        result := Render(template, vars)
        expected := "ID: 001, Title: Test"
        if result != expected {
            t.Errorf("Expected '%s', got '%s'", expected, result)
        }
    })

    t.Run("{{#if}} conditional with value", func(t *testing.T) {
        template := "{{#if overview}}Overview: {{overview}}{{/if}}"
        vars := Variables{Overview: "Test overview"}

        result := Render(template, vars)
        expected := "Overview: Test overview"
        if result != expected {
            t.Errorf("Expected '%s', got '%s'", expected, result)
        }
    })

    t.Run("{{#if}} conditional without value", func(t *testing.T) {
        template := "{{#if overview}}Overview: {{overview}}{{/if}}Done"
        vars := Variables{Overview: ""}

        result := Render(template, vars)
        expected := "Done"
        if result != expected {
            t.Errorf("Expected '%s', got '%s'", expected, result)
        }
    })

    t.Run("{{#ifnot}} conditional without value", func(t *testing.T) {
        template := "{{#ifnot overview}}No overview{{/ifnot}}"
        vars := Variables{Overview: ""}

        result := Render(template, vars)
        expected := "No overview"
        if result != expected {
            t.Errorf("Expected '%s', got '%s'", expected, result)
        }
    })

    t.Run("{{#ifnot}} conditional with value", func(t *testing.T) {
        template := "{{#ifnot overview}}No overview{{/ifnot}}"
        vars := Variables{Overview: "Has overview"}

        result := Render(template, vars)
        expected := ""
        if result != expected {
            t.Errorf("Expected '%s', got '%s'", expected, result)
        }
    })

    t.Run("empty section removal", func(t *testing.T) {
        template := "{{#if research}}Research: {{research}}{{/if}}"
        vars := Variables{Research: ""}

        result := Render(template, vars)
        expected := ""
        if result != expected {
            t.Errorf("Expected '%s', got '%s'", expected, result)
        }
    })

    t.Run("SDK mode boolean", func(t *testing.T) {
        template := "{{#if sdk_mode}}SDK enabled{{/if}}"
        vars := Variables{SDKMode: true}

        result := Render(template, vars)
        expected := "SDK enabled"
        if result != expected {
            t.Errorf("Expected '%s', got '%s'", expected, result)
        }
    })

    t.Run("all variables", func(t *testing.T) {
        template := "{{id}}|{{title}}|{{section}}|{{overview}}|{{item_path}}|{{branch_name}}|{{base_branch}}"
        vars := Variables{
            ID:         "001",
            Title:      "Test",
            Section:    "testing",
            Overview:   "Overview",
            ItemPath:   "/path/to/item",
            BranchName: "branch-001",
            BaseBranch: "main",
        }

        result := Render(template, vars)
        expected := "001|Test|testing|Overview|/path/to/item|branch-001|main"
        if result != expected {
            t.Errorf("Expected '%s', got '%s'", expected, result)
        }
    })
}

func TestGetTemplate(t *testing.T) {
    templates := []string{"research", "plan", "implement", "pr", "complete"}

    for _, tmpl := range templates {
        t.Run(tmpl, func(t *testing.T) {
            template := GetTemplate(tmpl)
            if template == "" {
                t.Errorf("Template '%s' is empty", tmpl)
            }
        })
    }
}
```

**Success Criteria:**
- [ ] Tests pass: `go test ./pkg/prompts -v`
- [ ] Coverage reaches 80%+
- [ ] All conditional blocks tested (`{{#if}}`, `{{#ifnot}}`)
- [ ] Empty section removal verified
- [ ] All 5 templates retrieved successfully

---

## Phase 2: Business Logic Tests (Priority: HIGH)

**Goal:** Test workflow orchestration and phase execution.

### 2.1 Implement `pkg/workflow` tests

**File**: `pkg/workflow/phases_test.go`
**Current coverage**: 0.0% (only placeholders)
**Target coverage**: 70%+

**Changes Required**:

Replace all TODO placeholders with actual tests:

```go
package workflow

import (
    "context"
    "os"
    "path/filepath"
    "testing"

    "github.com/mikehostetler/wreckit_go/pkg/agent"
    "github.com/mikehostetler/wreckit_go/pkg/models"
)

func TestRunPhaseResearch_Idempotent(t *testing.T) {
    dir := t.TempDir()
    item := &models.Item{
        ID:       "001-test",
        Title:    "Test Item",
        State:    models.StateIdea,
        Overview: "Test overview",
    }

    // Create existing research.md
    researchPath := filepath.Join(dir, ".wreckit/items/001-test/research.md")
    os.MkdirAll(filepath.Dir(researchPath), 0755)
    os.WriteFile(researchPath, []byte("existing research"), 0644)

    // Run phase
    result, err := RunPhaseResearch(context.Background(), item, Options{
        Root:      dir,
        Config:    &models.Config{},
        MockAgent: true,
    })

    if err != nil {
        t.Fatalf("RunPhaseResearch failed: %v", err)
    }

    // Should skip to researched state
    if result.Item.State != models.StateResearched {
        t.Errorf("Expected state '%s', got '%s'", models.StateResearched, result.Item.State)
    }

    // Research file should still exist
    if _, err := os.Stat(researchPath); os.IsNotExist(err) {
        t.Error("Research file was removed")
    }
}

func TestRunPhasePlan_Idempotent(t *testing.T) {
    dir := t.TempDir()
    item := &models.Item{
        ID:    "001-test",
        State: models.StateResearched,
    }

    // Create existing plan.md and prd.json
    planPath := filepath.Join(dir, ".wreckit/items/001-test/plan.md")
    prdPath := filepath.Join(dir, ".wreckit/items/001-test/prd.json")
    os.MkdirAll(filepath.Dir(planPath), 0755)
    os.WriteFile(planPath, []byte("existing plan"), 0644)
    os.WriteFile(prdPath, []byte(`{"schema_version":1,"id":"001-test","branch_name":"test","user_stories":[]}`), 0644)

    result, err := RunPhasePlan(context.Background(), item, Options{
        Root:      dir,
        Config:    &models.Config{},
        MockAgent: true,
    })

    if err != nil {
        t.Fatalf("RunPhasePlan failed: %v", err)
    }

    if result.Item.State != models.StatePlanned {
        t.Errorf("Expected state '%s', got '%s'", models.StatePlanned, result.Item.State)
    }
}

func TestRunPhaseImplement_AllStoriesComplete(t *testing.T) {
    item := &models.Item{
        ID:    "001-test",
        State: models.StatePlanned,
    }

    // Create PRD with all stories done
    prd := &models.Prd{
        SchemaVersion: 1,
        ID:            "001-test",
        BranchName:    "wreckit/001-test",
        UserStories: []models.Story{
            {
                ID:                 "US-001",
                Title:              "Story 1",
                AcceptanceCriteria: []string{"criteria"},
                Priority:           1,
                Status:             models.StoryStatusDone,
            },
        },
    }

    // Mock LoadPrd to return our test PRD
    // This requires making LoadPrd injectable or using a test helper

    result, err := RunPhaseImplement(context.Background(), item, prd, Options{
        MockAgent: true,
    })

    if err != nil {
        t.Fatalf("RunPhaseImplement failed: %v", err)
    }

    if result.Item.State != models.StateInPr {
        t.Errorf("Expected state '%s', got '%s'", models.StateInPr, result.Item.State)
    }
}

func TestRunPhaseImplement_HasPendingStories(t *testing.T) {
    item := &models.Item{
        ID:    "001-test",
        State: models.StatePlanned,
    }

    prd := &models.Prd{
        SchemaVersion: 1,
        ID:            "001-test",
        BranchName:    "wreckit/001-test",
        UserStories: []models.Story{
            {
                ID:                 "US-001",
                Title:              "Story 1",
                AcceptanceCriteria: []string{"criteria"},
                Priority:           1,
                Status:             models.StoryStatusPending,
            },
        },
    }

    // Mock agent should run and update story status
    // This requires more complex mocking setup

    result, err := RunPhaseImplement(context.Background(), item, prd, Options{
        MockAgent: true,
    })

    if err != nil {
        t.Fatalf("RunPhaseImplement failed: %v", err)
    }

    // State should remain in implementing
    if result.Item.State != models.StateImplementing {
        t.Errorf("Expected state '%s', got '%s'", models.StateImplementing, result.Item.State)
    }
}

func TestRunPhasePr_CreatesPR(t *testing.T) {
    dir := t.TempDir()
    item := &models.Item{
        ID:    "001-test",
        State: models.StateInPr,
    }

    // Initialize git repo
    // exec.Command("git", "-C", dir, "init").Run()
    // exec.Command("git", "-C", dir, "config", "user.name", "Test").Run()
    // exec.Command("git", "-C", dir, "config", "user.email", "test@test.com").Run()

    result, err := RunPhasePr(context.Background(), item, Options{
        Root:   dir,
        Config: &models.Config{},
        DryRun: true,
    })

    if err != nil {
        t.Fatalf("RunPhasePr failed: %v", err)
    }

    // In dry run, PR should be "created" with placeholder info
    // This test will need to be adjusted based on actual implementation
}

func TestRunPhaseComplete_PrMerged(t *testing.T) {
    prNumber := 123
    item := &models.Item{
        ID:       "001-test",
        State:    models.StateInPr,
        PrNumber: &prNumber,
    }

    // Mock IsPrMerged to return true
    // This requires making git operations injectable

    result, err := RunPhaseComplete(context.Background(), item, Options{
        Root:   t.TempDir(),
        Config: &models.Config{},
    })

    if err != nil {
        t.Fatalf("RunPhaseComplete failed: %v", err)
    }

    if result.Item.State != models.StateDone {
        t.Errorf("Expected state '%s', got '%s'", models.StateDone, result.Item.State)
    }
}

func TestRunPhaseComplete_PrNotMerged(t *testing.T) {
    prNumber := 123
    item := &models.Item{
        ID:       "001-test",
        State:    models.StateInPr,
        PrNumber: &prNumber,
    }

    // Mock IsPrMerged to return false

    result, err := RunPhaseComplete(context.Background(), item, Options{
        Root:   t.TempDir(),
        Config: &models.Config{},
    })

    if err != nil {
        t.Fatalf("RunPhaseComplete failed: %v", err)
    }

    if result.Item.State != models.StateInPr {
        t.Errorf("Expected state '%s', got '%s'", models.StateInPr, result.Item.State)
    }
}
```

**Note**: Many workflow tests require making dependencies injectable (git operations, PRD loading). This may require refactoring to support test doubles.

**Success Criteria:**
- [ ] Tests pass: `go test ./pkg/workflow -v`
- [ ] Coverage reaches 70%+
- [ ] All 5 phases tested (research, plan, implement, pr, complete)
- [ ] Idempotency verified for research and plan phases
- [ ] State transitions tested

### 2.2 Add `pkg/orchestrator` tests

**File**: `pkg/orchestrator/orchestrator_test.go` (NEW)
**Current coverage**: 0.0%
**Target coverage**: 70%+

**Changes Required**:

Test orchestration logic with mocked dependencies:

```go
package orchestrator

import (
    "testing"

    "github.com/mikehostetler/wreckit_go/pkg/logger"
    "github.com/mikehostetler/wreckit_go/pkg/models"
)

func TestOrchestrateAll_LoadsItems(t *testing.T) {
    // This test requires setting up a temporary repo structure
    // with config file and items directory

    // Create temp directory
    root := t.TempDir()
    // Create .wreckit directory structure
    // Create config.json
    // Create test items

    log := logger.NewLogger()
    log.Quiet = true

    result, err := OrchestrateAll(Options{
        Cwd:       root,
        DryRun:    true,
        MockAgent: true,
        NoTui:     true,
    }, log)

    if err != nil {
        t.Fatalf("OrchestrateAll failed: %v", err)
    }

    // Verify items were processed
    // This requires more setup
    _ = result
}

func TestOrchestrateNext_PrioritySelection(t *testing.T) {
    // Test that items with higher priority are selected first
    // Test creation time fallback

    // This requires creating test items and mocking dependencies
}

func TestShouldPrefer(t *testing.T) {
    critical := PriorityCritical
    high := PriorityHigh
    medium := PriorityMedium
    low := PriorityLow

    tests := []struct {
        name     string
        item1    *models.Item
        item2    *models.Item
        expected bool
    }{
        {
            name: "critical > high",
            item1: &models.Item{
                ID:           "001",
                PriorityHint: &critical,
                CreatedAt:    "2024-01-01T00:00:00Z",
            },
            item2: &models.Item{
                ID:           "002",
                PriorityHint: &high,
                CreatedAt:    "2024-01-02T00:00:00Z",
            },
            expected: true,
        },
        {
            name: "same priority, earlier created",
            item1: &models.Item{
                ID:           "001",
                PriorityHint: &medium,
                CreatedAt:    "2024-01-01T00:00:00Z",
            },
            item2: &models.Item{
                ID:           "002",
                PriorityHint: &medium,
                CreatedAt:    "2024-01-02T00:00:00Z",
            },
            expected: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := shouldPrefer(tt.item1, tt.item2)
            if result != tt.expected {
                t.Errorf("shouldPrefer() = %v, want %v", result, tt.expected)
            }
        })
    }
}
```

**Success Criteria:**
- [ ] Tests pass: `go test ./pkg/orchestrator -v`
- [ ] Coverage reaches 70%+
- [ ] Orchestration loop tested
- [ ] Priority selection logic tested
- [ ] Error recovery tested

---

## Phase 3: Integration Tests (Priority: MEDIUM)

**Goal:** Test external service integrations and complex interactions.

### 3.1 Complete `pkg/git` tests

**File**: `pkg/git/git_test.go`
**Current coverage**: 17.9%
**Target coverage**: 70%+

**Changes Required**:

Test git operations with temporary repositories:

```go
package git

import (
    "os"
    "os/exec"
    "path/filepath"
    "testing"
)

func setupTestRepo(t *testing.T) string {
    repo := t.TempDir()

    // Initialize git repo
    exec.Command("git", "-C", repo, "init").Run()
    exec.Command("git", "-C", repo, "config", "user.name", "Test").Run()
    exec.Command("git", "-C", repo, "config", "user.email", "test@test.com").Run()

    // Create initial commit
    filePath := filepath.Join(repo, "README.md")
    os.WriteFile(filePath, []byte("# Test"), 0644)
    exec.Command("git", "-C", repo, "add", ".").Run()
    exec.Command("git", "-C", repo, "commit", "-m", "Initial commit").Run()

    return repo
}

func TestEnsureBranch_NewBranch(t *testing.T) {
    repo := setupTestRepo(t)

    err := EnsureBranch("test-branch", Options{Cwd: repo})
    if err != nil {
        t.Fatalf("EnsureBranch failed: %v", err)
    }

    // Verify branch exists
    result, err := RunCommand([]string{"branch", "--list", "test-branch"}, Options{Cwd: repo})
    if err != nil {
        t.Fatalf("Failed to check branch: %v", err)
    }

    if result.Stdout == "" {
        t.Error("Branch was not created")
    }
}

func TestEnsureBranch_ExistingBranch(t *testing.T) {
    repo := setupTestRepo(t)

    // Create branch
    EnsureBranch("test-branch", Options{Cwd: repo})

    // Switch back to main
    RunCommand([]string{"checkout", "main"}, Options{Cwd: repo})

    // Ensure branch again (should checkout existing)
    err := EnsureBranch("test-branch", Options{Cwd: repo})
    if err != nil {
        t.Fatalf("EnsureBranch failed: %v", err)
    }

    // Verify we're on the branch
    result, _ := RunCommand([]string{"rev-parse", "--abbrev-ref", "HEAD"}, Options{Cwd: repo})
    if result.Stdout != "test-branch\n" {
        t.Errorf("Expected 'test-branch', got '%s'", result.Stdout)
    }
}

func TestCommitAll(t *testing.T) {
    repo := setupTestRepo(t)

    // Create a new file
    filePath := filepath.Join(repo, "test.txt")
    os.WriteFile(filePath, []byte("test"), 0644)

    err := CommitAll("Test commit", Options{Cwd: repo})
    if err != nil {
        t.Fatalf("CommitAll failed: %v", err)
    }

    // Verify commit was created
    result, _ := RunCommand([]string{"log", "--oneline", "-1"}, Options{Cwd: repo})
    if result.Stdout == "" {
        t.Error("Commit was not created")
    }
}

func TestGetCurrentBranch(t *testing.T) {
    repo := setupTestRepo(t)

    branch, err := GetCurrentBranch(Options{Cwd: repo})
    if err != nil {
        t.Fatalf("GetCurrentBranch failed: %v", err)
    }

    if branch != "main" {
        t.Errorf("Expected 'main', got '%s'", branch)
    }
}

func TestIsCleanWorkingTree(t *testing.T) {
    repo := setupTestRepo(t)

    // Clean tree
    clean, err := IsCleanWorkingTree(Options{Cwd: repo})
    if err != nil {
        t.Fatalf("IsCleanWorkingTree failed: %v", err)
    }
    if !clean {
        t.Error("Expected clean working tree")
    }

    // Make a change
    filePath := filepath.Join(repo, "test.txt")
    os.WriteFile(filePath, []byte("test"), 0644)

    clean, err = IsCleanWorkingTree(Options{Cwd: repo})
    if err != nil {
        t.Fatalf("IsCleanWorkingTree failed: %v", err)
    }
    if clean {
        t.Error("Expected dirty working tree")
    }
}

func TestHasUncommittedChanges(t *testing.T) {
    repo := setupTestRepo(t)

    // No changes
    hasChanges, err := HasUncommittedChanges(Options{Cwd: repo})
    if err != nil {
        t.Fatalf("HasUncommittedChanges failed: %v", err)
    }
    if hasChanges {
        t.Error("Expected no uncommitted changes")
    }

    // Make a change
    filePath := filepath.Join(repo, "test.txt")
    os.WriteFile(filePath, []byte("test"), 0644)

    hasChanges, err = HasUncommittedChanges(Options{Cwd: repo})
    if err != nil {
        t.Fatalf("HasUncommittedChanges failed: %v", err)
    }
    if !hasChanges {
        t.Error("Expected uncommitted changes")
    }
}
```

Test GitHub CLI operations (these will be harder to test without actual `gh`):

```go
func TestCreateOrUpdatePr_DryRun(t *testing.T) {
    // Test in dry run mode (should not actually call gh)
    result, err := CreateOrUpdatePr("main", "test-branch", "PR body", Options{
        DryRun: true,
    })

    if err != nil {
        t.Fatalf("CreateOrUpdatePr failed: %v", err)
    }

    // In dry run, should return empty result
    if result.URL != "" || result.Number != 0 {
        t.Error("Dry run should not create PR")
    }
}

func TestGhInstalled(t *testing.T) {
    // This test will pass if gh is installed, fail otherwise
    // That's OK - it documents the requirement
    installed := GhInstalled()
    _ = installed // Just verify it doesn't crash
}
```

**Success Criteria:**
- [ ] Tests pass: `go test ./pkg/git -v`
- [ ] Coverage reaches 70%+
- [ ] Branch operations tested
- [ ] Commit operations tested
- [ ] Working tree status tested
- [ ] PR operations tested (dry run)

### 3.2 Complete `pkg/agent` tests

**File**: `pkg/agent/runner_test.go`
**Current coverage**: 11.8%
**Target coverage**: 70%+

**Changes Required**:

Test real process runner (currently only mock runner is tested):

```go
package agent

import (
    "context"
    "os/exec"
    "strings"
    "testing"
    "time"
)

func TestRunner_Run_Success(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping real process test in short mode")
    }

    // Use echo command as a simple test
    cfg := Config{
        Command:        "echo",
        Args:           []string{"test"},
        TimeoutSeconds: 5,
    }

    runner := NewRunner(cfg)
    ctx := context.Background()

    result, err := runner.Run(ctx, "Hello", RunOptions{})
    if err != nil {
        t.Fatalf("Run failed: %v", err)
    }

    if !result.Success {
        t.Error("Expected success")
    }

    if !strings.Contains(result.Output, "Hello") {
        t.Errorf("Expected output to contain 'Hello', got '%s'", result.Output)
    }
}

func TestRunner_Run_Timeout(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping timeout test in short mode")
    }

    // Use sleep command that will timeout
    cfg := Config{
        Command:        "sleep",
        Args:           []string{"10"},
        TimeoutSeconds: 1,
    }

    runner := NewRunner(cfg)
    ctx := context.Background()

    result, err := runner.Run(ctx, "", RunOptions{})
    if err == nil {
        t.Error("Expected timeout error")
    }

    if !result.TimedOut {
        t.Error("Expected TimedOut to be true")
    }
}

func TestRunner_Run_WithCallback(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping callback test in short mode")
    }

    cfg := Config{
        Command:        "echo",
        Args:           []string{"test"},
        TimeoutSeconds: 5,
    }

    runner := NewRunner(cfg)
    ctx := context.Background()

    var callbackCalled bool
    opts := RunOptions{
        OnStdout: func(line string) {
            callbackCalled = true
        },
    }

    _, err := runner.Run(ctx, "Hello", opts)
    if err != nil {
        t.Fatalf("Run failed: %v", err)
    }

    if !callbackCalled {
        t.Error("Expected stdout callback to be called")
    }
}

func TestRunner_Stop(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping stop test in short mode")
    }

    cfg := Config{
        Command:        "sleep",
        Args:           []string{"10"},
        TimeoutSeconds: 30,
    }

    runner := NewRunner(cfg)
    ctx := context.Background()

    // Start runner in background
    done := make(chan error, 1)
    go func() {
        _, err := runner.Run(ctx, "", RunOptions{})
        done <- err
    }()

    // Wait a bit for process to start
    time.Sleep(100 * time.Millisecond)

    // Stop the runner
    runner.Stop()

    // Should return quickly with error
    select {
    case err := <-done:
        if err == nil {
            t.Error("Expected error after stop")
        }
    case <-time.After(1 * time.Second):
        t.Error("Runner did not stop in time")
    }
}

func TestRunner_SendAnswer(t *testing.T) {
    // This test requires a command that reads from stdin
    // For example: `cat` or a custom test script

    if testing.Short() {
        t.Skip("Skipping stdin test in short mode")
    }

    // Check if cat is available
    if _, err := exec.LookPath("cat"); err != nil {
        t.Skip("cat not available")
    }

    cfg := Config{
        Command:        "cat",
        TimeoutSeconds: 5,
    }

    runner := NewRunner(cfg)
    ctx := context.Background()

    // Start runner
    done := make(chan Result, 1)
    go func() {
        result, _ := runner.Run(ctx, "", RunOptions{})
        done <- result
    }()

    // Wait for process to start
    time.Sleep(100 * time.Millisecond)

    // Send answer
    err := runner.SendAnswer("test input\n")
    if err != nil {
        t.Fatalf("SendAnswer failed: %v", err)
    }

    // Close stdin to signal EOF
    runner.Stop()

    // Wait for result
    result := <-done

    if !strings.Contains(result.Output, "test input") {
        t.Errorf("Expected output to contain 'test input', got '%s'", result.Output)
    }
}
```

**Success Criteria:**
- [ ] Tests pass: `go test ./pkg/agent -v`
- [ ] Coverage reaches 70%+
- [ ] Real process runner tested
- [ ] Timeout handling tested
- [ ] Stop functionality tested
- [ ] Stdin/Stderr callbacks tested

### 3.3 Complete `pkg/sdk` tests

**File**: `pkg/sdk/client_test.go`
**Current coverage**: 50.0%
**Target coverage**: 70%+

**Changes Required**:

Add tests for query, sessions, and SDK runner:

```go
package sdk

import (
    "context"
    "testing"

    "github.com/mikehostetler/wreckit_go/pkg/models"
)

func TestClient_Query(t *testing.T) {
    // This test requires API key or mock
    // Use build tag to separate unit and integration tests

    t.Run("with mock", func(t *testing.T) {
        // Create mock SDK client
        // Test query execution
        // Verify output is returned
    })
}

func TestClient_CreateSession(t *testing.T) {
    t.Run("with mock", func(t *testing.T) {
        // Test session creation
        // Verify session ID is returned
        // Verify session data is persisted
    })
}

func TestClient_ResumeSession(t *testing.T) {
    t.Run("with mock", func(t *testing.T) {
        // Test session resumption
        // Verify existing session is loaded
    })
}

func TestClient_CloseSession(t *testing.T) {
    t.Run("with mock", func(t *testing.T) {
        // Test session closure
        // Verify session is cleaned up
    })
}

func TestSDKRunner_Run(t *testing.T) {
    cfg := models.AgentConfig{
        Model:      "claude-sonnet",
        MaxTurns:   10,
        Completion: "<COMPLETE>",
    }

    client, err := NewClient(&cfg)
    if err != nil {
        // Skip if no API key
        t.Skip("No API key configured")
    }

    runner := NewSDKRunner(client, "test-item")
    ctx := context.Background()

    result, err := runner.Run(ctx, "Hello", RunOptions{})
    if err != nil {
        t.Fatalf("Run failed: %v", err)
    }

    if !result.Success {
        t.Error("Expected success")
    }

    if result.Output == "" {
        t.Error("Expected output")
    }

    client.Close()
}
```

**Success Criteria:**
- [ ] Tests pass: `go test ./pkg/sdk -v`
- [ ] Coverage reaches 70%+
- [ ] Query execution tested
- [ ] Session lifecycle tested
- [ ] SDK runner tested

---

## Phase 4: UI Tests (Priority: MEDIUM)

**Goal:** Test TUI parsing and rendering logic.

### 4.1 Fix and complete `pkg/tui` tests

**File**: `pkg/tui/question_parser_test.go`
**Current coverage**: 22.2% with 1 failing test
**Target coverage**: 60%+

**Changes Required**:

First, fix the failing `TestGenerateQuestionID` test by using deterministic IDs:

```go
package tui

import (
    "strings"
    "testing"
)

// Fix the failing test by mocking time or using deterministic IDs
func TestGenerateQuestionID_Deterministic(t *testing.T) {
    // The issue is that generateQuestionID() uses timestamps
    // which can collide if called in quick succession

    // Solution: Mock time or test that IDs are unique across many calls
    ids := make(map[string]bool)
    for i := 0; i < 100; i++ {
        id := generateQuestionID()
        if ids[id] {
            t.Errorf("Duplicate ID generated: %s", id)
        }
        ids[id] = true

        if !strings.HasPrefix(id, "q-") {
            t.Errorf("Expected ID to start with 'q-', got '%s'", id)
        }
    }
}
```

Add tests for model update logic:

```go
func TestModelUpdate_AddItem(t *testing.T) {
    model := NewModel()
    model.items = []ItemStatus{}

    msg := AddItem(ItemStatus{
        ID:    "001",
        Title: "Test",
        State: "idea",
    })

    model.Update(msg)

    if len(model.items) != 1 {
        t.Errorf("Expected 1 item, got %d", len(model.items))
    }

    if model.items[0].ID != "001" {
        t.Errorf("Expected ID '001', got '%s'", model.items[0].ID)
    }
}

func TestModelUpdate_UpdateItem(t *testing.T) {
    model := NewModel()
    model.items = []ItemStatus{
        {ID: "001", Title: "Test", State: "idea"},
    }

    msg := UpdateItem(ItemStatus{
        ID:          "001",
        Title:       "Test",
        State:       "researched",
        CurrentPhase: "Running research",
    })

    model.Update(msg)

    if model.items[0].State != "researched" {
        t.Errorf("Expected state 'researched', got '%s'", model.items[0].State)
    }

    if model.items[0].CurrentPhase != "Running research" {
        t.Errorf("Expected phase 'Running research', got '%s'", model.items[0].CurrentPhase)
    }
}

func TestModelUpdate_LogMessage(t *testing.T) {
    model := NewModel()

    msg := LogMessage{
        ItemID: "001",
        Line:   "Test log message",
    }

    model.Update(msg)

    // Verify log was added
    // This depends on how logs are stored in the model
}

func TestModelUpdate_ActivityEvent(t *testing.T) {
    model := NewModel()

    msg := ActivityEvent{
        ItemID:    "001",
        Tool:      "Read",
        Input:     "file.txt",
        Timestamp: "2024-01-01T00:00:00Z",
    }

    model.Update(msg)

    // Verify activity was tracked
}
```

**Success Criteria:**
- [ ] All tests pass: `go test ./pkg/tui -v`
- [ ] Failing `TestGenerateQuestionID` is fixed
- [ ] Coverage reaches 60%+
- [ ] Model update logic tested
- [ ] Activity tracking tested

---

## Testing Strategy

### Unit Tests

Each package will have comprehensive unit tests covering:
- **Happy path** - Normal operation
- **Error cases** - Invalid inputs, failures
- **Edge cases** - Boundary conditions, nil values
- **Idempotency** - Operations can be repeated safely
- **Immutability** - `With*` methods don't modify originals

### Test Organization

```
pkg/
  models/
    item.go
    item_test.go        # Table-driven tests
  fs/
    json.go
    json_test.go        # File I/O tests with t.TempDir()
  workflow/
    phases.go
    phases_test.go      # Phase execution tests
  ...
```

### Running Tests

**Run all tests:**
```bash
go test ./... -v
```

**Run with coverage:**
```bash
go test ./... -cover -coverprofile=coverage.out
go tool cover -html=coverage.out
```

**Run with race detection:**
```bash
go test ./... -race
```

**Run specific package:**
```bash
go test ./pkg/models -v
```

**Run specific test:**
```bash
go test ./pkg/models -run TestItemClone -v
```

### Manual Testing Steps

After implementation, verify:

1. **All tests pass**: `go test ./... -v`
2. **Coverage targets met**: `go test ./... -cover`
3. **No race conditions**: `go test ./... -race`
4. **Failing test fixed**: `go test ./pkg/tui -run TestGenerateQuestionID`

## Migration Notes

**No data migration required** - This is purely adding tests.

**Code changes**:
- Some tests may require making dependencies injectable (e.g., git operations)
- Consider adding interfaces for external dependencies (git, SDK client)
- Add build tags for integration tests that require API keys

## References

- Research: `/Users/mhostetler/Source/MikeHostetler/wreckit_go/.wreckit/items/005-implement-comprehensive-unit-tests/research.md`
- `pkg/models/item.go:139-232` - Clone and With* methods
- `pkg/models/item_test.go:7-261` - Existing test patterns
- `pkg/workflow/phases.go:35-422` - Phase implementations
- `pkg/git/git.go:24-168` - Git operations
- `pkg/agent/runner.go:59-239` - Agent runner implementation
- Go testing best practices: https://golang.org/pkg/testing/
