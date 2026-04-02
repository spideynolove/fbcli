# Stack Research: fbcli

**Project:** fbcli — Go-based, agent-safe Facebook Pages CLI
**Researched:** 2026-04-02
**Overall confidence:** HIGH (all major decisions backed by official docs or maintained repos)

---

## Recommendation Summary

| Component | Recommended Library | Version | Why | Alternatives Considered |
|-----------|---------------------|---------|-----|-------------------------|
| CLI framework | `github.com/spf13/cobra` | v1.10.2 | Industry standard for large command trees; persistent flag inheritance; used by kubectl, gh CLI, Hugo | `urfave/cli` v3 |
| OS keyring | `github.com/zalando/go-keyring` | v0.2.8 | Pure-Go, no CGO, supports Secret Service/Keychain/Credential Manager; recent release Mar 2026 | `99designs/keyring` |
| HTTP client | `github.com/go-resty/resty/v3` | v3 | Chainable API, built-in retry+backoff, JSON auto-marshal, middleware hooks; Go 1.23+ | `hashicorp/go-retryablehttp`, stdlib `net/http` |
| Output rendering | `github.com/jedib0t/go-pretty/v6` | v6.7.8 | ASCII/Markdown/CSV/TSV tables + color; no TUI dependency; active maintenance Dec 2025 | `olekukonko/tablewriter`, `charmbracelet/lipgloss` |
| OAuth 2.0 | `golang.org/x/oauth2` | current | Official Go extended library; Facebook endpoint built-in; custom TokenSource interface fits keyring persistence | Custom implementation |
| Testing | `github.com/stretchr/testify` + `github.com/vektra/mockery/v3` | latest | Standard Go testing + testify assertions + mockery for interface mocks; table-driven tests for commands | `gomock` alone |

---

## Detailed Findings

### 1. CLI Framework: Cobra v1.10.2

**Recommendation: `github.com/spf13/cobra`**

Cobra is the de-facto standard for multi-level Go CLIs. The command tree `fb auth`, `fb pages`, `fb posts`, `fb comments`, `fb media` maps directly to Cobra's `Command.AddCommand` nesting. At 43.6k stars and used by Kubernetes tooling, GitHub CLI, and Hugo, it has the deepest ecosystem of any Go CLI framework.

Key advantages for fbcli:
- Persistent flags (`--output`, `--account`, `--page`, `--dry-run`) propagate down the entire command tree without re-declaration.
- `PersistentPreRunE` hook on the root command is the correct place to load auth context, validate `--account`/`--page`, and enforce `--readonly` before any subcommand runs.
- Shell completion generation (`fb completion zsh|bash|fish|powershell`) ships free.
- Man page generation ships free.
- `RunE` (error-returning variant) vs `Run` — always use `RunE` for structured error propagation.

**Gotchas (verified via GitHub issues):**

1. **PersistentPreRunE does not chain by default.** If a child command defines its own `PersistentPreRunE`, the parent's hook is silently skipped. Set `cobra.EnableTraverseRunHooks = true` at init to restore chain execution. This is critical for fbcli where the root hook loads auth and child hooks may add page-specific validation.

2. **Shell completion disables flag parsing.** When Cobra invokes `__complete`, it calls `PersistentPreRunE` but with flag parsing disabled. This means reading flag values in the root hook will return zero values during tab completion. Guard with `cmd.DisableFlagParsing` check or skip auth loading when `cmd.Name() == "__complete"`.

3. **Required persistent flags are not validated in PersistentPreRunE.** Cobra validates required flags after `PersistentPreRunE` runs. Do not assume a required persistent flag is non-empty inside the hook — check manually.

4. **`Run` vs `RunE` silently drops errors.** The `*PreRun` and `*PostRun` hooks only fire if the `Run`/`RunE` function is declared on the current command. Container-only commands (groups without their own action) must declare a no-op `RunE` or assign the `--help` behavior explicitly.

**Why not urfave/cli:** urfave/cli v3 is simpler but flag scoping is per-level only — a flag defined at the app level cannot be accessed after a subcommand name without explicit forwarding. This creates friction in large trees with deeply shared flags like `--account` and `--page`.

