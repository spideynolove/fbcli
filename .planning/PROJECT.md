# fbcli

## What This Is

`fbcli` is a Go-based command-line tool for managing Facebook Pages via the official Meta Graph/Pages APIs. It is designed to be used by both human operators and AI agents (LLMs, automation pipelines), following the `gogcli` pattern: unified binary, grouped subcommands, JSON-first output, multi-account support, OS keyring credential storage, command allowlisting, and dry-run enforcement. Personal-profile auto-posting is explicitly out of scope — the Pages API is the only programmatic publishing target.

## Core Value

An AI agent can safely publish, read, and manage Facebook Pages without shell-scraping, headless browsers, or custom glue — just deterministic commands, machine-readable JSON, and scoped credentials.

## Requirements

### Validated

- [x] OAuth browser flow + manual token import; token refresh; credentials stored in OS keyring (Validated in Phase 02: oauth-flow-token-management)
- [x] Multi-account support with `--account` flag and `FB_ACCOUNT` env var (Validated in Phase 02: keyring-backed account store)
- [x] Multi-page support with `--page` flag and `FB_PAGE` env var (Validated in Phase 02: page token storage per-account/per-page)

### Active

- [ ] Single `fb` binary with grouped subcommands (`fb auth`, `fb pages`, `fb posts`, `fb comments`, `fb media`)
- [ ] JSON-first output (`--output=json|table|plain`, default `table`) written to stdout; hints/errors to stderr
- [ ] Deterministic exit codes: 0 = success, 1 = API/user error, 2 = usage error
- [ ] `--dry-run` flag on all write commands (shows intent, no mutation)
- [x] `--readonly` mode — refuses all mutating operations (Validated in Phase 06: policy-engine-agent-features)
- [x] Command allowlist in config — restrict which commands a subagent may call (Validated in Phase 06: policy-engine-agent-features)
- [ ] `--confirm` flag / interactive prompt before destructive/publishing actions
- [ ] Page CRUD: list pages, get page details
- [ ] Post CRUD: create, list, get, update, delete Page posts
- [ ] Scheduled post publishing (`--scheduled-time`)
- [x] JSON schemas for agent tooling introspection via `fb schema export` (Validated in Phase 06: policy-engine-agent-features)

### Out of Scope

- Personal timeline auto-posting — Meta platform policy; Pages API is the supported programmatic surface
- Facebook Groups automation — progressively restricted by Meta; brittle foundation
- Real-time event streaming — not available in Pages API; defer to v2+
- MCP wrapper / agent profiles — v3 feature
- Video upload — storage/bandwidth complexity; defer to v2

## Context

- Modeled on `github.com/steipete/gogcli`: one binary, many command groups, JSON-first, multi-account, keyring auth, allowlists
- Meta Graph API v21+ / Pages API is the only official programmatic publishing surface for Page content
- AI agents need: deterministic commands, stable JSON schemas, dry-run mode, allowlists, scoped auth, and structured error objects with `retryable` field
- Cobra is the established Go CLI framework; `zalando/go-keyring` or `99designs/keyring` for OS keyring storage
- Output layer must support table (default), JSON, and plain renderers consistently across all commands

## Constraints

- **Tech stack**: Go — single static binary, strong CLI ecosystem, easy distribution, subprocess-friendly for MCP use
- **API**: Meta Graph/Pages API only — no unofficial endpoints, no browser automation
- **Auth**: OS keyring only — no plaintext credential files
- **Scope**: Pages API surface only for v1 — personal timeline and Groups are out of scope
- **Compatibility**: Must work on Linux, macOS, Windows (keyring abstraction required)

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Go over Python/Rust | Single static binary, gogcli parity, strong CLI ecosystem | — Pending |
| Pages API only (no personal timeline) | Meta platform policy; only supported programmatic surface | ✓ Good |
| OS keyring for credentials | Never plaintext; agent-safe secret handling | — Pending |
| Cobra for CLI framework | Standard Go CLI pattern; large command tree support | — Pending |
| JSON-first output with table default | Humans get readable tables; agents get `--output=json` | — Pending |
| Command allowlist in config | Restrict subagent blast radius; safe default for automation | — Pending |

## Evolution

This document evolves at phase transitions and milestone boundaries.

**After each phase transition** (via `/gsd:transition`):
1. Requirements invalidated? → Move to Out of Scope with reason
2. Requirements validated? → Move to Validated with phase reference
3. New requirements emerged? → Add to Active
4. Decisions to log? → Add to Key Decisions
5. "What This Is" still accurate? → Update if drifted

**After each milestone** (via `/gsd:complete-milestone`):
1. Full review of all sections
2. Core Value check — still the right priority?
3. Audit Out of Scope — reasons still valid?
4. Update Context with current state

---
*Last updated: 2026-04-13 after Phase 06 completion*
