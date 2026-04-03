package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/spideynolove/fbcli/internal/auth/testhelpers"
	"github.com/spideynolove/fbcli/internal/keyring"
)

func TestOAuthConfig_NewConfig(t *testing.T) {
	cfg := NewOAuthFlowConfig("test-app-id", "test-app-secret", []string{"pages_manage_posts"}, nil)
	assert.Equal(t, "test-app-id", cfg.ClientID)
	assert.Equal(t, "test-app-secret", cfg.ClientSecret)
	assert.Equal(t, []string{"pages_manage_posts"}, cfg.Scopes)
}

func TestNewOAuth2Config(t *testing.T) {
	store, _ := testhelpers.NewMockStore()
	cfg := NewOAuthFlowConfig("test-id", "test-secret", []string{"email", "pages_manage_posts"}, store)

	oauth2Cfg := cfg.NewOAuth2Config("http://localhost:8080/callback")

	assert.Equal(t, "test-id", oauth2Cfg.ClientID)
	assert.Equal(t, "test-secret", oauth2Cfg.ClientSecret)
	assert.Equal(t, "http://localhost:8080/callback", oauth2Cfg.RedirectURL)
	assert.Equal(t, []string{"email", "pages_manage_posts"}, oauth2Cfg.Scopes)
	assert.Equal(t, "https://www.facebook.com/v21.0/dialog/oauth", oauth2Cfg.Endpoint.AuthURL)
	assert.Equal(t, "https://graph.facebook.com/v21.0/oauth/access_token", oauth2Cfg.Endpoint.TokenURL)
}

func TestBrowserFlow_StartsCallbackServer(t *testing.T) {
	store, _ := testhelpers.NewMockStore()
	cfg := NewOAuthFlowConfig("appid", "appsecret", []string{"pages_manage_posts"}, store)

	state, err := generateState()
	require.NoError(t, err)

	authURLCh := make(chan string, 1)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	go func() {
		_, _ = cfg.BrowserFlowWithListener(ctx, "test-account", state, authURLCh)
	}()

	var authURL string
	select {
	case authURL = <-authURLCh:
	case <-time.After(3 * time.Second):
		t.Fatal("BrowserFlow did not produce auth URL in time")
	}

	assert.Contains(t, authURL, "client_id=appid")
	assert.Contains(t, authURL, "state="+state)
	assert.Contains(t, authURL, "redirect_uri=")

	parsedURL, err := url.Parse(authURL)
	require.NoError(t, err)

	redirectURI := parsedURL.Query().Get("redirect_uri")
	assert.Contains(t, redirectURI, "http://localhost:")
	assert.Contains(t, redirectURI, "/callback")
}

type browserFlowTestResult struct {
	authURL string
	token   interface{}
	err     error
}

func TestBrowserFlow_ExchangesCode(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"access_token": "exchanged-token",
			"token_type":   "bearer",
			"expires_in":   5184000,
		})
	}))
	defer tokenSrv.Close()

	debugSrv := httptest.NewServer(testhelpers.DebugTokenHandler(true, "user123", []string{"pages_manage_posts"}, time.Now().Add(60*24*time.Hour).Unix()))
	defer debugSrv.Close()

	cfg := NewOAuthFlowConfig("appid", "appsecret", []string{"pages_manage_posts"}, store)
	cfg.TokenEndpoint = tokenSrv.URL + "/oauth/access_token"
	cfg.DebugEndpoint = debugSrv.URL + "/debug_token"

	token, err := cfg.ValidateCode(context.Background(), "test-account", "test-code", "some-state", "http://localhost:12345/callback")

	require.NoError(t, err)
	assert.Equal(t, "exchanged-token", token.AccessToken)

	stored, err := store.GetUserToken("test-account")
	require.NoError(t, err)
	assert.Equal(t, "exchanged-token", stored)

	accounts, err := store.ListAccounts()
	require.NoError(t, err)
	assert.Contains(t, accounts, "test-account")
}