---

### 2. OS Keyring: zalando/go-keyring v0.2.8

**Recommendation: `github.com/zalando/go-keyring`**

The decisive factor is **no CGO**. go-keyring avoids C bindings entirely:
- macOS: shells to `/usr/bin/security` (always present, no Xcode required)
- Linux: communicates with GNOME Keyring via the Secret Service D-Bus interface using pure Go D-Bus bindings
- Windows: uses the Win32 Credential Manager via syscall

This means `CGO_ENABLED=0` static builds work, which matters for distributing a single binary without dynamic library dependencies. The library released v0.2.8 in March 2026, confirming active maintenance.

**Gotchas:**

1. **Linux headless environments (CI, servers without a display session).** The Secret Service D-Bus interface requires a running keyring daemon (GNOME Keyring, KWallet). On headless servers — including many CI environments — no daemon is active. This will cause a D-Bus connection error at runtime.
   - **Mitigation:** Detect the error and fall back to an encrypted-file backend, or document that headless Linux requires `gnome-keyring-daemon --unlock` to be started first. The `99designs/keyring` library handles this better with its `pass` and `file` fallback backends, but its last release was December 2022.
   - **Recommended approach:** Implement a thin wrapper that attempts Secret Service first; if connection fails, offer `--keyring-backend=file` flag that uses an AES-encrypted local file (implement manually or adopt the file backend logic from `99designs/keyring`).

2. **Windows Credential Manager item name length.** Credential Manager has a 512-byte limit on target names. Compose keyring keys carefully: `fbcli/account-name/token-type` is safe.

3. **macOS Keychain prompts.** First-time access on macOS will trigger a system dialog asking the user to allow `fbcli` to access the keychain. This is expected and not a bug, but must be documented.

**Why not 99designs/keyring:** Last release December 2022. The broader backend support (Pass, file fallback) is valuable, but the maintenance gap is a risk for a new project. Its CGO dependency on `libsecret` (for the Secret Service backend) also makes static builds harder. If the headless-server use case becomes critical, consider vendoring the `file` backend logic separately.

---

### 3. HTTP Client for Meta Graph API: resty v3

**Recommendation: `github.com/go-resty/resty/v3`**

Resty v3 requires Go 1.23+. For a new project starting in 2026, this is a clean baseline. It provides everything needed for a typed Meta API client:

- **Retry with exponential backoff** built in — configure once on the client, applies to all requests
- **Middleware hooks** (`OnBeforeRequest`, `OnAfterResponse`) for injecting access tokens, logging, and reading `X-App-Usage` rate-limit headers
- **JSON auto-marshal/unmarshal** via `SetResult(&T{})` and `SetBody(obj)` — reduces boilerplate in typed endpoint wrappers
- **Per-request and per-client base URL** — `client.SetBaseURL("https://graph.facebook.com/v21.0")` then `client.R().Get("/{page-id}/feed")`

**Meta-specific retry logic to implement on top of resty:**

The Graph API signals rate limits via:
- HTTP 429 with `Retry-After` header
- Error code 4 (app-level limit), 17 (user-level limit), 32 (page-level limit)
- `X-App-Usage` header fields `call_count`, `total_cputime`, `total_time` approaching 100%

Resty's `AddRetryCondition` callback receives the response; check for these codes and return `true` to trigger retry. Combine with `SetRetryAfter` to respect the `Retry-After` header value. For error code 190 (OAuth token expired), do not retry — surface to the user and trigger token refresh.

**Why not go-retryablehttp:** It is a thin wrapper that exposes the `*http.Client` interface cleanly, which is useful for integrating with other SDKs. However, it lacks resty's typed request/response model. For a project building typed wrappers for ~15 Graph API endpoints, resty's builder API reduces significant boilerplate.

**Why not stdlib net/http:** Acceptable for small numbers of endpoints. At the scale of fbcli (posts, pages, comments, media, insights, auth, raw escape hatch), a bare net/http client means writing retry logic, JSON marshaling helpers, error inspection, and token injection manually. Not worth it given resty's maturity.

