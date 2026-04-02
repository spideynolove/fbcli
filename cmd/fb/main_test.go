package main

import (
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}

func TestBuildAndVersion(t *testing.T) {
	cmd := exec.Command("go", "run", ".")
	cmd.Dir = "."
	cmd.Args = append(cmd.Args, "--version")
	out, err := cmd.CombinedOutput()
	assert.NoError(t, err)
	assert.Contains(t, string(out), "fbcli version")
}
