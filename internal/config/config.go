package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config holds all gac configuration.
type Config struct {
	// DefaultAccount is the default GA4 account ID.
	DefaultAccount string `yaml:"default_account,omitempty"`

	// DefaultProperty is the default GA4 property ID.
	DefaultProperty string `yaml:"default_property,omitempty"`

	// OutputFormat is the default output format (table, json, plain).
	OutputFormat string `yaml:"output_format,omitempty"`

	// ColorMode controls color output (auto, always, never).
	ColorMode string `yaml:"color_mode,omitempty"`

	// OAuthPort is the local port for OAuth callback.
	OAuthPort int `yaml:"oauth_port,omitempty"`

	path string `yaml:"-"`
}

// Load reads the config from disk. Returns defaults if file doesn't exist.
func Load() (*Config, error) {
	cfg := &Config{
		OutputFormat: DefaultOutputFormat,
		ColorMode:    DefaultColorMode,
		OAuthPort:    DefaultOAuthPort,
		path:         FilePath(),
	}

	data, err := os.ReadFile(cfg.path)
	if err != nil {
		if os.IsNotExist(err) {
			cfg.applyEnvOverrides()
			return cfg, nil
		}
		return nil, fmt.Errorf("reading config: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	// Apply env overrides after loading file.
	cfg.applyEnvOverrides()

	return cfg, nil
}

// Save writes the config to disk.
func (c *Config) Save() error {
	dir := filepath.Dir(c.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}

	if err := os.WriteFile(c.path, data, 0600); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}

	return nil
}

// Get returns a config value by key name.
func (c *Config) Get(key string) (string, error) {
	switch strings.ToLower(key) {
	case "default_account":
		return c.DefaultAccount, nil
	case "default_property":
		return c.DefaultProperty, nil
	case "output_format":
		return c.OutputFormat, nil
	case "color_mode":
		return c.ColorMode, nil
	case "oauth_port":
		return fmt.Sprintf("%d", c.OAuthPort), nil
	default:
		return "", fmt.Errorf("unknown config key: %s", key)
	}
}

// Set updates a config value by key name.
func (c *Config) Set(key, value string) error {
	switch strings.ToLower(key) {
	case "default_account":
		c.DefaultAccount = value
	case "default_property":
		c.DefaultProperty = value
	case "output_format":
		if value != "table" && value != "json" && value != "plain" {
			return fmt.Errorf("invalid output format %q: must be table, json, or plain", value)
		}
		c.OutputFormat = value
	case "color_mode":
		if value != "auto" && value != "always" && value != "never" {
			return fmt.Errorf("invalid color mode %q: must be auto, always, or never", value)
		}
		c.ColorMode = value
	case "oauth_port":
		var port int
		if _, err := fmt.Sscanf(value, "%d", &port); err != nil || port < 1 || port > 65535 {
			return fmt.Errorf("invalid port %q: must be 1-65535", value)
		}
		c.OAuthPort = port
	default:
		return fmt.Errorf("unknown config key: %s", key)
	}
	return nil
}

// List returns all config key-value pairs.
func (c *Config) List() map[string]string {
	return map[string]string{
		"default_account":  c.DefaultAccount,
		"default_property": c.DefaultProperty,
		"output_format":    c.OutputFormat,
		"color_mode":       c.ColorMode,
		"oauth_port":       fmt.Sprintf("%d", c.OAuthPort),
	}
}

// Path returns the config file path.
func (c *Config) Path() string {
	return c.path
}

// ValidKeys returns all valid config key names.
func ValidKeys() []string {
	return []string{
		"default_account",
		"default_property",
		"output_format",
		"color_mode",
		"oauth_port",
	}
}

func (c *Config) applyEnvOverrides() {
	if v := os.Getenv("GAC_DEFAULT_ACCOUNT"); v != "" {
		c.DefaultAccount = v
	}
	if v := os.Getenv("GAC_DEFAULT_PROPERTY"); v != "" {
		c.DefaultProperty = v
	}
	if v := os.Getenv("GAC_OUTPUT_FORMAT"); v != "" {
		c.OutputFormat = v
	}
	if v := os.Getenv("GAC_COLOR"); v != "" {
		c.ColorMode = v
	}
}
