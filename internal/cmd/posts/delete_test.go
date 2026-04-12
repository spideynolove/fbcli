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

func TestDeletePost_WithConfirm(t *testing.T) {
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

	err := runDeleteCommand(context.Background(), "test-token", "post_123", false, false, &outBuf, &errBuf, cmd, srv.URL)
	require.NoError(t, err)
	assert.Contains(t, errBuf.String(), "Post deleted: post_123")
}

func TestDeletePost_DryRun(t *testing.T) {
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("mock server should not be called during dry-run")
	}))
	defer srv.Close()

	cmd := newTestCmdWithFlags()
	cmd.SetContext(config.NewContext(context.Background(), &config.Config{DefaultPage: "page1"}))
	cmd.Flags().Set("confirm", "true")

	var outBuf bytes.Buffer
	cmd.SetOut(&outBuf)

	err := runDeleteCommand(context.Background(), "test-token", "post_123", false, true, &outBuf, io.Discard, cmd, srv.URL)
	require.NoError(t, err)

	output := outBuf.String()
	assert.Contains(t, output, `"id"`)
	assert.Contains(t, output, `"post_123"`)
	assert.Contains(t, output, `"action"`)
	assert.Contains(t, output, `"delete"`)
}

func TestDeletePost_MissingArg(t *testing.T) {
	assert.NotNil(t, deleteCmd.Args)
	err := deleteCmd.Args(deleteCmd, []string{})
	assert.Error(t, err, "ExactArgs(1) should reject empty args")

	err = deleteCmd.Args(deleteCmd, []string{"post_123"})
	assert.NoError(t, err, "ExactArgs(1) should accept one arg")
}

func TestDeletePost_NoConfirmNoTTY(t *testing.T) {
	orig := isTerminalFunc
	isTerminalFunc = func() bool { return false }
	defer func() { isTerminalFunc = orig }()

	cmd := newTestCmdWithFlags()
	cmd.SetContext(config.NewContext(context.Background(), &config.Config{DefaultPage: "page1"}))

	var outBuf bytes.Buffer
	cmd.SetOut(&outBuf)
	cmd.SetErr(io.Discard)

	err := runDeleteCommand(context.Background(), "test-token", "post_123", false, false, &outBuf, io.Discard, cmd, "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "confirmation required")
	assert.Contains(t, err.Error(), "--confirm")
}

func TestDeletePost_APIError(t *testing.T) {
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(403)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": map[string]interface{}{
				"message": "Insufficient permissions",
				"code":    200,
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

	err := runDeleteCommand(context.Background(), "test-token", "post_123", false, false, &outBuf, io.Discard, cmd, srv.URL)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to delete post")
}

func TestDeletePost_Use(t *testing.T) {
	assert.True(t, strings.Contains(deleteCmd.Use, "delete"))
	assert.True(t, strings.Contains(deleteCmd.Use, "post-id"))
}
