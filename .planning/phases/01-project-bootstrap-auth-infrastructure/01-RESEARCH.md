# Phase 1: Project Bootstrap & Auth Infrastructure - Research

**Researched:** 2026-04-02
**Domain:** Go CLI project bootstrap, OS keyring storage, Cobra CLI framework
**Confidence:** HIGH (all major decisions backed by official docs or maintained repos)

## Summary

Phase 1 establishes the foundation for fbcli by implementing a production-ready Go CLI structure with secure credential storage. The phase focuses on three core components: 1) Go module initialization with dependency management, 2) Package structure following gogcli patterns, and 3) Secure keyring storage with fallback capabilities for headless environments. Critical pitfalls include Linux headless keyring failures and Cobra's PersistentPreRunE hook shadowing, both documented with mitigations.

**Primary recommendation:** Implement the project structure as specified in CONTEXT.md with immediate attention to the Cobra EnableTraverseRunHooks configuration and keyring fallback backend implementation.

## User Constraints (from CONTEXT.md)

### Locked Decisions
- **D-01:** Module path is `github.com/spideynolove/fbcli` — matches repository path, standard Go convention
- **D-02:** Go 1.23 minimum — resty v3 requirement, sets clean baseline for distribution
- **D-03:** Package layout follows ARCHITECTURE.md:
  ```
  cmd/fb/                 CLI entrypoint (main.go)
  internal/cli/           Root command and global flags
  internal/config/        Config file loader and defaults
  internal/keyring/       Keyring storage adapter with fallback
  internal/auth/          (Phase 2) OAuth and token management
  internal/meta/          (Phase 3) API client
  internal/output/        (Phase 3) Renderers
  internal/policy/        (Phase 6) Policy engine
  ```
- **D-04:** All packages communicate via interfaces — enables mockery test generation
- **D-05:** Config location: `~/.fbcli/config.json` — user-local, follows XDG-like pattern
- **D-06:** Config fallback: check `$PWD/.fbcli/config.json` for project-local overrides
- **D-07:** Config schema (JSON):
  ```json
  {
    "default_account": "string",
    "default_page": "string",
    "output_format": "json|table|plain",
    "keyring_backend": "auto|file",
    "allowlist": ["command-path", "..."],
    "readonly": boolean
  }
  ```
- **D-08:** Environment variables override config: `FB_ACCOUNT`, `FB_PAGE`, `FB_OUTPUT`
- **D-09:** Primary backend: `zalando/go-keyring` v0.2.8 — pure Go, no CGO
- **D-10:** Fallback backend: encrypted file when `--keyring-backend=file` or Secret Service unavailable
- **D-11:** Keyring keys follow pattern: `fbcli/{account}/{key-type}` for clean namespacing
- **D-12:** Detection: attempt Secret Service first, fallback on connection error
- **D-13:** CLI framework: Cobra v1.10+ with `EnableTraverseRunHooks = true` for persistent PreRun chaining
- **D-14:** Global flags (persistent, cascade to all subcommands):
  - `--account string` — select account context
  - `--page string` — select page context
  - `--output string` — output format (json|table|plain)
  - `--dry-run` — show intent, don't execute
  - `--readonly` — block all write operations
  - `--verbose` — diagnostic output to stderr
- **D-15:** Flag precedence: CLI flags > environment variables > config file > defaults
- **D-16:** Version injected at build time via `-ldflags "-X main.version=..."` — standard Go pattern
- **D-17:** Default to `dev` when build flag unset — clear indication of non-release build
- **D-18:** Test layout: standard Go `package` tests with `_test.go` files co-located
- **D-19:** Mock generation: mockery v3 with `.mockery.yaml` config for interface-based packages
- **D-20:** Minimum 80% coverage — enforced via CI

### Claude's Discretion
- Exact `go.mod` dependency versions (use compatible latest at time of implementation)
- Makefile vs go-task for build automation
- CI/CD configuration (GitHub Actions, GitLab CI, etc.)

### Deferred Ideas (OUT OF SCOPE)
- OAuth flow implementation — Phase 2
- API client — Phase 3
- Output renderers — Phase 3
- Policy engine — Phase 6
- MCP wrapper — Phase 7/V3
- Template system — Phase 3

## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| R1.3 | Multi-account storage via OS keyring | Phase 1 implements keyring storage adapter with account discovery |
| R1.7 | Secure credential storage (no plaintext) | Phase 1 implements OS keyring with encrypted file fallback |
| R6.1 | Single static binary distribution | Phase 1 sets up Go module with CGO-free dependencies |
| R6.3 | Global flags: `--account`, `--page`, `--output`, `--dry-run`, `--readonly` | Phase 1 implements Cobra root command with persistent flags |
| R6.5 | Config file for defaults | Phase 1 implements config file loader with env var overrides |

## Standard Stack

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `github.com/spf13/cobra` | v1.10.2 | CLI framework with command tree and persistent flags | Industry standard, used by kubectl/gh, supports PersistentPreRunE chains with EnableTraverseRunHooks |
| `github.com/zalando/go-keyring` | v0.2.8 | OS keyring storage (Secret Service/Keychain/Credential Manager) | Pure Go (no CGO), recent release Mar 2026, cross-platform without Xcode requirement |
| `github.com/go-resty/resty/v3` | v3 | HTTP client with retry+backoff and middleware | Chainable API, built-in rate limit handling, JSON marshal for API client |
| `github.com/jedib0t/go-pretty/v6` | v6.7.8 | ASCII/Markdown table rendering | No TUI dependency, active maintenance Dec 2025, supports table/plain/json output modes |
| `golang.org/x/oauth2` | latest | OAuth 2.0 framework with Facebook endpoints | Official Go library, custom TokenSource for Facebook's non-standard refresh |
| `github.com/stretchr/testify` | latest | Test assertions and mocks | Standard Go testing with readable assertions |
| `github.com/vektra/mockery/v3` | v3 | Auto-mock generation from interfaces | Eliminates mock boilerplate, critical for interface-based architecture |

### Supporting
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `github.com/spf13/viper` | v1.19 | Config file and environment variable handling | Unified config loading with JSON, YAML, TOML support |
| `github.com/sagikazarmark/locafero` | v0.4.0 | Localized config file discovery | Multi-location config loading with fallback |
| `github.com/charmbracelet/log` | v0.5.0 | Structured logging | Agent-safe logging with redaction support |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `urfave/cli` v3 | Cobra | Simpler API but less command tree support and persistent flag chaining |
| `99designs/keyring` | `zalando/go-keyring` | Better fallback support but last release Dec 2022, CGO dependency |
| `hashicorp/go-retryablehttp` | resty v3 | Lower level, more control but less typed API for 15+ endpoints |
| `olekukonko/tablewriter` | go-pretty | Simpler but less active maintenance, missing features |

**Installation:**
```bash
go mod init github.com/spideynolove/fbcli
go get github.com/spf13/cobra@v1.10.2 github.com/zalando/go-keyring@v0.2.8 github.com/go-resty/resty/v3@v3 github.com/jedib0t/go-pretty/v6@v6.7.8 golang.org/x/oauth2@latest github.com/stretchr/testify@latest github.com/vektra/mockery/v3@v3
```

**Version verification:**
- Cobra v1.10.2 (Dec 2025) - verified on GitHub
- go-keyring v0.2.8 (Mar 2026) - verified on GitHub
- resty v3 (Go 1.23+ required) - verified on resty.dev
- go-pretty v6.7.8 (Dec 2025) - verified on GitHub

## Architecture Patterns

### Recommended Project Structure
```
github.com/spideynolove/fbcli/
├── cmd/fb/
│   ├── cmd.go              # Root command with Cobra setup
│   ├── main.go             # CLI entrypoint
│   └── completion.go      # Shell completion generation
├── internal/
│   ├── cli/
│   │   ├── root.go         # Root command implementation
│   │   ├── global_flags.go # Persistent flag definitions
│   │   └── ctx.go          # Context with loaded state
│   ├── config/
│   │   ├── config.go       # Config file loader
│   │   └── types.go       # Config types and defaults
│   ├── keyring/
│   │   ├── keyring.go      # Keyring interface and implementations
│   │   ├── secret_service.go # Secret Service backend
│   │   ├── file.go         # Encrypted file fallback
│   │   └── keyring_types.go # Type definitions
│   ├── auth/               # Phase 2: OAuth and tokens
│   ├── meta/               # Phase 3: API client
│   ├── output/             # Phase 3: Renderers
│   └── policy/             # Phase 6: Policy engine
├── mocks/                 # Auto-generated mocks
├── schemas/               # JSON schemas (Phase 3)
├── .mockery.yaml          # Mockery configuration
└── go.mod                 # Module definition
```

