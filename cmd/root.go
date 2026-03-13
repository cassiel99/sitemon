package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/cassiel99/sitemon/internal/config"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:   "sitemon",
	Short: "Monitor website availability from the command line",
	Long: `sitemon checks HTTP endpoints for availability and response time.

It can perform one-off checks, run a continuous watch loop, and report
historical uptime statistics. Target URLs are stored in a YAML config file.`,
}

// Execute runs the root command. Called from main.
func Execute(version string) {
	rootCmd.Version = version
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(
		&cfgFile,
		"config", "",
		"config file (default: $HOME/.sitemon/config.yaml)",
	)
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		viper.AddConfigPath(home + "/.sitemon")
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
	}

	viper.AutomaticEnv()

	// Missing config file is fine — commands that need it will handle the error.
	_ = viper.ReadInConfig()
}

// resolveConfigPath returns the active config file path.
func resolveConfigPath() string {
	if cfgFile != "" {
		return cfgFile
	}
	return config.DefaultConfigPath()
}
