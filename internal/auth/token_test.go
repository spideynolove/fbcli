package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/spideynolove/fbcli/internal/auth/testhelpers"
	"golang.org/x/oauth2"
)

func TestFacebookTokenSource_Token_Valid(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	token := &oauth2.Token{
		AccessToken: "valid-token",
		TokenType:   "bearer",
		Expiry:      time.Now().Add(30 * 24 * time.Hour),
	}

	src := NewFacebookTokenSource("client-id", "client-secret", token, store, "test-account")

	result, err := src.Token()
	require.NoError(t, err)
	assert.Equal(t, "valid-token", result.AccessToken)
	assert.Equal(t, token.Expiry.Unix(), result.Expiry.Unix())
}

func TestFacebookTokenSource_Token_RefreshesNearExpiry(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	exchangeSrv := httptest.NewServer(testhelpers.TokenExchangeHandler("new-refreshed-token", 5184000))
	defer exchangeSrv.Close()

	debugSrv := httptest.NewServer(testhelpers.DebugTokenHandler(true, "user123", []string{"pages_manage_posts"}, time.Now().Add(60*24*time.Hour).Unix()))
	defer debugSrv.Close()

	token := &oauth2.Token{
		AccessToken: "expiring-token",
		TokenType:   "bearer",
		Expiry:      time.Now().Add(3 * 24 * time.Hour),
	}

	src := NewFacebookTokenSource("client-id", "client-secret", token, store, "test-account")
	src.ExchangeEndpoint = exchangeSrv.URL

	result, err := src.Token()
	require.NoError(t, err)
	assert.Equal(t, "new-refreshed-token", result.AccessToken)

	stored, err := store.GetUserToken("test-account")
	require.NoError(t, err)
	assert.Equal(t, "new-refreshed-token", stored)
}

func TestFacebookTokenSource_Token_RefreshFailsStillValid(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	exchangeSrv := httptest.NewServer(testhelpers.ErrorHandler(500, "internal error"))
	defer exchangeSrv.Close()

	token := &oauth2.Token{
		AccessToken: "still-valid-token",
		TokenType:   "bearer",
		Expiry:      time.Now().Add(3 * 24 * time.Hour),
	}

	src := NewFacebookTokenSource("client-id", "client-secret", token, store, "test-account")
	src.ExchangeEndpoint = exchangeSrv.URL

	result, err := src.Token()
	require.NoError(t, err)
	assert.Equal(t, "still-valid-token", result.AccessToken)
}

func TestFacebookTokenSource_Token_RefreshFailsExpired(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	exchangeSrv := httptest.NewServer(testhelpers.ErrorHandler(500, "internal error"))
	defer exchangeSrv.Close()

	token := &oauth2.Token{
		AccessToken: "expired-token",
		TokenType:   "bearer",
		Expiry:      time.Now().Add(-1 * time.Hour),
	}

	src := NewFacebookTokenSource("client-id", "client-secret", token, store, "test-account")
	src.ExchangeEndpoint = exchangeSrv.URL

	_, err := src.Token()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "token expired")
}

func TestFetchAndStorePages_Success(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	pagesData := []map[string]interface{}{
		{
			"id":          "page-123",
			"name":        "Test Page",
			"category":    "BUSINESS",
			"access_token": "page-token-123",
			"tasks":       []string{"MANAGE", "CREATE_CONTENT"},
		},
		{
			"id":          "page-456",
			"name":        "Another Page",
			"category":    "PERSONAL",
			"access_token": "page-token-456",
			"tasks":       []string{"MANAGE"},
		},
	}

	pagesSrv := httptest.NewServer(testhelpers.PagesHandler(pagesData))
	defer pagesSrv.Close()

	cfg := NewOAuthFlowConfig("appid", "appsecret", []string{}, store)
	cfg.PagesEndpoint = pagesSrv.URL

	err := store.SetUserToken("test-account", "user-access-token")
	require.NoError(t, err)

	pages, err := cfg.FetchAndStorePages(context.Background(), "test-account")
	require.NoError(t, err)
	assert.Len(t, pages, 2)
	assert.Equal(t, "page-123", pages[0].ID)
	assert.Equal(t, "Test Page", pages[0].Name)
	assert.Equal(t, "page-token-123", pages[0].AccessToken)
	assert.Equal(t, "page-456", pages[1].ID)

	pageToken1, err := store.GetPageToken("test-account", "page-123")
	require.NoError(t, err)
	assert.Equal(t, "page-token-123", pageToken1)

	pageToken2, err := store.GetPageToken("test-account", "page-456")
	require.NoError(t, err)
	assert.Equal(t, "page-token-456", pageToken2)
}

