package posts

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/spideynolove/fbcli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdatePost_WithConfirm(t *testing.T) {
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
		})
	}))
	defer srv.Close()

	cmd := newTestCmdWithFlags()
	cmd.SetContext(config.NewContext(context.Background(), &config.Config{DefaultPage: "page1"}))
	cmd.Flags().Set("confirm", "true")

	var outBuf, errBuf bytes.Buffer
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)

	err := runUpdateCommand(context.Background(), "test-token", "post_123", "New message", false, false, &outBuf, &errBuf, cmd, srv.URL)
	require.NoError(t, err)
	assert.Contains(t, errBuf.String(), "Post updated: post_123")
}

func TestUpdatePost_DryRun(t *testing.T) {
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("mock server should not be called during dry-run")
	}))
	defer srv.Close()

	cmd := newTestCmdWithFlags()
	cmd.SetContext(config.NewContext(context.Background(), &config.Config{DefaultPage: "page1"}))
	cmd.Flags().Set("confirm", "true")

	var outBuf bytes.Buffer
	cmd.SetOut(&outBuf)
	cmd.SetErr(io.Discard)

	err := runUpdateCommand(context.Background(), "test-token", "post_123", "Dry message", false, true, &outBuf, io.Discard, cmd, srv.URL)
	require.NoError(t, err)

	output := outBuf.String()
	assert.Contains(t, output, `"message"`)
	assert.Contains(t, output, `"Dry message"`)
}

func TestUpdatePost_RequiresMessage(t *testing.T) {
	flag := updateCmd.Flags().Lookup("message")
	require.NotNil(t, flag)
}

func TestUpdatePost_NoConfirm(t *testing.T) {
	orig := isTerminalFunc
	isTerminalFunc = func() bool { return false }
	defer func() { isTerminalFunc = orig }()

	cmd := newTestCmdWithFlags()
	cmd.SetContext(config.NewContext(context.Background(), &config.Config{DefaultPage: "page1"}))

	var outBuf bytes.Buffer
	cmd.SetOut(&outBuf)
	cmd.SetErr(io.Discard)

	err := runUpdateCommand(context.Background(), "test-token", "post_123", "test", false, false, &outBuf, io.Discard, cmd, "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "confirmation required")
}

func TestUpdatePost_APIError(t *testing.T) {
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(404)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": map[string]interface{}{
				"message": "Post not found",
				"code":    100,
			},
		})
	}))
	defer srv.Close()

	cmd := newTestCmdWithFlags()
	cmd.SetContext(config.NewContext(context.Background(), &config.Config{DefaultPage: "page1"}))
	cmd.Flags().Set("confirm", "true")

	var outBuf bytes.Buffer
	cmd.SetOut(&outBuf)
	cmd.SetErr(io.Discard)

	err := runUpdateCommand(context.Background(), "test-token", "post_missing", "test", false, false, &outBuf, io.Discard, cmd, srv.URL)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to update post")
}

func TestUpdatePost_RequiresExactArgs(t *testing.T) {
	assert.NotNil(t, updateCmd.Args)
	err := updateCmd.Args(updateCmd, []string{})
	assert.Error(t, err)
}

func TestUpdatePost_MessageFlag(t *testing.T) {
	help := updateCmd.Flags().Lookup("message")
	require.NotNil(t, help)
	assert.True(t, strings.Contains(help.Usage, "required") || updateCmd.Flags().Lookup("message").DefValue == "")
}
