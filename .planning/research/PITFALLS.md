# Pitfalls Research: fbcli

**Project:** fbcli — Go-based, agent-safe Facebook Pages CLI
**Researched:** 2026-04-02
**Overall confidence:** HIGH

---

## Meta API Gotchas

### Token Expiry Without Refresh

**The gotcha:** Facebook long-lived tokens (60 days) cannot be refreshed via standard OAuth 2.0 refresh_token flow. The token exchange endpoint (`fb_exchange_token`) extends tokens but doesn't return a refresh token.

**What breaks:**
- Standard OAuth libraries (`golang.org/x/oauth2`) expect refresh_token and auto-refresh will fail silently
- Tokens expire after 60 days with no automatic renewal

**Defensive pattern:**
```go
// Custom TokenSource that checks expiry and calls fb_exchange_token proactively
type FacebookTokenSource struct {
    clientID     string
    clientSecret string
    token        *oauth2.Token
    keyring      Keyring
}

func (f *FacebookTokenSource) Token() (*oauth2.Token, error) {
    if f.token.Expiry.Sub(time.Now()) < 7*24*time.Hour {
        // Call fb_exchange_token to extend
        newToken, err := exchangeToken(f.clientID, f.clientSecret, f.token.AccessToken)
        if err != nil {
            return nil, err
        }
        f.token = newToken
        f.keyring.Store(f.token)
    }
    return f.token, nil
}
```

### Page Access Token Scope Mismatch

**The gotcha:** User access token may have scopes `pages_manage_posts`, but derived Page access tokens may lack permissions for specific Pages depending on the user's role.

**What breaks:**
- CLI shows Page in list, but operations fail with "Permission denied"
- User must be Admin or have specific tasks assigned on the Page

**Defensive pattern:**
- After fetching Pages via `/me/accounts`, check the `tasks` field for each Page
- Warn user if Page lacks required tasks for intended operations
- Provide clear error: "Page '{name}' missing task 'MANAGE_CONTENT'"

### API Version Deprecation

**The gotcha:** Meta Graph API has aggressive versioning (new version every ~6 months). Old versions are deprecated after ~2 years.

**What breaks:**
- Hardcoded API URLs like `graph.facebook.com/v19.0/...` stop working
- Field names change between versions
- Breaking changes to endpoints

**Defensive pattern:**
- Store API version in config file, default to latest known version
- Warn on startup if using deprecated version
- `--api-version` flag to override for testing
- Document breaking changes in CHANGELOG

### Business Verification Requirements

**The gotcha:** Some permissions (`pages_manage_posts`, `pages_read_engagement`) require App Review if the app is in Development Mode. Business verification may be required for certain permission groups.

**What breaks:**
- Auth flow succeeds but tokens lack expected scopes
- Confusing error messages from Meta

**Defensive pattern:**
- `fb auth status` should display granted scopes vs required scopes
- Clear docs on which permissions require App Review
- Provide link to App Review in error messages

---

## Token Management Pitfalls

### Silent Token Expiry

**The gotcha:** Standard OAuth auto-refresh libraries fail silently with Facebook tokens because there's no `refresh_token` field.

**Defensive pattern:**
- Do NOT use standard `oauth2.ReuseTokenSource` with Facebook
- Implement custom TokenSource that checks expiry proactively
- Add warning when token is within 7 days of expiry

### Token Leaks in Logs

**The gotcha:** Logging HTTP requests/responses may accidentally include access tokens in URL params or headers.

**Defensive pattern:**
- Never log full access token (log first 8 chars + "...")
- Redact token from request URLs in verbose logs
- Use structured logging with redaction middleware

### Page Token Invalidation After User Logout

**The gotcha:** When a user logs out of Facebook, derived Page access tokens may be invalidated but CLI has no way to know until API calls fail.

**Defensive pattern:**
- Catch error code 190 (session expired) and prompt user to re-auth
- Provide `fb auth login` refresh flow that doesn't require full re-setup

---

## OS Keyring Pitfalls

### Linux Headless/CI Environments

**The gotcha:** Secret Service D-Bus interface requires a running keyring daemon (`gnome-keyring-daemon`, `kwalletd`). Headless servers and CI environments lack these daemons.

**What breaks:**
- `go-keyring` calls fail with D-Bus connection error
- CLI unusable in automated pipelines

**Mitigation strategies:**

1. **Fallback file backend** (recommended):
```go
type KeyringBackend interface {
    Get(key string) (string, error)
    Set(key, value string) error
}

type KeyringStore struct {
    backend KeyringBackend
}

func NewKeyringStore(backendOverride string) *KeyringStore {
    backend := &SecretServiceBackend{}
    if backendOverride == "file" {
        backend = &EncryptedFileBackend{}
    }
    return &KeyringStore{backend: backend}
}
```

2. **Environment variable override**:
```bash
export FBCLI_KEYRING_BACKEND=file
fb posts list
```