func TestFetchAndStorePages_EmptyList(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	pagesSrv := httptest.NewServer(testhelpers.PagesHandler([]map[string]interface{}{}))
	defer pagesSrv.Close()

	cfg := NewOAuthFlowConfig("appid", "appsecret", []string{}, store)
	cfg.PagesEndpoint = pagesSrv.URL

	err := store.SetUserToken("test-account", "user-access-token")
	require.NoError(t, err)

	pages, err := cfg.FetchAndStorePages(context.Background(), "test-account")
	require.NoError(t, err)
	assert.Len(t, pages, 0)
}

func TestFetchAndStorePages_APIError(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	pagesSrv := httptest.NewServer(testhelpers.ErrorHandler(500, "Internal server error"))
	defer pagesSrv.Close()

	cfg := NewOAuthFlowConfig("appid", "appsecret", []string{}, store)
	cfg.PagesEndpoint = pagesSrv.URL

	err := store.SetUserToken("test-account", "user-access-token")
	require.NoError(t, err)

	_, err = cfg.FetchAndStorePages(context.Background(), "test-account")
	assert.Error(t, err)
}

func TestGetTokenStatus_Valid(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	expiresAt := time.Now().Add(3 * 24 * time.Hour).Unix()
	debugSrv := httptest.NewServer(testhelpers.DebugTokenHandler(true, "user123", []string{"pages_manage_posts", "email"}, expiresAt))
	defer debugSrv.Close()

	cfg := NewOAuthFlowConfig("appid", "appsecret", []string{}, store)
	cfg.DebugEndpoint = debugSrv.URL + "/debug_token"

	err := store.SetUserToken("test-account", "valid-token")
	require.NoError(t, err)

	status, err := cfg.GetTokenStatus(context.Background(), "test-account")
	require.NoError(t, err)
	assert.True(t, status.IsValid)
	assert.Equal(t, []string{"pages_manage_posts", "email"}, status.Scopes)
	assert.True(t, status.RequiresRefresh, "token expiring in 3 days should require refresh")
	assert.Less(t, status.ExpiresInDays, int64(7))
}

func TestGetTokenStatus_Expired(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	debugSrv := httptest.NewServer(testhelpers.DebugTokenHandler(false, "", nil, 0))
	defer debugSrv.Close()

	cfg := NewOAuthFlowConfig("appid", "appsecret", []string{}, store)
	cfg.DebugEndpoint = debugSrv.URL + "/debug_token"

	err := store.SetUserToken("test-account", "expired-token")
	require.NoError(t, err)

	status, err := cfg.GetTokenStatus(context.Background(), "test-account")
	require.NoError(t, err)
	assert.False(t, status.IsValid)
}

func TestGetTokenStatus_TokenNotFound(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	cfg := NewOAuthFlowConfig("appid", "appsecret", []string{}, store)

	_, err := cfg.GetTokenStatus(context.Background(), "nonexistent-account")
	assert.Error(t, err)
}

