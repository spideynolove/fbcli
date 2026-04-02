package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefault(t *testing.T) {
	cfg := Default()
	assert.Equal(t, "table", cfg.OutputFormat)
	assert.Equal(t, "auto", cfg.KeyringBackend)
	assert.Equal(t, "", cfg.DefaultAccount)
	assert.Equal(t, "", cfg.DefaultPage)
	assert.Nil(t, cfg.Allowlist)
	assert.False(t, cfg.Readonly)
}

func TestLoadWithoutConfigFile(t *testing.T) {
	cfg, err := Load(
		WithGlobalDir(t.TempDir()),
		WithProjectDir(t.TempDir()),
	)
	require.NoError(t, err)
	assert.Equal(t, "table", cfg.OutputFormat)
	assert.Equal(t, "auto", cfg.KeyringBackend)
}

func TestLoadWithGlobalConfig(t *testing.T) {
	dir := t.TempDir()
	cfgDir := filepath.Join(dir, ".fbcli")
	require.NoError(t, os.MkdirAll(cfgDir, 0o755))

	content := Config{
		DefaultAccount: "myaccount",
		OutputFormat:   "json",
		KeyringBackend: "file",
		Readonly:       true,
		Allowlist:      []string{"pages.list", "posts.list"},
	}
	data, err := json.Marshal(content)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(cfgDir, "config.json"), data, 0o644))

	cfg, err := Load(WithGlobalDir(dir), WithProjectDir(t.TempDir()))
	require.NoError(t, err)
	assert.Equal(t, "myaccount", cfg.DefaultAccount)
	assert.Equal(t, "json", cfg.OutputFormat)
	assert.Equal(t, "file", cfg.KeyringBackend)
	assert.True(t, cfg.Readonly)
	assert.Equal(t, []string{"pages.list", "posts.list"}, cfg.Allowlist)
}

func TestLoadWithProjectLocalOverride(t *testing.T) {
	globalDir := t.TempDir()
	globalCfgDir := filepath.Join(globalDir, ".fbcli")
	require.NoError(t, os.MkdirAll(globalCfgDir, 0o755))
	globalData, _ := json.Marshal(&Config{DefaultAccount: "global-acct", OutputFormat: "json"})
	require.NoError(t, os.WriteFile(filepath.Join(globalCfgDir, "config.json"), globalData, 0o644))

	projectDir := t.TempDir()
	projectCfgDir := filepath.Join(projectDir, ".fbcli")
	require.NoError(t, os.MkdirAll(projectCfgDir, 0o755))
	projectData, _ := json.Marshal(&Config{DefaultAccount: "project-acct"})
	require.NoError(t, os.WriteFile(filepath.Join(projectCfgDir, "config.json"), projectData, 0o644))

	cfg, err := Load(WithGlobalDir(globalDir), WithProjectDir(projectDir))
	require.NoError(t, err)
	assert.Equal(t, "project-acct", cfg.DefaultAccount)
	assert.Equal(t, "json", cfg.OutputFormat)
}

func TestEnvVarOverrides(t *testing.T) {
	t.Setenv("FB_ACCOUNT", "env-acct")
	t.Setenv("FB_PAGE", "env-page")
	t.Setenv("FB_OUTPUT", "plain")

	cfg, err := Load(
		WithGlobalDir(t.TempDir()),
		WithProjectDir(t.TempDir()),
	)
	require.NoError(t, err)
	assert.Equal(t, "env-acct", cfg.DefaultAccount)
	assert.Equal(t, "env-page", cfg.DefaultPage)
	assert.Equal(t, "plain", cfg.OutputFormat)
}

func TestEnvVarOverridesConfig(t *testing.T) {
	dir := t.TempDir()
	cfgDir := filepath.Join(dir, ".fbcli")
	require.NoError(t, os.MkdirAll(cfgDir, 0o755))
	data, _ := json.Marshal(&Config{DefaultAccount: "file-acct", OutputFormat: "json"})
	require.NoError(t, os.WriteFile(filepath.Join(cfgDir, "config.json"), data, 0o644))

	t.Setenv("FB_ACCOUNT", "env-acct")

	cfg, err := Load(WithGlobalDir(dir), WithProjectDir(t.TempDir()))
	require.NoError(t, err)
	assert.Equal(t, "env-acct", cfg.DefaultAccount)
	assert.Equal(t, "json", cfg.OutputFormat)
}

func TestInvalidOutputFormat(t *testing.T) {
	t.Setenv("FB_OUTPUT", "xml")

	_, err := Load(
		WithGlobalDir(t.TempDir()),
		WithProjectDir(t.TempDir()),
	)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "output_format")
}

func TestInvalidKeyringBackend(t *testing.T) {
	dir := t.TempDir()
	cfgDir := filepath.Join(dir, ".fbcli")
	require.NoError(t, os.MkdirAll(cfgDir, 0o755))
	raw := `{"keyring_backend":"invalid"}`
	require.NoError(t, os.WriteFile(filepath.Join(cfgDir, "config.json"), []byte(raw), 0o644))

	_, err := Load(WithGlobalDir(dir), WithProjectDir(t.TempDir()))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "keyring_backend")
}
