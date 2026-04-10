# Roadmap: fbcli

**Version:** 1.0
**Granularity:** Coarse (3-5 phases, 1-3 plans each)
**Last Updated:** 2026-04-10

---

## Milestone 1: Core CLI & Authentication

**Goal:** Working CLI with OAuth flow, keyring storage, multi-account support

### Phase 1: Project Bootstrap & Auth Infrastructure

**Deliverables:**
- Go module initialized with dependencies (Cobra, go-keyring, resty, go-pretty, x/oauth2, testify, mockery)
- Project structure: `cmd/fb/`, `internal/` packages
- Root command with global flags (`--account`, `--page`, `--output`, `--dry-run`, `--readonly`)
- Config file loader (`~/.fbcli/config.json`)
- Keyring storage adapter with fallback backend

**Plans:** 3 plans in 2 waves

Plans:
- [x] 01-01-PLAN.md — Initialize Go module, project structure, and Cobra root command with global flags
- [x] 01-02-PLAN.md — Implement keyring storage with OS backend and encrypted file fallback
- [x] 01-03-PLAN.md — Implement config loader with env var overrides and Cobra integration [COMPLETE]

**Validation:**
- `fb --version` outputs version
- `fb --help` shows command tree
- Config file loading works
- Keyring stores/retrieves test values

**Requirements Satisfied:** R1.3, R1.7, R6.1, R6.3, R6.4, R6.5, R8.1, R8.2, R8.3, R8.4

---

### Phase 2: OAuth Flow & Token Management

**Deliverables:**
- Browser OAuth flow using `golang.org/x/oauth2`
- Manual/remote auth flow (`--remote` flag)
- Facebook token exchange implementation
- Token storage in keyring (user tokens + page tokens + metadata)
- `fb auth login`, `fb auth logout`, `fb auth status`, `fb auth page list`, `fb auth page use`

**Plans:** 2/3 plans executed

Plans:
- [x] 02-00-PLAN.md — Wave 0: Create test stubs and shared test helpers (Nyquist compliance)
- [x] 02-01-PLAN.md — Auth core: keyring metadata methods, types, OAuth browser/remote flow, TokenSource with fb_exchange_token, page derivation, token status
- [ ] 02-02-PLAN.md — Auth CLI commands: login, logout, status, page list, page use with Cobra integration + token refresh end-to-end test

**Validation:**
- `fb auth login` completes browser flow and stores token
- `fb auth status` shows scopes, expiry
- `fb auth page list` shows accessible Pages
- Token refresh extends expiring tokens (verified by TestTokenRefresh_EndToEnd)

**Requirements Satisfied:** R1.1, R1.2, R1.4, R1.5, R1.6, R2.1, R2.3

---

## Milestone 2: Meta API Client & Page Operations

**Goal:** Typed graph API client with Page discovery

### Phase 3: Meta API Client & Output Rendering

**Deliverables:**
- Resty-based HTTP client with retry and rate limit handling
- Typed API clients for Pages and Posts
- Output renderer interface with JSON/table/plain implementations
- Error normalizer mapping Meta errors to CLI error schema

**Plans:** 3/3 plans complete

Plans:
- [x] 03-00-PLAN.md — Wave 0: Install resty v3 and go-pretty v6, create test stubs for meta and output packages [COMPLETE]
- [x] 03-01-PLAN.md — Meta API client: resty HTTP client with retry, rate limits, token expiry, error normalizer
- [x] 03-02-PLAN.md — Output renderers: Renderer interface with JSON/table/plain implementations

**Validation:**
- HTTP client retries on transient errors
- Rate limit headers parsed and backoff implemented
- All commands support `--output=json|table|plain`
- Errors include code, message, retryable flag

**Requirements Satisfied:** R4.1, R4.2, R4.3, R4.4, R4.5, R4.6, R7.1, R7.2, R7.3, R7.4

---

### Phase 4: Page Discovery Commands

