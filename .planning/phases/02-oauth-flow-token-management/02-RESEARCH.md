# Phase 2: OAuth Flow & Token Management - Research

**Researched:** 2026-04-03
**Domain:** OAuth 2.0 authentication, Facebook Graph API token management, Go CLI patterns
**Confidence:** HIGH

## Summary

Phase 2 implements the complete OAuth authentication flow for fbcli, enabling users to authenticate with Facebook via browser or manual token import, store credentials securely in the OS keyring, and manage page access tokens. The phase builds on Phase 1's keyring storage infrastructure to implement Facebook-specific token management patterns.

**Primary recommendation:** Use `golang.org/x/oauth2` with a custom `TokenSource` that implements Facebook's non-standard token exchange pattern (`fb_exchange_token`). Implement browser OAuth flow with a local callback server, manual/remote auth flow for headless environments, and page token derivation via the `/me/accounts` endpoint.

## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| **R1.1** | Browser-based OAuth 2.0 login flow | golang.org/x/oauth2 provides Facebook endpoint; local callback server pattern documented |
| **R1.2** | Manual token import for remote/headless auth | Manual flow instructions from Meta docs; token validation via debug_token endpoint |
| **R1.4** | Page access token derivation and storage | `/me/accounts` endpoint returns page tokens; storage schema defined in keyring research |
| **R1.5** | Token inspection and expiry warnings | `debug_token` endpoint provides scopes and expiry; warning pattern defined |
| **R1.6** | Token refresh via Facebook exchange endpoint | `fb_exchange_token` flow documented; custom TokenSource pattern required |
| **R2.1** | List Pages user can administer | `/me/accounts` endpoint with pagination; tasks field for permission checking |
| **R2.3** | Set default Page context | Config storage pattern from Phase 1; page selection via flag/env/config |

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `golang.org/x/oauth2` | current (via go.mod) | OAuth 2.0 client implementation | Official Go extended library; Facebook endpoint built-in; custom TokenSource interface |
| `golang.org/x/oauth2/facebook` | current | Facebook-specific OAuth endpoints | Pre-configured Auth and Token URLs for Meta's OAuth v3.2 dialog |
| `github.com/go-resty/resty/v3` | v3 | HTTP client for token exchange | Chainable API, built-in retry, JSON auto-marshal for API calls |
| `github.com/zalando/go-keyring` | v0.2.8 (in go.mod) | OS keyring storage | Already integrated in Phase 1; pure Go, no CGO |
| `github.com/spf13/cobra` | v1.10.2 (in go.mod) | CLI command structure | Already integrated; command tree pattern |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `github.com/stretchr/testify` | v1.11.1 (in go.mod) | Test assertions | Unit and integration tests for auth flow |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `golang.org/x/oauth2` | Custom OAuth implementation | x/oauth2 is battle-tested; custom implementation requires handling edge cases (state CSRF, token parsing) |
| Local callback server | Manual token copy-paste only | Browser flow is better UX; manual required for headless/remote environments |

**Installation:**
```bash
# No new packages needed - all dependencies already in go.mod from Phase 1
# oauth2 will be added when first imported
go get golang.org/x/oauth2
go get golang.org/x/oauth2/facebook
```

**Version verification:**
```bash
# Go packages follow Go versioning - latest compatible versions will be pulled
go mod tidy
```

## Architecture Patterns

### Recommended Package Structure

```
internal/auth/
├── oauth.go           # OAuth configuration and flow helpers
├── oauth_test.go      # Tests for OAuth flow
├── token.go           # Custom TokenSource implementation
├── token_test.go      # Token exchange and refresh tests
├── types.go           # Auth data structures (Token, Account, Page)
└── mocks/             # Generated mocks for interfaces

internal/cmd/auth/
├── login.go           # fb auth login command
├── login_test.go      # Login command tests
├── logout.go          # fb auth logout command
├── status.go          # fb auth status command
├── page.go            # fb auth page list/use commands
└── page_test.go       # Page command tests
```

### Pattern 1: Browser OAuth Flow with Local Callback Server

**What:** Spawn a local HTTP server to receive OAuth callback, open browser, capture authorization code.

**When to use:** Standard `fb auth login` command on desktop systems with browser access.

