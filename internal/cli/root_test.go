package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/spideynolove/fbcli/internal/config"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRootCommandExists(t *testing.T) {
	assert.Equal(t, "fb", RootCmd.Use)
	assert.Contains(t, RootCmd.Short, "Facebook Pages CLI")
}

func TestGlobalFlagsRegistered(t *testing.T) {
	pf := RootCmd.PersistentFlags()
	_, err := pf.GetString("account")
	assert.NoError(t, err)
	_, err = pf.GetString("page")
	assert.NoError(t, err)
	_, err = pf.GetString("output")
	assert.NoError(t, err)
	_, err = pf.GetBool("dry-run")
	assert.NoError(t, err)
	_, err = pf.GetBool("readonly")
	assert.NoError(t, err)
	_, err = pf.GetBool("verbose")
	assert.NoError(t, err)
}

func TestVersionCommand(t *testing.T) {
	SetVersion("test-version", "abc1234")
	buf := new(bytes.Buffer)
	SetOutput(buf)

	RootCmd.SetArgs([]string{"version"})
	err := RootCmd.Execute()

	assert.NoError(t, err)
	assert.Contains(t, buf.String(), "fbcli version test-version")
	assert.Contains(t, buf.String(), "commit: abc1234")
}

func TestPersistentPreRunELoadsConfig(t *testing.T) {
	dir := t.TempDir()
	cfgDir := filepath.Join(dir, ".fbcli")
	require.NoError(t, os.MkdirAll(cfgDir, 0o755))
	cfgData, _ := json.Marshal(&config.Config{DefaultAccount: "test-acct", OutputFormat: "json"})
	require.NoError(t, os.WriteFile(filepath.Join(cfgDir, "config.json"), cfgData, 0o644))

	t.Setenv("HOME", dir)

	buf := new(bytes.Buffer)
	SetOutput(buf)
	RootCmd.SetArgs([]string{"version"})
	err := RootCmd.Execute()
	assert.NoError(t, err)
}

func TestMissingConfigFile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	buf := new(bytes.Buffer)
	SetOutput(buf)
	RootCmd.SetArgs([]string{"version"})
	err := RootCmd.Execute()
	assert.NoError(t, err)
}

func TestFlagPrecedence(t *testing.T) {
	dir := t.TempDir()
	cfgDir := filepath.Join(dir, ".fbcli")
	require.NoError(t, os.MkdirAll(cfgDir, 0o755))
	cfgData, _ := json.Marshal(&config.Config{OutputFormat: "json"})
	require.NoError(t, os.WriteFile(filepath.Join(cfgDir, "config.json"), cfgData, 0o644))

	t.Setenv("HOME", dir)
	t.Setenv("FB_OUTPUT", "plain")

	buf := new(bytes.Buffer)
	SetOutput(buf)
	RootCmd.SetArgs([]string{"--output", "table", "version"})
	err := RootCmd.Execute()
	assert.NoError(t, err)
}

func TestHelpWorks(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	buf := new(bytes.Buffer)
	SetOutput(buf)
	RootCmd.SetArgs([]string{"--help"})
	err := RootCmd.Execute()
	assert.NoError(t, err)
}

func TestNewContext(t *testing.T) {
	ctx := NewContext()
	assert.NotNil(t, ctx)
	assert.Nil(t, ctx.Config)
}

func TestConfigFromContextReturnsNilForBareContext(t *testing.T) {
	result := ConfigFromContext(context.Background())
	assert.Nil(t, result)
}

func TestConfigFromContextValues(t *testing.T) {
	cfg := &config.Config{
		DefaultAccount: "test-acct",
		OutputFormat:   "json",
	}
	cliCtx := NewContext()
	cliCtx.Config = cfg

	ctx := context.WithValue(context.Background(), ctxKey{}, cliCtx)
	result := ConfigFromContext(ctx)
	require.NotNil(t, result)
	assert.Equal(t, cfg, result)
	assert.Equal(t, "test-acct", result.DefaultAccount)
	assert.Equal(t, "json", result.OutputFormat)
}

func TestConfigFromContextReturnsNilWithoutCliContext(t *testing.T) {
	ctx := context.WithValue(context.Background(), ctxKey{}, nil)
	result := ConfigFromContext(ctx)
	assert.Nil(t, result)
}

func TestPersistentPreRunEAttachesConfig(t *testing.T) {
	dir := t.TempDir()
	cfgDir := filepath.Join(dir, ".fbcli")
	require.NoError(t, os.MkdirAll(cfgDir, 0o755))
	cfgData, _ := json.Marshal(&config.Config{DefaultAccount: "attached-acct", OutputFormat: "json"})
	require.NoError(t, os.WriteFile(filepath.Join(cfgDir, "config.json"), cfgData, 0o644))

	t.Setenv("HOME", dir)

	var capturedCtx context.Context
	testCmd := &cobra.Command{
		Use: "test-capture",
		RunE: func(cmd *cobra.Command, args []string) error {
			capturedCtx = cmd.Context()
			return nil
		},
	}
	RootCmd.AddCommand(testCmd)
	defer func() {
		RootCmd.RemoveCommand(testCmd)
	}()

	buf := new(bytes.Buffer)
	SetOutput(buf)
	RootCmd.SetArgs([]string{"test-capture"})
	err := RootCmd.Execute()
	require.NoError(t, err)
	require.NotNil(t, capturedCtx)

	result := ConfigFromContext(capturedCtx)
	require.NotNil(t, result)
	assert.Equal(t, "attached-acct", result.DefaultAccount)
	assert.Equal(t, "json", result.OutputFormat)
}

func TestVersionCommandDoesNotAttachConfig(t *testing.T) {
	dir := t.TempDir()
	cfgDir := filepath.Join(dir, ".fbcli")
	require.NoError(t, os.MkdirAll(cfgDir, 0o755))
	cfgData, _ := json.Marshal(&config.Config{DefaultAccount: "should-not-appear", OutputFormat: "json"})
	require.NoError(t, os.WriteFile(filepath.Join(cfgDir, "config.json"), cfgData, 0o644))

	t.Setenv("HOME", dir)

	var capturedCtx context.Context
	origRunE := versionCmd.RunE
	versionCmd.RunE = func(cmd *cobra.Command, args []string) error {
		capturedCtx = cmd.Context()
		fmt.Fprintf(cmd.OutOrStdout(), "fbcli version test (commit: test)\n")
		return nil
	}
	defer func() { versionCmd.RunE = origRunE }()

	buf := new(bytes.Buffer)
	SetOutput(buf)
	RootCmd.SetArgs([]string{"version"})
	err := RootCmd.Execute()
	require.NoError(t, err)
	require.NotNil(t, capturedCtx)

	result := ConfigFromContext(capturedCtx)
	assert.Nil(t, result)
}

func TestResolveFlagsWithChanges(t *testing.T) {
	cfg := config.Default()
	cfg.DefaultAccount = "config-acct"
	cfg.OutputFormat = "json"

	RootCmd.SetArgs([]string{"--account", "flag-acct", "--output", "plain", "--readonly", "version"})
	RootCmd.Execute()

	pf := RootCmd.PersistentFlags()
	ResolveFlags(RootCmd, cfg)

	assert.True(t, pf.Changed("account"))
	assert.Equal(t, "flag-acct", cfg.DefaultAccount)
	assert.True(t, pf.Changed("output"))
	assert.Equal(t, "plain", cfg.OutputFormat)
	assert.True(t, pf.Changed("readonly"))
	assert.True(t, cfg.Readonly)
}