3. **Document CI setup**:
```yaml
# .github/workflows/test.yml
- name: Start keyring daemon
  run: |
    eval $(dbus-launch --sh-syntax)
    gnome-keyring-daemon --unlock
```

### macOS Keychain Prompts

**The gotcha:** First-time keyring access on macOS triggers system dialog asking user to allow `fbcli` access. Confuses users in automation.

**Mitigation:**
- Document this expected behavior in README
- Provide option to `--keyring-backend=file` on macOS if needed

### Windows Credential Manager Limits

**The gotcha:** Credential Manager has 512-byte limit on target names and 2560-byte limit on credential values.

**What breaks:**
- Long tokens (Facebook tokens can be ~200 chars) stored OK
- Complex key names may exceed limit

**Defensive pattern:**
- Keep key names short: `fbcli/{account}/token` not `fbcli/account/{account-label}/access-token`
- Truncate long values and warn user

---

## AI-Agent Compatibility Pitfalls

### Interactive Prompts in Non-Interactive Mode

**The gotcha:** Commands that prompt for confirmation (`--confirm`) block agent execution when stdin is not a TTY.

**What breaks:**
- LLM tool calls hang waiting for input
- CI/CD pipelines stall

**Defensive pattern:**
```go
func confirm(msg string) bool {
    if !isTerminal() {
        log.Fatal("--confirm required in non-interactive mode")
    }
    // ... prompt logic
}
```

### Non-Deterministic Exit Codes

**The gotcha:** Using `os.Exit(1)` for both "resource not found" and "API error" makes it hard for agents to distinguish recoverable vs fatal errors.

**Defensive pattern:**
- Exit code 0: success
- Exit code 1: recoverable error (API rate limit, network error)
- Exit code 2: usage error (missing flags, invalid params)
- Exit code 3: fatal error (auth required, permission denied)

### Unparseable Error Messages

**The gotcha:** Error messages meant for humans ("Oops, something went wrong") are useless for LLM error recovery.

**Defensive pattern:**
- All errors to stderr should be machine-parseable when `--output=json`
- Include error code, retryable flag, request ID in structured format

### Inconsistent JSON Schema

**The gotcha:** Adding/removing fields breaks agent integrations that expect stable schemas.

**Defensive pattern:**
- Versioned schemas in `schemas/v1/`, `schemas/v2/`
- Never remove fields without deprecation period
- Document breaking changes clearly

---

## Go Distribution Pitfalls

### CGO in Keyring Libraries

**The gotcha:** Some keyring libraries require CGO (e.g., linking to `libsecret` on Linux). This breaks cross-compilation.

**Impact:**
- `GOOS=linux GOARCH=arm64 go build` fails
- Static binaries (`CGO_ENABLED=0`) fail to link

**Mitigation:**
- Use `zalando/go-keyring` (pure Go) — confirmed no CGO
- Test `CGO_ENABLED=0` builds in CI from day one
- Document CGO requirement in README if alternative used

### Binary Size Bloat

**The gotcha:** Go binaries can become large (50-100MB) with many dependencies.

**Mitigation:**
- Use `upx` to compress release binaries
- Avoid unnecessary dependencies
- Profile binary size: `go tool nm -size {binary} | sort -rn`

### Cross-Platform Release Testing

**The gotcha:** Binary works on dev machine but fails on target OS due to path separators, line endings, or syscall differences.

**Mitigation:**
- Test on Linux, macOS, Windows in CI before releases
- Use `filepath.Join()` not `strings.Join()` with `/`
- Test WSL separately (known keyring issues)

---

## Meta App Review Requirements

### Permissions Requiring Review

| Permission | Requires App Review | Self-Use Only |
|------------|---------------------|---------------|
| `pages_read_engagement` | Yes (in Production Mode) | Development Mode OK |
| `pages_manage_posts` | Yes (in Production Mode) | Development Mode OK |
| `pages_manage_metadata` | Yes | Development Mode OK |

### Development Mode Limitations

**In Development Mode:**
- App can only be used by developers/role-holders listed in App Dashboard
- Max 10 developers/role-holders
- Permissions granted immediately without review

**Production Mode:**
- Requires App Review for permissions
- Business verification may be required
- Can be used by any user

**Impact on fbcli:**
- V1 targeted at **self-use** (Development Mode) — no App Review needed
- Distributing to others requires App Review
- Documentation must clearly distinguish self-use vs production use

---

## Sources

- Meta Long-Lived Token Exchange: https://developers.facebook.com/docs/facebook-login/guides/access-tokens
- Meta App Review: https://developers.facebook.com/docs/app-review
- Cobra non-TTY gotchas: https://github.com/spf13/cobra/issues/1047
- go-keyring CGO-free: https://github.com/zalando/go-keyring
- Linux keyring headless issues: https://github.com/99designs/keyring/issues/144