**Example:**
```go
// Source: golang.org/x/oauth2 + Meta OAuth docs

package auth

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/facebook"
)

type OAuthConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       []string
}

func (c *OAuthConfig) NewConfig() *oauth2.Config {
	return &oauth2.Config{
		ClientID:     c.ClientID,
		ClientSecret: c.ClientSecret,
		RedirectURL:  c.RedirectURL,
		Scopes:       c.Scopes,
		Endpoint:     facebook.Endpoint,
	}
}

func (c *OAuthConfig) BrowserFlow(ctx context.Context) (*oauth2.Token, error) {
	config := c.NewConfig()

	// Generate random state for CSRF protection
	state := randomState()

	// Start local callback server
	codeCh := make(chan string)
	errCh := make(chan error)

	server := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/callback" {
				http.NotFound(w, r)
				return
			}

			// Verify state
			if r.URL.Query().Get("state") != state {
				errCh <- fmt.Errorf("invalid state parameter")
				return
			}

			code := r.URL.Query().Get("code")
			if code == "" {
				errCh <- fmt.Errorf("no code in callback")
				return
			}

			// Send success response
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusOK)
			fmt.Fprintf(w, "<html><body>Authentication successful! You can close this window.</body></html>")

			codeCh <- code
		}),
	}

	// Find available port
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		return nil, fmt.Errorf("finding available port: %w", err)
	}

	// Update redirect URL with actual port
	port := listener.Addr().(*net.TCPAddr).Port
	c.RedirectURL = fmt.Sprintf("http://localhost:%d/callback", port)
	config.RedirectURL = c.RedirectURL

	// Start server in background
	go func() {
		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			errCh <- fmt.Errorf("callback server error: %w", err)
		}
	}()
	defer server.Shutdown(ctx)

	// Open browser
	authURL := config.AuthCodeURL(state, oauth2.AccessTypeOffline)
	if err := openBrowser(authURL); err != nil {
		return nil, fmt.Errorf("opening browser: %w", err)
	}

	// Wait for callback or timeout
	select {
	case code := <-codeCh:
		// Exchange code for token
		return config.Exchange(ctx, code)
	case err := <-errCh:
		return nil, err
	case <-time.After(5 * time.Minute):
		return nil, fmt.Errorf("authentication timed out")
	}
}

func openBrowser(url string) error {
	// Platform-specific browser opening
	// Linux: xdg-open
	// macOS: open
	// Windows: start
	cmd := exec.Command("xdg-open", url)
	return cmd.Start()
}

func randomState() string {
	// Generate cryptographically random state string
	// Implementation omitted for brevity
	return "random-state-string"
}
```

### Pattern 2: Custom TokenSource for Facebook Token Exchange

**What:** Implement `oauth2.TokenSource` interface that proactively exchanges tokens before expiry.

**When to use:** All API calls requiring Facebook access tokens.

**Example:**
```go
// Source: Meta token exchange docs + x/oauth2 patterns

package auth

import (
	"context"
	"net/http"
	"time"

	"golang.org/x/oauth2"
)

// FacebookTokenSource implements oauth2.TokenSource with Facebook-specific refresh logic
type FacebookTokenSource struct {
	clientID     string
	clientSecret string
	token        *oauth2.Token
	keyring      KeyringStore
	account      string
	httpClient   *http.Client
}

// NewFacebookTokenSource creates a TokenSource that auto-refreshes via fb_exchange_token
func NewFacebookTokenSource(clientID, clientSecret string, token *oauth2.Token, keyring KeyringStore, account string) *FacebookTokenSource {
	return &FacebookTokenSource{
		clientID:     clientID,
		clientSecret: clientSecret,
		token:        token,
		keyring:      keyring,
		account:      account,
		httpClient:   &http.Client{Timeout: 30 * time.Second},
	}
}

// Token returns the current token, exchanging it if near expiry
func (f *FacebookTokenSource) Token() (*oauth2.Token, error) {
	// Facebook long-lived tokens last 60 days
	// Proactively refresh if within 7 days of expiry
	if f.token.Expiry.Sub(time.Now()) < 7*24*time.Hour {
		newToken, err := f.exchangeToken()
		if err != nil {
			// If exchange fails, return existing token if still valid
			if f.token.Valid() {
				return f.token, nil
			}
			return nil, err
		}

		// Update stored token
		f.token = newToken
		if err := f.keyring.SetUserToken(f.account, newToken.AccessToken); err != nil {
			return nil, fmt.Errorf("storing refreshed token: %w", err)
		}
	}

	return f.token, nil
}

// exchangeToken calls Facebook's fb_exchange_token endpoint
func (f *FacebookTokenSource) exchangeToken() (*oauth2.Token, error) {
	// GET /oauth/access_token
	// ?grant_type=fb_exchange_token
	// &client_id={app-id}
	// &client_secret={app-secret}
	// &fb_exchange_token={short-lived-token}

	url := fmt.Sprintf(
		"https://graph.facebook.com/oauth/access_token?grant_type=fb_exchange_token&client_id=%s&client_secret=%s&fb_exchange_token=%s",
		f.clientID,
		f.clientSecret,
		f.token.AccessToken,
	)

	resp, err := f.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("requesting token exchange: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token exchange failed with status %d", resp.StatusCode)
	}

	var result struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding exchange response: %w", err)
	}

	return &oauth2.Token{
		AccessToken: result.AccessToken,
		Expiry:      time.Now().Add(time.Duration(result.ExpiresIn) * time.Second),
	}, nil
}
```

