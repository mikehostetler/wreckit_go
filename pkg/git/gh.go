package git

import (
	"encoding/json"
	"fmt"
	"os/exec"
)

// PrResult represents the result of a PR creation/update
type PrResult struct {
	URL     string
	Number  int
	Created bool
}

// prView represents the GitHub CLI view output
type prView struct {
	Number int    `json:"number"`
	URL    string `json:"url"`
	State  string `json:"state"`
	Merged bool   `json:"merged"`
}

// prList represents a single PR from list output
type prList struct {
	Number int    `json:"number"`
	URL    string `json:"url"`
	State  string `json:"state"`
}

// CreateOrUpdatePr creates or updates a pull request
func CreateOrUpdatePr(baseBranch, branchName, body string, opts Options) (PrResult, error) {
	// Check if PR already exists
	listResult, err := RunCommand([]string{
		"pr", "list",
		"--head", branchName,
		"--json", "number,url,state",
	}, opts)

	var existingPRs []prList
	if err == nil && listResult.Stdout != "" {
		if err := json.Unmarshal([]byte(listResult.Stdout), &existingPRs); err == nil {
			// Find open PR
			for _, pr := range existingPRs {
				if pr.State == "OPEN" {
					// Update existing PR
					editCmd := []string{"pr", "edit", fmt.Sprint(pr.Number), "--body", body}
					_, err := RunCommand(editCmd, opts)
					if err != nil {
						return PrResult{}, fmt.Errorf("failed to update PR: %w", err)
					}
					return PrResult{
						URL:     pr.URL,
						Number:  pr.Number,
						Created: false,
					}, nil
				}
			}
		}
	}

	// Create new PR
	createArgs := []string{
		"pr", "create",
		"--base", baseBranch,
		"--head", branchName,
		"--body", body,
		"--json", "number,url",
	}

	createResult, err := RunCommand(createArgs, opts)
	if err != nil {
		return PrResult{}, fmt.Errorf("failed to create PR: %w", err)
	}

	var newPr prView
	if err := json.Unmarshal([]byte(createResult.Stdout), &newPr); err != nil {
		return PrResult{}, fmt.Errorf("failed to parse PR result: %w", err)
	}

	return PrResult{
		URL:     newPr.URL,
		Number:  newPr.Number,
		Created: true,
	}, nil
}

// IsPrMerged checks if a PR is merged
func IsPrMerged(prNumber int, opts Options) bool {
	result, _ := RunCommand([]string{
		"pr", "view", fmt.Sprint(prNumber),
		"--json", "merged",
	}, opts)

	var view struct {
		Merged bool `json:"merged"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &view); err != nil {
		return false
	}

	return view.Merged
}

// GetPrState gets the current state of a PR
func GetPrState(prNumber int, opts Options) (string, error) {
	result, err := RunCommand([]string{
		"pr", "view", fmt.Sprint(prNumber),
		"--json", "state",
	}, opts)

	if err != nil {
		return "", err
	}

	var view struct {
		State string `json:"state"`
	}
	if err := json.Unmarshal([]byte(result.Stdout), &view); err != nil {
		return "", err
	}

	return view.State, nil
}

// MergePr merges a PR
func MergePr(prNumber int, opts Options) error {
	_, err := RunCommand([]string{
		"pr", "merge", fmt.Sprint(prNumber),
		"--merge",
	}, opts)
	return err
}

// ClosePr closes a PR
func ClosePr(prNumber int, opts Options) error {
	_, err := RunCommand([]string{
		"pr", "close", fmt.Sprint(prNumber),
	}, opts)
	return err
}

// GhInstalled checks if gh CLI is installed
func GhInstalled() bool {
	_, err := exec.LookPath("gh")
	return err == nil
}