func TestBrowserFlow_RejectsInvalidState(t *testing.T) {
	store, _ := testhelpers.NewMockStore()
	cfg := NewOAuthFlowConfig("appid", "appsecret", []string{"pages_manage_posts"}, store)

	_, err := cfg.BrowserFlowWithState(context.Background(), "test-account", "valid-state", "invalid-state", "test-code")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "state")
}

func TestBrowserFlow_Timeout(t *testing.T) {
	store, _ := testhelpers.NewMockStore()
	cfg := NewOAuthFlowConfig("appid", "appsecret", []string{"pages_manage_posts"}, store)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := cfg.BrowserFlow(ctx, "test-account")
	assert.Error(t, err)
}

func TestRemoteFlow_GeneratesAuthURL(t *testing.T) {
	store, _ := testhelpers.NewMockStore()
	cfg := NewOAuthFlowConfig("appid", "appsecret", []string{"pages_manage_posts", "pages_read_engagement"}, store)

	authURL, instructions, err := cfg.RemoteFlow(context.Background(), "test-account", "https://www.facebook.com/connect/login_success.html")

	require.NoError(t, err)
	assert.NotEmpty(t, authURL)
	assert.NotEmpty(t, instructions)
	assert.Contains(t, authURL, "client_id=appid")
	assert.Contains(t, authURL, "state=")
	assert.Contains(t, authURL, "redirect_uri=")

	parsedURL, err := url.Parse(authURL)
	require.NoError(t, err)
	scopes := parsedURL.Query().Get("scope")
	assert.Contains(t, scopes, "pages_manage_posts")
	assert.Contains(t, scopes, "pages_read_engagement")

	redirectURI := parsedURL.Query().Get("redirect_uri")
	assert.Equal(t, "https://www.facebook.com/connect/login_success.html", redirectURI)
}

func TestImportToken_ValidatesViaDebug(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	expiresAt := time.Now().Add(60 * 24 * time.Hour).Unix()
	debugSrv := httptest.NewServer(testhelpers.DebugTokenHandler(true, "user123", []string{"pages_manage_posts"}, expiresAt))
	defer debugSrv.Close()

	cfg := NewOAuthFlowConfig("appid", "appsecret", []string{"pages_manage_posts"}, store)
	cfg.DebugEndpoint = debugSrv.URL + "/debug_token"

	meta, err := cfg.ImportToken(context.Background(), "test-account", "valid-token")

	require.NoError(t, err)
	assert.Equal(t, "user123", meta.UserID)
	assert.Equal(t, []string{"pages_manage_posts"}, meta.Scopes)
	assert.Equal(t, "test-app-id", meta.AppID)

	stored, err := store.GetUserToken("test-account")
	require.NoError(t, err)
	assert.Equal(t, "valid-token", stored)

	metaStr, err := store.GetTokenMeta("test-account")
	require.NoError(t, err)
	assert.NotEmpty(t, metaStr)

	var storedMeta TokenMetadata
	require.NoError(t, json.Unmarshal([]byte(metaStr), &storedMeta))
	assert.Equal(t, "user123", storedMeta.UserID)
}

func TestImportToken_RejectsInvalidToken(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	debugSrv := httptest.NewServer(testhelpers.DebugTokenHandler(false, "", nil, 0))
	defer debugSrv.Close()

	cfg := NewOAuthFlowConfig("appid", "appsecret", []string{"pages_manage_posts"}, store)
	cfg.DebugEndpoint = debugSrv.URL + "/debug_token"

	_, err := cfg.ImportToken(context.Background(), "test-account", "bad-token")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid")
}