### Pattern 3: Page Token Derivation and Storage

**What:** Fetch accessible pages via `/me/accounts`, extract page tokens, store in keyring.

**When to use:** After successful user authentication in `fb auth login`.

**Example:**
```go
// Source: Meta Pages API docs

package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/spideynolove/fbcli/internal/keyring"
)

type Page struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Category     string   `json:"category"`
	AccessToken  string   `json:"access_token"`
	Perms        []string `json:"perms"`
	Tasks        []string `json:"tasks"`
}

type PagesResponse struct {
	Data   []Page `json:"data"`
	Paging Paging `json:"paging"`
}

type Paging struct {
	Next string `json:"next"`
}

// FetchAndStorePages retrieves accessible pages and stores their tokens
func (a *AuthManager) FetchAndStorePages(ctx context.Context, account string) ([]Page, error) {
	userToken, err := a.keyring.GetUserToken(account)
	if err != nil {
		return nil, fmt.Errorf("getting user token: %w", err)
	}

	// Call /me/accounts endpoint
	url := "https://graph.facebook.com/me/accounts?access_token=" + userToken

	resp, err := a.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetching pages: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("pages API returned status %d", resp.StatusCode)
	}

	var pagesResp PagesResponse
	if err := json.NewDecoder(resp.Body).Decode(&pagesResp); err != nil {
		return nil, fmt.Errorf("decoding pages response: %w", err)
	}

	// Store each page token
	for _, page := range pagesResp.Data {
		if err := a.keyring.SetPageToken(account, page.ID, page.AccessToken); err != nil {
			return nil, fmt.Errorf("storing page token for %s: %w", page.ID, err)
		}
	}

	return pagesResp.Data, nil
}
```

### Anti-Patterns to Avoid

- **Using standard oauth2.ReuseTokenSource:** Facebook doesn't return refresh_token, so standard auto-refresh will fail silently. Use custom TokenSource.
- **Storing tokens in plaintext:** Always use keyring storage from Phase 1, never environment variables or config files.
- **Hardcoding OAuth callback port:** Use `localhost:0` to find available port dynamically.
- **Ignoring token expiry warnings:** Warn users when token < 7 days from expiry via `fb auth status`.
- **Assuming page tokens inherit user scopes:** Page tokens have separate scopes; check `tasks` field for permissions.

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| OAuth URL generation and state management | Manual string concatenation | `golang.org/x/oauth2.Config.AuthCodeURL()` | CSRF protection, proper URL encoding, tested |
| Token exchange HTTP calls | Manual HTTP requests | `oauth2.Config.Exchange()` | Handles error responses, token parsing, retry logic |
| Local HTTP callback server | Manual net/http code | Standard `http.Server` with channel pattern | Clean shutdown, timeout handling, concurrent safety |
| Browser opening | OS-specific commands | `exec.Command("xdg-open")` with fallback | Cross-platform compatibility, error handling |
| Token expiry calculation | Manual time arithmetic | `token.Expiry.Sub(time.Now())` | Clear intent, timezone-safe |
| Keyring storage | File-based token storage | Phase 1 KeyringStore | OS-level security, multi-platform, already implemented |

