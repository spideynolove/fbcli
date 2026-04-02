package config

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