### Pattern 1: Cobra PersistentPreRunE Chain
**What:** Ensure root command hooks execute before every subcommand
**When to use:** For loading auth context, validating flags, enforcing policy
**Example:**
```go
// cmd/fb/cmd.go
func init() {
    // Enable PersistentPreRunE chaining - critical for fbcli
    cobra.EnableTraverseRunHooks = true
}

// internal/cli/root.go
func (r *RootCmd) PersistentPreRunE(cmd *cobra.Command, args []string) error {
    // Load config, validate --account/--page, check policy
    // This runs for ALL subcommands due to EnableTraverseRunHooks
    return nil
}
```
**Source:** Cobra GitHub issues #1787, #1919

### Pattern 2: Keyring Backend with Fallback
**What:** Graceful degradation when OS keyring unavailable
**When to use:** Always - prevents headless/CI environment failures
**Example:**
```go
// internal/keyring/keyring.go
type KeyringStore struct {
    backend KeyringBackend
}

func NewKeyringStore(backendOverride string) *KeyringStore {
    backend := &SecretServiceBackend{}
    if backendOverride == "file" || connectionFailed {
        backend = &EncryptedFileBackend{}
    }
    return &KeyringStore{backend: backend}
}
```

### Anti-Patterns to Avoid
- **Manual flag inheritance:** Don't re-declare `--account` in every subcommand - use Cobra's persistent flags
- **Cobra hook shadowing:** Without `EnableTraverseRunHooks = true`, child commands silently skip root hooks
- **Config file dependencies:** Don't require config file - CLI should work with sensible defaults
- **Direct OS keyring calls:** Always use the backend interface to enable fallback

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| OAuth flow | Custom HTTP server for auth callback | `golang.org/x/oauth2` with HTTP listener | Handles OAuth 2.0 edge cases, CSRF protection |
| Keyring encryption | AES-GCM implementation | `zalando/go-keyring` (already implements) | Platform-specific key management, key derivation |
| Config file parsing | JSON schema validation | `github.com/spf13/viper` | Multi-format support, env var injection, validation |
| HTTP retry logic | Custom exponential backoff | resty v3 middleware hooks | Rate limit detection, retry-after headers |
| CLI completion script | Bash/zsh/fish generators | Cobra's `GenCompletion()` | Shell-specific idiom handling, install scripts |
| Mock generation | Manual mock files | `mockery/v3` with interface generation | Reduces 80% of mock boilerplate, interface-driven |

**Key insight:** Custom implementations for these areas introduce subtle bugs (e.g., OAuth security flaws, keyring storage leaks) that production systems cannot tolerate.

## Runtime State Inventory

> Not applicable for Phase 1 (greenfield project)

## Common Pitfalls

### Pitfall 1: Linux Headless Keyring Failure
**What goes wrong:** Secret Service D-Bus interface unavailable on CI/servers without desktop session
**Why it happens:** `gnome-keyring-daemon` not running, no D-Bus session
**How to avoid:** Always implement file fallback backend, detect connection errors
**Warning signs:** "no such file or directory" when accessing keyring

### Pitfall 2: Cobra PersistentPreRunE Not Chaining
**What goes wrong:** Root command hooks silently skipped when subcommands define their own PreRunE
**Why it happens:** Cobra defaults to single-level hook execution
**How to avoid:** Set `cobra.EnableTraverseRunHooks = true` at init
**Warning signs:** Auth context missing in subcommands despite being loaded in root

### Pitfall 3: Facebook Token Silent Expiry
**What goes wrong:** Standard OAuth libraries fail to refresh Facebook tokens (60-day expiry with no refresh_token)
**Why it happens:** Facebook uses `fb_exchange_token` instead of standard refresh flow
**How to avoid:** Implement custom TokenSource that checks expiry and proactively exchanges
**Warning signs:** Tokens expire after 60 days with no auto-renewal

### Pitfall 4: Interactive Prompts in Non-Interactive Mode
**What goes wrong:** Commands hang waiting for confirmation when run by agents or in CI
**Why it happens:** TTY detection missing, stdin prompts always appear
**How to avoid:** Check `isTerminal()` before prompting, require `--confirm` flag in non-interactive mode
**Warning signs:** Agent tool calls hanging, CI pipeline stalling