**Key insight:** OAuth is a solved security protocol. Custom implementations risk CSRF vulnerabilities, timing attacks, and token leakage. The x/oauth2 library is actively maintained by the Go team and handles edge cases.

## Common Pitfalls

### Pitfall 1: Token Exchange Doesn't Return Refresh Token

**What goes wrong:** Standard OAuth libraries expect `refresh_token` field in token response. Facebook doesn't provide this.

**Why it happens:** Meta uses a proprietary token exchange system (`fb_exchange_token`) instead of standard OAuth 2.0 refresh tokens.

**How to avoid:** Implement custom `TokenSource` that proactively calls exchange endpoint when token is within 7 days of expiry. Never use `oauth2.ReuseTokenSource` directly.

**Warning signs:** Tokens expire after 60 days with no auto-refresh, API calls start returning 190 error code.

### Pitfall 2: Page Token Scope Mismatch

**What goes wrong:** User token has required scopes, but page operations fail with permission denied.

**Why it happens:** Page tokens inherit from user token but user must have specific tasks assigned on the Page (e.g., `MANAGE_CONTENT`, `MODERATE_CONTENT`).

**How to avoid:** After fetching pages via `/me/accounts`, check `tasks` field for each page. Warn if required tasks are missing.

**Warning signs:** API error code 200 (permission denied) on page operations despite valid user token.

### Pitfall 3: Silent Token Expiry in CI/Headless Environments

**What goes wrong:** Automated scripts fail after 60 days when tokens expire.

**Why it happens:** Headless environments can't run browser OAuth flow; manual token import requires human intervention.

**How to avoid:** Implement `fb auth login --remote` for manual token import. Provide clear instructions for token refresh via Meta's developer tools.

**Warning signs:** CI jobs start failing after working for months, error 190 (session expired).

### Pitfall 4: Cobra PersistentPreRunE Doesn't Chain

**What goes wrong:** Auth loading hook in root command doesn't run for child commands.

**Why it happens:** Cobra's default behavior doesn't chain `PersistentPreRunE` hooks when child defines its own.

**How to avoid:** Set `cobra.EnableTraverseRunHooks = true` in root command initialization.

**Warning signs:** Nil pointer errors when accessing auth context in subcommands.

### Pitfall 5: Browser Opening Fails on Headless Systems

**What goes wrong:** `fb auth login` hangs trying to open browser on SSH session.

**Why it happens:** No display server available, `xdg-open` fails silently.

**How to avoid:** Detect non-interactive environment (no TTY, no DISPLAY). Provide `--remote` flag for manual flow. Show clear error message.

**Warning signs:** Command hangs after "Opening browser..." message.

## Code Examples

Verified patterns from official sources:

### Browser OAuth Flow Initialization

```go
// Source: https://pkg.go.dev/golang.org/x/oauth2
// Source: https://developers.facebook.com/docs/facebook-login/web

import (
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/facebook"
)

var oAuthConfig = &oauth2.Config{
	ClientID:     os.Getenv("FB_APP_ID"),
	ClientSecret: os.Getenv("FB_APP_SECRET"),
	RedirectURL:  "http://localhost:8080/callback",
	Scopes:       []string{"pages_manage_posts", "pages_read_engagement"},
	Endpoint:     facebook.Endpoint,
}

// Generate auth URL
func authURL(state string) string {
	return oAuthConfig.AuthCodeURL(state, oauth2.AccessTypeOffline)
}
```

### Manual Token Import with Validation

```go
// Source: https://developers.facebook.com/docs/facebook-login/guides/access-tokens/debugging

func (a *AuthManager) ImportToken(ctx context.Context, account, token string) error {
	// Validate token via debug_token endpoint
	url := fmt.Sprintf(
		"https://graph.facebook.com/debug_token?input_token=%s&access_token=%s|%s",
		token,
		os.Getenv("FB_APP_ID"),
		os.Getenv("FB_APP_SECRET"),
	)

	resp, err := a.httpClient.Get(url)
	if err != nil {
		return fmt.Errorf("validating token: %w", err)
	}
	defer resp.Body.Close()

	var debugResp struct {
		Data struct {
			IsValid    bool     `json:"is_valid"`
			ExpiresAt  int64    `json:"expires_at"`
			Scopes     []string `json:"scopes"`
			UserID     string   `json:"user_id"`
			AppID      string   `json:"app_id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&debugResp); err != nil {
		return fmt.Errorf("decoding debug response: %w", err)
	}

	if !debugResp.Data.IsValid {
		return fmt.Errorf("token is invalid")
	}

	// Store token
	if err := a.keyring.SetUserToken(account, token); err != nil {
		return fmt.Errorf("storing token: %w", err)
	}

	// Store metadata
	metadata := TokenMetadata{
		UserID:    debugResp.Data.UserID,
		Scopes:    debugResp.Data.Scopes,
		ExpiresAt: time.Unix(debugResp.Data.ExpiresAt, 0),
	}
	return a.storeMetadata(account, metadata)
}
```

### Token Status Inspection

```go
// Source: Meta debug_token endpoint docs

