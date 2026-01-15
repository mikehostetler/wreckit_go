package workflow

import (
	"context"
	"fmt"
	"time"

	"github.com/mikehostetler/wreckit_go/pkg/agent"
	"github.com/mikehostetler/wreckit_go/pkg/fs"
	"github.com/mikehostetler/wreckit_go/pkg/git"
	"github.com/mikehostetler/wreckit_go/pkg/models"
	"github.com/mikehostetler/wreckit_go/pkg/prompts"
	"github.com/mikehostetler/wreckit_go/pkg/sdk"
	"github.com/mikehostetler/wreckit_go/pkg/tui"
)

// PhaseResult represents the result of a workflow phase
type PhaseResult struct {
	Success bool
	Item    *models.Item
	Error   string
}

// Options controls workflow execution
type Options struct {
	Root      string
	Config    *models.Config
	DryRun    bool
	MockAgent bool
	OnOutput  func(line string)
	OnEvent   func(event interface{})
}

// RunPhaseResearch executes the research phase
func RunPhaseResearch(ctx context.Context, item *models.Item, opts Options) (PhaseResult, error) {
	researchPath := fs.GetResearchPath(opts.Root, item.ID)

	// Check idempotency - skip if research.md already exists
	if fs.FileExists(researchPath) {
		newItem := item.WithState(models.StateResearched)
		return PhaseResult{Success: true, Item: newItem}, nil
	}

	// Create session if in SDK mode and item doesn't have one
	if opts.Config.IsSDKMode() && item.SessionID == nil {
		sdkClient, err := sdk.NewClient(&opts.Config.Agent)
		if err == nil {
			session, err := sdkClient.CreateSession(ctx, item.ID)
			if err == nil {
				item = item.WithSessionID(session.ID)
				// Save session data to disk
				sessionData := &sdk.SessionData{
					SessionID:    session.ID,
					ItemID:       item.ID,
					CreatedAt:    session.CreatedAt,
					UpdatedAt:    time.Now(),
					MessageCount: 0,
				}
				if saveErr := sdk.SaveSession(opts.Root, item.ID, sessionData); saveErr != nil {
					fmt.Printf("Warning: failed to save session: %v\n", saveErr)
				}
				// Save updated item with session ID
				if saveErr := fs.WriteJSON(fs.GetItemJsonPath(opts.Root, item.ID), item); saveErr != nil {
					fmt.Printf("Warning: failed to save item with session: %v\n", saveErr)
				}
			}
			sdkClient.Close()
		}
	}

	// Build prompt
	itemPath := fs.GetItemDir(opts.Root, item.ID)
	template := prompts.GetTemplate("research")
	prompt := prompts.Render(template, prompts.Variables{
		ID:               item.ID,
		Title:            item.Title,
		Section:          item.Section,
		Overview:         item.Overview,
		ItemPath:         itemPath,
		BranchName:       fmt.Sprintf("%s%s", opts.Config.BranchPrefix, item.ID),
		BaseBranch:       opts.Config.BaseBranch,
		CompletionSignal: opts.Config.GetCompletionSignal(),
		SDKMode:          opts.Config.IsSDKMode(),
	})

	// Run agent
	result, err := runAgent(ctx, prompt, opts)
	if err != nil || !result.Success {
		newItem := item.WithError(fmt.Errorf("research phase failed: %w", err))
		return PhaseResult{
			Success: false,
			Item:    newItem,
			Error:   fmt.Sprintf("agent failed: %v", err),
		}, err
	}

	// Transition state
	newItem := item.WithState(models.StateResearched)
	return PhaseResult{Success: true, Item: newItem}, nil
}

