package completion

import (
	"bytes"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testRootCmd() *cobra.Command {
	return &cobra.Command{Use: "fb"}
}

func TestCompletionGenerationBash(t *testing.T) {
	var buf bytes.Buffer
	err := runCompletion(testRootCmd(), &buf, "bash")
	require.NoError(t, err)
	output := buf.String()
	assert.Contains(t, output, "complete")
}

func TestCompletionGenerationZsh(t *testing.T) {
	var buf bytes.Buffer
	err := runCompletion(testRootCmd(), &buf, "zsh")
	require.NoError(t, err)
	output := buf.String()
	assert.Contains(t, output, "#compdef")
}

func TestCompletionGenerationFish(t *testing.T) {
	var buf bytes.Buffer
	err := runCompletion(testRootCmd(), &buf, "fish")
	require.NoError(t, err)
	output := buf.String()
	assert.Contains(t, output, "complete")
}

func TestCompletionGenerationPowerShell(t *testing.T) {
	var buf bytes.Buffer
	err := runCompletion(testRootCmd(), &buf, "powershell")
	require.NoError(t, err)
	output := buf.String()
	assert.Contains(t, output, "Register-ArgumentCompleter")
}

func TestCompletionInvalidShell(t *testing.T) {
	var buf bytes.Buffer
	err := runCompletion(testRootCmd(), &buf, "invalid-shell")
	assert.Error(t, err, "invalid shell should return error")
}