func TestGetTokenStatus_ValidLongExpiry(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	expiresAt := time.Now().Add(50 * 24 * time.Hour).Unix()
	debugSrv := httptest.NewServer(testhelpers.DebugTokenHandler(true, "user123", []string{"pages_manage_posts"}, expiresAt))
	defer debugSrv.Close()

	cfg := NewOAuthFlowConfig("appid", "appsecret", []string{}, store)
	cfg.DebugEndpoint = debugSrv.URL + "/debug_token"

	err := store.SetUserToken("test-account", "valid-token")
	require.NoError(t, err)

	status, err := cfg.GetTokenStatus(context.Background(), "test-account")
	require.NoError(t, err)
	assert.True(t, status.IsValid)
	assert.False(t, status.RequiresRefresh, "token expiring in 50 days should not require refresh")
	assert.GreaterOrEqual(t, status.ExpiresInDays, int64(7))
}

func TestTokenRefresh_EndToEnd(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	exchangeSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "fb_exchange_token", r.URL.Query().Get("grant_type"))
		assert.Equal(t, "client-id", r.URL.Query().Get("client_id"))
		assert.Equal(t, "client-secret", r.URL.Query().Get("client_secret"))
		assert.Equal(t, "original-token", r.URL.Query().Get("fb_exchange_token"))

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"access_token": "refreshed-token",
			"token_type":   "bearer",
			"expires_in":   5184000,
		})
	}))
	defer exchangeSrv.Close()

	token := &oauth2.Token{
		AccessToken: "original-token",
		TokenType:   "bearer",
		Expiry:      time.Now().Add(2 * 24 * time.Hour),
	}

	src := NewFacebookTokenSource("client-id", "client-secret", token, store, "test-account")
	src.ExchangeEndpoint = exchangeSrv.URL

	result, err := src.Token()
	require.NoError(t, err)
	assert.Equal(t, "refreshed-token", result.AccessToken)

	stored, err := store.GetUserToken("test-account")
	require.NoError(t, err)
	assert.Equal(t, "refreshed-token", stored)

	metaStr, err := store.GetTokenMeta("test-account")
	require.NoError(t, err)
	assert.NotEmpty(t, metaStr)

	var meta TokenMetadata
	require.NoError(t, json.Unmarshal([]byte(metaStr), &meta))
	assert.Equal(t, "refreshed-token", meta.UserID)

	newExpiry := time.Now().Add(60 * 24 * time.Hour)
	debugSrv := httptest.NewServer(testhelpers.DebugTokenHandler(
		true, "user123", []string{"pages_manage_posts"}, newExpiry.Unix(),
	))
	defer debugSrv.Close()

	oauthCfg := NewOAuthFlowConfig("client-id", "client-secret", []string{}, store)
	oauthCfg.DebugEndpoint = debugSrv.URL + "/debug_token"

	status, err := oauthCfg.GetTokenStatus(context.Background(), "test-account")
	require.NoError(t, err)

	assert.True(t, status.IsValid, "status should be valid after refresh")
	assert.False(t, status.RequiresRefresh, "token with ~60 day expiry should not require refresh")
	assert.GreaterOrEqual(t, status.ExpiresInDays, int64(50), "expires_in_days should reflect ~60 day new expiry, not the original ~3 day expiry")
}

func TestFacebookTokenSource_StoresMetadataOnRefresh(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	exchangeSrv := httptest.NewServer(testhelpers.TokenExchangeHandler("new-token-with-meta", 5184000))
	defer exchangeSrv.Close()

	token := &oauth2.Token{
		AccessToken: "old-token",
		TokenType:   "bearer",
		Expiry:      time.Now().Add(1 * 24 * time.Hour),
	}

	src := NewFacebookTokenSource("client-id", "client-secret", token, store, "test-account")
	src.ExchangeEndpoint = exchangeSrv.URL

	_, err := src.Token()
	require.NoError(t, err)

	metaStr, err := store.GetTokenMeta("test-account")
	require.NoError(t, err)
	assert.NotEmpty(t, metaStr, "metadata should be stored in keyring after refresh")

	var meta TokenMetadata
	require.NoError(t, json.Unmarshal([]byte(metaStr), &meta))
	assert.Equal(t, "new-token-with-meta", meta.UserID)
}