// RunPhasePlan executes the plan phase
func RunPhasePlan(ctx context.Context, item *models.Item, opts Options) (PhaseResult, error) {
	planPath := fs.GetPlanPath(opts.Root, item.ID)
	prdPath := fs.GetPrdPath(opts.Root, item.ID)

	// Check idempotency - skip if both plan.md and prd.json exist
	if fs.FileExists(planPath) && fs.FileExists(prdPath) {
		newItem := item.WithState(models.StatePlanned)
		return PhaseResult{Success: true, Item: newItem}, nil
	}

	// Load research if it exists
	var researchContent string
	if data, err := fs.ReadFile(fs.GetResearchPath(opts.Root, item.ID)); err == nil {
		researchContent = data
	}

	// Build prompt
	itemPath := fs.GetItemDir(opts.Root, item.ID)
	template := prompts.GetTemplate("plan")
	prompt := prompts.Render(template, prompts.Variables{
		ID:               item.ID,
		Title:            item.Title,
		Section:          item.Section,
		Overview:         item.Overview,
		ItemPath:         itemPath,
		BranchName:       fmt.Sprintf("%s%s", opts.Config.BranchPrefix, item.ID),
		BaseBranch:       opts.Config.BaseBranch,
		CompletionSignal: opts.Config.GetCompletionSignal(),
		SDKMode:          opts.Config.IsSDKMode(),
		Research:         researchContent,
	})

	// Run agent
	result, err := runAgent(ctx, prompt, opts)
	if err != nil || !result.Success {
		newItem := item.WithError(fmt.Errorf("plan phase failed: %w", err))
		return PhaseResult{Success: false, Item: newItem, Error: err.Error()}, err
	}

	// Validate PRD was created
	var prd models.Prd
	if err := fs.ReadJSON(prdPath, &prd); err != nil {
		newItem := item.WithError(fmt.Errorf("PRD not created or invalid: %w", err))
		return PhaseResult{Success: false, Item: newItem, Error: err.Error()}, err
	}

	if err := models.ValidatePrd(&prd); err != nil {
		newItem := item.WithError(fmt.Errorf("PRD validation failed: %w", err))
		return PhaseResult{Success: false, Item: newItem, Error: err.Error()}, err
	}

	// Transition state
	newItem := item.WithState(models.StatePlanned)
	return PhaseResult{Success: true, Item: newItem}, nil
}

