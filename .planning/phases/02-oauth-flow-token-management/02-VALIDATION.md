---
phase: 2
slug: oauth-flow-token-management
status: draft
nyquist_compliant: true
wave_0_complete: true
created: 2026-04-03
---

# Phase 2 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | go test |
| **Config file** | none — standard Go testing |
| **Quick run command** | `go test ./internal/auth/... ./internal/cmd/auth/... -count=1 -short` |
| **Full suite command** | `go test ./... -count=1 -cover` |
| **Estimated runtime** | ~15 seconds |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/auth/... ./internal/cmd/auth/... -count=1 -short`
- **After every plan wave:** Run `go test ./... -count=1 -cover`
- **Before `/gsd:verify-work`:** Full suite must be green
- **Max feedback latency:** 15 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|-----------|-------------------|-------------|--------|
| 2-00-01 | 00 | 0 | (infra) | unit | `go build ./internal/auth/testhelpers/...` | YES | ⬜ pending |
| 2-00-02 | 00 | 0 | (infra) | unit | `go test ./internal/auth/... ./internal/cmd/auth/... -run "^$" -count=1` | YES | ⬜ pending |
| 2-01-01 | 01 | 1 | R1.1 | unit | `go test ./internal/auth/... -run TestOAuthConfig` | YES | ⬜ pending |
| 2-01-02 | 01 | 1 | R1.1 | integration | `go test ./internal/auth/... -run TestBrowserFlow` | YES | ⬜ pending |
| 2-01-03 | 01 | 1 | R1.2 | unit | `go test ./internal/auth/... -run TestRemoteFlow` | YES | ⬜ pending |
| 2-01-04 | 01 | 1 | R1.4 | unit | `go test ./internal/auth/... -run TestFetchAndStorePages` | YES | ⬜ pending |
| 2-01-05 | 01 | 1 | R1.5 | unit | `go test ./internal/auth/... -run TestGetTokenStatus` | YES | ⬜ pending |
| 2-01-06 | 01 | 1 | R1.6 | unit | `go test ./internal/auth/... -run TestFacebookTokenSource` | YES | ⬜ pending |
| 2-02-01 | 02 | 2 | R1.1 | integration | `go test ./internal/cmd/auth/... -run TestLoginCommand` | YES | ⬜ pending |
| 2-02-02 | 02 | 2 | R1.2 | integration | `go test ./internal/cmd/auth/... -run TestAuthCommand` | YES | ⬜ pending |
| 2-02-03 | 02 | 2 | R2.1 | integration | `go test ./internal/cmd/auth/... -run TestPageList` | YES | ⬜ pending |
| 2-02-04 | 02 | 2 | R2.3 | integration | `go test ./internal/cmd/auth/... -run TestPageUse` | YES | ⬜ pending |
| 2-02-05 | 02 | 2 | R1.6 | integration | `go test ./internal/auth/... -run TestTokenRefresh_EndToEnd` | YES | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [x] `internal/auth/testhelpers/helpers.go` — shared mock HTTP server and keyring backend
- [x] `internal/auth/oauth_test.go` — stubs for OAuth config, browser flow, remote flow
- [x] `internal/auth/token_test.go` — stubs for TokenSource, token refresh, exchange (including TestTokenRefresh_EndToEnd)
- [x] `internal/cmd/auth/login_test.go` — stubs for login commands
- [x] `internal/cmd/auth/page_test.go` — stubs for page commands (list, use)

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Browser opens OAuth consent page | R1.1 | Requires real browser + network | Run `fb auth login` and verify browser opens Facebook login |
| Token stored in OS keyring after login | R1.1 | Requires real keyring access | After `fb auth login`, check keyring entry exists via system tool |
| `fb auth status` displays human-readable output | R1.6 | Visual output verification | Run `fb auth status` and verify table output format |

---

## Validation Sign-Off

- [x] All tasks have `<automated>` verify or Wave 0 dependencies
- [x] Sampling continuity: no 3 consecutive tasks without automated verify
- [x] Wave 0 covers all MISSING references
- [x] No watch-mode flags
- [x] Feedback latency < 15s
- [x] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
