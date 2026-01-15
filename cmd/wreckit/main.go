package main

import (
	"os"

	"github.com/mikehostetler/wreckit_go/pkg/logger"
	"github.com/mikehostetler/wreckit_go/pkg/orchestrator"
	"github.com/mikehostetler/wreckit_go/pkg/tui"
	"github.com/spf13/cobra"
)

var (
	verbose   bool
	quiet     bool
	debug     bool
	noTui     bool
	tuiDebug  bool
	dryRun    bool
	mockAgent bool
	cwd       string
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "wreckit",
		Short: "Autonomous agent orchestration for turning ideas into PRs",
		Long: `Wreckit is a CLI tool that orchestrates autonomous AI agents to work
through a deterministic workflow: idea → research → plan → implement → PR → done.`,
		RunE: runOrchestrateAll,
	}

	// Persistent flags (available on all subcommands)
	rootCmd.PersistentFlags().BoolVar(&verbose, "verbose", false, "Enable verbose output")
	rootCmd.PersistentFlags().BoolVar(&quiet, "quiet", false, "Suppress non-essential output")
	rootCmd.PersistentFlags().BoolVar(&debug, "debug", false, "Output structured JSON logs")
	rootCmd.PersistentFlags().BoolVar(&noTui, "no-tui", false, "Disable terminal UI")
	rootCmd.PersistentFlags().BoolVar(&tuiDebug, "tui-debug", false, "Enable TUI debug mode")
	rootCmd.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "Show what would be done without actually doing it")
	rootCmd.PersistentFlags().BoolVar(&mockAgent, "mock-agent", false, "Simulate agent responses for testing")
	rootCmd.PersistentFlags().StringVar(&cwd, "cwd", "", "Override working directory")

	// Add subcommands
	rootCmd.AddCommand(statusCmd())
	rootCmd.AddCommand(listCmd())
	rootCmd.AddCommand(showCmd())
	rootCmd.AddCommand(researchCmd())
	rootCmd.AddCommand(planCmd())
	rootCmd.AddCommand(implementCmd())
	rootCmd.AddCommand(prCmd())
	rootCmd.AddCommand(completeCmd())
	rootCmd.AddCommand(nextCmd())

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func runOrchestrateAll(cmd *cobra.Command, args []string) error {
	log := logger.New(verbose, quiet, debug)

	// Create TUI runner
	tuiRunner := tui.NewRunner(tui.Options{
		NoTui:     noTui,
		DebugMode: tuiDebug,
	})

	// Start TUI (non-blocking if noTui is false)
	if err := tuiRunner.Start(); err != nil {
		return err
	}

	// Ensure TUI quits when we're done
	defer tuiRunner.Quit()

	result, err := orchestrator.OrchestrateAll(orchestrator.Options{
		DryRun:    dryRun,
		NoTui:     noTui,
		MockAgent: mockAgent,
		Cwd:       cwd,
		Verbose:   verbose,
		Quiet:     quiet,
		Debug:     debug,
		TuiRunner: tuiRunner,
	}, log)

	if err != nil {
		return err
	}

	// Run TUI to completion if enabled
	if !noTui {
		if err := tuiRunner.Run(); err != nil {
			log.Warn("TUI error: %v", err)
		}
	}

	// Report results
	if len(result.Completed) > 0 {
		log.Info("✅ Completed %d items:", len(result.Completed))
		for _, id := range result.Completed {
			log.Info("  - %s", id)
		}
	}

	if len(result.Failed) > 0 {
		log.Warn("❌ Failed %d items:", len(result.Failed))
		for _, id := range result.Failed {
			log.Warn("  - %s", id)
		}
	}

	if len(result.Completed) == 0 && len(result.Failed) == 0 {
		log.Info("No items to process")
	}

	return nil
}

func statusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show current status",
		RunE: func(cmd *cobra.Command, args []string) error {
			log := logger.New(verbose, quiet, debug)
			log.Info("Status command not yet implemented")
			return nil
		},
	}
}

func listCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all items",
		RunE: func(cmd *cobra.Command, args []string) error {
			log := logger.New(verbose, quiet, debug)
			log.Info("List command not yet implemented")
			return nil
		},
	}
}

func showCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <id>",
		Short: "Show item details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			log := logger.New(verbose, quiet, debug)
			log.Info("Show command not yet implemented")
			return nil
		},
	}
}

func researchCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "research <id>",
		Short: "Run research phase",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			log := logger.New(verbose, quiet, debug)
			log.Info("Research command not yet implemented")
			return nil
		},
	}
}

func planCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "plan <id>",
		Short: "Run plan phase",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			log := logger.New(verbose, quiet, debug)
			log.Info("Plan command not yet implemented")
			return nil
		},
	}
}

func implementCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "implement <id>",
		Short: "Run implement phase",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			log := logger.New(verbose, quiet, debug)
			log.Info("Implement command not yet implemented")
			return nil
		},
	}
}

func prCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "pr <id>",
		Short: "Run PR phase",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			log := logger.New(verbose, quiet, debug)
			log.Info("PR command not yet implemented")
			return nil
		},
	}
}

func completeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "complete <id>",
		Short: "Run complete phase",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			log := logger.New(verbose, quiet, debug)
			log.Info("Complete command not yet implemented")
			return nil
		},
	}
}

func nextCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "next",
		Short: "Run next incomplete item",
		RunE: func(cmd *cobra.Command, args []string) error {
			log := logger.New(verbose, quiet, debug)

			result, err := orchestrator.OrchestrateNext(orchestrator.Options{
				DryRun:    dryRun,
				NoTui:     noTui,
				MockAgent: mockAgent,
				Cwd:       cwd,
				Verbose:   verbose,
				Quiet:     quiet,
				Debug:     debug,
			}, log)

			if err != nil {
				return err
			}

			if len(result.Completed) > 0 {
				log.Info("✅ Completed: %s", result.Completed[0])
			}

			if len(result.Failed) > 0 {
				log.Warn("❌ Failed: %s", result.Failed[0])
			}

			if len(result.Completed) == 0 && len(result.Failed) == 0 {
				log.Info("No items to process")
			}

			return nil
		},
	}
}