// RunPhaseImplement executes the implement phase
func RunPhaseImplement(ctx context.Context, item *models.Item, opts Options) (PhaseResult, error) {
	prdPath := fs.GetPrdPath(opts.Root, item.ID)

	// Load PRD
	var prd models.Prd
	if err := fs.ReadJSON(prdPath, &prd); err != nil {
		newItem := item.WithError(fmt.Errorf("failed to load PRD: %w", err))
		return PhaseResult{Success: false, Item: newItem, Error: err.Error()}, err
	}

	// Find next pending story
	nextStoryIndex := -1
	for i := range prd.UserStories {
		if prd.UserStories[i].Status == models.StoryStatusPending {
			nextStoryIndex = i
			break
		}
	}

	// All stories done?
	if nextStoryIndex == -1 {
		newItem := item.WithState(models.StateInPr)
		return PhaseResult{Success: true, Item: newItem}, nil
	}

	story := &prd.UserStories[nextStoryIndex]

	// Load plan if it exists
	var planContent string
	if data, err := fs.ReadFile(fs.GetPlanPath(opts.Root, item.ID)); err == nil {
		planContent = data
	}

	// Load progress log if it exists
	var progressContent string
	if data, err := fs.ReadFile(fs.GetProgressLogPath(opts.Root, item.ID)); err == nil {
		progressContent = data
	}

	// Build prompt
	itemPath := fs.GetItemDir(opts.Root, item.ID)
	template := prompts.GetTemplate("implement")

	// Format story details for prompt
	storyDetails := fmt.Sprintf("\n\n## Current Story\n\n**ID:** %s\n**Title:** %s\n\n### Acceptance Criteria\n",
		story.ID, story.Title)
	for i, criteria := range story.AcceptanceCriteria {
		storyDetails += fmt.Sprintf("%d. %s\n", i+1, criteria)
	}

	prompt := prompts.Render(template, prompts.Variables{
		ID:               item.ID,
		Title:            item.Title,
		Overview:         item.Overview,
		ItemPath:         itemPath,
		BranchName:       fmt.Sprintf("%s%s", opts.Config.BranchPrefix, item.ID),
		BaseBranch:       opts.Config.BaseBranch,
		CompletionSignal: opts.Config.GetCompletionSignal(),
		SDKMode:          opts.Config.IsSDKMode(),
		Plan:             planContent,
		Progress:         progressContent,
	})

	prompt += storyDetails

	// Ensure we're on the correct branch
	branchName := fmt.Sprintf("%s%s", opts.Config.BranchPrefix, item.ID)
	if err := git.EnsureBranch(branchName, git.Options{Cwd: opts.Root, DryRun: opts.DryRun}); err != nil {
		newItem := item.WithError(fmt.Errorf("failed to checkout branch: %w", err))
		return PhaseResult{Success: false, Item: newItem, Error: err.Error()}, err
	}

	// Run agent
	result, err := runAgent(ctx, prompt, opts)
	if err != nil || !result.Success {
		// Log failure but don't fail the phase - agent may have made progress
		logEntry := fmt.Sprintf("[%s] Failed to complete story %s: %v\n",
			time.Now().Format(time.RFC3339), story.ID, err)
		fs.AppendFile(fs.GetProgressLogPath(opts.Root, item.ID), logEntry)

		newItem := item.WithError(fmt.Errorf("implement phase story %s failed: %w", story.ID, err))
		return PhaseResult{Success: false, Item: newItem, Error: err.Error()}, err
	}

	// Update story status to done
	prd.UserStories[nextStoryIndex].Status = models.StoryStatusDone
	if err := fs.WriteJSON(prdPath, &prd); err != nil {
		newItem := item.WithError(fmt.Errorf("failed to update PRD: %w", err))
		return PhaseResult{Success: false, Item: newItem, Error: err.Error()}, err
	}

	// Log progress
	logEntry := fmt.Sprintf("[%s] Completed story %s: %s\n",
		time.Now().Format(time.RFC3339), story.ID, story.Title)
	fs.AppendFile(fs.GetProgressLogPath(opts.Root, item.ID), logEntry)

	// Send story progress to TUI if available
	if opts.OnEvent != nil {
		maxStories := len(prd.UserStories)
		completedStories := 0
		for i := range prd.UserStories {
			if prd.UserStories[i].Status == models.StoryStatusDone {
				completedStories++
			}
		}

		opts.OnEvent(tui.StoryProgress(item.ID, story.ID, completedStories, maxStories))
	}

	// Check if all stories are now done
	allDone := true
	for i := range prd.UserStories {
		if prd.UserStories[i].Status == models.StoryStatusPending {
			allDone = false
			break
		}
	}

	var newItem *models.Item
	if allDone {
		// All stories complete, transition to in_pr state
		newItem = item.WithState(models.StateImplementing)
		// Update item state to in_pr since we'll now create a PR
		newItem = newItem.WithState(models.StateInPr)
	} else {
		// More stories to do, stay in implementing state
		newItem = item.WithState(models.StateImplementing)
	}

	return PhaseResult{Success: true, Item: newItem}, nil
}

// RunPhasePr creates or updates a pull request
func RunPhasePr(ctx context.Context, item *models.Item, opts Options) (PhaseResult, error) {
	branchName := fmt.Sprintf("%s%s", opts.Config.BranchPrefix, item.ID)

	// Load plan for PR description
	var planContent string
	if data, err := fs.ReadFile(fs.GetPlanPath(opts.Root, item.ID)); err == nil {
		planContent = data
	}

	// Build PR description
	template := prompts.GetTemplate("pr")
	description := prompts.Render(template, prompts.Variables{
		ID:       item.ID,
		Title:    item.Title,
		Overview: item.Overview,
		Plan:     planContent,
	})

	// Ensure branch
	if err := git.EnsureBranch(branchName, git.Options{Cwd: opts.Root, DryRun: opts.DryRun}); err != nil {
		newItem := item.WithError(fmt.Errorf("failed to ensure branch: %w", err))
		return PhaseResult{Success: false, Item: newItem, Error: err.Error()}, err
	}

	// Commit all changes
	if err := git.CommitAll(fmt.Sprintf("Implement %s: %s", item.ID, item.Title), git.Options{Cwd: opts.Root, DryRun: opts.DryRun}); err != nil {
		newItem := item.WithError(fmt.Errorf("failed to commit: %w", err))
		return PhaseResult{Success: false, Item: newItem, Error: err.Error()}, err
	}

	// Push branch
	if err := git.PushBranch(branchName, git.Options{Cwd: opts.Root, DryRun: opts.DryRun}); err != nil {
		newItem := item.WithError(fmt.Errorf("failed to push: %w", err))
		return PhaseResult{Success: false, Item: newItem, Error: err.Error()}, err
	}

	// Create or update PR
	prResult, err := git.CreateOrUpdatePr(opts.Config.BaseBranch, branchName, description, git.Options{Cwd: opts.Root, DryRun: opts.DryRun})
	if err != nil {
		newItem := item.WithError(fmt.Errorf("failed to create/update PR: %w", err))
		return PhaseResult{Success: false, Item: newItem, Error: err.Error()}, err
	}

	// Update item with PR info
	newItem := item.WithPrInfo(prResult.Number, prResult.URL)
	branchPtr := branchName
	newItem.Branch = &branchPtr

	return PhaseResult{Success: true, Item: newItem}, nil
}

