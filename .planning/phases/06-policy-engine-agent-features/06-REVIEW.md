---
phase: 06-policy-engine-agent-features
reviewed: 2026-04-13T00:00:00Z
depth: standard
files_reviewed: 16
files_reviewed_list:
  - go.mod
  - go.sum
  - internal/cli/root.go
  - internal/cmd/completion/completion.go
  - internal/cmd/completion/completion_test.go
  - internal/cmd/policy/policy.go
  - internal/cmd/policy/policy_test.go
  - internal/cmd/posts/create.go
  - internal/cmd/posts/delete.go
  - internal/cmd/posts/schedule.go
  - internal/cmd/posts/update.go
  - internal/cmd/schema/export.go
  - internal/cmd/schema/export_test.go
  - internal/policy/annotations.go
  - internal/policy/checker.go
  - internal/policy/checker_test.go
findings:
  critical: 0
  warning: 2
  info: 3
  total: 5
status: issues_found
---

# Phase 06: Code Review Report

**Reviewed:** 2026-04-13T00:00:00Z
**Depth:** standard
**Files Reviewed:** 16
**Status:** issues_found

## Summary

Reviewed 16 source files comprising the policy engine, post CRUD commands (create, delete, schedule, update), completion command, schema export, and CLI root wiring. The codebase is well-structured and follows consistent patterns. The policy checker correctly enforces readonly mode and allowlist restrictions. Post commands properly annotate mutations and implement confirmation prompts.

Two warnings found: silent error swallowing in the glob matcher (which can make allowlist debugging difficult) and an unused parameter in the schema export command. Three informational items cover dead code, missing test coverage for allowlist validation, and a glob pattern edge case.

No security vulnerabilities, crashes, or data-loss risks were identified.

## Critical Issues

None.

## Warnings

### WR-01: Invalid allowlist glob patterns silently ignored

**File:** `internal/policy/checker.go:81`
**Issue:** `filepath.Match` returns an error when given an invalid glob pattern (e.g., unclosed bracket `[`). The error is discarded with `matched, _ := filepath.Match(...)`. If a user configures an invalid pattern in the allowlist, the affected commands will be silently denied with a generic "not allowed by policy" error, giving no indication that the pattern itself is malformed. This makes allowlist misconfiguration very difficult to diagnose.
**Fix:**
```go
func matchGlob(pattern, s string) (bool, error) {
	normalized := strings.ReplaceAll(pattern, ":", " ")
	matched, err := filepath.Match(normalized, s)
	if err != nil {
		return false, fmt.Errorf("invalid allowlist pattern %q: %w", pattern, err)
	}
	return matched, nil
}
```
Then propagate the error through `CheckCommand` and `IsAllowed`. Alternatively, validate patterns at config load time in `config.validate()`.

### WR-02: Unused rootCmd parameter in NewSchemaExportCmd

**File:** `internal/cmd/schema/export.go:13`
**Issue:** `NewSchemaExportCmd` accepts `rootCmd *cobra.Command` but never uses it. The function closes over `rootCmd` in the `RunE` but `runExport` does not reference it. This is dead code that implies future use but currently serves no purpose.
**Fix:**
```go
func NewSchemaExportCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:       "export [post|all]",
		Short:     "Export JSON schemas for CLI data types",
		Args:      cobra.ExactValidArgs(1),
		ValidArgs: []string{"post", "all"},
		RunE: func(cmd *cobra.Command, args []string) error {
			return runExport(cmd.OutOrStdout(), args[0])
		},
	}
	return cmd
}
```
Update the call site in `internal/cli/root.go:76` accordingly: `cmdschema.NewSchemaExportCmd()`.

## Info

### IN-01: Unreachable dead code in checker CommandPath normalization

**File:** `internal/policy/checker.go:28-30`
**Issue:** After `cmdPath = strings.TrimPrefix(cmdPath, "fb ")`, the check `if cmdPath == "fb"` is unreachable in practice. `CheckCommand` is called from `PersistentPreRunE`, which only fires when a non-root subcommand executes. `CommandPath()` will always return `"fb <subcommand>"` at that point, so the trim produces the subcommand path and the `"fb"` literal check never matches. This is defensive code, not harmful, but it is dead.
**Fix:** Remove lines 28-30 if the defensive check is not deemed necessary for future use cases (e.g., if `CheckCommand` is ever called directly on the root command).

### IN-02: No validation of allowlist patterns at config load time

**File:** `internal/config/config.go:109-123`
**Issue:** The `validate` function checks `OutputFormat` and `KeyringBackend` but does not validate that `Allowlist` entries are valid glob patterns. Invalid patterns will only surface as silent command denials at runtime (related to WR-01).
**Fix:** Add pattern validation in `validate`:
```go
for _, pattern := range cfg.Allowlist {
	normalized := strings.ReplaceAll(pattern, ":", " ")
	if _, err := filepath.Match(normalized, ""); err != nil {
		return fmt.Errorf("invalid allowlist pattern %q: %w", pattern, err)
	}
}
```

### IN-03: scheduleCmd has no confirmation prompt

**File:** `internal/cmd/posts/schedule.go:22-48`
**Issue:** The schedule command is annotated with `IsMutating: "true"` but lacks `ConfirmPrompt` annotation, unlike `delete.go` and `update.go`. Scheduled posts are also mutating operations that the user may want to confirm before execution, especially in non-interactive/agent contexts.
**Fix:** Add the `ConfirmPrompt` annotation and call `confirmAction` in the `RunE`, consistent with the pattern in `delete.go` and `update.go`:
```go
Annotations: map[string]string{
    policy.IsMutating:    "true",
    policy.ConfirmPrompt: "This will schedule a post for future publication",
},
```

---

_Reviewed: 2026-04-13T00:00:00Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
