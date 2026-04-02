package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type LoadOption func(*loadOptions)

type loadOptions struct {
	globalDir  string
	projectDir string
}

func WithGlobalDir(dir string) LoadOption {
	return func(o *loadOptions) { o.globalDir = dir }
}

func WithProjectDir(dir string) LoadOption {
	return func(o *loadOptions) { o.projectDir = dir }
}

func Load(opts ...LoadOption) (*Config, error) {
	o := &loadOptions{}
	for _, opt := range opts {
		opt(o)
	}

	cfg := Default()

	if o.globalDir == "" {
		home, err := os.UserHomeDir()
		if err == nil {
			o.globalDir = home
		}
	}

	if o.globalDir != "" {
		if err := mergeFile(cfg, filepath.Join(o.globalDir, ".fbcli", "config.json")); err != nil {
			return nil, err
		}
	}

	if o.projectDir == "" {
		o.projectDir, _ = os.Getwd()
	}

	if o.projectDir != "" && o.projectDir != o.globalDir {
		if err := mergeFile(cfg, filepath.Join(o.projectDir, ".fbcli", "config.json")); err != nil {
			return nil, err
		}
	}

	if v := os.Getenv("FB_ACCOUNT"); v != "" {
		cfg.DefaultAccount = v
	}
	if v := os.Getenv("FB_PAGE"); v != "" {
		cfg.DefaultPage = v
	}
	if v := os.Getenv("FB_OUTPUT"); v != "" {
		cfg.OutputFormat = v
	}

	if err := validate(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func mergeFile(cfg *Config, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("reading config file %s: %w", path, err)
	}
	if len(data) == 0 {
		return nil
	}
	var overlay Config
	if err := json.Unmarshal(data, &overlay); err != nil {
		return fmt.Errorf("parsing config file %s: %w", path, err)
	}
	if overlay.DefaultAccount != "" {
		cfg.DefaultAccount = overlay.DefaultAccount
	}
	if overlay.DefaultPage != "" {
		cfg.DefaultPage = overlay.DefaultPage
	}
	if overlay.OutputFormat != "" {
		cfg.OutputFormat = overlay.OutputFormat
	}
	if overlay.KeyringBackend != "" {
		cfg.KeyringBackend = overlay.KeyringBackend
	}
	if overlay.Allowlist != nil {
		cfg.Allowlist = overlay.Allowlist
	}
	if overlay.Readonly {
		cfg.Readonly = overlay.Readonly
	}
	return nil
}

func validate(cfg *Config) error {
	switch cfg.OutputFormat {
	case "json", "table", "plain":
	default:
		return fmt.Errorf("invalid output_format %q: must be json, table, or plain", cfg.OutputFormat)
	}

	switch cfg.KeyringBackend {
	case "auto", "file":
	default:
		return fmt.Errorf("invalid keyring_backend %q: must be auto or file", cfg.KeyringBackend)
	}

	return nil
}
