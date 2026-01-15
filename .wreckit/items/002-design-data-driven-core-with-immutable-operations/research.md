# Research: Design data-driven core with immutable operations

**Date**: 2025-01-15
**Item**: 002-design-data-driven-core-with-immutable-operations

## Research Question
Need to translate the TypeScript implementation's state management approach into a Go architecture that ensures data immutability and operation idempotency.

**Motivation:** Immutable, idempotent operations improve reliability, testability, and make the system easier to reason about and debug.

**Success criteria:**
- Core operations are immutable
- Operations can be safely retried (idempotent)
- Data flow is clear and deterministic
- State changes are predictable and auditable

**Technical constraints:**
- Must be implemented in Go
- Must integrate with Claude Code SDK workflow
- Must maintain compatibility with wreckit folder storage

**Signals:** priority: high

## Summary

The research reveals that **the Go implementation already has a solid foundation for immutable, data-driven core operations**, but there are opportunities to strengthen the pattern and align more closely with the TypeScript reference implementation's explicit domain-driven design.

**Current State:**
- Go version implements immutable operations via `Clone()` and `With*()` methods (item.go:134-201)
- State transitions are validated but only at the state machine level (validation.go:58-84)
- Workflow phases create new items on success but lack explicit transition validation before mutations
- File operations are atomic (fs/json.go:24-46)

**Key Finding:** The TypeScript version has a more explicit **domain layer** with pure functions that validate transitions before applying them (src/domain/transitions.ts:16-45). The Go version mixes this logic into workflow phases, making it harder to test and reason about in isolation.

**Recommendation:** Extract the Go implementation's state transition logic into a dedicated domain package following the TypeScript pattern, creating explicit `ApplyStateTransition()` and validation functions that return new Item instances rather than mutating in place.

## Current State Analysis

### Existing Implementation

The Go codebase already implements basic immutable operations:

1. **Immutable Item Updates** (pkg/models/item.go:134-201):
   - `Clone()` method creates deep copies of Items
   - `WithState(state)` returns new Item with updated state and timestamp
   - `WithError(err)` returns new Item with error message
   - `WithPrInfo(prNumber, prURL)` returns new Item with PR information
   - All `With*` methods call `Clone()` internally, ensuring original is never modified

2. **Atomic File Operations** (pkg/fs/json.go:24-46):
   - `WriteJSON()` writes to temporary file then renames for atomicity
   - Prevents partial writes that could corrupt state
   - Ensures crashes don't leave inconsistent data

3. **State Machine Validation** (pkg/models/validation.go:58-84):
   - `ValidateStateTransition(current, next)` enforces linear progression
   - Only allows forward movement by one state
   - Prevents invalid transitions

4. **Idempotent Phase Execution** (pkg/workflow/phases.go:33-40):
   - Each phase checks if required artifacts already exist
   - Skips execution if artifacts present, returns success
   - Allows safe re-running after interruptions

**However**, there are gaps compared to TypeScript version:

- State transition validation is **not called** before transitions in workflow phases
- Validation logic is embedded in phases, not in pure domain functions
- No explicit `TransitionResult`/`TransitionError` pattern
- Missing "build validation context" step before transitions

### Key Files

- `pkg/models/item.go:134-201` - Immutable update methods (Clone, WithState, WithError, WithPrInfo)
- `pkg/models/validation.go:58-84` - State transition validation
- `pkg/workflow/phases.go:33-40` - Idempotency checks in phase execution
- `pkg/fs/json.go:24-46` - Atomic file write operations
- `pkg/orchestrator/orchestrator.go:300-302` - Item persistence after updates

### TypeScript Reference Implementation

The TypeScript version has a more **explicit domain-driven design**:

- **src/domain/states.ts:12-58** - Canonical state ordering, `getNextState()`
- **src/domain/transitions.ts:16-45** - Pure `applyStateTransition()` function
  - Takes `Readonly<Item>` as input (compile-time immutability)
  - Validates transition before applying
  - Returns `TransitionResult | TransitionError` (discriminated union)
  - Never mutates input, always returns new Item
