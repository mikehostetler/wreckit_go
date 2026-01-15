# Research: Port Wreckit from TypeScript to Go

**Date**: 2025-01-15
**Item**: 001-port-wreckit-from-typescript-to-go

## Research Question
Need to recreate the deterministic workflow orchestration, Claude Code SDK wrapping, and CLI functionality in Go while maintaining feature parity with the TypeScript version.

**Motivation:** Migrate from TypeScript to Go for better performance, simpler deployment, or ecosystem alignment. The existing TypeScript implementation provides a proven working reference.

**Success criteria:**
- Go implementation fully replicates TypeScript feature set
- Can orchestrate prompt sessions and workflow iterations
- Successfully wraps Claude Code SDK
- Creates pull requests with end results
- All information correctly stored to wreckit folder

**Technical constraints:**
- Must wrap Claude Code SDK
- Must support deterministic workflow loops
- Must integrate with Git for PR creation
- Must store state to wreckit folder

**In scope:**
- Porting all core features from TypeScript version
- Maintaining the same CLI interaction model
- Preserving the wreckit folder data structure
**Out of scope:**
- Features not present in the TypeScript reference implementation

**Signals:** priority: high

## Summary

The TypeScript Wreckit implementation is a sophisticated CLI tool (~8,200 lines of TypeScript code) that orchestrates autonomous AI agents through a deterministic workflow pipeline. The system follows a "Ralph Wiggum Loop" pattern: `idea → research → plan → implement → PR → done`. Each item progresses through these states sequentially, with the Claude Code SDK agent performing different work at each phase.

The architecture is highly modular with clear separation of concerns: CLI layer (`src/index.ts`), workflow orchestration (`src/workflow/itemWorkflow.ts`), agent abstraction layer (`src/agent/runner.ts`), Git operations (`src/git/index.ts`), file system utilities (`src/fs/`), domain models (`src/domain/`), and a React/Ink-based TUI (`src/tui/`). The system uses JSON files for state persistence with Zod schemas for validation. The agent integration is flexible, supporting both SDK mode (via `@anthropic-ai/claude-agent-sdk`) and process mode (spawning CLI commands), with MCP (Model Context Protocol) servers for structured tool callbacks.

Porting this to Go requires several key considerations: (1) Go lacks direct SDK integration with Claude Code, so we'll need to use the process mode by spawning the `claude` CLI as a child process, (2) The React/Ink TUI will need to be replaced with a Go terminal UI library like `bubbletea` or `lipgloss`, (3) JSON handling in Go is more verbose than TypeScript's structural typing and requires explicit struct definitions, (4) The 39 non-test files across 15+ modules will need careful translation, (5) The MCP server implementation for tool callbacks will need to be re-architected to work via stdin/stdout IPC with the Claude CLI.

The Go port should maintain the same data-driven, immutable core operations. Key files to port include: `src/workflow/itemWorkflow.ts` (868 lines - core workflow logic), `src/agent/runner.ts` (435 lines - agent abstraction), `src/git/index.ts` (516 lines - Git operations), `src/commands/orchestrator.ts` (218 lines - orchestration loop), and `src/schemas.ts` (145 lines - data models). The wreckit folder structure (`.wreckit/config.json`, `.wreckit/items/{id}/item.json`, `research.md`, `plan.md`, `prd.json`, `progress.log`) must remain identical for compatibility.

## Current State Analysis

### Existing Implementation

The TypeScript Wreckit codebase at `/Users/mhostetler/Source/MikeHostetler/wreckit` is a production-ready CLI tool with the following characteristics:

**Codebase Structure:**
- 39 TypeScript source files (excluding tests)
- 55 test files (including isospec property-based tests)
- ~8,200 total lines of TypeScript code
- Organized into 15+ modules with clear boundaries

**Core Architecture:**

1. **CLI Entry Point** (`src/index.ts:1-546`): Uses Commander.js for command parsing. Supports commands: `ideas`, `status`, `list`, `show`, `research`, `plan`, `implement`, `pr`, `complete`, `run`, `next`, `doctor`, `init`, `sdk-info`. Global options include `--verbose`, `--quiet`, `--debug`, `--no-tui`, `--tui-debug`, `--dry-run`, `--mock-agent`, `--cwd`.

