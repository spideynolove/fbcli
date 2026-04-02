# Phase 1: Project Bootstrap & Auth Infrastructure - Context

**Gathered:** 2026-04-02
**Status:** Ready for planning

<domain>
## Phase Boundary

Initialize the Go project infrastructure: module setup, package structure, root command with global flags, config file loader, and keyring storage adapter with headless fallback. This phase establishes the foundation that all future commands build upon.

**Deliverables:**
- Go module initialized with dependencies (Cobra, go-keyring, resty, go-pretty, x/oauth2, testify, mockery)
- Project structure: `cmd/fb/`, `internal/` packages
- Root command with global flags (`--account`, `--page`, `--output`, `--dry-run`, `--readonly`)
- Config file loader (`~/.fbcli/config.json`)
- Keyring storage adapter with fallback backend

**Validation:**
- `fb --version` outputs version
- `fb --help` shows command tree
- Config file loading works
- Keyring stores/retrieves test values

</domain>

<decisions>
## Implementation Decisions

### Go Module & Package Structure
- **D-01:** Module path is `github.com/spideynolove/fbcli` — matches repository path, standard Go convention
- **D-02:** Go 1.23 minimum — resty v3 requirement, sets clean baseline for distribution
- **D-03:** Package layout follows ARCHITECTURE.md from research:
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

### Config File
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

### Keyring Storage
- **D-09:** Primary backend: `zalando/go-keyring` v0.2.8 — pure Go, no CGO
- **D-10:** Fallback backend: encrypted file when `--keyring-backend=file` or Secret Service unavailable
- **D-11:** Keyring keys follow pattern: `fbcli/{account}/{key-type}` for clean namespacing
- **D-12:** Detection: attempt Secret Service first, fallback on connection error

### Root Command & Global Flags
- **D-13:** CLI framework: Cobra v1.10+ with `EnableTraverseRunHooks = true` for persistent PreRun chaining
- **D-14:** Global flags (persistent, cascade to all subcommands):
  - `--account string` — select account context
  - `--page string` — select page context
  - `--output string` — output format (json|table|plain)
  - `--dry-run` — show intent, don't execute
  - `--readonly` — block all write operations
  - `--verbose` — diagnostic output to stderr
- **D-15:** Flag precedence: CLI flags > environment variables > config file > defaults

### Version & Build Info
- **D-16:** Version injected at build time via `-ldflags "-X main.version=..."` — standard Go pattern
- **D-17:** Default to `dev` when build flag unset — clear indication of non-release build

### Testing Strategy
- **D-18:** Test layout: standard Go `package` tests with `_test.go` files co-located
- **D-19:** Mock generation: mockery v3 with `.mockery.yaml` config for interface-based packages
- **D-20:** Minimum 80% coverage — enforced via CI

### Claude's Discretion
- Exact `go.mod` dependency versions (use compatible latest at time of implementation)
- Makefile vs go-task for build automation
- CI/CD configuration (GitHub Actions, GitLab CI, etc.)

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Research & Architecture
- `.planning/research/STACK.md` — Complete technology stack decisions with rationale and alternatives considered
- `.planning/research/ARCHITECTURE.md` — Internal architecture patterns including command allowlist, multi-account store, output renderer interface
- `.planning/research/PITFALLS.md` — Known risks including Linux headless keyring, Cobra hook shadowing

### Requirements & Specifications
- `.planning/REQUIREMENTS.md` — Complete requirements matrix; Phase 1 primarily addresses R1.3, R1.7, R6.1, R6.3, R6.5
- `.planning/ROADMAP.md` § Phase 1 — Full phase description including deliverables and validation criteria
- `CLAUDE.md` — Project-specific guidance including communication rules, testing requirements, security checklist

### gogcli Reference
- Research SUMMARY.md references `github.com/steipete/gogcli` as the pattern to emulate for CLI structure, multi-account, and keyring integration

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- None — greenfield project

### Established Patterns
- None — Phase 1 establishes patterns for future phases

### Integration Points
- None — this is the foundation layer; future phases depend on this phase's config and keyring packages

</code_context>

<specifics>
## Specific Ideas

- "I want `fb --version` to show something like `fbcli version dev (commit: abc1234)` for dev builds"
- "Config file should be optional — CLI works without it, using sensible defaults"
- "Keyring fallback should be automatic in CI environments — don't make users pass extra flags"

</specifics>

<deferred>
## Deferred Ideas

- OAuth flow implementation — Phase 2
- API client — Phase 3
- Output renderers — Phase 3
- Policy engine — Phase 6
- MCP wrapper — Phase 7/V3

</deferred>

---

*Phase: 01-project-bootstrap-auth-infrastructure*
*Context gathered: 2026-04-02*