- **src/domain/validation.ts:31-112** - Context-specific validation functions
  - `canEnterResearched()`, `canEnterPlanned()`, etc.
  - Each checks specific preconditions (files exist, PRD valid, etc.)
- **src/workflow/itemWorkflow.ts:81-100** - `buildValidationContext()` builds context before transitions
- **src/fs/json.ts:64-72** - Atomic writes with `safeWriteJson`

## Technical Considerations

### Dependencies

**Internal:**
- `pkg/models` - Core data structures (Item, Prd, Story)
- `pkg/fs` - File system operations (ReadJSON, WriteJSON)
- `pkg/workflow` - Phase execution logic
- `pkg/orchestrator` - Main orchestration loop

**External:**
- Go standard library (`encoding/json`, `os`, `time`)
- No additional dependencies needed

### Patterns to Follow

**From TypeScript Implementation:**
1. **Pure Domain Functions** (src/domain/transitions.ts):
   ```typescript
   export function applyStateTransition(
     item: Readonly<Item>,
     ctx: ValidationContext
   ): TransitionResult | TransitionError
   ```
   - Never mutates input
   - Validates before transitioning
   - Returns explicit success/error types

2. **Validation Context** (src/domain/validation.ts:4-10):
   ```typescript
   export interface ValidationContext {
     hasResearchMd: boolean;
     hasPlanMd: boolean;
     prd: Prd | null;
     hasPr: boolean;
     prMerged: boolean;
   }
   ```
   - Encapsulates all state needed for validation
   - Built from filesystem once per transition attempt

3. **Context-Specific Validators** (src/domain/validation.ts:31-83):
   - Each state has explicit `canEnter*()` function
   - Clear error messages for validation failures
   - Testable in isolation

**Existing Go Patterns:**
1. **Immutable Updates** (pkg/models/item.go:177-183):
   ```go
   func (i *Item) WithState(state WorkflowState) *Item {
     clone := i.Clone()
     clone.State = state
     clone.UpdatedAt = time.Now().Format(time.RFC3339)
     return clone
   }
   ```

2. **Idempotent Phases** (pkg/workflow/phases.go:36-40):
   ```go
   if fs.FileExists(researchPath) {
     newItem := item.WithState(models.StateResearched)
     return PhaseResult{Success: true, Item: newItem}, nil
   }
   ```

## Risks and Mitigations

| Risk | Impact | Mitigation |
|------|--------|------------|
| **Breaking existing workflow** if state transition logic is refactored | High | Keep existing phase logic intact initially, add domain layer as pure functions that phases call |
| **Performance overhead** from additional validation on every transition | Low | Validation is cheap (file checks, JSON parsing). Can be optimized later if needed. |
| **Incompatibility with TypeScript** if domain logic diverges | Medium | Use TypeScript's domain layer as specification; ensure Go functions have same behavior |
| **Test coverage gaps** in new domain functions | Medium | Write unit tests mirroring TypeScript test suite (src/__tests__/edge-cases/item-states.test.ts) |
| **Go lacks discriminated unions** like TypeScript's `TransitionResult | TransitionError` | Low | Use Go's conventional `(result, error)` return pattern, already idiomatic |

## Recommended Approach

### Phase 1: Create Domain Package (New)

Create `pkg/domain/` package matching TypeScript structure:

1. **pkg/domain/states.go**:
   - `GetNextState(current WorkflowState) WorkflowState` (already exists in models)
   - Keep as is, move if needed for organization

2. **pkg/domain/validation.go**:
   - `type ValidationContext struct` (mirror TS interface)
   - `canEnterResearched(ctx ValidationContext) error`
   - `canEnterPlanned(ctx ValidationContext) error`
   - `canEnterImplementing(ctx ValidationContext) error`
   - `canEnterInPr(ctx ValidationContext) error`
   - `canEnterDone(ctx ValidationContext) error`
   - Extract from existing workflow phases