2. **Workflow State Machine** (`src/workflow/itemWorkflow.ts:1-868`): Implements the deterministic workflow loop with 6 phases:
   - `runPhaseResearch()` (lines 147-247): Agent analyzes codebase, produces `research.md`
   - `runPhasePlan()` (lines 249-378): Agent creates `plan.md` and `prd.json` with user stories
   - `runPhaseImplement()` (lines 380-549): Iterates through PRD stories, commits changes
   - `runPhasePr()` (lines 586-780): Creates Git branch, commits, pushes, creates/updates PR via `gh` CLI
   - `runPhaseComplete()` (lines 782-828): Checks if PR is merged
   - `getNextPhase()` (lines 848-867): Maps current state to next phase

3. **Agent Abstraction** (`src/agent/runner.ts:1-435`): Supports two execution modes:
   - **SDK Mode** (`config.mode === "sdk"`): Uses `@anthropic-ai/claude-agent-sdk` package with `query()` function for direct SDK integration (lines 151-169)
   - **Process Mode**: Spawns a child process with `spawn()` from Node.js (lines 175-274)
   - Includes timeout handling, output streaming, completion signal detection
   - Registry pattern for cleanup on exit (lines 6-53)

4. **Claude SDK Integration** (`src/agent/claude-sdk-runner.ts:1-263`):
   - Uses `@anthropic-ai/claude-agent-sdk` query function
   - Passes `permissionMode: "bypassPermissions"` for autonomous operation
   - Supports MCP servers via `mcpServers` option (line 39)
   - Parses SDK messages and converts to structured events (lines 221-262)
   - Comprehensive error handling for auth, rate limits, context, network issues (lines 112-184)

5. **MCP Server** (`src/agent/mcp/wreckitMcpServer.ts:1-180`): Defines custom tools for structured callbacks:
   - `save_interview_ideas`: Captures ideas from interview sessions
   - `save_parsed_ideas`: Saves parsed ideas from documents
   - `save_prd`: Saves PRD with user stories during plan phase
   - `update_story_status`: Updates story status during implementation
   - Uses Zod schemas for validation

6. **Git Integration** (`src/git/index.ts:1-516`): Comprehensive Git operations via CLI commands:
   - `ensureBranch()`: Creates or checks out feature branches (lines 170-206)
   - `commitAll()`: Stages and commits all changes (lines 336-349)
   - `pushBranch()`: Pushes to remote (lines 351-369)
   - `createOrUpdatePr()`: Uses GitHub CLI for PR operations (lines 392-444)
   - `mergeAndPushToBase()`: Direct merge mode support (lines 446-494)
   - Preflight checks with detailed error messages (lines 264-334)

7. **Data Models** (`src/schemas.ts:1-145`): Zod schemas define all data structures:
   - `WorkflowState`: Union of 6 states (idea, researched, planned, implementing, in_pr, done)
   - `Item`: Main entity with ID, title, state, overview, timestamps, PR info
   - `Prd`: Contains user_stories array with Story objects
   - `Config`: Agent settings, Git configuration, timeouts
   - Discriminated union for AgentConfigUnion (process, claude_sdk, amp_sdk, codex_sdk, opencode_sdk)

8. **File System Layer** (`src/fs/paths.ts:1-91`): Centralized path management:
   - `.wreckit/config.json`: Configuration
   - `.wreckit/index.json`: Item index
   - `.wreckit/items/{id}/item.json`: Item metadata
   - `.wreckit/items/{id}/research.md`: Research phase output
   - `.wreckit/items/{id}/plan.md`: Plan phase output
   - `.wreckit/items/{id}/prd.json`: Product requirements with user stories
   - `.wreckit/items/{id}/progress.log`: Implementation progress log

9. **Prompt Templates** (`src/prompts.ts:1-113`): Template system with variable substitution:
   - Supports 5 templates: research, plan, implement, ideas, pr
   - Custom templates from `.wreckit/prompts/` override bundled defaults
   - Simple template engine with `{{var}}` substitution and `{{#if}}` conditionals

10. **Orchestration** (`src/commands/orchestrator.ts:1-218`):
    - `orchestrateAll()`: Runs all non-done items sequentially (lines 39-175)
    - `orchestrateNext()`: Finds and runs next incomplete item (lines 177-210)
    - TUI integration with view adapters (lines 86-114)
    - Progress tracking and error aggregation

11. **TUI** (`src/tui/`): React-based terminal UI using Ink framework:
    - Real-time display of agent activity, tool executions, iteration progress
    - Item status grid with state icons
    - Toggle for raw log output
    - Debug mode for frame inspection

**Current Patterns and Conventions:**

