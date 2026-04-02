package cli

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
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
