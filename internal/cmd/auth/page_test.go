package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/spideynolove/fbcli/internal/auth"
	"github.com/spideynolove/fbcli/internal/auth/testhelpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLogoutCommand_Success(t *testing.T) {
	store, _ := testhelpers.NewMockStore()
	store.AddAccount("test-acct")
	store.SetUserToken("test-acct", "some-token")

	buf := new(bytes.Buffer)
	err := runLogoutCommand(store, "test-acct", buf)
	require.NoError(t, err)
	assert.Contains(t, buf.String(), "Logged out account 'test-acct'")

	accounts, _ := store.ListAccounts()
	for _, a := range accounts {
		assert.NotEqual(t, "test-acct", a)
	}
}

func TestLogoutCommand_NoAccount(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	buf := new(bytes.Buffer)
	err := runLogoutCommand(store, "nonexistent", buf)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestStatusCommand_ShowsTokenInfo(t *testing.T) {
	store, _ := testhelpers.NewMockStore()
	store.SetUserToken("test-acct", "valid-token")

	debugSrv := httptest.NewServer(testhelpers.DebugTokenHandler(true, "user123", []string{"pages_manage_posts", "email"}, 0))
	defer debugSrv.Close()

	buf := new(bytes.Buffer)
	err := runStatusCommand(context.Background(), store, "test-acct", "app-id", "app-secret", debugSrv.URL+"/debug_token", "table", buf)
	require.NoError(t, err)
	output := buf.String()
	assert.Contains(t, output, "Account: test-acct")
	assert.Contains(t, output, "Status:")
}

func TestStatusCommand_NoToken(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	buf := new(bytes.Buffer)
	err := runStatusCommand(context.Background(), store, "test-acct", "", "", "", "table", buf)
	require.NoError(t, err)
	assert.Contains(t, buf.String(), "Not authenticated")
}

func TestStatusCommand_JSON(t *testing.T) {
	store, _ := testhelpers.NewMockStore()
	store.SetUserToken("test-acct", "valid-token")

	debugSrv := httptest.NewServer(testhelpers.DebugTokenHandler(true, "user123", []string{"pages_manage_posts"}, 0))
	defer debugSrv.Close()

	buf := new(bytes.Buffer)
	err := runStatusCommand(context.Background(), store, "test-acct", "app-id", "app-secret", debugSrv.URL+"/debug_token", "json", buf)
	require.NoError(t, err)

	var status auth.TokenStatus
	err = json.Unmarshal(buf.Bytes(), &status)
	require.NoError(t, err)
	assert.True(t, status.IsValid)
}

func TestPageListCommand_ShowsPages(t *testing.T) {
	store, _ := testhelpers.NewMockStore()
	store.SetUserToken("test-acct", "valid-token")

	pagesSrv := httptest.NewServer(testhelpers.PagesHandler([]map[string]interface{}{
		{"id": "page1", "name": "Test Page", "category": "BUSINESS", "access_token": "pt1", "tasks": []string{"MANAGE"}},
	}))
	defer pagesSrv.Close()

	buf := new(bytes.Buffer)
	err := runPageListCommand(context.Background(), store, "test-acct", "app-id", "app-secret", pagesSrv.URL, "table", buf)
	require.NoError(t, err)
	output := buf.String()
	assert.Contains(t, output, "page1")
	assert.Contains(t, output, "Test Page")
	assert.Contains(t, output, "BUSINESS")
}

func TestPageListCommand_JSON(t *testing.T) {
	store, _ := testhelpers.NewMockStore()
	store.SetUserToken("test-acct", "valid-token")

	pagesSrv := httptest.NewServer(testhelpers.PagesHandler([]map[string]interface{}{
		{"id": "page1", "name": "Test Page", "category": "BUSINESS", "access_token": "pt1", "tasks": []string{"MANAGE"}},
	}))
	defer pagesSrv.Close()

	buf := new(bytes.Buffer)
	err := runPageListCommand(context.Background(), store, "test-acct", "app-id", "app-secret", pagesSrv.URL, "json", buf)
	require.NoError(t, err)

	var pages []auth.Page
	err = json.Unmarshal(buf.Bytes(), &pages)
	require.NoError(t, err)
	assert.Len(t, pages, 1)
	assert.Equal(t, "page1", pages[0].ID)
	assert.Equal(t, "Test Page", pages[0].Name)
}

func TestPageListCommand_NoPages(t *testing.T) {
	store, _ := testhelpers.NewMockStore()
	store.SetUserToken("test-acct", "valid-token")

	pagesSrv := httptest.NewServer(testhelpers.PagesHandler([]map[string]interface{}{}))
	defer pagesSrv.Close()

	buf := new(bytes.Buffer)
	err := runPageListCommand(context.Background(), store, "test-acct", "app-id", "app-secret", pagesSrv.URL, "table", buf)
	require.NoError(t, err)
	assert.Contains(t, buf.String(), "No Pages found")
}

func TestPageUseCommand_SetsDefault(t *testing.T) {
	store, _ := testhelpers.NewMockStore()
	store.SetUserToken("test-acct", "valid-token")
	store.SetPageToken("test-acct", "page-123", "page-token-123")

	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, ".fbcli", "config.json")
	os.MkdirAll(filepath.Dir(cfgPath), 0755)

	buf := new(bytes.Buffer)
	err := runPageUseCommand(store, "test-acct", "page-123", cfgPath, buf)
	require.NoError(t, err)
	assert.Contains(t, buf.String(), "Default page set to page-123")

	data, err := os.ReadFile(cfgPath)
	require.NoError(t, err)
	assert.Contains(t, string(data), "page-123")
}

func TestPageUseCommand_InvalidPageID(t *testing.T) {
	store, _ := testhelpers.NewMockStore()
	store.SetUserToken("test-acct", "valid-token")

	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, ".fbcli", "config.json")

	buf := new(bytes.Buffer)
	err := runPageUseCommand(store, "test-acct", "nonexistent-page", cfgPath, buf)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestPageUseCommand_NoPageArg(t *testing.T) {
	authCmd := NewAuthCmd()
	useCmd, _, err := authCmd.Find([]string{"page", "use"})
	require.NoError(t, err)
	require.NotNil(t, useCmd.Args)

	err = useCmd.Args(useCmd, []string{})
	assert.Error(t, err)
}

func TestStatusCommand_WarningRefresh(t *testing.T) {
	store, _ := testhelpers.NewMockStore()
	store.SetUserToken("test-acct", "valid-token")

	expiresAt := 0
	debugSrv := httptest.NewServer(testhelpers.DebugTokenHandler(true, "user123", []string{"pages_manage_posts"}, int64(expiresAt)))
	defer debugSrv.Close()

	buf := new(bytes.Buffer)
	err := runStatusCommand(context.Background(), store, "test-acct", "app-id", "app-secret", debugSrv.URL+"/debug_token", "table", buf)
	require.NoError(t, err)
	output := buf.String()
	_ = output
}

func TestPageListCommand_NotAuthenticated(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	buf := new(bytes.Buffer)
	err := runPageListCommand(context.Background(), store, "test-acct", "app-id", "app-secret", "", "table", buf)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not authenticated")
}