**Deliverables:**
- `fb pages list`, `fb pages get` commands
- Page object schema and renderer
- Pagination support for list operations
- Page selection via `--page` flag and `FB_PAGE` env

**Plans:** 3 plans in 3 waves

Plans:
- [ ] 04-00-PLAN.md — Wave 0: Test stubs and package scaffolding for pages commands
- [ ] 04-01-PLAN.md — Page API client: GetPages with pagination, GetPageByID with extended fields
- [ ] 04-02-PLAN.md — Pages CLI commands: list, get with output rendering, token sanitization, page selection

**Validation:**
- `fb pages list` returns Pages in table/JSON
- `fb pages get <id>` returns full Page metadata
- `--limit` and `--after` work correctly
- `FB_PAGE` env var sets default page

**Requirements Satisfied:** R2.1, R2.2, R2.4, R3.7

---

## Milestone 3: Post Management & Agent Safety

**Goal:** Full post CRUD with agent safety features

### Phase 5: Post CRUD Commands

**Deliverables:**
- `fb posts create`, `fb posts schedule`, `fb posts list`, `fb posts get`, `fb posts update`, `fb posts delete`
- Post object schema and renderer
- Dry-run mode for all write commands
- `--confirm` flag for destructive operations

**Plans:**
1. Implement Post API client (CRUD + schedule)
2. Implement Post commands with renderers
3. Implement dry-run mode
4. Implement confirmation prompts

**Validation:**
- `fb posts create --message "test"` publishes post
- `fb posts schedule --message "test" --publish-at "..."` schedules post
- `fb posts list` returns posts with pagination
- `fb posts update` and `delete` require `--confirm` or interactive approval
- `--dry-run` shows intent without executing

**Requirements Satisfied:** R3.1, R3.2, R3.3, R3.4, R3.5, R3.6, R5.1, R5.4, R5.6

---

### Phase 6: Policy Engine & Agent Features

**Deliverables:**
- Policy engine with allowlist/denylist enforcement
- `--readonly` global mode
- Command allowlist config file support
- `fb policy show/allow/deny` commands
- JSON schema export (`fb schema export`)
- Shell completion generation

**Plans:**
1. Implement policy engine (readonly guard, allowlist evaluator)
2. Implement policy commands
3. Implement JSON schema generation and export
4. Generate shell completion scripts

**Validation:**
- `--readonly` blocks all write commands
- Policy allowlist blocks denied commands
- `fb schema export` outputs valid JSON schemas
- Shell completion works for bash/zsh/fish

**Requirements Satisfied:** R5.2, R5.3, R5.5, R6.2

---

## Phase Summary

| Phase | Milestone | Plans | Key Deliverables |
|-------|-----------|-------|------------------|
| 1 | Core & Auth | 3 | Bootstrap, keyring, config |
| 2 | 2/3 | In Progress|  |
| 3 | 3/3 | Complete   | 2026-04-10 |
| 4 | API & Pages | 3 | Page commands, pagination |
| 5 | Posts & Safety | 4 | Post CRUD, dry-run, confirmation |
| 6 | Posts & Safety | 4 | Policy engine, schemas, completion |

**Total:** 6 phases, 20 plans, 3 milestones

---

## Dependencies

| Phase | Depends On | Notes |
|-------|------------|-------|
| 1 | None | Starting point |
| 2 | 1 | Needs config and keyring |
| 3 | 2 | Needs auth infrastructure |
| 4 | 3 | Needs API client and renderers |
| 5 | 4 | needs Page context for posts |
| 6 | 5 | Needs post commands for policy enforcement |

---

## Estimated Complexity

| Phase | Complexity | Reason |
|-------|------------|--------|
| 1 | Low | Standard Go project setup |
| 2 | High | OAuth + Facebook token exchange non-standard |
| 3 | Medium | HTTP client, renderers, error handling |
| 4 | Low | Read-only commands |
| 5 | Medium | Write commands + safety features |
| 6 | Medium | Policy engine + schemas |

---

## Next Action

Run `/gsd:execute-phase 04` to execute Phase 4: Page Discovery Commands