- **Error Handling**: Custom error types (`InvalidJsonError`, `SchemaValidationError`, `RepoNotFoundError`) thrown and caught at command boundaries
- **State Transitions**: Strict validation via `validateTransition()` before state changes
- **Idempotency**: Phases skip if artifacts exist (e.g., research.md already present)
- **Immutability**: Item states updated via spread operators: `{ ...item, state: newState }`
- **Logging**: Structured logging with Pino, supports JSON/pretty/quiet modes
- **Testing**: Comprehensive test coverage with Bun test runner, includes isospec property-based tests

### Key Files

**Core Workflow:**
- `src/workflow/itemWorkflow.ts:1-868` - Heart of the system. Defines all 5 phase functions (research, plan, implement, pr, complete), validation context builder, prompt variable builder, and the getNextPhase() state machine. This is the most critical file to port.

- `src/commands/orchestrator.ts:39-175` - Main loop that iterates through items and runs the workflow. Handles TUI lifecycle, progress tracking, error aggregation. The `orchestrateAll()` function is the entry point for autonomous operation.

**Agent Integration:**
- `src/agent/runner.ts:128-173` - Agent dispatch logic. Tries SDK mode first, falls back to process mode on auth failure. This abstraction layer allows supporting multiple agent backends.

- `src/agent/claude-sdk-runner.ts:8-110` - SDK mode implementation. Uses `@anthropic-ai/claude-agent-sdk/query()` with streaming message handling. The MCP server integration happens here (line 39).

- `src/agent/mcp/wreckitMcpServer.ts:45-180` - MCP tool definitions. These tools provide structured callbacks from the agent to wreckit (e.g., saving PRD data as JSON instead of parsing markdown).

**Data & State:**
- `src/schemas.ts:1-98` - All data type definitions. The `Item` schema (lines 35-58) and `Prd` schema (lines 69-74) are particularly important. The discriminated union for `AgentConfigUnion` (lines 131-144) shows the multi-agent backend design.

- `src/domain/states.ts:12-19` - Canonical state ordering. The `WORKFLOW_STATES` array is the source of truth for state progression. Important to keep this synchronized with `getNextPhase()` in workflow.

- `src/fs/paths.ts:1-91` - All path resolution logic. The `.wreckit/` folder structure is entirely defined here. Each file has a dedicated getter function.

**Git Operations:**
- `src/git/index.ts:170-206` - Branch management. `ensureBranch()` handles both creating new branches and checking out existing ones. Critical for PR workflow.

- `src/git/index.ts:392-444` - PR creation/update. Uses `gh` CLI commands. Supports both creating new PRs and updating existing ones.

**CLI:**
- `src/index.ts:22-93` - Main command entry point. The default action (no subcommand) calls `orchestrateAll()`, which is the primary use case.

## Technical Considerations

### Dependencies

**TypeScript Dependencies (to be replaced with Go equivalents):**

1. **@anthropic-ai/claude-agent-sdk** (v0.2.7) - Direct Claude SDK integration
   - **Go Replacement**: No official Go SDK exists. Must use process mode by spawning the `claude` CLI as a child process and communicating via stdin/stdout.

2. **commander** (v14.0.2) - CLI command parsing
   - **Go Replacement**: `cobra` (standard), `urfave/cli`, or `kingpin` for command-line interface

3. **ink** (v6.6.0) + **react** (v19.2.3) - Terminal UI framework
   - **Go Replacement**: `bubbletea` ( Elm architecture TUI), `lipgloss` (styling), `bubbles` (pre-built components)

4. **zod** (v4.3.5) - Schema validation
   - **Go Replacement**: No direct equivalent. Use struct tags with validation libraries like `go-playground/validator`, or manual validation

5. **@clack/prompts** (v0.11.0) - Interactive prompts
   - **Go Replacement**: `survey`, `promptui`, or `bubbletea` custom prompts

6. **pino** (v10.1.1) - Structured logging
   - **Go Replacement**: `zap`, `zerolog`, or the standard `log` package with structured output

7. **Node.js built-ins**: `fs`, `path`, `child_process`
   - **Go Replacements**: `os`, `path/filepath`, `os/exec` packages

**External Tools (remain the same):**
- `git` CLI - Git operations
- `gh` CLI - GitHub PR operations
- `claude` CLI - Claude Code agent (used in process mode)

### Patterns to Follow