3. **pkg/domain/transitions.go**:
   - `ApplyStateTransition(item *Item, ctx ValidationContext) (*Item, error)`
   - Pure function that:
     - Gets next state
     - Validates transition with context
     - Returns new Item with updated state and timestamp
     - Returns error if validation fails

4. **pkg/domain/context.go**:
   - `BuildValidationContext(root string, item *Item) (ValidationContext, error)`
   - Checks filesystem for required artifacts
   - Loads PRD if exists
   - Mirrors src/workflow/itemWorkflow.ts:81-100

### Phase 2: Refactor Workflow Phases

Update workflow phases to use domain functions:

**Before** (pkg/workflow/phases.go:68-70):
```go
// Transition state
newItem := item.WithState(models.StateResearched)
return PhaseResult{Success: true, Item: newItem}, nil
```

**After**:
```go
// Build validation context
ctx, err := domain.BuildValidationContext(opts.Root, item)
if err != nil {
  return PhaseResult{Success: false, Item: item, Error: err.Error()}, err
}

// Apply state transition
newItem, err := domain.ApplyStateTransition(item, ctx)
if err != nil {
  return PhaseResult{Success: false, Item: item, Error: err.Error()}, err
}

return PhaseResult{Success: true, Item: newItem}, nil
```

This ensures:
- Transitions are validated **before** being applied
- Clear separation between validation and mutation
- Testable in isolation
- Consistent with TypeScript pattern

### Phase 3: Strengthen Immutability Guarantees

1. **Add linter/enforcer for immutability**:
   - Consider `go vet` or `staticcheck` rules to catch direct field mutations
   - Document that `With*` methods are the only valid way to update Items

2. **Make Item fields private** (breaking change, consider carefully):
   ```go
   type Item struct {
     id   string
     state WorkflowState
     // ... fields private
   }
   ```
   - Prevents accidental direct mutation
   - Requires getters for all field access
   - More verbose but safer

3. **Add transition audit log**:
   - Log every state transition with timestamp, old state, new state
   - Store in `.wreckit/items/{id}/transitions.log`
   - Enables debugging and replay

### Phase 4: Testing Strategy

1. **Unit tests for domain functions** (pkg/domain/):
   - Test each `canEnter*` validator with valid/invalid contexts
   - Test `ApplyStateTransition()` with all valid transitions
   - Test error cases (missing files, invalid PRD, etc.)
   - Mirror TypeScript tests in `src/__tests__/edge-cases/item-states.test.ts`

2. **Integration tests for workflow**:
   - Test full workflow with mock agent
   - Verify idempotency (run same phase twice, should succeed both times)
   - Verify immutability (original item unchanged after transition)

3. **Property-based tests** (optional, using gopter):
   - Generate random valid state sequences
   - Verify transitions are always valid
   - Verify idempotency properties

## Open Questions

1. **Should we make Item fields private?**
   - Pros: Prevents accidental mutation, enforces immutability at compile time
   - Cons: Breaking change, more verbose, less idiomatic Go
   - **Recommendation**: Keep public for now, rely on documentation and code review

2. **Should we add a transition audit log?**
   - Pros: Debugging, replay, compliance
   - Cons: More files, more I/O
   - **Recommendation**: Nice to have, defer until needed

3. **How do we handle concurrent access to the same item?**
   - Current implementation doesn't handle this (no locking)
   - TypeScript version also doesn't handle it
   - **Recommendation**: Out of scope for this item, create separate item for concurrency if needed

4. **Should we add optimistic locking for item updates?**
   - Add `version` field to Item, increment on each update
   - Check version before writing to detect conflicts
   - **Recommendation**: Out of scope, single-user workflow assumed

5. **What about the Prd structure? Should it also be immutable?**
   - Current implementation mutates PRD in place (phases.go:216)
   - TypeScript version also mutates PRD in place
   - **Recommendation**: Leave PRD mutable for now, it's transient and doesn't represent persistent state
