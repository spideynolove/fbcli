package posts

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/spideynolove/fbcli/internal/config"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestPostsServer(handler http.HandlerFunc) (*httptest.Server, error) {
	srv := httptest.NewServer(handler)
	return srv, nil
}

func newTestCmdWithFlags() *cobra.Command {
	cmd := &cobra.Command{}
	cmd.Flags().String("account", "", "")
	cmd.Flags().String("page", "", "")
	cmd.Flags().String("output", "table", "")
	cmd.Flags().Bool("dry-run", false, "")
	cmd.Flags().Bool("confirm", false, "")
	cmd.Flags().Bool("verbose", false, "")
	return cmd
}

func TestCreatePost_TableOutput(t *testing.T) {
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":           "post_123",
			"message":      "Hello world",
			"created_time": "2025-01-01T00:00:00Z",
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	err := runCreateCommand(context.Background(), "test-token", "page1", "Hello world", "table", false, false, &buf, io.Discard, srv.URL)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "post_123")
	assert.Contains(t, output, "Hello world")
}

func TestCreatePost_JSONOutput(t *testing.T) {
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":           "post_123",
			"message":      "Hello world",
			"created_time": "2025-01-01T00:00:00Z",
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	err := runCreateCommand(context.Background(), "test-token", "page1", "Hello world", "json", false, false, &buf, io.Discard, srv.URL)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, `"id"`)
	assert.Contains(t, output, `"post_123"`)
	assert.Contains(t, output, `"Hello world"`)
}

func TestCreatePost_DryRun(t *testing.T) {
	var called int32
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&called, 1)
		t.Error("mock server should not be called during dry-run")
	}))
	defer srv.Close()

	var buf bytes.Buffer
	err := runCreateCommand(context.Background(), "test-token", "page1", "Hello world", "json", false, true, &buf, io.Discard, srv.URL)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, `"message"`)
	assert.Contains(t, output, `"Hello world"`)
	assert.Equal(t, int32(0), atomic.LoadInt32(&called), "API should not be called during dry-run")
}

func TestCreatePost_RequiresMessage(t *testing.T) {
	flag := createCmd.Flags().Lookup("message")
	require.NotNil(t, flag)
	assert.True(t, createCmd.Flags().Lookup("message").DefValue == "", "message flag should exist")
}

func TestCreatePost_NoPage(t *testing.T) {
	cmd := newTestCmdWithFlags()
	cfg := &config.Config{}
	cmd.SetContext(config.NewContext(context.Background(), cfg))

	_, err := resolvePageID(cmd, cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no page selected")
}

func TestCreatePost_APIError(t *testing.T) {
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(500)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": map[string]interface{}{
				"message": "Internal error",
				"code":    1,
			},
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	err := runCreateCommand(context.Background(), "test-token", "page1", "Hello world", "json", false, false, &buf, io.Discard, srv.URL)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create post")
}

func TestCreatePost_VerifiesPayload(t *testing.T) {
	var receivedBody map[string]string
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&receivedBody)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":           "post_456",
			"message":      "Test payload",
			"created_time": "2025-06-01T00:00:00Z",
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	err := runCreateCommand(context.Background(), "test-token", "page1", "Test payload", "json", false, false, &buf, io.Discard, srv.URL)
	require.NoError(t, err)
	assert.Equal(t, "Test payload", receivedBody["message"])
}
