package cmd

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/spf13/cobra"

	"github.com/cassiel99/sitemon/internal/config"
	"github.com/cassiel99/sitemon/internal/display"
)

var (
	addName   string
	addStatus int
)

var addCmd = &cobra.Command{
	Use:   "add <url>",
	Short: "Add a URL to the monitoring list",
	Example: `  sitemon add https://example.com
  sitemon add https://example.com --name "My Site"
  sitemon add https://api.example.com/health --status 200 --name "API Health"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		rawURL := args[0]
		if _, err := url.ParseRequestURI(rawURL); err != nil {
			return fmt.Errorf("invalid URL: %s", rawURL)
		}

		if err := config.EnsureConfigDir(); err != nil {
			return fmt.Errorf("creating config directory: %w", err)
		}

		target := config.Target{
			URL:            rawURL,
			Name:           addName,
			ExpectedStatus: addStatus,
		}
		if target.ExpectedStatus == http.StatusOK {
			// Don't store the default to keep config clean.
			target.ExpectedStatus = 0
		}

		cfgPath := resolveConfigPath()
		if err := config.AddTarget(cfgPath, target); err != nil {
			return err
		}

		display.Success("Added %s", rawURL)
		display.Info("Config: %s", cfgPath)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
	addCmd.Flags().StringVarP(&addName, "name", "n", "", "human-readable name for the target")
	addCmd.Flags().IntVarP(&addStatus, "status", "s", http.StatusOK, "expected HTTP status code")
}
