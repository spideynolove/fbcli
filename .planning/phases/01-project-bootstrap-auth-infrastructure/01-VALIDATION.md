---
phase: 1
slug: project-bootstrap-auth-infrastructure
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-04-02
---

# Phase 1 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | go test + testify |
| **Config file** | .mockery.yaml (Wave 0 installs) |
| **Quick run command** | `go test ./... -short` |
| **Full suite command** | `go test ./... -cover` |
| **Estimated runtime** | ~5 seconds |

---

## Sampling Rate

- **After every task commit:** Run `go test ./... -short`
- **After every plan wave:** Run `go test ./... -cover`
- **Before `/gsd:verify-work`:** Full suite must be green
- **Max feedback latency:** 10 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|-----------|-------------------|-------------|--------|
| 01-01-01 | 01 | 1 | R6.1 | unit | `go test ./cmd/fb` | ❌ W0 | ⬜ pending |
| 01-01-02 | 01 | 1 | R6.3 | unit | `go test ./internal/cli` | ❌ W0 | ⬜ pending |
| 01-02-01 | 02 | 1 | R1.7, R8.1 | unit | `go test ./internal/keyring` | ❌ W0 | ⬜ pending |
| 01-03-01 | 03 | 1 | R6.5 | unit | `go test ./internal/config` | ❌ W0 | ⬜ pending |
| 01-03-02 | 03 | 1 | R6.4 | unit | `go test ./internal/config -run TestEnvVar` | ❌ W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `go.mod` — Go module initialized with dependencies
- [ ] `.mockery.yaml` — mockery config for interface mocking
- [ ] `cmd/fb/main_test.go` — stub test for version command
- [ ] `internal/cli/root_test.go` — stub test for root command
- [ ] `internal/keyring/keyring_test.go` — stub test for keyring interface
- [ ] `internal/config/config_test.go` — stub test for config loader

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| `fb --version` outputs version | R6.1 | Binary build artifact | Run `go run cmd/fb/main.go --version` |
| `fb --help` shows command tree | R6.3 | CLI visual output | Run `go run cmd/fb/main.go --help` |
| Keyring stores test value | R1.7 | Requires keyring daemon | Run `fb test-keyring` (manual helper) |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 10s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
