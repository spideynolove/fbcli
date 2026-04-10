---
phase: 4
slug: page-discovery-commands
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-04-10
---

# Phase 4 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | go test |
| **Config file** | none — existing infrastructure |
| **Quick run command** | `go test ./internal/meta/... ./internal/cmd/pages/... ./internal/output/... -count=1 -timeout=30s` |
| **Full suite command** | `go test ./... -count=1 -timeout=60s` |
| **Estimated runtime** | ~10 seconds |

---

## Sampling Rate

- **After every task commit:** Run `go test ./internal/meta/... ./internal/cmd/pages/... -count=1 -timeout=30s`
- **After every plan wave:** Run `go test ./... -count=1 -timeout=60s`
- **Before `/gsd-verify-work`:** Full suite must be green
- **Max feedback latency:** 30 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 04-01-01 | 01 | 1 | R2.1, R2.2 | T-4-01 | Page tokens not logged | unit | `go test ./internal/meta/... -run TestPage` | W0 | ⬜ pending |
| 04-01-02 | 01 | 1 | R3.7 | — | Pagination cursor validated | unit | `go test ./internal/meta/... -run TestPagination` | W0 | ⬜ pending |
| 04-02-01 | 02 | 2 | R2.1, R2.2 | — | N/A | unit | `go test ./internal/cmd/pages/... -run TestPagesCmd` | W0 | ⬜ pending |
| 04-02-02 | 02 | 2 | R4.1, R4.2, R4.3 | — | N/A | unit | `go test ./internal/cmd/pages/... -run TestPagesOutput` | W0 | ⬜ pending |
| 04-03-01 | 03 | 3 | R2.4, R6.4 | — | Page ID validated | unit | `go test ./internal/cmd/pages/... -run TestPageSelect` | W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `internal/meta/pages_test.go` — stubs for Page API client tests
- [ ] `internal/cmd/pages/pages_test.go` — stubs for pages command tests

*If none: "Existing infrastructure covers all phase requirements."*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| None | — | — | — |

*If none: "All phase behaviors have automated verification."*

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 30s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
