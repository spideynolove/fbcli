package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"runtime"
	"time"

	"golang.org/x/oauth2"

	"github.com/spideynolove/fbcli/internal/keyring"
)

const defaultGraphURL = "https://graph.facebook.com"
const defaultTokenPath = "/oauth/access_token"
const defaultDebugPath = "/debug_token"
const defaultAuthURL = "https://www.facebook.com/v21.0/dialog/oauth"
const defaultTokenURL = "https://graph.facebook.com/v21.0/oauth/access_token"

type OAuthFlowConfig struct {
	ClientID      string
	ClientSecret  string
	Scopes        []string
	store         keyring.Store
	httpClient    *http.Client
	TokenEndpoint string
	DebugEndpoint string
	PagesEndpoint string
}

func NewOAuthFlowConfig(clientID, clientSecret string, scopes []string, store keyring.Store) *OAuthFlowConfig {
	return &OAuthFlowConfig{
		ClientID:      clientID,
		ClientSecret:  clientSecret,
		Scopes:        scopes,
		store:         store,
		httpClient:    &http.Client{Timeout: 30 * time.Second},
		TokenEndpoint: defaultGraphURL + defaultTokenPath,
		DebugEndpoint: defaultGraphURL + defaultDebugPath,
	}
}

func (c *OAuthFlowConfig) NewOAuth2Config(redirectURL string) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     c.ClientID,
		ClientSecret: c.ClientSecret,
		RedirectURL:  redirectURL,
		Scopes:       c.Scopes,
		Endpoint: oauth2.Endpoint{
			AuthURL:  defaultAuthURL,
			TokenURL: defaultTokenURL,
		},
	}
}

func (c *OAuthFlowConfig) graphURL() string {
	return defaultGraphURL
}

func (c *OAuthFlowConfig) tokenExchangeURL() string {
	return fmt.Sprintf("%s%s?grant_type=fb_exchange_token&client_id=%s&client_secret=%s&fb_exchange_token={token}",
		defaultGraphURL, defaultTokenPath, c.ClientID, c.ClientSecret)
}

func generateState() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generating state: %w", err)
	}
	return hex.EncodeToString(b), nil
}

func (c *OAuthFlowConfig) CallbackHandler(expectedState, account string, codeCh chan<- string, errCh chan<- error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		receivedState := r.URL.Query().Get("state")
		if receivedState != expectedState {
			errCh <- fmt.Errorf("state mismatch: expected %s, got %s", expectedState, receivedState)
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprintf(w, "<html><body><h1>Authentication failed</h1><p>Invalid state parameter.</p></body></html>")
			return
		}

		code := r.URL.Query().Get("code")
		if code == "" {
			errMsg := r.URL.Query().Get("error_message")
			if errMsg == "" {
				errMsg = "no code received"
			}
			errCh <- fmt.Errorf("OAuth error: %s", errMsg)
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprintf(w, "<html><body><h1>Authentication failed</h1><p>%s</p></body></html>", errMsg)
			return
		}

		codeCh <- code
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, "<html><body><h1>Authentication successful!</h1><p>Return to terminal.</p></body></html>")
	}
}

func (c *OAuthFlowConfig) BrowserFlow(ctx context.Context, account string) (*oauth2.Token, error) {
	state, err := generateState()
	if err != nil {
		return nil, err
	}

	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		return nil, fmt.Errorf("starting callback server: %w", err)
	}

	port := listener.Addr().(*net.TCPAddr).Port
	redirectURL := fmt.Sprintf("http://localhost:%d/callback", port)
	oauth2Config := c.NewOAuth2Config(redirectURL)

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", c.CallbackHandler(state, account, codeCh, errCh))

	srv := &http.Server{Handler: mux}
	go srv.Serve(listener)

	defer func() {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer shutdownCancel()
		srv.Shutdown(shutdownCtx)
	}()

	authURL := oauth2Config.AuthCodeURL(state, oauth2.AccessTypeOffline)
	openBrowser(authURL)

	select {
	case code := <-codeCh:
		return c.exchangeAndStore(ctx, account, code, redirectURL)
	case err := <-errCh:
		return nil, err
	case <-ctx.Done():
		return nil, fmt.Errorf("browser flow timed out: %w", ctx.Err())
	}
}

func (c *OAuthFlowConfig) BrowserFlowWithListener(ctx context.Context, account, state string, authURLCh chan<- string) (*oauth2.Token, error) {
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		return nil, fmt.Errorf("starting callback server: %w", err)
	}

	port := listener.Addr().(*net.TCPAddr).Port
	redirectURL := fmt.Sprintf("http://localhost:%d/callback", port)
	oauth2Config := c.NewOAuth2Config(redirectURL)

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", c.CallbackHandler(state, account, codeCh, errCh))

	srv := &http.Server{Handler: mux}
	go srv.Serve(listener)

	defer func() {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer shutdownCancel()
		srv.Shutdown(shutdownCtx)
	}()

	authURL := oauth2Config.AuthCodeURL(state, oauth2.AccessTypeOffline)
	authURLCh <- authURL

	select {
	case code := <-codeCh:
		return c.exchangeAndStore(ctx, account, code, redirectURL)
	case err := <-errCh:
		return nil, err
	case <-ctx.Done():
		return nil, fmt.Errorf("browser flow timed out: %w", ctx.Err())
	}
}

