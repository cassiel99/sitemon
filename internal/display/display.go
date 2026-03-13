package display

import (
	"fmt"
	"os"
	"time"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"

	"github.com/cassiel99/sitemon/internal/checker"
	"github.com/cassiel99/sitemon/internal/storage"
)

var (
	green  = color.New(color.FgGreen, color.Bold)
	red    = color.New(color.FgRed, color.Bold)
	yellow = color.New(color.FgYellow, color.Bold)
)

// PrintResults renders a table of check results to stdout.
func PrintResults(results []checker.Result) {
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"STATUS", "NAME", "URL", "CODE", "RESPONSE"})
	table.SetBorder(false)
	table.SetColumnSeparator("  ")
	table.SetHeaderColor(
		tablewriter.Colors{tablewriter.Bold},
		tablewriter.Colors{tablewriter.Bold},
		tablewriter.Colors{tablewriter.Bold},
		tablewriter.Colors{tablewriter.Bold},
		tablewriter.Colors{tablewriter.Bold},
	)

	for _, r := range results {
		var status, code string

		if r.Up {
			status = green.Sprint("UP")
		} else {
			status = red.Sprint("DOWN")
		}

		if r.Error != nil {
			code = red.Sprint("ERR")
		} else {
			code = fmt.Sprintf("%d", r.StatusCode)
			if r.StatusCode >= 500 {
				code = red.Sprint(code)
			} else if r.StatusCode >= 400 {
				code = yellow.Sprint(code)
			}
		}

		name := r.Target.Name
		if name == "" {
			name = "-"
		}

		table.Append([]string{
			status,
			name,
			r.Target.URL,
			code,
			fmt.Sprintf("%dms", r.Duration.Milliseconds()),
		})
	}
	table.Render()
}

// PrintStats renders an uptime report table.
func PrintStats(stats []storage.Stats) {
	if len(stats) == 0 {
		fmt.Println("No data yet. Run 'sitemon watch' or 'sitemon check' first.")
		return
	}

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"NAME", "URL", "UPTIME", "AVG RESP", "CHECKS", "LAST CHECK"})
	table.SetBorder(false)
	table.SetColumnSeparator("  ")

	for _, s := range stats {
		uptime := fmt.Sprintf("%.1f%%", s.Uptime)
		switch {
		case s.Uptime >= 99:
			uptime = green.Sprint(uptime)
		case s.Uptime >= 90:
			uptime = yellow.Sprint(uptime)
		default:
			uptime = red.Sprint(uptime)
		}

		name := s.Name
		if name == "" {
			name = "-"
		}

		var lastCheck string
		if !s.LastCheck.IsZero() {
			lastCheck = s.LastCheck.Format(time.RFC3339)
		}

		table.Append([]string{
			name,
			s.URL,
			uptime,
			fmt.Sprintf("%.0fms", s.AvgMs),
			fmt.Sprintf("%d", s.Total),
			lastCheck,
		})
	}
	table.Render()
}

// Success prints a green success message.
func Success(format string, args ...any) {
	green.Fprintf(os.Stdout, "✓ "+format+"\n", args...)
}

// Err prints a red error message to stderr.
func Err(format string, args ...any) {
	red.Fprintf(os.Stderr, "✗ "+format+"\n", args...)
}

// Info prints a plain informational message.
func Info(format string, args ...any) {
	fmt.Fprintf(os.Stdout, format+"\n", args...)
}