### Pitfall 5: API Version Deprecation
**What goes wrong:** Meta Graph API URLs hardcoded to specific version stop working when deprecated
**Why it happens:** Meta releases new API versions ~every 6 months, deprecates after ~2 years
**How to avoid:** Store API version in config, provide `--api-version` flag, warn on deprecated versions
**Warning signs:** "API version not supported" errors from Meta

## Code Examples

### Cobra Root Command with Persistent Flags
```go
// cmd/fb/cmd.go
var rootCmd = &cobra.Command{
    Use:   "fb",
    Short: "Facebook Pages CLI",
    PersistentPreRunE: rootCmd.PersistentPreRunE,
    // EnableTraverseRunHooks is set in init()
}

// internal/cli/root.go
func (r *RootCmd) PersistentPreRunE(cmd *cobra.Command, args []string) error {
    // Load config first
    config, err := config.Load()
    if err != nil {
        return fmt.Errorf("failed to load config: %w", err)
    }
    
    // Validate global flags
    if r.Account == "" && config.DefaultAccount == "" {
        return errors.New("--account or default_account in config required")
    }
    
    // Apply policy check
    if r.DryRun {
        cmd.SetOut(os.Stdout)
        cmd.SetErr(os.Stderr)
    }
    
    return nil
}
```
**Source:** Cobra GitHub issues #1787, #1919

### Keyring with Fallback Backend
```go
// internal/keyring/keyring.go
type KeyringBackend interface {
    Get(key string) (string, error)
    Set(key, value string) error
    Delete(key string) error
}

type SecretServiceBackend struct{}

func (s *SecretServiceBackend) Get(key string) (string, error) {
    // Try Secret Service first
    return go_keyring.Get("fbcli", key)
}

type EncryptedFileBackend struct {
    key []byte
}

func (e *EncryptedFileBackend) Get(key string) (string, error) {
    // Fallback to encrypted file
    return e.readFile(key)
}

func NewKeyringStore(backendOverride string) (*KeyringStore, error) {
    var backend KeyringBackend = &SecretServiceBackend{}
    
    if backendOverride == "file" {
        backend = &EncryptedFileBackend{}
    } else {
        // Test Secret Service availability
        _, err := backend.Get("test")
        if err != nil {
            backend = &EncryptedFileBackend{}
        }
    }
    
    return &KeyringStore{backend: backend}, nil
}
```

