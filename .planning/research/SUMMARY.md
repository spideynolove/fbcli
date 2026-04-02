# Research Summary: fbcli

**Project:** fbcli — Go-based, agent-safe Facebook Pages CLI
**Synthesized:** 2026-04-02
**Coverage:** Stack, Features, Architecture, Pitfalls

---

## Executive Summary

`fbcli` is technically feasible with high confidence. The chosen stack (Cobra, go-keyring, resty, go-pretty, x/oauth2, testify+mockery) supports all v1 requirements. Key risks (Facebook token refresh pattern, Linux headless keyring) have clear mitigations.

---

## Key Technical Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| **CLI Framework** | Cobra v1.10+ | Industry standard, persistent flag inheritance, used by kubectl/gh/hugo |
| **OS Keyring** | zalando/go-keyring v0.2.8 | Pure Go, no CGO, supports all platforms (with headless fallback) |
| **HTTP Client** | resty v3 | Chainable API, built-in retry, JSON auto-marshal, middleware hooks |
| **Output Rendering** | go-pretty v6 | ASCII tables, respects NO_COLOR, active maintenance (Dec 2025) |
| **OAuth 2.0** | golang.org/x/oauth2 | Official Go extended library, custom TokenSource for FB token exchange |
| **Testing** | testify + mockery v3 | Standard Go testing with auto-generated interface mocks |

---

## Critical Implementation Patterns

### 1. Facebook Token Exchange (NOT Standard OAuth)

Facebook does **not** provide refresh tokens. Implement custom TokenSource:

```go
type FacebookTokenSource struct {
    clientID     string
    clientSecret string
    token        *oauth2.Token
    keyring      Keyring
}

func (f *FacebookTokenSource) Token() (*oauth2.Token, error) {
    if f.token.Expiry.Sub(time.Now()) < 7*24*time.Hour {
        newToken, err := exchangeFBToken(f.clientID, f.clientSecret, f.token.AccessToken)
        if err != nil {
            return nil, err
        }
        f.token = newToken
        f.keyring.Store(f.token)
    }
    return f.token, nil
}
```

### 2. Cobra PersistentPreRunE Chain

Set at init to prevent child commands from shadowing root auth hook:

```go
func init() {
    cobra.EnableTraverseRunHooks = true
}
```

### 3. Command Allowlist Enforcement

```go
func (p *PolicyEngine) PersistentPreRunE(cmd *Command, args []string) error {
    if p.IsDenied(cmd.CommandPath()) {
        return fmt.Errorf("command blocked by policy: %s", cmd.CommandPath())
    }
    if p.ReadonlyEnabled() && p.IsWriteCommand(cmd.CommandPath()) {
        return fmt.Errorf("write command blocked in readonly mode")
    }
    return nil
}
```

### 4. Output Renderer Interface

```go
type Renderer interface {
    RenderPost(post Post) error
    RenderPostList(posts []Post) error
    RenderPage(page Page) error
    RenderError(err Error) error
}

func NewRenderer(w io.Writer, format OutputFormat) Renderer
```

### 5. Keyring Fallback for Headless Linux

```go
type KeyringBackend interface {
    Get(key string) (string, error)
    Set(key, value string) error
}

// Detect headless and offer fallback
func NewKeyringStore() KeyringBackend {
    backend := &SecretServiceBackend{}
    if !backend.Available() {
        return &EncryptedFileBackend{} // Fallback
    }
    return backend
}
```

---

## Risk Mitigation

| Risk | Severity | Mitigation |
|------|----------|------------|
| **FB token non-refresh** | HIGH | Custom TokenSource with proactive exchange; warn at 7 days |
| **Linux headless keyring** | HIGH | Implement `--keyring-backend=file` encrypted fallback |
| **Cobra hook shadowing** | MEDIUM | Set `EnableTraverseRunHooks = true` |
| **Meta rate limits** | MEDIUM | Parse `X-App-Usage` headers; implement backoff |
| **App Review for distribution** | LOW | V1 = self-use (Development Mode), no review needed |

---

## OAuth Scopes Summary

| Scope | Purpose | Required For |
|-------|---------|--------------|
| `pages_read_engagement` | Read Pages, posts, comments | All read commands |
| `pages_manage_posts` | Create/edit/delete posts | Post CRUD commands |
| `pages_manage_metadata` | Update Page properties | Optional |

**Minimum request:** Always request minimum required scopes per command to reduce friction.

---

## Exit Code Contract

| Code | Meaning | Agent Action |
|------|---------|--------------|
| 0 | Success | Continue |
| 1 | Recoverable error (rate limit, network) | Retry with backoff |
| 2 | Usage error (missing flags, invalid params) | Fix command and retry |
| 3 | Fatal error (auth required, permission denied) | Human intervention required |

---

## v1 Command Set (Coarse Phases)

Based on research, v1 should implement:

**Phase 1: Auth + Infrastructure**
- `fb auth login`, `fb auth logout`, `fb auth status`
- `fb auth page list`, `fb auth page use`
- Config, keyring, policy engine

**Phase 2: Pages Discovery**
- `fb pages list`, `fb pages get`
- `fb pages feed list`

**Phase 3: Post CRUD**
- `fb posts create`, `fb posts schedule`
- `fb posts list`, `fb posts get`
- `fb posts update`, `fb posts delete`

**Phase 4: Polish + Agent Safety**
- `fb policy show/allow/deny`
- `fb schema export`
- Shell completion, man pages

---

## Next Steps

1. **Requirements:** Define scoped requirements from research
2. **Roadmap:** Break into 3-5 coarse phases with explicit deliverables
3. **Phase 1 Planning:** Detailed plan for auth + infrastructure
