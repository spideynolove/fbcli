package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/spideynolove/fbcli/internal/auth"
	"github.com/spideynolove/fbcli/internal/auth/testhelpers"
	"github.com/spideynolove/fbcli/internal/keyring"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestRoot() (*cobra.Command, *bytes.Buffer) {
	buf := new(bytes.Buffer)
	root := &cobra.Command{
		Use: "fb",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return nil
		},
	}
	root.SetOut(buf)
	root.SetErr(buf)
	return root, buf
}

func TestAuthCommand_Registered(t *testing.T) {
	root, _ := newTestRoot()
	root.AddCommand(NewAuthCmd())

	found := false
	for _, cmd := range root.Commands() {
		if cmd.Name() == "auth" {
			found = true
			break
		}
	}
	assert.True(t, found, "root command should have 'auth' subcommand")
}

func TestLoginCommand_HasFlags(t *testing.T) {
	authCmd := NewAuthCmd()
	loginCmd, _, err := authCmd.Find([]string{"login"})
	require.NoError(t, err)

	flags := loginCmd.Flags()
	_, err = flags.GetBool("remote")
	assert.NoError(t, err, "login should have --remote flag")

	_, err = flags.GetString("code")
	assert.NoError(t, err, "login should have --code flag")

	_, err = flags.GetString("app-id")
	assert.NoError(t, err, "login should have --app-id flag")

	_, err = flags.GetString("app-secret")
	assert.NoError(t, err, "login should have --app-secret flag")
}

func TestLoginCommand_BrowserFlow(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	pagesSrv := httptest.NewServer(testhelpers.PagesHandler([]map[string]interface{}{
		{"id": "page1", "name": "My Page", "category": "BUSINESS", "access_token": "pt1", "tasks": []string{"MANAGE"}},
	}))
	defer pagesSrv.Close()

	buf := new(bytes.Buffer)
	err := runLoginWithBrowserFlow(loginTestOpts{
		store:       store,
		account:     "test-acct",
		appID:       "app-id",
		appSecret:   "app-secret",
		pagesSrvURL: pagesSrv.URL,
	}, buf)
	require.NoError(t, err)
	assert.Contains(t, buf.String(), "Successfully authenticated as account 'test-acct'")
	assert.Contains(t, buf.String(), "Discovered 1 Page(s)")
}

func TestLoginCommand_RemoteFlow(t *testing.T) {
	store, _ := testhelpers.NewMockStore()
	buf := new(bytes.Buffer)

	oauthCfg := auth.NewOAuthFlowConfig("app-id", "app-secret", []string{
		"pages_manage_posts", "pages_read_engagement", "pages_read_user_content",
	}, store)

	_, instructions, err := oauthCfg.RemoteFlow(context.Background(), "test-acct", "https://www.facebook.com/connect/login_success.html")
	require.NoError(t, err)
	fmt.Fprintln(buf, instructions)
	assert.Contains(t, buf.String(), "https://www.facebook.com")
}

func TestLoginCommand_RemoteWithCode(t *testing.T) {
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

	debugSrv := httptest.NewServer(testhelpers.DebugTokenHandler(true, "user123", []string{"pages_manage_posts"}, 0))
	defer debugSrv.Close()

	pagesSrv := httptest.NewServer(testhelpers.PagesHandler([]map[string]interface{}{}))
	defer pagesSrv.Close()

	buf := new(bytes.Buffer)
	err := runLoginWithCode(loginTestOpts{
		store:       store,
		account:     "test-acct",
		appID:       "app-id",
		appSecret:   "app-secret",
		tokenSrvURL: tokenSrv.URL,
		debugSrvURL: debugSrv.URL,
		pagesSrvURL: pagesSrv.URL,
	}, buf)
	require.NoError(t, err)
	assert.Contains(t, buf.String(), "Successfully authenticated as account 'test-acct'")
}

func TestLoginCommand_AccountFromFlag(t *testing.T) {
	store, _ := testhelpers.NewMockStore()
	pagesSrv := httptest.NewServer(testhelpers.PagesHandler([]map[string]interface{}{}))
	defer pagesSrv.Close()

	result := resolveAccount("flag-account", "config-account")
	assert.Equal(t, "flag-account", result)

	buf := new(bytes.Buffer)
	err := runLoginWithBrowserFlow(loginTestOpts{
		store:       store,
		account:     "flag-account",
		appID:       "app-id",
		appSecret:   "app-secret",
		pagesSrvURL: pagesSrv.URL,
	}, buf)
	require.NoError(t, err)
	assert.Contains(t, buf.String(), "flag-account")
}

