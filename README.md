# Wreckit Go

Autonomous agent orchestration for turning ideas into pull requests.

## Overview

Wreckit is a CLI tool that orchestrates autonomous AI agents to work through a deterministic workflow:

```
idea → research → plan → implement → PR → done
```

This is a Go port of the original TypeScript Wreckit implementation, maintaining full feature parity and data compatibility.

## Features

- **Deterministic Workflow**: Items progress through 6 states sequentially
- **Agent Orchestration**: Integrates with Claude Code CLI for AI-powered execution
- **Git Integration**: Automatic branch management and PR creation
- **State Persistence**: JSON-based storage in `.wreckit/` folder
- **Idempotent Operations**: Safe to resume interrupted workflows
- **Data Compatibility**: Works with existing TypeScript Wreckit repositories

## Installation

### From Source

```bash
go install github.com/mikehostetler/wreckit_go/cmd/wreckit@latest
```

### Build from Source

```bash
git clone https://github.com/mikehostetler/wreckit_go.git
cd wreckit_go
go build -o wreckit ./cmd/wreckit
sudo mv wreckit /usr/local/bin/  # Or add to PATH
```

## Prerequisites

- Go 1.21 or later (if building from source)
- Git (for repository operations)
- GitHub CLI (`gh`) (for PR operations)
- Claude CLI (`claude`) (for agent execution)

**Note**: Wreckit supports both process mode (default) and SDK mode for agent execution. See [docs/SDK_MIGRATION.md](docs/SDK_MIGRATION.md) for details on SDK mode benefits and configuration.

## Quick Start

### Initialize a Repository

```bash
cd your-project
wreckit
```

This creates the `.wreckit/` folder structure with default configuration.

### Workflow Commands

```bash
# Run all items through workflow
wreckit

# Run next incomplete item
wreckit next

# Show status
wreckit status

# List all items
wreckit list

# Run specific phase for an item
wreckit research 001-my-item
wreckit plan 001-my-item
wreckit implement 001-my-item
wreckit pr 001-my-item
wreckit complete 001-my-item
```

## Configuration

Wreckit stores configuration in `.wreckit/config.json`:

```json
{
  "schema_version": 1,
  "base_branch": "main",
  "branch_prefix": "wreckit/",
  "merge_mode": "pr",
  "agent": {
    "mode": "sdk",
    "command": "claude",
    "args": [],
    "completion_signal": "<promise>COMPLETE</promise>"
  },
  "max_iterations": 100,
  "timeout_seconds": 3600
}
```

### Configuration Options

- **base_branch**: The base branch for PRs (default: `main`)
- **branch_prefix**: Prefix for feature branches (default: `wreckit/`)
- **merge_mode**: Either `pr` (create PR) or `direct` (merge directly)
- **agent.mode**: Agent execution mode (`sdk` or `process`)
- **agent.command**: Command to run for agent (default: `claude`)
- **completion_signal**: Signal that agent uses to indicate completion
- **max_iterations**: Maximum agent iterations per phase
- **timeout_seconds**: Timeout for agent execution

## Data Structure

### Item States

Items progress through these states:

1. **idea**: Initial state, item created
2. **researched**: Research phase completed
3. **planned**: Planning phase completed, PRD created
4. **implementing**: Implementation in progress
5. **in_pr**: Pull request created
6. **done**: PR merged, item complete

### Folder Structure

```
.wreckit/
├── config.json          # Configuration
├── index.json           # Item index
├── prompts/             # Custom prompt templates
└── items/
    └── {item-id}/
        ├── item.json    # Item metadata
        ├── research.md  # Research phase output
        ├── plan.md      # Plan phase output
        ├── prd.json     # Product requirements
        └── progress.log # Implementation progress
```

## Command Reference

### Global Flags

- `--verbose`: Enable verbose output
- `--quiet`: Suppress non-essential output
- `--debug`: Output structured JSON logs
- `--no-tui`: Disable terminal UI
- `--dry-run`: Show what would be done without executing
- `--mock-agent`: Simulate agent responses (for testing)
- `--cwd <dir>`: Override working directory

### Commands

#### `wreckit` (default)

Run all items through the workflow.

#### `wreckit next`

Run the next incomplete item (by priority and creation time).

#### `wreckit status`

Show current status of all items.

#### `wreckit list`

List all items with their states.

#### `wreckit show <id>`

Show detailed information about an item.

#### `wreckit research <id>`

Run the research phase for an item.

#### `wreckit plan <id>`

Run the planning phase for an item.

#### `wreckit implement <id>`

Run the implementation phase for an item.

#### `wreckit pr <id>`

Create or update a pull request for an item.

#### `wreckit complete <id>`

Check if PR is merged and mark item as done.

## Workflow Phases

### Research Phase

The agent explores the codebase and documents findings in `research.md`.

### Plan Phase

The agent creates a detailed implementation plan in `plan.md` and generates a product requirements document (`prd.json`) with user stories.

### Implement Phase

The agent iterates through user stories in the PRD, implementing each according to its acceptance criteria. Progress is logged to `progress.log`.

### PR Phase

Creates a Git branch, commits all changes, pushes to remote, and creates/updates a pull request.

### Complete Phase

Checks if the PR has been merged and transitions the item to done state.

## Migration from TypeScript Version

The Go version is **100% data compatible** with the TypeScript version:

1. Existing `.wreckit/` folders work unchanged
2. Same JSON schemas for all data structures
3. Same folder structure and file names
4. No migration needed - just install and run

Both versions can coexist on the same system.

## Development

### Running Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test ./... -cover

# Run specific package
go test ./pkg/models/...
```

### Building

```bash
# Build binary
go build -o wreckit ./cmd/wreckit

# Build for multiple platforms
GOOS=linux GOARCH=amd64 go build -o wreckit-linux ./cmd/wreckit
GOOS=darwin GOARCH=amd64 go build -o wreckit-mac ./cmd/wreckit
```

### Code Quality

```bash
# Run go vet
go vet ./...

# Run golangci-lint (if installed)
golangci-lint run
```

## Architecture

The codebase is organized into packages:

- **pkg/models**: Data structures and validation
- **pkg/fs**: File system operations and path management
- **pkg/git**: Git and GitHub CLI operations
- **pkg/agent**: Agent process runner
- **pkg/prompts**: Template engine for prompts
- **pkg/workflow**: Workflow phase implementations
- **pkg/orchestrator**: Main orchestration loop
- **pkg/logger**: Structured logging
- **cmd/wreckit**: CLI entry point

## Contributing

Contributions are welcome! Please see the TypeScript Wreckit repository for the original implementation and design decisions.

## License

MIT License - see LICENSE file for details

## Acknowledgments

- Original TypeScript Wreckit: https://github.com/mikehostetler/wreckit
- Built with [Cobra](https://github.com/spf13/cobra) CLI framework
- Agent integration via Claude Code CLI
