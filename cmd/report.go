package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/cassiel99/sitemon/internal/config"
	"github.com/cassiel99/sitemon/internal/display"
	"github.com/cassiel99/sitemon/internal/storage"
)

var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "Show uptime and response time statistics",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("loading config: %w", err)
		}

		store, err := storage.New(cfg.Storage.Path)
		if err != nil {
			return fmt.Errorf("opening storage: %w", err)
		}

		stats, err := store.Stats()
		if err != nil {
			return fmt.Errorf("reading stats: %w", err)
		}

		display.Info("Uptime Report\n")
		display.PrintStats(stats)

		display.Info("\nHistory file: %s", cfg.Storage.Path)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(reportCmd)
}
