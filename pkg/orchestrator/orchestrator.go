package orchestrator

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/mikehostetler/wreckit_go/internal/config"
	"github.com/mikehostetler/wreckit_go/pkg/fs"
	"github.com/mikehostetler/wreckit_go/pkg/logger"
	"github.com/mikehostetler/wreckit_go/pkg/models"
	"github.com/mikehostetler/wreckit_go/pkg/tui"
	"github.com/mikehostetler/wreckit_go/pkg/workflow"
)

// Options controls orchestration
type Options struct {
	Force     bool
	DryRun    bool
	NoTui     bool
	MockAgent bool
	Cwd       string
	Verbose   bool
	Quiet     bool
	Debug     bool
	TuiRunner *tui.Runner
}

// Result represents the result of orchestration
type Result struct {
	Completed []string
	Failed    []string
	Remaining []string
}

// OrchestrateAll runs all items through the workflow
func OrchestrateAll(opts Options, log *logger.Logger) (Result, error) {
	// Find repo root
	root, err := findRepoRoot(opts.Cwd)
	if err != nil {
		return Result{}, fmt.Errorf("failed to find repo root: %w", err)
	}

	// Load config
	cfg, err := loadConfig(root)
	if err != nil {
		return Result{}, fmt.Errorf("failed to load config: %w", err)
	}

	// Load all items
	items, err := loadAllItems(root)
	if err != nil {
		return Result{}, fmt.Errorf("failed to load items: %w", err)
	}

	log.Info("Found %d items", len(items))

	// Initialize TUI with items
	if opts.TuiRunner != nil {
		for _, item := range items {
			opts.TuiRunner.Send(tui.AddItem(tui.ItemStatus{
				ID:    item.ID,
				Title: item.Title,
				State: string(item.State),
			}))
		}
	}

	var result Result
	ctx := context.Background()

	for _, item := range items {
		if item.State == models.StateDone {
			log.Debug("Skipping %s (already done)", item.ID)
			continue
		}

		log.Info("Processing %s: %s (state: %s)", item.ID, item.Title, item.State)

		// Update TUI with current item
		if opts.TuiRunner != nil {
			opts.TuiRunner.Send(tui.UpdateItem(tui.ItemStatus{
				ID:          item.ID,
				Title:       item.Title,
				State:       string(item.State),
				CurrentPhase: fmt.Sprintf("Running %s phase", item.State),
			}))
		}

		// Run workflow for this item
		workflowOpts := workflow.Options{
			Root:      root,
			Config:    cfg,
			DryRun:    opts.DryRun,
			MockAgent: opts.MockAgent,
			OnOutput: func(line string) {
				log.Output(line)
				// Send to TUI
				if opts.TuiRunner != nil {
					opts.TuiRunner.Send(tui.AgentOutput(line, item.ID))
				}
			},
			OnEvent: func(event interface{}) {
				// Send structured events to TUI
				if opts.TuiRunner != nil {
					opts.TuiRunner.Send(event)
				}
			},
		}

		phaseResult, err := runNextPhase(ctx, &item, workflowOpts, log)

		if err != nil || !phaseResult.Success {
			log.Error("Failed to process %s: %v", item.ID, err)
			result.Failed = append(result.Failed, item.ID)

			// Update TUI with error
			if opts.TuiRunner != nil {
				opts.TuiRunner.Send(tui.UpdateItem(tui.ItemStatus{
					ID:    item.ID,
					Title: item.Title,
					State: string(item.State),
					Error: err.Error(),
				}))
			}

			// Update item with error
			if err := saveItem(root, phaseResult.Item); err != nil {
				log.Error("Failed to save item %s: %v", item.ID, err)
			}
		} else {
			log.Info("Completed %s", item.ID)
			result.Completed = append(result.Completed, item.ID)

			// Update TUI with success
			if opts.TuiRunner != nil {
				opts.TuiRunner.Send(tui.UpdateItem(tui.ItemStatus{
					ID:    item.ID,
					Title: item.Title,
					State: string(phaseResult.Item.State),
				}))
			}

			// Save updated item
			if err := saveItem(root, phaseResult.Item); err != nil {
				log.Error("Failed to save item %s: %v", item.ID, err)
			}
		}
	}

	// Rebuild index
	if err := rebuildIndex(root, log); err != nil {
		log.Error("Failed to rebuild index: %v", err)
	}

	return result, nil
}

