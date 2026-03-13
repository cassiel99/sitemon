package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

type Target struct {
	URL            string `mapstructure:"url"             yaml:"url"`
	Name           string `mapstructure:"name"            yaml:"name"`
	ExpectedStatus int    `mapstructure:"expected_status" yaml:"expected_status"`
}

type Notifications struct {
	SlackWebhook string `mapstructure:"slack_webhook" yaml:"slack_webhook"`
}

type Storage struct {
	Path string `mapstructure:"path" yaml:"path"`
}

type Config struct {
	Interval      time.Duration `mapstructure:"interval"      yaml:"interval"`
	Timeout       time.Duration `mapstructure:"timeout"       yaml:"timeout"`
	Targets       []Target      `mapstructure:"targets"       yaml:"targets"`
	Notifications Notifications `mapstructure:"notifications" yaml:"notifications"`
	Storage       Storage       `mapstructure:"storage"       yaml:"storage"`
}

// Load reads config from viper and applies defaults.
func Load() (*Config, error) {
	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}
	applyDefaults(&cfg)
	return &cfg, nil
}

func applyDefaults(cfg *Config) {
	if cfg.Interval == 0 {
		cfg.Interval = 30 * time.Second
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 10 * time.Second
	}
	if cfg.Storage.Path == "" {
		home, _ := os.UserHomeDir()
		cfg.Storage.Path = filepath.Join(home, ".sitemon", "history.json")
	}
}

// DefaultConfigPath returns the default config file path.
func DefaultConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".sitemon", "config.yaml")
}

// EnsureConfigDir creates the config directory if it doesn't exist.
func EnsureConfigDir() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	return os.MkdirAll(filepath.Join(home, ".sitemon"), 0o755)
}

// AddTarget adds a target to the config file.
func AddTarget(cfgPath string, target Target) error {
	cfg, err := loadFromFile(cfgPath)
	if err != nil {
		cfg = &Config{}
	}
	for _, t := range cfg.Targets {
		if t.URL == target.URL {
			return fmt.Errorf("URL already exists: %s", target.URL)
		}
	}
	cfg.Targets = append(cfg.Targets, target)
	return saveToFile(cfgPath, cfg)
}

// RemoveTarget removes a target from the config file by URL.
func RemoveTarget(cfgPath string, url string) error {
	cfg, err := loadFromFile(cfgPath)
	if err != nil {
		return err
	}
	found := false
	updated := cfg.Targets[:0]
	for _, t := range cfg.Targets {
		if t.URL == url {
			found = true
			continue
		}
		updated = append(updated, t)
	}
	if !found {
		return fmt.Errorf("URL not found: %s", url)
	}
	cfg.Targets = updated
	return saveToFile(cfgPath, cfg)
}

func loadFromFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func saveToFile(path string, cfg *Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
