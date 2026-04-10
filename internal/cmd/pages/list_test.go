package pages

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/spideynolove/fbcli/internal/config"
	"github.com/spideynolove/fbcli/internal/meta"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestPagesServer(handler http.HandlerFunc) (*meta.Client, *httptest.Server) {
	srv := httptest.NewServer(handler)
	return meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0)), srv
}

func TestPagesListCmd(t *testing.T) {
	_, srv := newTestPagesServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []map[string]interface{}{
				{
					"id":           "p1",
					"name":         "My Page",
					"category":     "BUSINESS",
					"access_token": "secret123",
					"tasks":        []string{"MANAGE", "CREATE_CONTENT"},
				},
			},
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	err := runPagesListCommand(context.Background(), "test-token", 0, "", "table", false, &buf, io.Discard, srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "p1") {
		t.Errorf("expected output to contain 'p1', got: %s", output)
	}
	if !strings.Contains(output, "My Page") {
		t.Errorf("expected output to contain 'My Page', got: %s", output)
	}
	if strings.Contains(output, "secret123") {
		t.Errorf("output must NOT contain access token 'secret123', got: %s", output)
	}
}

func TestPagesListJSON(t *testing.T) {
	_, srv := newTestPagesServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []map[string]interface{}{
				{
					"id":           "p1",
					"name":         "My Page",
					"category":     "BUSINESS",
					"access_token": "secret123",
					"tasks":        []string{"MANAGE"},
				},
			},
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	err := runPagesListCommand(context.Background(), "test-token", 0, "", "json", false, &buf, io.Discard, srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, `"id"`) || !strings.Contains(output, `"p1"`) {
		t.Errorf("expected JSON output to contain page id, got: %s", output)
	}
	if strings.Contains(output, "secret123") {
		t.Errorf("JSON output must NOT contain access token, got: %s", output)
	}
}

func TestPagesListTable(t *testing.T) {
	_, srv := newTestPagesServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []map[string]interface{}{
				{
					"id":           "p1",
					"name":         "My Page",
					"category":     "BUSINESS",
					"access_token": "secret123",
					"tasks":        []string{"MANAGE"},
				},
			},
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	err := runPagesListCommand(context.Background(), "test-token", 0, "", "table", false, &buf, io.Discard, srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(strings.ToUpper(output), "ID") {
		t.Errorf("expected table output to contain 'ID' header, got: %s", output)
	}
	if !strings.Contains(strings.ToUpper(output), "NAME") {
		t.Errorf("expected table output to contain 'Name' header, got: %s", output)
	}
}

func TestPagesListPlain(t *testing.T) {
	_, srv := newTestPagesServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []map[string]interface{}{
				{
					"id":           "p1",
					"name":         "My Page",
					"category":     "BUSINESS",
					"access_token": "secret123",
					"tasks":        []string{"MANAGE"},
				},
			},
		})
	}))
	defer srv.Close()

	var buf bytes.Buffer
	err := runPagesListCommand(context.Background(), "test-token", 0, "", "plain", false, &buf, io.Discard, srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "p1") {
		t.Errorf("expected plain output to contain 'p1', got: %s", output)
	}
	if !strings.Contains(output, "My Page") {
		t.Errorf("expected plain output to contain 'My Page', got: %s", output)
	}
	tabCheck := strings.Contains(output, "p1\t")
	if !tabCheck {
		t.Errorf("expected plain output to contain tab-separated 'p1\\t', got: %s", output)
	}
}

func TestPagesListPagination(t *testing.T) {
	var callCount int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := atomic.AddInt32(&callCount, 1)
		w.Header().Set("Content-Type", "application/json")
		if count == 1 {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"data": []map[string]interface{}{
					{
						"id":           "p1",
						"name":         "Page One",
						"category":     "BUSINESS",
						"access_token": "secret123",
						"tasks":        []string{"MANAGE"},
					},
				},
				"paging": map[string]interface{}{
					"cursors": map[string]string{
						"before": "abc",
						"after":  "def",
					},
					"next": "/me/accounts?after=def",
				},
			})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []interface{}{},
		})
	}))
	defer srv.Close()

	var stdout, stderr bytes.Buffer
	err := runPagesListCommand(context.Background(), "test-token", 10, "", "table", false, &stdout, &stderr, srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := stdout.String()
	if !strings.Contains(out, "p1") {
		t.Errorf("expected stdout to contain 'p1', got: %s", out)
	}
	if strings.Contains(out, "secret123") {
		t.Errorf("stdout must NOT contain access token, got: %s", out)
	}

	errOut := stderr.String()
	if !strings.Contains(errOut, "More results: use --after def") {
		t.Errorf("expected stderr pagination hint, got: %s", errOut)
	}
}

func TestConfigFromCmdWithContext(t *testing.T) {
	cfg := &config.Config{
		DefaultPage:    "ctx-page-123",
		DefaultAccount: "ctx-acct-456",
	}

	cmd := &cobra.Command{}
	cmd.SetContext(config.NewContext(context.Background(), cfg))

	result := configFromCmd(cmd)
	require.NotNil(t, result)
	assert.Equal(t, "ctx-page-123", result.DefaultPage)
	assert.Equal(t, "ctx-acct-456", result.DefaultAccount)
}

func TestConfigFromCmdFallback(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetContext(context.Background())

	result := configFromCmd(cmd)
	require.NotNil(t, result)
	assert.Equal(t, "table", result.OutputFormat)
	assert.Equal(t, "auto", result.KeyringBackend)
}

func TestResolveAccountPrecedence(t *testing.T) {
	tests := []struct {
		name        string
		flagAccount string
		cfgDefault  string
		expected    string
	}{
		{"flag overrides config", "flag-acct", "cfg-acct", "flag-acct"},
		{"config when no flag", "", "cfg-acct", "cfg-acct"},
		{"default when both empty", "", "", "default"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := resolveAccount(tt.flagAccount, tt.cfgDefault)
			assert.Equal(t, tt.expected, result)
		})
	}
}
