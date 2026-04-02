# Requirements: fbcli

**Version:** 1.0
**Status:** Active
**Last Updated:** 2026-04-02

---

## Requirement Categories

### R1: Authentication & Authorization

| ID | Requirement | Priority | V1 | Success Criteria |
|----|-------------|----------|----|------------------|
| **R1.1** | Browser-based OAuth 2.0 login flow | P0 | ✓ | User can run `fb auth login` and complete auth in browser |
| **R1.2** | Manual token import for remote/headless auth | P1 | ✓ | `fb auth login --remote` provides instructions for manual completion |
| **R1.3** | Multi-account storage via OS keyring | P0 | ✓ | Multiple Meta app/page contexts stored, selectable via `--account` |
| **R1.4** | Page access token derivation and storage | P0 | ✓ | `fb auth page list` shows accessible Pages; page tokens stored separately |
| **R1.5** | Token inspection and expiry warnings | P1 | ✓ | `fb auth status` shows scopes, expiry, and warns if < 7 days remaining |
| **R1.6** | Token refresh via Facebook exchange endpoint | P0 | ✓ | Tokens proactively extended before expiry via `fb_exchange_token` |
| **R1.7** | Secure credential storage (no plaintext) | P0 | ✓ | All tokens stored in OS keyring only |

### R2: Page Discovery & Management

| ID | Requirement | Priority | V1 | Success Criteria |
|----|-------------|----------|----|------------------|
| **R2.1** | List Pages user can administer | P0 | ✓ | `fb pages list` returns Page objects with id, name, category, tasks |
| **R2.2** | Get details for a specific Page | P1 | ✓ | `fb pages get <page-id>` returns full Page metadata |
| **R2.3** | Set default Page context | P1 | ✓ | `fb auth page use <page-id>` sets default for subsequent commands |
| **R2.4** | Page selection via `--page` flag and `FB_PAGE` env | P1 | ✓ | Commands use specified page context deterministically |

### R3: Post CRUD Operations

| ID | Requirement | Priority | V1 | Success Criteria |
|----|-------------|----------|----|------------------|
| **R3.1** | Create published Page post | P0 | ✓ | `fb posts create --message "..."` publishes immediately |
| **R3.2** | Create scheduled Page post | P1 | ✓ | `fb posts schedule --message "..." --publish-at "2025-12-31T23:59:59Z"` schedules post |
| **R3.3** | List recent Page posts | P0 | ✓ | `fb posts list` returns paginated post list |
| **R3.4** | Get single post details | P1 | ✓ | `fb posts get <post-id>` returns full post metadata |
| **R3.5** | Update existing post message | P1 | ✓ | `fb posts update <post-id> --message "..."` updates post |
| **R3.6** | Delete post | P1 | ✓ | `fb posts delete <post-id>` removes post (with confirmation) |
| **R3.7** | Pagination support for list operations | P1 | ✓ | `--limit`, `--after` cursor flags work correctly |

### R4: Output & Rendering

| ID | Requirement | Priority | V1 | Success Criteria |
|----|-------------|----------|----|------------------|
| **R4.1** | JSON output mode for all commands | P0 | ✓ | `--output=json` returns stable, parseable JSON |
| **R4.2** | Table output mode (default) | P1 | ✓ | Human-readable ASCII tables |
| **R4.3** | Plain output mode for scripting | P1 | ✓ | `--output=plain` returns TSV/CSV compatible output |
| **R4.4** | Structured error output | P0 | ✓ | Errors include code, message, retryable flag |
| **R4.5** | stdout/stderr separation | P0 | ✓ | Data to stdout, hints/errors to stderr |
| **R4.6** | Deterministic exit codes | P0 | ✓ | 0=success, 1=API error, 2=usage error |

### R5: Agent Safety

