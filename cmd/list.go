package cmd

import (
	"fmt"
	"os"

	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"

	"github.com/cassiel99/sitemon/internal/config"
	"github.com/cassiel99/sitemon/internal/display"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all monitored targets",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("loading config: %w", err)
		}
		if len(cfg.Targets) == 0 {
			display.Info("No targets configured. Use 'sitemon add <url>' to add one.")
			return nil
		}

		table := tablewriter.NewWriter(os.Stdout)
		table.SetHeader([]string{"#", "NAME", "URL", "EXPECTED STATUS"})
		table.SetBorder(false)
		table.SetColumnSeparator("  ")

		for i, t := range cfg.Targets {
			name := t.Name
			if name == "" {
				name = "-"
			}
			status := "200 (default)"
			if t.ExpectedStatus != 0 {
				status = fmt.Sprintf("%d", t.ExpectedStatus)
			}
			table.Append([]string{
				fmt.Sprintf("%d", i+1),
				name,
				t.URL,
				status,
			})
		}
		table.Render()

		display.Info("\nConfig: %s", resolveConfigPath())
		display.Info("Interval: %s | Timeout: %s", cfg.Interval, cfg.Timeout)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