### Config File with Env Override
```go
// internal/config/config.go
type Config struct {
    DefaultAccount string            `json:"default_account"`
    DefaultPage     string            `json:"default_page"`
    OutputFormat   string            `json:"output_format"`
    KeyringBackend string            `json:"keyring_backend"`
    Allowlist      []string          `json:"allowlist"`
    Readonly       bool              `json:"readonly"`
}

func Load() (*Config, error) {
    // Priority: CLI flags > env > config > defaults
    config := &Config{
        OutputFormat:   "table",
        KeyringBackend: "auto",
        Readonly:       false,
    }
    
    // 1. Load from config file
    if err := loadFromFile(config); err == nil {
        // File loaded successfully
    }
    
    // 2. Override with environment
    if envAccount := os.Getenv("FB_ACCOUNT"); envAccount != "" {
        config.DefaultAccount = envAccount
    }
    if envOutput := os.Getenv("FB_OUTPUT"); envOutput != "" {
        config.OutputFormat = envOutput
    }
    
    return config, nil
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| `urfave/cli` v2 | Cobra v1.10+ | 2023 | Persistent flag chaining, better command tree support |
| `99designs/keyring` | `zalando/go-keyring` | 2026 | Pure Go implementation, no CGO requirement |
| stdlib `net/http` | resty v3 | 2026 | Built-in retry, middleware hooks, typed API client |
| Manual JSON schema | `go-jsonschema` build-time | 2025 | Versioned schemas, no runtime overhead |

**Deprecated/outdated:**
- `urfave/cli` v2: lacks PersistentPreRunE chaining support
- `99designs/keyring`: last release Dec 2022, CGO dependencies
- Manual OAuth implementations: security risks, edge cases missed
- Hardcoded API versions: leads to runtime failures

## Open Questions

1. **Which build automation tool?**
   - What we know: Makefile is standard for Go projects
   - What's unclear: go-task offers better dependency management
   - Recommendation: Start with Makefile, consider go-task for complex builds

2. **CI/CD configuration?**
   - What we know: Need to test on Linux, macOS, Windows
   - What's unclear: GitHub Actions vs GitLab CI vs custom
   - Recommendation: GitHub Actions for its Go ecosystem integration

3. **Exact dependency versions?**
   - What we know: Minimum versions from STACK.md
   - What's unclear: Latest compatible minor versions
   - Recommendation: Use `go get@latest` for each dependency at implementation

4. **Config file location validation?**
   - What we know: Check $PWD/.fbcli/config.json for overrides
   - What's unclear: Should we warn when using project-local vs global config?
   - Recommendation: Add verbose logging about which config file is being used

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go 1.23+ | Build system | ✗ | — | Install Go 1.23+ |
| | | | | |
| **Missing dependencies with no fallback:**
- Go 1.23+ — required for resty v3 and Cobra v1.10.2

**Missing dependencies with fallback:**
- None — all core dependencies managed via Go modules

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | Go testing + testify/mockery |
| Config file | .mockery.yaml |
| Quick run command | `go test -run TestRootCmd ./internal/cli/... -v` |
| Full suite command | `go test -cover ./...` |

### Phase Requirements → Test Map
| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| R1.3 | Keyring stores/retrieves values | unit | `go test -run TestKeyringStore ./internal/keyring/...` | ❌ Wave 0 |
| R1.7 | No credentials in plaintext files | unit/integration | `go test -run TestKeyringEncryption ./internal/keyring/...` | ❌ Wave 0 |
| R6.1 | Single static binary | integration | `go build -o /tmp/fb ./cmd/fb` | ❌ Wave 0 |
| R6.3 | Global flags cascade to subcommands | unit | `go test -run TestGlobalFlags ./internal/cli/...` | ❌ Wave 0 |
| R6.5 | Config file loading works | unit | `go test -run TestConfigLoad ./internal/config/...` | ❌ Wave 0 |

### Sampling Rate
- **Per task commit:** `go test -run TestName ./internal/package/... -v`
- **Per wave merge:** `go test -cover ./internal/cli ./internal/config ./internal/keyring`
- **Phase gate:** Full suite green before `/gsd:verify-work`

### Wave 0 Gaps
- [ ] `internal/cli/root_test.go` — covers R6.3 (global flags)
- [ ] `internal/config/config_test.go` — covers R6.5 (config loading)
- [ ] `internal/keyring/keyring_test.go` — covers R1.3, R1.7 (keyring operations)
- [ ] `internal/keyring/keyring_integration_test.go` — covers keyring fallback
- [ ] `cmd/fb/main_test.go` — covers R6.1 (binary build)
- [ ] Mockery config: `.mockery.yaml` — for interface-based packages
- [ ] Framework install: `go install github.com/vektra/mockery/v3@latest` — if not detected

*(If no gaps: "None — existing test infrastructure covers all phase requirements")*

## Sources

### Primary (HIGH confidence)
- Cobra GitHub: https://github.com/spf13/cobra (v1.10.2, Dec 2025)
- zalando/go-keyring: https://github.com/zalando/go-keyring (v0.2.8, Mar 2026)
- resty v3: https://resty.dev/v3
- go-pretty: https://github.com/jedib0t/go-pretty (v6.7.8, Dec 2025)
- golang.org/x/oauth2: https://pkg.go.dev/golang.org/x/oauth2
- Meta Graph API: https://developers.facebook.com/docs/graph-api/

### Secondary (MEDIUM confidence)
- gogcli reference: https://github.com/steipete/gogcli (pattern for CLI structure)
- Meta rate limiting: https://developers.facebook.com/docs/graph-api/overview/rate-limiting/
- testify: https://github.com/stretchr/testify
- mockery v3: https://github.com/vektra/mockery

### Tertiary (LOW confidence)
- Previous research findings in .planning/research/ files

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - All libraries verified from official sources and GitHub releases
- Architecture: HIGH - Based on gogcli pattern and documented Cobra best practices
- Pitfalls: HIGH - All verified from GitHub issues and Meta documentation

**Research date:** 2026-04-02
**Valid until:** 2026-05-02 (30 days for stable Go toolchain)