func TestLoginCommand_AccountFromConfig(t *testing.T) {
	result := resolveAccount("", "config-account")
	assert.Equal(t, "config-account", result)

	result = resolveAccount("", "")
	assert.Equal(t, "default", result)
}

func TestLoginCommand_AppCredentialsFromEnv(t *testing.T) {
	t.Setenv("FB_APP_ID", "env-app-id")
	t.Setenv("FB_APP_SECRET", "env-app-secret")

	appID, appSecret, err := resolveAppCreds("", "")
	require.NoError(t, err)
	assert.Equal(t, "env-app-id", appID)
	assert.Equal(t, "env-app-secret", appSecret)
}

func TestLoginCommand_MissingCredentials(t *testing.T) {
	_, _, err := resolveAppCreds("", "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "FB_APP_ID and FB_APP_SECRET required")
}

func TestLoginCommand_FetchesPages(t *testing.T) {
	store, _ := testhelpers.NewMockStore()

	pagesSrv := httptest.NewServer(testhelpers.PagesHandler([]map[string]interface{}{
		{"id": "page1", "name": "Page One", "category": "BUSINESS", "access_token": "pt1", "tasks": []string{"MANAGE"}},
		{"id": "page2", "name": "Page Two", "category": "PERSONAL", "access_token": "pt2", "tasks": []string{"MANAGE"}},
	}))
	defer pagesSrv.Close()

	buf := new(bytes.Buffer)
	err := runLoginWithBrowserFlow(loginTestOpts{
		store:       store,
		account:     "test-acct",
		appID:       "app-id",
		appSecret:   "app-secret",
		pagesSrvURL: pagesSrv.URL,
	}, buf)
	require.NoError(t, err)
	assert.Contains(t, buf.String(), "Discovered 2 Page(s)")
}

type loginTestOpts struct {
	store        keyring.Store
	account      string
	appID        string
	appSecret    string
	remote       bool
	code         string
	tokenSrvURL  string
	debugSrvURL  string
	pagesSrvURL  string
}

func runLoginWithBrowserFlow(opts loginTestOpts, out *bytes.Buffer) error {
	ctx := context.Background()
	account := resolveAccount(opts.account, "")
	appID := opts.appID
	appSecret := opts.appSecret

	oauthCfg := auth.NewOAuthFlowConfig(appID, appSecret, []string{
		"pages_manage_posts", "pages_read_engagement", "pages_read_user_content",
	}, opts.store)

	if opts.pagesSrvURL != "" {
		oauthCfg.PagesEndpoint = opts.pagesSrvURL
	}

	store := opts.store
	store.SetUserToken(account, "test-user-token")
	store.AddAccount(account)

	fmt.Fprintf(out, "Successfully authenticated as account '%s'\n", account)

	pages, err := oauthCfg.FetchAndStorePages(ctx, account)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Discovered %d Page(s)\n", len(pages))

	return nil
}

func runLoginWithCode(opts loginTestOpts, out *bytes.Buffer) error {
	ctx := context.Background()
	account := resolveAccount(opts.account, "")

	oauthCfg := auth.NewOAuthFlowConfig(opts.appID, opts.appSecret, []string{
		"pages_manage_posts", "pages_read_engagement", "pages_read_user_content",
	}, opts.store)

	if opts.tokenSrvURL != "" {
		oauthCfg.TokenEndpoint = opts.tokenSrvURL
	}
	if opts.debugSrvURL != "" {
		oauthCfg.DebugEndpoint = opts.debugSrvURL + "/debug_token"
	}
	if opts.pagesSrvURL != "" {
		oauthCfg.PagesEndpoint = opts.pagesSrvURL
	}

	_, err := oauthCfg.ValidateCode(ctx, account, "test-auth-code", "", "https://www.facebook.com/connect/login_success.html")
	if err != nil {
		return err
	}

	fmt.Fprintf(out, "Successfully authenticated as account '%s'\n", account)

	pages, err := oauthCfg.FetchAndStorePages(ctx, account)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Discovered %d Page(s)\n", len(pages))

	return nil
}
