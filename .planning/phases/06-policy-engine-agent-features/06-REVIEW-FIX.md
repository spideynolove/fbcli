---
phase: 06-policy-engine-agent-features
fixed_at: 2026-04-13T00:00:00Z
review_path: .planning/phases/06-policy-engine-agent-features/06-REVIEW.md
iteration: 1
findings_in_scope: 2
fixed: 2
skipped: 0
status: all_fixed
---

# Phase 06: Code Review Fix Report

**Fixed at:** 2026-04-13T00:00:00Z
**Source review:** .planning/phases/06-policy-engine-agent-features/06-REVIEW.md
**Iteration:** 1

**Summary:**
- Findings in scope: 2
- Fixed: 2
- Skipped: 0

## Fixed Issues

### WR-01: Invalid allowlist glob patterns silently ignored

**Files modified:** `internal/policy/checker.go`
**Commit:** 7cc5cc3
**Applied fix:** Changed `matchGlob` to return `(bool, error)` instead of `bool`, propagating `filepath.Match` errors with a descriptive message including the invalid pattern. Updated `CheckCommand` and `IsAllowed` callers to handle and wrap the error. Verified with `go vet` and existing tests passing.

### WR-02: Unused rootCmd parameter in NewSchemaExportCmd

**Files modified:** `internal/cmd/schema/export.go`, `internal/cli/root.go`
**Commit:** 1851d5f
**Applied fix:** Removed unused `rootCmd *cobra.Command` parameter from `NewSchemaExportCmd`. Updated call site in `internal/cli/root.go` to call `cmdschema.NewSchemaExportCmd()` without arguments. Verified with `go vet` and existing tests passing.

---

_Fixed: 2026-04-13T00:00:00Z_
_Fixer: Claude (gsd-code-fixer)_
_Iteration: 1_
