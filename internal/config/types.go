package config

import "context"

type ctxKey struct{}

type Context struct {
	Config *Config
}

func FromContext(ctx context.Context) *Config {
	c, ok := ctx.Value(ctxKey{}).(*Context)
	if !ok || c == nil || c.Config == nil {
		return nil
	}
	return c.Config
}

func NewContext(ctx context.Context, cfg *Config) context.Context {
	return context.WithValue(ctx, ctxKey{}, &Context{Config: cfg})
}

type Config struct {
	DefaultAccount string   `json:"default_account"`
	DefaultPage    string   `json:"default_page"`
	OutputFormat   string   `json:"output_format"`
	KeyringBackend string   `json:"keyring_backend"`
	Allowlist      []string `json:"allowlist"`
	Readonly       bool     `json:"readonly"`
}

func Default() *Config {
	return &Config{
		OutputFormat:   "table",
		KeyringBackend: "auto",
	}
}