// RunPhaseComplete checks if PR is merged and transitions to done
func RunPhaseComplete(ctx context.Context, item *models.Item, opts Options) (PhaseResult, error) {
	if item.PrNumber == nil {
		// No PR yet, can't be complete
		return PhaseResult{Success: true, Item: item}, nil
	}

	merged := git.IsPrMerged(*item.PrNumber, git.Options{Cwd: opts.Root, DryRun: opts.DryRun})
	if !merged {
		// PR not merged yet
		return PhaseResult{Success: true, Item: item}, nil
	}

	// Close session if in SDK mode
	if opts.Config.IsSDKMode() && item.SessionID != nil {
		if err := sdk.DeleteSession(opts.Root, item.ID); err != nil {
			// Log error but don't fail phase
			fmt.Printf("Warning: failed to delete session: %v\n", err)
		}
		// Clear session from item
		item = item.ClearSession()
		// Save updated item
		if saveErr := fs.WriteJSON(fs.GetItemJsonPath(opts.Root, item.ID), item); saveErr != nil {
			fmt.Printf("Warning: failed to save item after clearing session: %v\n", saveErr)
		}
	}

	// Transition to done
	newItem := item.WithState(models.StateDone)
	return PhaseResult{Success: true, Item: newItem}, nil
}

// runAgent executes the agent with proper configuration
func runAgent(ctx context.Context, prompt string, opts Options) (agent.Result, error) {
	if opts.MockAgent {
		// Use mock agent for testing
		mock := &agent.MockRunner{
			Output: "Mock output\n<promise>COMPLETE</promise>",
		}
		return mock.Run(ctx, prompt, agent.RunOptions{
			Cwd:      opts.Root,
			DryRun:   opts.DryRun,
			OnStdout: opts.OnOutput,
		})
	}

	// Choose runner based on config mode
	if opts.Config.IsSDKMode() {
		// Use SDK runner
		sdkRunner, err := sdk.NewSDKRunner(opts.Config.Agent)
		if err != nil {
			// Fallback to process mode with warning
			fmt.Printf("Failed to create SDK runner: %v, falling back to process mode\n", err)
		} else {
			defer sdkRunner.Stop()
			return sdkRunner.Run(ctx, prompt, agent.RunOptions{
				Cwd:      opts.Root,
				DryRun:   opts.DryRun,
				OnStdout: opts.OnOutput,
			})
		}
	}

	// Use process-based runner (original implementation)
	runner := agent.NewRunner(agent.Config{
		Command:          opts.Config.Agent.Command,
		Args:             opts.Config.Agent.Args,
		CompletionSignal: opts.Config.GetCompletionSignal(),
		TimeoutSeconds:   opts.Config.TimeoutSeconds,
		MaxIterations:    opts.Config.MaxIterations,
	})

	return runner.Run(ctx, prompt, agent.RunOptions{
		Cwd:      opts.Root,
		DryRun:   opts.DryRun,
		OnStdout: opts.OnOutput,
	})
}