---

### 4. Output Rendering: go-pretty v6

**Recommendation: `github.com/jedib0t/go-pretty/v6`**

go-pretty v6.7.8 (December 2025) provides exactly what fbcli's three output modes need:

- **`table` mode:** ASCII/Unicode borders, column alignment, color (respects `NO_COLOR`), auto-fit to terminal width
- **`plain` mode:** TSV-compatible output via `table.RenderCSV()` or `table.RenderTSV()` — low-noise for scripting
- **`json` mode:** Implement separately using `encoding/json` — do not use a table library for JSON; marshal the typed structs directly

The output layer design should be:
```
type Renderer interface {
    RenderPost(p Post)
    RenderPostList(posts []Post)
    RenderPage(p Page)
    // ...
}
```
With three implementations: `TableRenderer` (go-pretty), `PlainRenderer` (TSV/newline-separated), `JSONRenderer` (encoding/json). This keeps output logic isolated from command logic and is fully testable.

**Why not olekukonko/tablewriter:** v1.0.0 has known missing functionality per the maintainer's own docs. v1.1.4 is the stable current release, but the migration turbulence and the simpler API of go-pretty (which adds progress bars and lists useful for media upload UX) makes go-pretty the better single dependency.

**Why not charmbracelet/lipgloss:** lipgloss is designed for interactive TUI applications in the Bubble Tea ecosystem. Its table module has open rendering bugs (issues #381, #385 as of the repo). More importantly, lipgloss imports the entire Bubble Tea stack as a transitive dependency, which is unnecessary weight for a non-interactive CLI. Lipgloss shines for interactive terminal apps; fbcli is a one-shot command tool.

---

### 5. OAuth 2.0: golang.org/x/oauth2

**Recommendation: `golang.org/x/oauth2`**

The `x/oauth2` package includes a `facebook` sub-package with the correct Auth and Token URLs for Meta's OAuth endpoint (v3.2 dialog). For fbcli this is sufficient with one custom implementation on top.

**Integration design:**

1. `fb auth login` opens a local HTTP listener on `localhost:PORT`, generates an authorization URL via `oauth2.Config.AuthCodeURL(state, opts...)`, opens the browser (via `os/exec` + platform-specific opener), captures the callback, and calls `oauth2.Config.Exchange(ctx, code)` to get the token.

2. Token persistence: implement a custom `oauth2.TokenSource` that wraps the standard `oauth2.ReuseTokenSource` and, on each successful refresh, writes the updated token back to the keyring. This is the correct pattern — the x/oauth2 `TokenSource` interface was designed for this.

3. **Facebook-specific gotcha:** Facebook's Graph API uses long-lived user tokens (60-day expiry) that are not refreshed via a standard OAuth 2.0 refresh token flow. Instead, Meta provides a separate `fb_exchange_token` endpoint to extend tokens. The `x/oauth2` auto-refresh will fail silently because Facebook does not return a `refresh_token` in the initial exchange. Implement a custom `TokenSource.Token()` that checks `token.Expiry` and calls the exchange endpoint proactively when within 7 days of expiry.

4. Page access tokens: Meta's model has user tokens and page tokens as separate entities. After user auth, call `/{user-id}/accounts` to get per-page access tokens, then store each in the keyring under `fbcli/{account}/{page-id}/token`.

**No third-party OAuth library needed** beyond `x/oauth2`. The browser-launch helper is ~20 lines of stdlib code.

---

### 6. Testing: testify + mockery

**Recommendation: `github.com/stretchr/testify` + `github.com/vektra/mockery/v3`**

The standard Go testing pattern for a CLI this size:

- **Unit tests:** table-driven tests using `testing` package + `testify/assert` and `testify/require` for readable assertions
- **Mock generation:** `mockery/v3` with `.mockery.yaml` config — auto-generates mocks from interfaces (`MetaClient`, `KeyringStore`, `Renderer`, `PolicyChecker`). This is the critical enabler: all internal packages communicate via interfaces, mocks are generated once and checked in.
- **Command tests:** Cobra's `cmd.SetArgs()` + `cmd.SetOut(buf)` + `cmd.Execute()` pattern captures stdout into a buffer for assertion without spawning a process. Use `cmd.SetErr(errBuf)` to capture stderr separately — matching fbcli's stdout/stderr contract.
- **Integration tests:** Build tag `//go:build integration` to separate tests requiring a real network (Meta API calls with a test page token). These run in CI with a dedicated test page, not in the default `go test ./...` run.
- **Coverage target:** 80% minimum per CLAUDE.md. Command handlers are thin; business logic in internal packages (policy, auth, meta client) is where coverage matters most.

**Mockery configuration:**
```yaml
# .mockery.yaml
with-expecter: true
dir: "{{.InterfaceDir}}/mocks"
outpkg: mocks
filename: "{{.InterfaceName}}.go"
```

**Why not gomock alone:** gomock v2 is maintained by Google and works well, but mockery's auto-generation from interfaces reduces the boilerplate of maintaining mock files manually, and testify's assertion style is more readable than gomock's `EXPECT().Method().Return()` chains for complex multi-call scenarios.

---

## Key Risks

| Risk | Severity | Likelihood | Mitigation |
|------|----------|------------|------------|
| **Linux headless keyring failure** — Secret Service D-Bus not available on servers/CI | HIGH | HIGH | Implement `--keyring-backend=file` encrypted fallback; document requirement for desktop session or daemon |
| **Facebook long-lived token non-refresh** — `x/oauth2` auto-refresh won't work; silent expiry at 60 days | HIGH | CERTAIN | Custom `TokenSource` that calls `fb_exchange_token` proactively; surface expiry warnings in `fb auth status` |
| **Cobra PersistentPreRunE silently dropped** — child commands shadow root hook | MEDIUM | MEDIUM | Set `cobra.EnableTraverseRunHooks = true` at startup; write an integration test that validates auth hook fires for every leaf command |
| **Meta API rate limits during agent automation** — 200 calls/user/hour, 600 calls/app/minute | MEDIUM | MEDIUM | Read `X-App-Usage` header on every response; surface utilization in `--verbose` output; implement circuit-breaker in the resty middleware |
| **resty v3 Go 1.23 minimum** — older Go toolchains blocked | LOW | LOW | Pin `go 1.23` in `go.mod`; document requirement; use Go version in CI matrix |
| **go-pretty rendering on Windows console** — ANSI color codes not supported in older cmd.exe | LOW | LOW | Detect `NO_COLOR` env var and non-TTY stdout; go-pretty respects `NO_COLOR` natively |
| **tablewriter v1.0.0 migration trap** — if imported by transitives | LOW | LOW | Pin `go-pretty` directly; avoid importing tablewriter even transitively |
| **CGO requirements on cross-compilation** — zalando/go-keyring is pure Go but some D-Bus implementations may vary | LOW | LOW | Test `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build` in CI from day 1 |

---

## Sources

- Cobra GitHub: https://github.com/spf13/cobra (v1.10.2, Dec 2025)
- Cobra PersistentPreRun validation issue: https://github.com/spf13/cobra/issues/1787
- Cobra PersistentPreRun completion issue: https://github.com/spf13/cobra/issues/1919
- zalando/go-keyring: https://github.com/zalando/go-keyring (v0.2.8, Mar 2026)
- 99designs/keyring: https://github.com/99designs/keyring (v1.2.2, Dec 2022)
- go-resty v3: https://resty.dev/v3
- go-pretty: https://github.com/jedib0t/go-pretty (v6.7.8, Dec 2025)
- golang.org/x/oauth2 facebook sub-package: https://pkg.go.dev/golang.org/x/oauth2/facebook
- Meta Graph API rate limiting: https://developers.facebook.com/docs/graph-api/overview/rate-limiting/
- testify: https://github.com/stretchr/testify
- mockery v3: https://github.com/vektra/mockery
- Testing Cobra commands: https://gianarb.it/blog/golang-mockmania-cli-command-with-cobra
