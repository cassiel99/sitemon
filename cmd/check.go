package cmd

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/cassiel99/sitemon/internal/checker"
	"github.com/cassiel99/sitemon/internal/config"
	"github.com/cassiel99/sitemon/internal/display"
)

var (
	checkTimeout int
	checkStatus  int
)

var checkCmd = &cobra.Command{
	Use:   "check <url> [url...]",
	Short: "Check availability of one or more URLs immediately",
	Example: `  sitemon check https://example.com
  sitemon check https://example.com https://google.com
  sitemon check https://api.example.com --status 201 --timeout 5`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, _ := config.Load()

		timeout := cfg.Timeout
		if cmd.Flags().Changed("timeout") {
			timeout = time.Duration(checkTimeout) * time.Second
		}

		expectedStatus := checkStatus

		chkr := checker.New(timeout)

		targets := make([]config.Target, len(args))
		for i, url := range args {
			targets[i] = config.Target{
				URL:            url,
				ExpectedStatus: expectedStatus,
			}
		}

		ctx := context.Background()
		results := chkr.CheckAll(ctx, targets)

		display.PrintResults(results)

		// Exit with non-zero code if any target is down (useful for scripting).
		for _, r := range results {
			if !r.Up {
				os.Exit(1)
			}
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(checkCmd)
	checkCmd.Flags().IntVarP(&checkTimeout, "timeout", "t", 10, "request timeout in seconds")
	checkCmd.Flags().IntVarP(&checkStatus, "status", "s", http.StatusOK, "expected HTTP status code")
}
