package git

import (
	"bufio"
	"fmt"
	"os/exec"
	"strings"
)

// Options controls git command execution
type Options struct {
	Cwd    string
	DryRun bool
}

// CommandResult represents the result of a git command
type CommandResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// RunCommand executes a git command
func RunCommand(args []string, opts Options) (CommandResult, error) {
	if opts.DryRun {
		return CommandResult{}, nil
	}

	cmd := exec.Command("git", args...)
	if opts.Cwd != "" {
		cmd.Dir = opts.Cwd
	}

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return CommandResult{}, err
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return CommandResult{}, err
	}

	if err := cmd.Start(); err != nil {
		return CommandResult{}, err
	}

	// Read stdout
	var stdout strings.Builder
	stdoutScanner := bufio.NewScanner(stdoutPipe)
	for stdoutScanner.Scan() {
		line := stdoutScanner.Text()
		stdout.WriteString(line)
		stdout.WriteString("\n")
	}

	// Read stderr
	var stderr strings.Builder
	stderrScanner := bufio.NewScanner(stderrPipe)
	for stderrScanner.Scan() {
		line := stderrScanner.Text()
		stderr.WriteString(line)
		stderr.WriteString("\n")
	}

	err = cmd.Wait()

	exitCode := 0
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			exitCode = exitError.ExitCode()
		}
	}

	return CommandResult{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		ExitCode: exitCode,
	}, err
}

// EnsureBranch creates or checks out a branch
func EnsureBranch(branchName string, opts Options) error {
	// Check if branch exists locally
	result, _ := RunCommand([]string{"rev-parse", "--verify", branchName}, opts)
	if result.ExitCode == 0 {
		// Branch exists, checkout
		_, err := RunCommand([]string{"checkout", branchName}, opts)
		return err
	}

	// Check if branch exists on remote
	remoteResult, _ := RunCommand([]string{"rev-parse", "--verify", "origin/"+branchName}, opts)
	if remoteResult.ExitCode == 0 {
		// Branch exists on remote, checkout and track
		_, err := RunCommand([]string{"checkout", "--track", "origin/"+branchName}, opts)
		return err
	}

	// Create new branch from current HEAD
	_, err := RunCommand([]string{"checkout", "-b", branchName}, opts)
	return err
}

// CommitAll stages and commits all changes
func CommitAll(message string, opts Options) error {
	// Stage all changes
	_, err := RunCommand([]string{"add", "-A"}, opts)
	if err != nil {
		return fmt.Errorf("failed to stage changes: %w", err)
	}

	// Check if there are changes to commit
	statusResult, _ := RunCommand([]string{"status", "--porcelain"}, opts)
	if strings.TrimSpace(statusResult.Stdout) == "" {
		// No changes to commit
		return nil
	}

	// Commit with message
	_, err = RunCommand([]string{"commit", "-m", message}, opts)
	if err != nil {
		return fmt.Errorf("failed to commit: %w", err)
	}

	return nil
}

// PushBranch pushes a branch to remote
func PushBranch(branchName string, opts Options) error {
	_, err := RunCommand([]string{"push", "-u", "origin", branchName}, opts)
	if err != nil {
		return fmt.Errorf("failed to push branch %s: %w", branchName, err)
	}
	return nil
}

// GetCurrentBranch returns the current branch name
func GetCurrentBranch(opts Options) (string, error) {
	result, err := RunCommand([]string{"rev-parse", "--abbrev-ref", "HEAD"}, opts)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(result.Stdout), nil
}

// IsCleanWorkingTree checks if the working tree is clean
func IsCleanWorkingTree(opts Options) (bool, error) {
	result, err := RunCommand([]string{"status", "--porcelain"}, opts)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(result.Stdout) == "", nil
}

// GetRepoRoot returns the git repository root directory
func GetRepoRoot(opts Options) (string, error) {
	result, err := RunCommand([]string{"rev-parse", "--show-toplevel"}, opts)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(result.Stdout), nil
}

// HasUncommittedChanges checks if there are uncommitted changes
func HasUncommittedChanges(opts Options) bool {
	result, _ := RunCommand([]string{"diff", "--quiet"}, opts)
	return result.ExitCode != 0
}