1. **Data-Driven Core**: All state is persisted as JSON files in `.wreckit/`. The Go version must maintain the exact same file format and structure for compatibility. Use immutable structs and return new instances rather than mutating in place.

2. **State Machine**: The 6-state workflow is strictly enforced. Use constants or enums for states, and validate transitions before applying them. Consider implementing a state pattern with transition guards.

3. **Idempotency**: Every phase checks if required artifacts exist before running. Research phase skips if `research.md` exists, plan phase skips if both `plan.md` and `prd.json` exist, etc. This pattern allows resuming interrupted workflows.

4. **Error Aggregation**: The orchestrator continues through all items even when some fail, collecting errors for reporting at the end. Return structured results (completed, failed, remaining arrays) rather than early exits.

5. **Graceful Degradation**: SDK mode falls back to process mode on authentication failure. Implement similar fallback behavior in Go.

6. **Separation of Concerns**: The TypeScript codebase has clear module boundaries (agent, git, fs, domain, workflow, tui). Maintain these boundaries in Go using packages.

7. **Template System**: The prompt template system supports variable substitution and conditionals. Implement a similar engine in Go, possibly using `text/template` or a simple regex-based replacer.

8. **Structured Logging**: The TypeScript version uses Pino for structured logging with JSON output support. In Go, use a structured logger that can output JSON for machine parsing and pretty-print for human reading.

9. **Process Spawning**: The agent runner spawns child processes with timeout handling, output streaming, and signal forwarding. Go's `os/exec` with `context.Context` can handle this, but special care is needed for stdin/stdout piping and signal handling.

10. **Configuration Hierarchy**: Config is loaded with defaults, overridden by `.wreckit/config.json`, and further overridden by CLI flags. Implement this three-layer configuration system.

## Risks and Mitigations

| Risk | Impact | Mitigation |
|------|--------|------------|
| **No official Claude SDK for Go** | High | Use process mode to spawn `claude` CLI. The TypeScript version already supports this as a fallback. Ensure stdin/stdout communication is robust and handles all message types. |
| **MCP server integration complexity** | High | The TypeScript SDK has built-in MCP support. For Go process mode, the Claude CLI will handle MCP servers. Wreckit only needs to provide the MCP server configuration to the CLI. |
| **React/Ink TUI replacement** | Medium | `bubbletea` is a mature alternative with similar Elm architecture. Study the existing TUI carefully to replicate all features: item grid, progress bars, log toggling, iteration counters, tool execution display. |
| **JSON schema validation** | Medium | TypeScript uses Zod for runtime validation. Go requires manual validation or struct tags. Implement validation functions for all schemas (Item, Prd, Config) and call them after JSON unmarshaling. |
| **Error handling verbosity** | Medium | Go's error handling is more verbose than TypeScript's exceptions. Use error wrapping (`fmt.Errorf` with `%w`) and define custom error types for recoverable errors. |
| **Test coverage translation** | Medium | The TypeScript version has 55 test files including isospec property-based tests. Go has `testing` package for unit tests. For property-based testing, use `gopter` or `quickcheck`. Prioritize testing workflow phases and state transitions. |
| **Signal handling and process cleanup** | Medium | The orchestrator must clean up agent processes on SIGINT/SIGTERM. Go's `signal.Notify` and `context.Context` cancellation can handle this, but test thoroughly to avoid orphaned `claude` processes. |
| **Platform compatibility** | Low | The TypeScript version runs on Node.js (macOS/Linux). Go has better cross-platform support. Test on both macOS and Linux. Windows support may require additional work for TUI and process spawning. |
| **Configuration compatibility** | Low | Existing `.wreckit/config.json` files must work with the Go version. Maintain exact schema compatibility. Consider a config migration path if schema evolves. |
| **Performance differences** | Low | Go should be faster for I/O-bound operations (Git, file ops), but agent execution time dominates. The performance difference will be negligible overall. |

## Recommended Approach

**Phase 1: Core Data Structures and File System (Foundation)**
1. Define Go structs for all schemas: `Item`, `Prd`, `Story`, `Config`, `Index`
2. Implement JSON marshaling/unmarshaling with validation
3. Port `src/fs/paths.ts` to a Go package with path helper functions
4. Implement atomic file operations (read/write JSON files)
5. Create configuration loading with defaults and overrides

**Phase 2: Git and Agent Process Spawning (Infrastructure)**
1. Port `src/git/index.ts` to Go using `os/exec` for git/gh CLI commands
2. Implement agent runner that spawns `claude` CLI process
3. Handle stdin/stdout piping, timeouts, completion signal detection
4. Implement process cleanup and signal handling
5. Add dry-run and mock-agent modes for testing