type TokenStatus struct {
	IsValid      bool      `json:"is_valid"`
	ExpiresAt    time.Time `json:"expires_at"`
	Scopes       []string  `json:"scopes"`
	ExpiresIn    int64     `json:"expires_in_days"`
	RequiresRefresh bool   `json:"requires_refresh"`
}

func (a *AuthManager) GetTokenStatus(ctx context.Context, account string) (*TokenStatus, error) {
	token, err := a.keyring.GetUserToken(account)
	if err != nil {
		return nil, fmt.Errorf("getting token: %w", err)
	}

	// Call debug_token
	url := fmt.Sprintf(
		"https://graph.facebook.com/debug_token?input_token=%s",
		token,
	)

	resp, err := a.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("debugging token: %w", err)
	}
	defer resp.Body.Close()

	var debugResp struct {
		Data struct {
			IsValid   bool     `json:"is_valid"`
			ExpiresAt int64    `json:"expires_at"`
			Scopes    []string `json:"scopes"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&debugResp); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	expiresAt := time.Unix(debugResp.Data.ExpiresAt, 0)
	expiresIn := int64(time.Until(expiresAt).Hours() / 24)

	return &TokenStatus{
		IsValid:        debugResp.Data.IsValid,
		ExpiresAt:      expiresAt,
		Scopes:         debugResp.Data.Scopes,
		ExpiresIn:      expiresIn,
		RequiresRefresh: expiresIn < 7,
	}, nil
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Manual token copy-paste only | Browser OAuth flow with local callback | 2020+ | Better UX, security (state parameter) |
| Short-lived tokens (1-2 hours) | Long-lived tokens (60 days) | 2019 | Fewer re-auths, but custom refresh needed |
| Standard OAuth refresh tokens | Facebook `fb_exchange_token` endpoint | Ongoing | Must implement custom TokenSource |
| Single account only | Multi-account with keyring prefixes | Modern pattern | Required for agent automation |

**Deprecated/outdated:**
- **Facebook OAuth v1.0:** Replaced by OAuth v2.0; use `golang.org/x/oauth2/facebook` endpoint
- **Implicit grant flow:** Security risk; use authorization code flow with PKCE
- **Client-side auth only:** Server-side flow required for Page API access

## Open Questions

1. **OAuth App ID and Secret Management**
   - What we know: App credentials required for OAuth flow and token exchange
   - What's unclear: How users should provide their own app credentials vs using a provided app
   - Recommendation: Support both modes - allow users to bring their own app via config, provide a default app for development mode. Phase should implement `--app-id` and `--app-secret` flags with environment variable fallback.

2. **State Management for CSRF Protection**
   - What we know: OAuth requires state parameter to prevent CSRF attacks
   - What's unclear: Should state be stored in keyring, memory, or local file during flow
   - Recommendation: Use ephemeral in-memory state with crypto-random generation. No persistence needed - state only valid during single OAuth flow (~5 minutes).

3. **Page Token Refresh Strategy**
   - What we know: Page tokens have separate expiry from user tokens
   - What's unclear: Whether page tokens need separate refresh via `/me/accounts` re-fetch
   - Recommendation: Page tokens are derived from user tokens. Re-fetch via `/me/accounts` when user token is refreshed. Store new page tokens in keyring.

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go toolchain | Build and test | ✗ | — | Cannot proceed without Go installation |
| xdg-open | Browser opening (Linux) | ✓ | system | Manual URL display |
| HTTP server (stdlib) | OAuth callback | ✓ | stdlib | — |
| Keyring (Phase 1) | Token storage | ✓ | v0.2.8 | File fallback (implemented) |

**Missing dependencies with no fallback:**
- Go toolchain — REQUIRED for all development. Must install Go 1.25+ before starting Phase 2.

**Missing dependencies with fallback:**
- None — browser opening can fall back to manual URL display for headless environments.

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | testify v1.11.1 + Go standard testing |
| Config file | None — uses Go testing conventions |
| Quick run command | `go test ./internal/auth/... -run TestBrowserFlow -v` |
| Full suite command | `go test ./... -cover` |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| R1.1 | Browser OAuth flow completes and stores token | integration | `go test ./internal/cmd/auth/... -run TestLoginBrowser -v` | ❌ Wave 0 |
| R1.2 | Manual token import validates and stores | unit | `go test ./internal/cmd/auth/... -run TestLoginImport -v` | ❌ Wave 0 |
| R1.4 | Page tokens derived and stored | integration | `go test ./internal/auth/... -run TestFetchPages -v` | ❌ Wave 0 |
| R1.5 | Token status shows scopes and expiry | unit | `go test ./internal/auth/... -run TestTokenStatus -v` | ❌ Wave 0 |
| R1.6 | Token refresh extends expiry | unit | `go test ./internal/auth/... -run TestTokenRefresh -v` | ❌ Wave 0 |
| R2.1 | List accessible pages | integration | `go test ./internal/cmd/auth/... -run TestPageList -v` | ❌ Wave 0 |
| R2.3 | Set default page context | unit | `go test ./internal/cmd/auth/... -run TestPageUse -v` | ❌ Wave 0 |

### Sampling Rate

- **Per task commit:** `go test ./internal/auth/... -run TestSpecific -v`
- **Per wave merge:** `go test ./... -cover`
- **Phase gate:** Full suite green before `/gsd:verify-work`

### Wave 0 Gaps

- [ ] `internal/auth/oauth_test.go` — covers R1.1 (browser OAuth flow)
- [ ] `internal/auth/token_test.go` — covers R1.5, R1.6 (token status and refresh)
- [ ] `internal/cmd/auth/login_test.go` — covers R1.1, R1.2 (login commands)
- [ ] `internal/cmd/auth/status_test.go` — covers R1.5 (status command)
- [ ] `internal/cmd/auth/page_test.go` — covers R2.1, R2.3 (page commands)
- [ ] Mock generation: `mockery --all --dir=./internal/auth` — if interfaces added

**Note:** Existing test infrastructure from Phase 1 provides patterns. New test files follow established structure (table-driven tests, testify assertions).

## Sources

### Primary (HIGH confidence)

- **golang.org/x/oauth2** - OAuth 2.0 client implementation, Facebook endpoint
- **golang.org/x/oauth2/facebook** - Facebook-specific OAuth configuration
- **Meta Graph API Access Tokens** - https://developers.facebook.com/docs/facebook-login/guides/access-tokens
- **Meta Pages API** - https://developers.facebook.com/docs/pages-api/
- **Meta Token Debugging** - https://developers.facebook.com/docs/facebook-login/guides/access-tokens/debugging
- **Meta OAuth Manual Flow** - https://developers.facebook.com/docs/facebook-login/guides/advanced/manual-flow

### Secondary (MEDIUM confidence)

- **fbcli STACK.md** - Technology stack decisions (verified via official docs)
- **fbcli FEATURES.md** - Meta API capabilities and token handling patterns
- **fbcli ARCHITECTURE.md** - Multi-account storage, keyring schema
- **fbcli PITFALLS.md** - Facebook-specific OAuth gotchas
- **Cobra CLI documentation** - Command structure and flag patterns
- **zalando/go-keyring** - Phase 1 implementation patterns

### Tertiary (LOW confidence)

- **gogcli GitHub** - Reference implementation for OAuth in Go CLIs (pattern verification only)
- **Go testing patterns** - Standard testify and table-driven test patterns

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - All libraries are official Go packages or already in go.mod
- Architecture: HIGH - Patterns verified against Meta official documentation
- Pitfalls: HIGH - Facebook-specific gotchas documented in official Meta docs and verified against project research

**Research date:** 2026-04-03
**Valid until:** 2026-05-03 (30 days - OAuth patterns stable, Meta API versioned)
