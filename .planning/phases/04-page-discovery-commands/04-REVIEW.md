---
phase: 04-page-discovery-commands
reviewed: 2026-04-11T00:00:00Z
depth: standard
files_reviewed: 11
files_reviewed_list:
  - internal/cli/ctx.go
  - internal/cli/root.go
  - internal/cli/root_test.go
  - internal/cmd/pages/get.go
  - internal/cmd/pages/get_test.go
  - internal/cmd/pages/list.go
  - internal/cmd/pages/list_test.go
  - internal/cmd/pages/pages.go
  - internal/config/types.go
  - internal/meta/pages.go
  - internal/meta/pages_test.go
findings:
  critical: 0
  warning: 1
  info: 4
  total: 5
status: issues_found
---

# Phase 4: Code Review Report

**Reviewed:** 2026-04-11T00:00:00Z
**Depth:** standard
**Files Reviewed:** 11
**Status:** issues_found

## Summary

Reviewed the full page discovery command layer across 11 files: CLI root/bootstrap, config context, pages subcommands (list, get), Meta API client methods, and all associated tests. The code is well-structured and demonstrates good security practices -- access tokens are sanitized before output, page IDs are validated against path traversal and injection, and `url.PathEscape` provides a second layer of defense. The config context propagation from `PersistentPreRunE` through `config.NewContext` to `configFromCmd` is correctly implemented.

One warning was found in test code: `TestResolveFlagsWithChanges` executes `RootCmd` without setting an output writer, risking panics or writing to a previous test's buffer. Several info-level items cover redundant test helpers and an incomplete percent-encoding check in the page ID validator (mitigated by `url.PathEscape`).

## Warnings

### WR-01: TestResolveFlagsWithChanges executes RootCmd without SetOutput

**File:** `internal/cli/root_test.go:197-209`
**Issue:** `TestResolveFlagsWithChanges` calls `RootCmd.Execute()` on line 199 without first calling `SetOutput(buf)`. Every other test in this file calls `SetOutput` before executing. If this test runs after a test that set output to a `bytes.Buffer` scoped to that test function, `RootCmd` holds a dangling reference to a finalized buffer. If it runs first (alphabetically it does not), `RootCmd` still writes to `os.Stdout` which is incorrect for a unit test. Additionally, the test calls `RootCmd.Execute()` with `--account`, `--output`, and `--readonly` flags followed by `version`, which triggers `PersistentPreRunE` and config loading. Since `HOME` is not overridden in this test, it may load the developer's real `~/.fbcli/config.json` or fail depending on environment, making this test non-hermetic.

**Fix:**
```go
func TestResolveFlagsWithChanges(t *testing.T) {
    dir := t.TempDir()
    t.Setenv("HOME", dir)

    cfg := config.Default()
    cfg.DefaultAccount = "config-acct"
    cfg.OutputFormat = "json"

    buf := new(bytes.Buffer)
    SetOutput(buf)
    RootCmd.SetArgs([]string{"--account", "flag-acct", "--output", "plain", "--readonly", "version"})
    RootCmd.Execute()

    pf := RootCmd.PersistentFlags()
    ResolveFlags(RootCmd, cfg)

    assert.True(t, pf.Changed("account"))
    assert.Equal(t, "flag-acct", cfg.DefaultAccount)
    assert.True(t, pf.Changed("output"))
    assert.Equal(t, "plain", cfg.OutputFormat)
    assert.True(t, pf.Changed("readonly"))
    assert.True(t, cfg.Readonly)
}
```

## Info

### IN-01: Custom contains/containsStr reimplements strings.Contains

**File:** `internal/meta/pages_test.go:316-327`
**Issue:** The `contains` and `containsStr` functions are hand-rolled implementations of `strings.Contains`. This adds unnecessary code that must be maintained and understood by readers. Go's standard library `strings.Contains` handles the edge cases (empty substring, substring longer than string) correctly.

**Fix:** Replace all calls to `contains(err.Error(), ...)` with `strings.Contains(err.Error(), ...)` and remove both helper functions. The `strings` import is already present in the file.

### IN-02: validatePageID checks encoded slash but not other encoded delimiters

**File:** `internal/meta/pages.go:34`
**Issue:** The validator explicitly checks for `%2f` (encoded `/`) but does not check for `%26` (`&`), `%3f` (`?`), or `%23` (`#`). A value like `123%26access_token%3Dstolen` would pass `validatePageID` since `%26` and `%3D` are not in the checked set. However, `url.PathEscape` on line 74 re-encodes the `%` character as `%25`, so the actual HTTP request would send `123%2526access_token%253Dstolen` -- the server decodes this as the literal string `123%26access_token%3Dstolen`, not as query parameters. The defense is effective but the validator is incomplete as a standalone check.

**Fix:** For completeness, either add checks for `%26`, `%3f`, `%23` or simply check for any `%` character:
```go
if strings.Contains(id, "%") {
    return fmt.Errorf("invalid page ID %q: must not contain percent-encoded characters", id)
}
```

### IN-03: Global flag variables in global_flags.go are process-wide mutable state

**File:** `internal/cli/global_flags.go:8-15`
**Issue:** The package-level `var` declarations (`Account`, `Page`, `Output`, etc.) are bound to Cobra flags via `StringVarP`/`BoolVarP` in `init()`. Since Cobra parses flags into these globals, they are shared mutable state for the entire process. This is the standard Cobra pattern and works correctly for a CLI (single invocation), but it means the `ResolveFlags` function reads from globals that could be stale if called at the wrong time. The tests in `root_test.go` demonstrate this fragility -- tests must carefully sequence `SetArgs` and `Execute` calls.

**Fix:** Acceptable for a CLI application. No change needed now. For future commands, consider binding flags to local variables within command closures instead.

### IN-04: get.go duplicates sanitization pattern from list.go

**File:** `internal/cmd/pages/get.go:50-51`
**Issue:** The token sanitization pattern (`sanitized := *page; sanitized.AccessToken = ""`) is duplicated between `get.go` (line 50-51) and `list.go` (line 63-67). If the `auth.Page` struct gains additional sensitive fields, both locations must be updated.

**Fix:** Consider adding a `Sanitize()` method to `auth.Page` that returns a copy with sensitive fields cleared:
```go
func (p Page) Sanitized() Page {
    p.AccessToken = ""
    return p
}
```

---

_Reviewed: 2026-04-11T00:00:00Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