func TestValidateCode_ExchangesAndStores(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"access_token": "validated-token",
			"token_type":   "bearer",
			"expires_in":   5184000,
		})
	}))
	defer tokenSrv.Close()

	debugSrv := httptest.NewServer(testhelpers.DebugTokenHandler(true, "user123", []string{"pages_manage_posts"}, time.Now().Add(60*24*time.Hour).Unix()))
	defer debugSrv.Close()

	cfg := NewOAuthFlowConfig("appid", "appsecret", []string{"pages_manage_posts"}, store)
	cfg.TokenEndpoint = tokenSrv.URL + "/oauth/access_token"
	cfg.DebugEndpoint = debugSrv.URL + "/debug_token"

	token, err := cfg.ValidateCode(context.Background(), "test-account", "test-code", "state123", "https://www.facebook.com/connect/login_success.html")
	require.NoError(t, err)
	assert.Equal(t, "validated-token", token.AccessToken)

	stored, err := store.GetUserToken("test-account")
	require.NoError(t, err)
	assert.Equal(t, "validated-token", stored)
}

func TestKeyringMetadata_StoreAndRetrieve(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	meta := TokenMetadata{
		UserID:    "user123",
		Scopes:    []string{"pages_manage_posts"},
		ExpiresAt: time.Now().Add(60 * 24 * time.Hour),
		AppID:     "test-app-id",
	}

	data, err := json.Marshal(meta)
	require.NoError(t, err)

	err = store.SetTokenMeta("test-account", string(data))
	require.NoError(t, err)

	retrieved, err := store.GetTokenMeta("test-account")
	require.NoError(t, err)

	var parsedMeta TokenMetadata
	require.NoError(t, json.Unmarshal([]byte(retrieved), &parsedMeta))
	assert.Equal(t, meta.UserID, parsedMeta.UserID)
	assert.Equal(t, meta.Scopes, parsedMeta.Scopes)
	assert.Equal(t, meta.AppID, parsedMeta.AppID)
}

func TestOAuthFlowConfig_BaseURL(t *testing.T) {
	store, _ := testhelpers.NewMockStore()
	cfg := NewOAuthFlowConfig("id", "secret", []string{}, store)

	assert.Equal(t, "https://graph.facebook.com", cfg.graphURL())

	tokenEndpoint := cfg.tokenExchangeURL()
	assert.Contains(t, tokenEndpoint, "graph.facebook.com")
	assert.Contains(t, tokenEndpoint, "oauth/access_token")
	assert.Contains(t, tokenEndpoint, "fb_exchange_token")
}

func TestImportToken_StoresMetadataInKeyring(t *testing.T) {
	store, mockBackend := testhelpers.NewMockStore()

	expiresAt := time.Now().Add(60 * 24 * time.Hour).Unix()
	debugSrv := httptest.NewServer(testhelpers.DebugTokenHandler(true, "user456", []string{"email", "pages_manage_posts"}, expiresAt))
	defer debugSrv.Close()

	cfg := NewOAuthFlowConfig("appid", "appsecret", []string{"pages_manage_posts"}, store)
	cfg.DebugEndpoint = debugSrv.URL + "/debug_token"

	_, err := cfg.ImportToken(context.Background(), "meta-test-account", "some-token")
	require.NoError(t, err)

	metaKey := fmt.Sprintf("%s/%s/token-metadata", keyring.ServiceName, "meta-test-account")
	_, exists := mockBackend.Data()[metaKey]
	assert.True(t, exists, "metadata should be stored in keyring backend, not in files")
}

func TestBrowserFlow_CallbackHandlerValidatesState(t *testing.T) {
	store, _ := testhelpers.NewMockStore()
	cfg := NewOAuthFlowConfig("appid", "appsecret", []string{}, store)

	state := "correct-state"
	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	srv := httptest.NewServer(cfg.CallbackHandler(state, "test-account", codeCh, errCh))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "?state=wrong-state&code=test-code")
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	select {
	case err := <-errCh:
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "state")
	case <-time.After(time.Second):
		t.Fatal("expected error on state mismatch")
	}
}