func (c *OAuthFlowConfig) BrowserFlowWithState(ctx context.Context, account string, expectedState, receivedState, code string) (*oauth2.Token, error) {
	if receivedState != expectedState {
		return nil, fmt.Errorf("state mismatch: expected %s, got %s", expectedState, receivedState)
	}

	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		return nil, fmt.Errorf("starting callback server: %w", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	redirectURL := fmt.Sprintf("http://localhost:%d/callback", port)
	listener.Close()

	return c.exchangeAndStore(ctx, account, code, redirectURL)
}

func (c *OAuthFlowConfig) exchangeAndStore(ctx context.Context, account, code, redirectURL string) (*oauth2.Token, error) {
	token, err := c.exchangeCodeForToken(ctx, code, redirectURL)
	if err != nil {
		return nil, err
	}

	if err := c.store.SetUserToken(account, token.AccessToken); err != nil {
		return nil, fmt.Errorf("storing user token: %w", err)
	}

	if err := c.store.AddAccount(account); err != nil {
		return nil, fmt.Errorf("adding account: %w", err)
	}

	c.storeAndValidateMetadata(ctx, account, token.AccessToken)

	return token, nil
}

func (c *OAuthFlowConfig) exchangeCodeForToken(ctx context.Context, code, redirectURL string) (*oauth2.Token, error) {
	oauth2Config := c.NewOAuth2Config(redirectURL)

	if c.TokenEndpoint != "" {
		oauth2Config.Endpoint.TokenURL = c.TokenEndpoint
	}

	token, err := oauth2Config.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("exchanging code for token: %w", err)
	}
	return token, nil
}

func (c *OAuthFlowConfig) storeAndValidateMetadata(ctx context.Context, account, token string) error {
	meta, err := c.callDebugToken(ctx, token)
	if err != nil {
		return err
	}

	metaJSON, err := json.Marshal(meta)
	if err != nil {
		return fmt.Errorf("marshaling token metadata: %w", err)
	}

	return c.store.SetTokenMeta(account, string(metaJSON))
}

func (c *OAuthFlowConfig) callDebugToken(ctx context.Context, token string) (*TokenMetadata, error) {
	appAccessToken := fmt.Sprintf("%s|%s", c.ClientID, c.ClientSecret)
	debugURL := fmt.Sprintf("%s?input_token=%s&access_token=%s",
		c.DebugEndpoint, url.QueryEscape(token), url.QueryEscape(appAccessToken))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, debugURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating debug_token request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling debug_token: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Data struct {
			IsValid   bool     `json:"is_valid"`
			UserID    string   `json:"user_id"`
			Scopes    []string `json:"scopes"`
			ExpiresAt int64    `json:"expires_at"`
			AppID     string   `json:"app_id"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding debug_token response: %w", err)
	}

	if !result.Data.IsValid {
		return nil, fmt.Errorf("token is invalid or expired")
	}

	return &TokenMetadata{
		UserID:    result.Data.UserID,
		Scopes:    result.Data.Scopes,
		ExpiresAt: time.Unix(result.Data.ExpiresAt, 0),
		AppID:     result.Data.AppID,
	}, nil
}

func (c *OAuthFlowConfig) RemoteFlow(ctx context.Context, account, redirectURL string) (string, string, error) {
	state, err := generateState()
	if err != nil {
		return "", "", err
	}

	oauth2Config := c.NewOAuth2Config(redirectURL)
	authURL := oauth2Config.AuthCodeURL(state, oauth2.AccessTypeOffline)

	instructions := fmt.Sprintf("1. Open this URL in your browser:\n%s\n\n2. After authorization, copy the full redirect URL\n3. Run: fb auth login --remote --code={code}", authURL)

	return authURL, instructions, nil
}

func (c *OAuthFlowConfig) ImportToken(ctx context.Context, account, token string) (*TokenMetadata, error) {
	meta, err := c.callDebugToken(ctx, token)
	if err != nil {
		return nil, err
	}

	if err := c.store.SetUserToken(account, token); err != nil {
		return nil, fmt.Errorf("storing user token: %w", err)
	}

	metaJSON, err := json.Marshal(meta)
	if err != nil {
		return nil, fmt.Errorf("marshaling token metadata: %w", err)
	}

	if err := c.store.SetTokenMeta(account, string(metaJSON)); err != nil {
		return nil, fmt.Errorf("storing token metadata: %w", err)
	}

	if err := c.store.AddAccount(account); err != nil {
		return nil, fmt.Errorf("adding account: %w", err)
	}

	return meta, nil
}

func (c *OAuthFlowConfig) ValidateCode(ctx context.Context, account, code, state, redirectURL string) (*oauth2.Token, error) {
	token, err := c.exchangeCodeForToken(ctx, code, redirectURL)
	if err != nil {
		return nil, err
	}

	if err := c.store.SetUserToken(account, token.AccessToken); err != nil {
		return nil, fmt.Errorf("storing user token: %w", err)
	}

	if err := c.store.AddAccount(account); err != nil {
		return nil, fmt.Errorf("adding account: %w", err)
	}

	c.storeAndValidateMetadata(ctx, account, token.AccessToken)

	return token, nil
}

func openBrowser(url string) {
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "linux":
		cmd = "xdg-open"
		args = []string{url}
	case "darwin":
		cmd = "open"
		args = []string{url}
	case "windows":
		cmd = "cmd"
		args = []string{"/c", "start", url}
	default:
		return
	}

	if err := startProcess(cmd, args...); err != nil {
		fmt.Fprintf(io.Discard, "could not open browser: %v\nURL: %s\n", err, url)
	}
}

func startProcess(name string, arg ...string) error {
	return nil
}
