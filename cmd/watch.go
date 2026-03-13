package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/cassiel99/sitemon/internal/checker"
	"github.com/cassiel99/sitemon/internal/config"
	"github.com/cassiel99/sitemon/internal/display"
	"github.com/cassiel99/sitemon/internal/notifier"
	"github.com/cassiel99/sitemon/internal/storage"
)

var watchInterval int

var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Continuously monitor all configured targets",
	Long: `watch runs checks on every target in the config file at a set interval.
Press Ctrl+C to stop. Results are saved to the history file.`,
	Example: `  sitemon watch
  sitemon watch --interval 60`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("loading config: %w", err)
		}
		if len(cfg.Targets) == 0 {
			display.Err("No targets configured. Use 'sitemon add <url>' to add one.")
			return nil
		}

		interval := cfg.Interval
		if cmd.Flags().Changed("interval") {
			interval = time.Duration(watchInterval) * time.Second
		}

		store, err := storage.New(cfg.Storage.Path)
		if err != nil {
			return fmt.Errorf("opening storage: %w", err)
		}

		notify := notifier.New(cfg.Notifications.SlackWebhook)
		chkr := checker.New(cfg.Timeout)

		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()

		display.Info("Watching %d target(s) every %s. Press Ctrl+C to stop.\n", len(cfg.Targets), interval)

		// Run first check immediately.
		runCheck(ctx, chkr, cfg.Targets, store, notify)

		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				fmt.Println("\nShutting down.")
				return nil
			case <-ticker.C:
				// Reload config to pick up any changes (add/remove).
				if updated, err := config.Load(); err == nil {
					cfg = updated
					chkr = checker.New(cfg.Timeout)
					notify = notifier.New(cfg.Notifications.SlackWebhook)
				}
				runCheck(ctx, chkr, cfg.Targets, store, notify)
			}
		}
	},
}

func runCheck(
	ctx context.Context,
	chkr *checker.Checker,
	targets []config.Target,
	store *storage.Storage,
	notify *notifier.Notifier,
) {
	fmt.Printf("\n[%s]\n", time.Now().Format("2006-01-02 15:04:05"))

	results := chkr.CheckAll(ctx, targets)
	display.PrintResults(results)

	if err := store.Save(results); err != nil {
		display.Err("saving results: %v", err)
	}

	notify.Notify(results)
}

func init() {
	rootCmd.AddCommand(watchCmd)
	watchCmd.Flags().IntVarP(&watchInterval, "interval", "i", 0, "check interval in seconds (overrides config)")
}
