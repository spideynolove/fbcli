---
phase: 3
slug: meta-api-client-output-rendering
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-04-03
---

# Phase 3 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | go test + testify v1.11.1 |
| **Config file** | none — uses Go testing conventions |
| **Quick run command** | `go test ./internal/meta/... ./internal/output/... -v` |
| **Full suite command** | `go test ./... -cover` |
| **Estimated runtime** | ~10 seconds |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/meta/... ./internal/output/... -v`
- **After every plan wave:** Run `go test ./... -cover`
- **Before `/gsd:verify-work`:** Full suite must be green
- **Max feedback latency:** 10 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|-----------|-------------------|-------------|--------|
| 03-01-01 | 01 | 1 | R7.1 | unit | `go test ./internal/meta/... -run TestRetryLogic -v` | ❌ W0 | ⬜ pending |
| 03-01-02 | 01 | 1 | R7.2 | unit | `go test ./internal/meta/... -run TestRateLimitBackoff -v` | ❌ W0 | ⬜ pending |
| 03-01-03 | 01 | 1 | R7.3 | unit | `go test ./internal/meta/... -run TestTokenExpiry -v` | ❌ W0 | ⬜ pending |
| 03-01-04 | 01 | 1 | R7.4 | unit | `go test ./internal/meta/... -run TestPermissionError -v` | ❌ W0 | ⬜ pending |
| 03-02-01 | 02 | 1 | R4.1 | unit | `go test ./internal/output/... -run TestJSONRenderer -v` | ❌ W0 | ⬜ pending |
| 03-02-02 | 02 | 1 | R4.2 | unit | `go test ./internal/output/... -run TestTableRenderer -v` | ❌ W0 | ⬜ pending |
| 03-02-03 | 02 | 1 | R4.3 | unit | `go test ./internal/output/... -run TestPlainRenderer -v` | ❌ W0 | ⬜ pending |
| 03-02-04 | 02 | 1 | R4.5 | integration | `go test ./internal/output/... -run TestStreamSeparation -v` | ❌ W0 | ⬜ pending |
| 03-03-01 | 03 | 1 | R4.4 | unit | `go test ./internal/meta/... -run TestNormalizeError -v` | ❌ W0 | ⬜ pending |
| 03-03-02 | 03 | 1 | R4.6 | unit | `go test ./internal/meta/... -run TestExitCodes -v` | ❌ W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `internal/meta/client_test.go` — stubs for R7.1, R7.2, R7.3, R7.4
- [ ] `internal/output/renderer_test.go` — stubs for R4.1, R4.2, R4.3
- [ ] `internal/meta/errors_test.go` — stubs for R4.4, R4.6
- [ ] HTTP test server setup for mocking Meta API responses
- [ ] `go get github.com/go-resty/resty/v3 github.com/jedib0t/go-pretty/v6` — install dependencies

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| None | — | — | — |

*All phase behaviors have automated verification.*

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 10s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