// OrchestrateNext runs the next incomplete item
func OrchestrateNext(opts Options, log *logger.Logger) (Result, error) {
	// Find repo root
	root, err := findRepoRoot(opts.Cwd)
	if err != nil {
		return Result{}, fmt.Errorf("failed to find repo root: %w", err)
	}

	// Load config
	cfg, err := loadConfig(root)
	if err != nil {
		return Result{}, fmt.Errorf("failed to load config: %w", err)
	}

	// Load all items
	items, err := loadAllItems(root)
	if err != nil {
		return Result{}, fmt.Errorf("failed to load items: %w", err)
	}

	// Find next incomplete item (by priority and creation time)
	var nextItem *models.Item
	for i := range items {
		if items[i].State != models.StateDone {
			if nextItem == nil {
				nextItem = &items[i]
			} else {
				// Compare priority
				if shouldPrefer(&items[i], nextItem) {
					nextItem = &items[i]
				}
			}
		}
	}

	if nextItem == nil {
		log.Info("No incomplete items found")
		return Result{}, nil
	}

	log.Info("Processing %s: %s (state: %s)", nextItem.ID, nextItem.Title, nextItem.State)

	ctx := context.Background()
	workflowOpts := workflow.Options{
		Root:      root,
		Config:    cfg,
		DryRun:    opts.DryRun,
		MockAgent: opts.MockAgent,
		OnOutput: func(line string) {
			log.Output(line)
		},
	}

	phaseResult, err := runNextPhase(ctx, nextItem, workflowOpts, log)

	result := Result{}

	if err != nil || !phaseResult.Success {
		log.Error("Failed to process %s: %v", nextItem.ID, err)
		result.Failed = append(result.Failed, nextItem.ID)
	} else {
		log.Info("Completed %s", nextItem.ID)
		result.Completed = append(result.Completed, nextItem.ID)
	}

	// Save updated item
	if err := saveItem(root, phaseResult.Item); err != nil {
		log.Error("Failed to save item %s: %v", nextItem.ID, err)
	}

	// Rebuild index
	if err := rebuildIndex(root, log); err != nil {
		log.Error("Failed to rebuild index: %v", err)
	}

	return result, nil
}

func runNextPhase(ctx context.Context, item *models.Item, opts workflow.Options, log *logger.Logger) (workflow.PhaseResult, error) {
	switch item.State {
	case models.StateIdea:
		log.Debug("Running research phase for %s", item.ID)
		return workflow.RunPhaseResearch(ctx, item, opts)
	case models.StateResearched:
		log.Debug("Running plan phase for %s", item.ID)
		return workflow.RunPhasePlan(ctx, item, opts)
	case models.StatePlanned:
		log.Debug("Running implement phase for %s", item.ID)
		return workflow.RunPhaseImplement(ctx, item, opts)
	case models.StateImplementing:
		log.Debug("Running implement phase for %s", item.ID)
		return workflow.RunPhaseImplement(ctx, item, opts)
	case models.StateInPr:
		log.Debug("Running PR phase for %s", item.ID)
		return workflow.RunPhasePr(ctx, item, opts)
	case models.StateDone:
		log.Debug("Running complete phase for %s", item.ID)
		return workflow.RunPhaseComplete(ctx, item, opts)
	default:
		return workflow.PhaseResult{}, fmt.Errorf("unexpected state: %s", item.State)
	}
}

func findRepoRoot(cwd string) (string, error) {
	if cwd == "" {
		cwd = "."
	}
	return fs.FindRepoRoot(cwd)
}

func loadConfig(root string) (*models.Config, error) {
	return config.LoadOrCreateConfig(root)
}

func loadAllItems(root string) ([]models.Item, error) {
	itemsDir := fs.GetItemsDir(root)

	// Read all item directories
	itemDirs, err := os.ReadDir(itemsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []models.Item{}, nil
		}
		return nil, err
	}

	var items []models.Item
	for _, itemDir := range itemDirs {
		if !itemDir.IsDir() {
			continue
		}

		itemID := itemDir.Name()
		itemPath := fs.GetItemJsonPath(root, itemID)

		var item models.Item
		if err := fs.ReadJSON(itemPath, &item); err != nil {
			continue // Skip items that can't be loaded
		}

		items = append(items, item)
	}

	return items, nil
}

func saveItem(root string, item *models.Item) error {
	itemPath := fs.GetItemJsonPath(root, item.ID)
	return fs.WriteJSON(itemPath, item)
}

func rebuildIndex(root string, log *logger.Logger) error {
	items, err := loadAllItems(root)
	if err != nil {
		return err
	}

	var indexItems []models.IndexItem
	for _, item := range items {
		indexItems = append(indexItems, models.IndexItem{
			ID:    item.ID,
			State: item.State,
			Title: item.Title,
		})
	}

	index := models.Index{
		SchemaVersion: 1,
		Items:         indexItems,
		GeneratedAt:   time.Now().Format(time.RFC3339),
	}

	indexPath := fs.GetIndexPath(root)
	return fs.WriteJSON(indexPath, &index)
}

func shouldPrefer(a, b *models.Item) bool {
	// Prefer higher priority
	if a.PriorityHint != nil && b.PriorityHint != nil {
		priorityOrder := map[models.PriorityHint]int{
			models.PriorityCritical: 4,
			models.PriorityHigh:     3,
			models.PriorityMedium:   2,
			models.PriorityLow:      1,
		}

		priorityA := priorityOrder[*a.PriorityHint]
		priorityB := priorityOrder[*b.PriorityHint]

		if priorityA != priorityB {
			return priorityA > priorityB
		}
	}

	// Prefer older items (created earlier)
	return a.CreatedAt < b.CreatedAt
}
