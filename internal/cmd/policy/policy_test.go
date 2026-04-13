package policy

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/spideynolove/fbcli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPolicyShow(t *testing.T) {
	cfg := &config.Config{
		Readonly: true,
		Allowlist: []string{"posts list"},
	}

	var buf bytes.Buffer
	err := runShowCommand(cfg, &buf, "table")
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "readonly: enabled")
	assert.Contains(t, output, "posts list")
}

func TestPolicyShowEmpty(t *testing.T) {
	cfg := config.Default()

	var buf bytes.Buffer
	err := runShowCommand(cfg, &buf, "table")
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "readonly: disabled")
	assert.Contains(t, output, "allowlist: none")
}

func TestPolicyAllow(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := config.Default()

	err := runAllowCommand(cfg, "posts create", tmpDir)
	require.NoError(t, err)

	assert.Contains(t, cfg.Allowlist, "posts create")

	configPath := filepath.Join(tmpDir, ".fbcli", "config.json")
	data, err := os.ReadFile(configPath)
	require.NoError(t, err)

	var saved config.Config
	err = json.Unmarshal(data, &saved)
	require.NoError(t, err)
	assert.Contains(t, saved.Allowlist, "posts create")
}

func TestPolicyDeny(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := &config.Config{
		OutputFormat: "table",
		Allowlist:    []string{"posts create", "posts list"},
	}

	err := runDenyCommand(cfg, "posts create", tmpDir)
	require.NoError(t, err)

	assert.NotContains(t, cfg.Allowlist, "posts create")
	assert.Contains(t, cfg.Allowlist, "posts list")
}