**Phase 3: Workflow Engine (Core Logic)**
1. Port the 5 phase functions from `src/workflow/itemWorkflow.ts`
2. Implement state transition validation
3. Build prompt templates and variable substitution
4. Create the orchestration loop (`orchestrateAll`, `orchestrateNext`)
5. Add progress tracking and error aggregation

**Phase 4: CLI Interface (User Interaction)**
1. Set up `cobra` CLI with all subcommands
2. Implement global flags and option parsing
3. Add command handlers that call workflow functions
4. Implement status, list, show commands for querying state

**Phase 5: TUI (Visual Feedback)**
1. Design bubbletea model for TUI state
2. Implement item grid view with state icons
3. Add progress bars for iterations and stories
4. Create log viewer with toggle
5. Handle agent event streaming and tool execution display

**Phase 6: Testing and Polish (Quality Assurance)**
1. Write unit tests for each phase function
2. Add integration tests for full workflows
3. Implement property-based tests for state transitions
4. Test error scenarios and recovery paths
5. Performance benchmark against TypeScript version

**Design Decisions:**

- **Package Structure**: Mirror the TypeScript module structure with Go packages: `cmd/wreckit` (CLI), `pkg/workflow` (phases), `pkg/agent` (runner), `pkg/git` (operations), `pkg/fs` (paths), `pkg/models` (schemas), `pkg/tui` (interface)
- **Error Handling**: Define error package with sentinel errors for common cases (`ErrNotFound`, `ErrInvalidState`, `ErrAgentFailed`). Use error wrapping for context.
- **Logging**: Use `zerolog` for structured logging with JSON output capability. Implement log levels matching TypeScript version.
- **Configuration**: Support environment variables and CLI flags to override config.json. Use `viper` for configuration management.
- **Context Management**: Use `context.Context` throughout for cancellation and timeout propagation. This is idiomatic Go and handles SIGINT gracefully.
- **Testing**: Use table-driven tests for phase functions with various input states. Use `testify` for assertions if needed, or stick to standard library.

## Open Questions

1. **MCP Server Implementation**: The TypeScript version creates an in-process MCP server that the Claude SDK connects to directly. In Go process mode, how do we provide MCP tools to the `claude` CLI? Does the CLI support loading MCP servers via configuration, or do we need a different approach (e.g., standalone MCP server process)?

2. **Completion Signal Detection**: The TypeScript version scans stdout for a completion signal string (e.g., `<promise>COMPLETE</promise>`). Is this reliable in Go, or should we use exit codes exclusively? The signal approach allows detecting completion even when the agent doesn't exit cleanly.

3. **Prompt Template Engine**: The TypeScript version has a custom template system with `{{var}}` substitution and `{{#if}}` conditionals. Should we use Go's `text/template` (more powerful but complex syntax) or port the simple template engine (maintains compatibility with existing templates)?

4. **TUI Framework Choice**: `bubbletea` is the leading Go TUI framework, but it has a learning curve. Should we prioritize a simpler text-based progress display first, then add TUI later? Or implement TUI from the start to match TypeScript feature parity?

5. **Configuration Schema Versioning**: The TypeScript config has a `schema_version` field. Should the Go version support multiple schema versions with migration logic, or assume all users are on the latest version?

6. **Agent Output Parsing**: The TypeScript SDK parses structured messages from the agent (assistant text, tool calls, tool results). In process mode, we only get raw stdout/stderr. Do we need to parse this output, or is streaming it to the user sufficient? The MCP server approach suggests we need structured callbacks, which requires some parsing.

7. **Concurrent Execution**: The TypeScript orchestrator runs items sequentially. Should the Go version maintain this, or could we run multiple items concurrently with goroutines? Concurrent execution would be faster but might complicate TUI display and error handling.

8. **Binary Distribution**: The TypeScript version is distributed via npm. Go can compile to a standalone binary. Should we add build scripts for cross-platform binaries, or just provide source for users to compile? This affects the deployment model.

9. **Testing Strategy**: The TypeScript version has extensive isospec tests. Should we prioritize porting these property-based tests, or focus on traditional unit tests first? Property-based tests are valuable but add complexity.

10. **Documentation Standards**: The TypeScript codebase has good code comments and a comprehensive README. Should we maintain the same documentation standards in Go, including inline godoc comments?
