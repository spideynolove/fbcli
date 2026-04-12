package posts

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListPosts_TableOutput(t *testing.T) {
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []map[string]interface{}{
				{
					"id":           "post_1",
					"message":      "First post",
					"created_time": "2025-01-01T00:00:00Z",
					"is_published": true,
				},
			},
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	err := runListCommand(context.Background(), "test-token", "page1", 0, "", "table", false, &buf, io.Discard, srv.URL)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "post_1")
	assert.Contains(t, output, "First post")
}

func TestListPosts_JSONOutput(t *testing.T) {
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []map[string]interface{}{
				{
					"id":           "post_1",
					"message":      "JSON post",
					"created_time": "2025-01-01T00:00:00Z",
					"is_published": true,
				},
			},
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	err := runListCommand(context.Background(), "test-token", "page1", 0, "", "json", false, &buf, io.Discard, srv.URL)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, `"id"`)
	assert.Contains(t, output, `"post_1"`)
}

func TestListPosts_PaginationHint(t *testing.T) {
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []map[string]interface{}{
				{
					"id":           "post_1",
					"message":      "Paged post",
					"created_time": "2025-01-01T00:00:00Z",
					"is_published": true,
				},
			},
			"paging": map[string]interface{}{
				"cursors": map[string]string{
					"before": "abc",
					"after":  "def",
				},
				"next": "/page1/feed?after=def",
			},
		})
	}))
	defer srv.Close()

	var stdout, stderr bytes.Buffer
	err := runListCommand(context.Background(), "test-token", "page1", 10, "", "table", false, &stdout, &stderr, srv.URL)
	require.NoError(t, err)

	errOut := stderr.String()
	assert.Contains(t, errOut, "More results: use --after def")
}

func TestListPosts_EmptyResult(t *testing.T) {
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []interface{}{},
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	err := runListCommand(context.Background(), "test-token", "page1", 0, "", "json", false, &buf, io.Discard, srv.URL)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "[]")
}

func TestListPosts_PlainOutput(t *testing.T) {
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []map[string]interface{}{
				{
					"id":           "post_plain",
					"message":      "Plain post",
					"created_time": "2025-01-01T00:00:00Z",
					"is_published": true,
				},
			},
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	err := runListCommand(context.Background(), "test-token", "page1", 0, "", "plain", false, &buf, io.Discard, srv.URL)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "post_plain")
	assert.Contains(t, output, "Plain post")
}

func TestListPosts_ScheduledStatus(t *testing.T) {
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []map[string]interface{}{
				{
					"id":           "post_sched",
					"message":      "Scheduled",
					"created_time": "2025-01-01T00:00:00Z",
					"is_published": false,
				},
			},
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	err := runListCommand(context.Background(), "test-token", "page1", 0, "", "table", false, &buf, io.Discard, srv.URL)
	require.NoError(t, err)

	assert.Contains(t, buf.String(), "scheduled")
}
