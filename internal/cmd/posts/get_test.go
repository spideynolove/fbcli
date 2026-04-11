package posts

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetPost_TableOutput(t *testing.T) {
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":            "post_123",
			"message":       "Hello world",
			"created_time":  "2025-01-01T00:00:00Z",
			"updated_time":  "2025-01-02T00:00:00Z",
			"permalink_url": "https://facebook.com/post_123",
			"is_published":  true,
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	err := runGetCommand(context.Background(), "test-token", "post_123", "table", false, &buf, srv.URL)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "post_123")
	assert.Contains(t, output, "Hello world")
	assert.Contains(t, output, "https://facebook.com/post_123")
}

func TestGetPost_JSONOutput(t *testing.T) {
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":            "post_456",
			"message":       "JSON test",
			"created_time":  "2025-01-01T00:00:00Z",
			"updated_time":  "2025-01-02T00:00:00Z",
			"permalink_url": "https://facebook.com/post_456",
			"is_published":  true,
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	err := runGetCommand(context.Background(), "test-token", "post_456", "json", false, &buf, srv.URL)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, `"id"`)
	assert.Contains(t, output, `"post_456"`)
	assert.Contains(t, output, `"message"`)
}

func TestGetPost_MissingArg(t *testing.T) {
	if getCmd.Args == nil {
		t.Error("expected getCmd to have Args validator")
	}
	err := getCmd.Args(getCmd, []string{})
	assert.Error(t, err, "ExactArgs(1) should reject empty args")

	err = getCmd.Args(getCmd, []string{"post_123"})
	assert.NoError(t, err, "ExactArgs(1) should accept one arg")
}

func TestGetPost_WithReactions(t *testing.T) {
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":            "post_react",
			"message":       "React test",
			"created_time":  "2025-01-01T00:00:00Z",
			"is_published":  true,
			"reactions": map[string]interface{}{
				"summary": map[string]interface{}{
					"total_count":    42,
					"viewer_reaction": "LIKE",
				},
			},
			"comments_count": 5,
			"shares_count":   3,
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	err := runGetCommand(context.Background(), "test-token", "post_react", "table", false, &buf, srv.URL)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "42")
	assert.Contains(t, output, "5")
	assert.Contains(t, output, "3")
}

func TestGetPost_Use(t *testing.T) {
	assert.True(t, strings.Contains(getCmd.Use, "get"))
	assert.True(t, strings.Contains(getCmd.Use, "post-id"))
}
