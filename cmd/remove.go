package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/cassiel99/sitemon/internal/config"
	"github.com/cassiel99/sitemon/internal/display"
)

var removeCmd = &cobra.Command{
	Use:     "remove <url>",
	Aliases: []string{"rm", "delete"},
	Short:   "Remove a URL from the monitoring list",
	Example: `  sitemon remove https://example.com`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfgPath := resolveConfigPath()
		if err := config.RemoveTarget(cfgPath, args[0]); err != nil {
			return fmt.Errorf("removing target: %w", err)
		}
		display.Success("Removed %s", args[0])
		return nil
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)
}
