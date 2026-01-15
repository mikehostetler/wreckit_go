package fs

import (
	"fmt"
	"os"
	"path/filepath"
)

var (
	// ErrRepoNotFound is returned when .git or .wreckit directory not found
	ErrRepoNotFound = fmt.Errorf("repository root not found")
	// ErrInvalidRepo is returned when .wreckit exists without .git
	ErrInvalidRepo = fmt.Errorf("found .wreckit but no .git directory")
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
			return "", ErrInvalidRepo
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

// GetPromptsDir returns the custom prompts directory path
func GetPromptsDir(root string) string {
	return filepath.Join(GetWreckitDir(root), "prompts")
}

// FileExists checks if a file exists
func FileExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir()
}

// DirExists checks if a directory exists
func DirExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}
