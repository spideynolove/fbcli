package pages

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/spideynolove/fbcli/internal/config"
	"github.com/spideynolove/fbcli/internal/meta"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPagesGetCmd(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":           "123",
			"name":         "Test Page",
			"category":     "BUSINESS",
			"access_token": "secret456",
			"tasks":        []string{"MANAGE"},
		})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	var buf bytes.Buffer
	err := runPagesGetCommand(context.Background(), client, "123", "table", &buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Test Page") {
		t.Errorf("expected output to contain 'Test Page', got: %s", output)
	}
	if strings.Contains(output, "secret456") {
		t.Errorf("output must NOT contain access token 'secret456', got: %s", output)
	}
}

func TestPagesGetJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":           "123",
			"name":         "Test Page",
			"category":     "BUSINESS",
			"access_token": "secret456",
			"tasks":        []string{"MANAGE"},
		})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	var buf bytes.Buffer
	err := runPagesGetCommand(context.Background(), client, "123", "json", &buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, `"name":"Test Page"`) && !strings.Contains(output, `"name": "Test Page"`) {
		t.Errorf("expected JSON output to contain page name, got: %s", output)
	}
	if strings.Contains(output, "secret456") {
		t.Errorf("JSON output must NOT contain access token, got: %s", output)
	}
}

func TestPagesGetTable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":           "123",
			"name":         "Test Page",
			"category":     "BUSINESS",
			"access_token": "secret456",
			"tasks":        []string{"MANAGE"},
		})
	}))
	defer srv.Close()

	client := meta.NewClient("test-token", meta.WithBaseURL(srv.URL), meta.WithRetryCount(0))

	var buf bytes.Buffer
	err := runPagesGetCommand(context.Background(), client, "123", "table", &buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(strings.ToUpper(output), "FIELD") {
		t.Errorf("expected table output to contain 'Field' header, got: %s", output)
	}
	if !strings.Contains(strings.ToUpper(output), "VALUE") {
		t.Errorf("expected table output to contain 'Value' header, got: %s", output)
	}
}

func TestPagesGetPageSelect(t *testing.T) {
	if getCmd.Args == nil {
		t.Error("expected getCmd to have Args validator (ExactArgs(1))")
	}
	if !strings.Contains(getCmd.Use, "get") {
		t.Errorf("expected getCmd.Use to contain 'get', got: %s", getCmd.Use)
	}

	err := getCmd.Args(getCmd, []string{})
	if err == nil {
		t.Error("expected ExactArgs(1) to reject empty args")
	}

	err = getCmd.Args(getCmd, []string{"123"})
	if err != nil {
		t.Errorf("expected ExactArgs(1) to accept one arg, got: %v", err)
	}
}

func TestGetConfigFromCmdWithContext(t *testing.T) {
	cfg := &config.Config{
		DefaultPage:    "get-ctx-page",
		DefaultAccount: "get-ctx-acct",
	}

	cmd := &cobra.Command{}
	cmd.SetContext(config.NewContext(context.Background(), cfg))

	result := configFromCmd(cmd)
	require.NotNil(t, result)
	assert.Equal(t, "get-ctx-page", result.DefaultPage)
	assert.Equal(t, "get-ctx-acct", result.DefaultAccount)
}

func TestGetConfigFromCmdFallback(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.SetContext(context.Background())

	result := configFromCmd(cmd)
	require.NotNil(t, result)
	assert.Equal(t, "table", result.OutputFormat)
	assert.Equal(t, "auto", result.KeyringBackend)
}