| ID | Requirement | Priority | V1 | Success Criteria |
|----|-------------|----------|----|------------------|
| **R5.1** | `--dry-run` flag for all write commands | P0 | ✓ | Shows intent without executing |
| **R5.2** | `--readonly` global mode | P0 | ✓ | Blocks all write operations when enabled |
| **R5.3** | Command allowlist in config | P1 | ✓ | Config file defines allowed/denied commands |
| **R5.4** | `--confirm` flag for destructive operations | P1 | ✓ | Explicit confirmation before delete/update |
| **R5.5** | Stable JSON schemas | P1 | ✓ | Schemas available via `fb schema export` |
| **R5.6** | Non-TTY safe operation | P0 | ✓ | No interactive prompts in non-terminal mode |

### R6: CLI UX

| ID | Requirement | Priority | V1 | Success Criteria |
|----|-------------|----------|----|------------------|
| **R6.1** | Single static binary distribution | P0 | ✓ | No runtime dependencies |
| **R6.2** | Shell completion (bash/zsh/fish/powershell) | P1 | ✓ | `fb completion <shell>` generates completion script |
| **R6.3** | Global flags: `--account`, `--page`, `--output`, `--dry-run`, `--readonly` | P0 | ✓ | Persistent flags work across all subcommands |
| **R6.4** | Environment variable support | P1 | ✓ | `FB_ACCOUNT`, `FB_PAGE` provide defaults |
| **R6.5** | Config file for defaults | P1 | ✓ | `~/.fbcli/config.json` stores user preferences |
| **R6.6** | Help text and examples | P1 | ✓ | `--help` shows usage + examples |

### R7: Error Handling & Resilience

| ID | Requirement | Priority | V1 | Success Criteria |
|----|-------------|----------|----|------------------|
| **R7.1** | HTTP retry with exponential backoff | P0 | ✓ | Transient errors retry automatically |
| **R7.2** | Rate limit detection and backoff | P0 | ✓ | Reads `X-App-Usage` headers, backs off |
| **R7.3** | Token expiry handling | P0 | ✓ | Detects expired tokens, prompts re-auth |
| **R7.4** | Permission error clarity | P1 | ✓ | Errors show missing scope explicitly |
| **R7.5** | Network timeout handling | P1 | ✓ | `--timeout` flag configures request timeout |
| **R7.6** | Request ID correlation | P2 | ✓ | `--request-id` for debugging |

### R8: Cross-Platform Support

| ID | Requirement | Priority | V1 | Success Criteria |
|----|-------------|----------|----|------------------|
| **R8.1** | Linux support (Secret Service) | P0 | ✓ | Works with GNOME Keyring/KWallet |
| **R8.2** | macOS support (Keychain) | P0 | ✓ | Stores in macOS Keychain |
| **R8.3** | Windows support (Credential Manager) | P0 | ✓ | Stores in Windows Credential Manager |
| **R8.4** | Headless fallback for CI | P1 | ✓ | `--keyring-backend=file` for environments without keyring daemon |

---

## Out of Scope (V1)

| Feature | Reason |
|---------|--------|
| Personal timeline auto-posting | Not supported by Meta official API; use Share Dialog |
| Facebook Groups automation | Progressively restricted by Meta; unstable target |
| Media uploads (photo/video) | Defer to V2 (storage/bandwidth complexity) |
| Comments moderation | Defer to V2 (nice-to-have, not core) |
| Insights/analytics | Defer to V2 |
| Share dialog launcher | Defer to V3 |
| MCP wrapper | Defer to V3 |
| Template system | Defer to V3 |

---

## Non-Functional Requirements

### NFR1: Performance
- Startup time: < 100ms for auth-loaded commands
- API request timeout: 30s default, configurable

### NFR2: Security
- No credentials in plaintext files
- No credentials in logs (redact tokens)
- Minimum privilege: request only required scopes

### NFR3: Reliability
- 80% test coverage minimum
- All commands tested with mocked API client
- Integration tests for auth flow

### NFR4: Maintainability
- All packages communicate via interfaces
- Auto-generated mocks (mockery)
- Clean separation: CLI layer → policy → auth → API → output

---

## Success Criteria

V1 is complete when:

1. A user can run `fb auth login`, select a Page, and create a post
2. An AI agent can run `fb posts list --output=json` and receive parseable JSON
3. `--dry-run` and `--readonly` modes work correctly
4. Binary runs on Linux, macOS, Windows without runtime dependencies
5. All requirements marked V1 have passing tests
