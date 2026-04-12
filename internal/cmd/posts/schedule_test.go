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

func TestSchedulePost_PublishAt(t *testing.T) {
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":       "sched_123",
			"message":  "Scheduled post",
			"is_published": false,
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	err := runScheduleCommand(context.Background(), "test-token", "page1", "Scheduled post", "2025-12-31T23:59:59Z", "", "json", false, false, &buf, io.Discard, srv.URL)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, `"id"`)
	assert.Contains(t, output, `"sched_123"`)
}

func TestSchedulePost_RelativeTime(t *testing.T) {
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":       "sched_456",
			"message":  "Future post",
			"is_published": false,
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	err := runScheduleCommand(context.Background(), "test-token", "page1", "Future post", "", "1h", "json", false, false, &buf, io.Discard, srv.URL)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, `"id"`)
	assert.Contains(t, output, `"sched_456"`)
}

func TestSchedulePost_BothFlags(t *testing.T) {
	var buf bytes.Buffer
	err := runScheduleCommand(context.Background(), "test-token", "page1", "test", "2025-12-31T23:59:59Z", "1h", "json", false, false, &buf, io.Discard, "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "specify exactly one")
}

func TestSchedulePost_NeitherFlag(t *testing.T) {
	var buf bytes.Buffer
	err := runScheduleCommand(context.Background(), "test-token", "page1", "test", "", "", "json", false, false, &buf, io.Discard, "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "specify exactly one")
}

func TestSchedulePost_InvalidDuration(t *testing.T) {
	var buf bytes.Buffer
	err := runScheduleCommand(context.Background(), "test-token", "page1", "test", "", "invalid", "json", false, false, &buf, io.Discard, "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid --in duration")
}

func TestSchedulePost_DryRun(t *testing.T) {
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("mock server should not be called during dry-run")
	}))
	defer srv.Close()

	var buf bytes.Buffer
	err := runScheduleCommand(context.Background(), "test-token", "page1", "test", "", "2h", "json", false, true, &buf, io.Discard, srv.URL)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, `"message"`)
	assert.Contains(t, output, `"published": false`)
	assert.Contains(t, output, `"scheduled_publish_time"`)
}

func TestSchedulePost_InvalidPublishAt(t *testing.T) {
	var buf bytes.Buffer
	err := runScheduleCommand(context.Background(), "test-token", "page1", "test", "not-a-date", "", "json", false, false, &buf, io.Discard, "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid --publish-at format")
}

func TestSchedulePost_TableOutput(t *testing.T) {
	srv, _ := newTestPostsServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":       "sched_789",
			"message":  "Table test",
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	var errBuf bytes.Buffer
	err := runScheduleCommand(context.Background(), "test-token", "page1", "Table test", "2025-12-31T23:59:59Z", "", "table", false, false, &buf, &errBuf, srv.URL)
	require.NoError(t, err)

	assert.Contains(t, buf.String(), "sched_789")
	assert.Contains(t, errBuf.String(), "Post scheduled")
}
