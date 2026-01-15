# SDK Mode Migration Guide

## Overview

Wreckit Go supports two agent execution modes:

- **Process Mode** (default): Spawns `claude` CLI as a child process via stdin/stdout pipes
- **SDK Mode** (new): Uses the official Claude Agent SDK for Go for better session management and interactive capabilities

This guide explains how to migrate from process mode to SDK mode and the benefits of doing so.

## Table of Contents

- [Prerequisites](#prerequisites)
- [Configuration](#configuration)
- [Benefits of SDK Mode](#benefits-of-sdk-mode)
- [Migration Steps](#migration-steps)
- [Rollback](#rollback)
- [Troubleshooting](#troubleshooting)

## Prerequisites

Before enabling SDK mode, ensure you have:

1. **Claude Code CLI 2.0.0+** installed:
   ```bash
   claude --version
   ```

2. **Anthropic API key** set as environment variable:
   ```bash
   export ANTHROPIC_API_KEY=your_api_key_here
   ```

3. **Latest wreckit Go**:
   ```bash
   go install github.com/mikehostetler/wreckit_go@latest
   ```

## Configuration

Update `.wreckit/config.json` in your repository:

```json
{
  "agent": {
    "mode": "sdk",
    "api_key": "${ANTHROPIC_API_KEY}",
    "model": "claude-sonnet-4-5",
    "max_turns": 10,
    "max_thinking_tokens": 20000
  }
}
```

### Configuration Options

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `mode` | string | Yes | - | Must be `"sdk"` for SDK mode |
| `api_key` | string | Yes | - | Anthropic API key (use `${ANTHROPIC_API_KEY}` for env var) |
| `model` | string | No | `claude-sonnet-4-5` | Claude model to use |
| `max_turns` | int | No | `10` | Maximum conversation turns |
| `max_thinking_tokens` | int | No | - | Extended thinking budget (optional) |
| `command` | string | No | `claude` | Fallback command for process mode |
| `args` | array | No | `[]` | Fallback arguments for process mode |

### Example Configurations

#### Minimal SDK Mode Configuration
```json
{
  "agent": {
    "mode": "sdk",
    "api_key": "${ANTHROPIC_API_KEY}"
  }
}
```

#### Complete SDK Mode Configuration
```json
{
  "agent": {
    "mode": "sdk",
    "api_key": "${ANTHROPIC_API_KEY}",
    "model": "claude-sonnet-4-5",
    "max_turns": 20,
    "max_thinking_tokens": 20000
  }
}
```

#### Hybrid Configuration (SDK with Fallback)
```json
{
  "agent": {
    "mode": "sdk",
    "api_key": "${ANTHROPIC_API_KEY}",
    "model": "claude-sonnet-4-5",
    "command": "claude",
    "args": ["--dangerously-skip-permissions", "--print"],
    "completion_signal": "<promise>COMPLETE</promise>"
  }
}
```

## Benefits of SDK Mode

### 1. Session Continuity
- **Context maintained across workflow phases**: Research, plan, and implementation phases share conversation context
- **Automatic session persistence**: Session state saved to `.wreckit/items/{id}/session.json`
- **Resume after interruption**: If workflow crashes, sessions can be resumed

**Process mode limitation**: Each phase starts with fresh context, losing information from previous phases.

### 2. Interactive Questions
- **AskUserQuestion tool support**: Agent can request clarifying information during execution
- **Bidirectional communication**: Questions appear in TUI modal, answers sent back to agent
- **Better workflow results**: Agent can ask for missing information instead of guessing

**Process mode limitation**: Cannot receive clarifying questions from agent mid-workflow.

### 3. Better Error Handling
- **Structured error messages**: SDK provides detailed error information
- **Graceful degradation**: Automatic fallback to process mode if SDK fails
- **Error context**: More context about what went wrong during execution

**Process mode limitation**: Limited error information from process exit codes.

### 4. Streaming Responses
- **Real-time output**: See agent responses as they're generated
- **Lower latency**: Direct connection to Claude API without CLI overhead
- **Better TUI integration**: Native support for TUI callbacks and events

**Process mode limitation**: Output buffered by process stdin/stdout pipes.

### 5. Resource Efficiency
- **No process spawning overhead**: SDK client is in-process
- **Shared resources**: Multiple workflow phases share same client
- **Cleaner shutdown**: Proper resource cleanup via SDK client

**Process mode limitation**: Each phase spawns new `claude` process.

## Migration Steps

### Step 1: Verify Prerequisites

Check CLI version:
```bash
claude --version  # Should be 2.0.0 or higher
```

Verify API key:
```bash
echo $ANTHROPIC_API_KEY  # Should not be empty
```

### Step 2: Backup Current Configuration

```bash
cp .wreckit/config.json .wreckit/config.json.backup
```

### Step 3: Update Configuration

Edit `.wreckit/config.json`:
```json
{
  "agent": {
    "mode": "sdk",
    "api_key": "${ANTHROPIC_API_KEY}",
    "model": "claude-sonnet-4-5"
  }
}
```

### Step 4: Test SDK Mode

Run a simple workflow:
```bash
wreckit item create --title "Test SDK mode"
wreckit run <item-id>
```

Verify:
- ✓ Agent executes successfully
- ✓ Session file created: `.wreckit/items/<id>/session.json`
- ✓ Output appears in real-time

### Step 5: Monitor for Issues

Watch for:
- SDK client creation errors (should fallback to process mode)
- Question modal appearance in TUI
- Session persistence across phases

If issues occur, see [Troubleshooting](#troubleshooting).

## Rollback

To rollback to process mode:

### Option 1: Change Mode
Update `.wreckit/config.json`:
```json
{
  "agent": {
    "mode": "process"
  }
}
```

### Option 2: Restore Backup
```bash
cp .wreckit/config.json.backup .wreckit/config.json
```

### Option 3: Remove API Key
Simply remove or comment out the `api_key` field to trigger fallback:
```json
{
  "agent": {
    "mode": "sdk",
    "api_key": ""
  }
}
```

After rollback, you may optionally delete session files:
```bash
rm .wreckit/*/session.json
```

## Troubleshooting

### SDK client creation fails

**Symptom**: Warning message "Failed to create SDK runner: <error>, falling back to process mode"

**Solutions**:
1. Check `ANTHROPIC_API_KEY` is set: `echo $ANTHROPIC_API_KEY`
2. Verify API key is valid: Test with `claude` CLI directly
3. Check network connectivity to Anthropic API
4. Ensure Claude Code CLI is installed: `claude --version`

**Expected behavior**: Wreckit automatically falls back to process mode with a warning.

### Questions not appearing

**Symptom**: Agent doesn't ask clarifying questions during workflow

**Solutions**:
1. Verify agent is using SDK mode (check `.wreckit/config.json`)
2. Check TUI is enabled (not running with `--no-tui` flag)
3. Review agent output for tool use events
4. Ensure OnQuestion callback is wired in workflow code

### Session not persisting

**Symptom**: No `.wreckit/items/<id>/session.json` file created

**Solutions**:
1. Check file permissions: `ls -la .wreckit/items/<id>/`
2. Verify disk space available: `df -h`
3. Check for errors in workflow logs
4. Ensure item state is "research" or later (sessions created at research phase)

### Migration breaks existing repos

**Symptom**: Workflows fail after enabling SDK mode

**Solutions**:
1. Check for breaking changes in `.wreckit/config.json` syntax
2. Verify no custom tooling depends on process mode behavior
3. Test with simple item first
4. Rollback to process mode and investigate: See [Rollback](#rollback)

### Performance worse than process mode

**Symptom**: SDK mode slower than process mode

**Possible causes**:
1. **First-time overhead**: SDK client initialization has one-time cost
2. **Network latency**: Direct API calls vs local CLI caching
3. **Model differences**: Different models may have different response times

**Solutions**:
1. Run multiple workflows to amortize initialization cost
2. Consider using faster model (e.g., `claude-3-5-haiku`)
3. Monitor response times with `--verbose` flag
4. Rollback to process mode if performance is critical

## Advanced Configuration

### Custom Model Selection

```json
{
  "agent": {
    "mode": "sdk",
    "api_key": "${ANTHROPIC_API_KEY}",
    "model": "claude-3-5-haiku"
  }
}
```

Available models:
- `claude-sonnet-4-5` (default, balanced)
- `claude-3-5-haiku` (fastest, lower cost)
- `claude-opus-4-5` (most capable, higher cost)

### Extended Thinking

```json
{
  "agent": {
    "mode": "sdk",
    "api_key": "${ANTHROPIC_API_KEY}",
    "max_thinking_tokens": 20000
  }
}
```

Enables Claude to think through complex problems before responding.

### High-Turn Conversations

```json
{
  "agent": {
    "mode": "sdk",
    "api_key": "${ANTHROPIC_API_KEY}",
    "max_turns": 50
  }
}
```

Allows longer conversations with the agent (useful for complex tasks).

## FAQ

**Q: Do I need to change my workflow prompts?**

A: No, SDK mode is a drop-in replacement. Your existing prompts work unchanged.

**Q: Can I use SDK mode for some items and process mode for others?**

A: Not currently. Mode is set globally in `.wreckit/config.json`. However, SDK mode will automatically fall back to process mode if SDK client creation fails.

**Q: What happens to my existing process-mode items?**

A: They continue to work normally. Items created before SDK migration have no session files and will work with either mode.

**Q: Is SDK mode required?**

A: No, process mode remains fully supported. SDK mode is optional but recommended for better session management and interactive capabilities.

**Q: Does SDK mode cost more?**

A: Pricing depends on your Anthropic API usage, not the mode. SDK mode may be more efficient as it avoids spawning multiple CLI processes.

**Q: Can I use a custom API endpoint?**

A: Currently, SDK mode uses the default Anthropic API endpoint. Custom endpoints would require modifying the SDK client code.

## Support

For issues or questions:

1. Check this guide's [Troubleshooting](#troubleshooting) section
2. Review workflow logs with `--verbose` flag
3. Open an issue on [GitHub](https://github.com/MikeHostetler/wreckit_go/issues)
4. Check [Claude Code documentation](https://docs.anthropic.com/claude-code)

## Changelog

### Version 1.0.0 (2026-01-15)
- Initial SDK mode support
- Session management across workflow phases
- AskUserQuestion tool integration
- Backward compatibility with process mode
- Fallback mechanism for SDK failures
