---
phase: 05-post-crud-commands
reviewed: 2026-04-12T00:00:00Z
depth: standard
files_reviewed: 19
files_reviewed_list:
  - internal/cli/global_flags.go
  - internal/cli/root.go
  - internal/cmd/posts/create.go
  - internal/cmd/posts/create_test.go
  - internal/cmd/posts/delete.go
  - internal/cmd/posts/delete_test.go
  - internal/cmd/posts/get.go
  - internal/cmd/posts/get_test.go
  - internal/cmd/posts/helpers.go
  - internal/cmd/posts/list.go
  - internal/cmd/posts/list_test.go
  - internal/cmd/posts/posts.go
  - internal/cmd/posts/schedule.go
  - internal/cmd/posts/schedule_test.go
  - internal/cmd/posts/update.go
  - internal/cmd/posts/update_test.go
  - internal/meta/posts.go
  - internal/meta/posts_test.go
  - internal/meta/types.go
findings:
  critical: 2
  warning: 3
  info: 3
  total: 8
status: issues_found
---

# Phase 05: Code Review Report

**Reviewed:** 2026-04-12T00:00:00Z
**Depth:** standard
**Files Reviewed:** 19
**Status:** issues_found

## Summary

Reviewed the post CRUD commands (create, schedule, list, get, update, delete), the CLI wiring in `global_flags.go` and `root.go`, the Meta API client methods in `internal/meta/posts.go`, and their associated types and tests.

The code is well-structured overall with clean separation between command handlers, helpers, and API client. Input validation in `validatePostID` blocks path traversal, query injection, and encoded-slash attacks. Tests cover the main paths including dry-run, JSON/table output, confirmation flows, and API errors.

Two critical issues were found: missing `--readonly` enforcement on mutating commands (a stated CLI contract requirement), and `resolvePageToken` silently falling back to a user token when a page-specific token is not found (which may lack publish permissions). Three warnings and three info items were also identified.

## Critical Issues

### CR-01: Mutating commands do not enforce --readonly guard

**File:** `internal/cmd/posts/create.go:20-38`, `internal/cmd/posts/delete.go:13-36`, `internal/cmd/posts/schedule.go:21-44`, `internal/cmd/posts/update.go:15-38`
**Issue:** The CLI contract in `CLAUDE.md` states: "Write commands additionally require: Respect `--readonly` mode (refuse to mutate)". The `--readonly` flag is registered in `global_flags.go` and propagated into `cfg.Readonly`, but none of the four mutating commands (`create`, `delete`, `schedule`, `update`) check this value before proceeding. A user running `fb --readonly posts create --message "hello"` would successfully create a post.

**Fix:** Add a guard at the top of each mutating command's `RunE` function (or in a shared helper):

```go
func checkReadonly(cfg *config.Config) error {
    if cfg.Readonly {
        return fmt.Errorf("operation blocked: readonly mode is enabled")
    }
}
```

Then call it in each mutating `RunE` before any API interaction:

```go
RunE: func(cmd *cobra.Command, args []string) error {
    cfg := configFromCmd(cmd)
    if err := checkReadonly(cfg); err != nil {
        return err
    }
    // ... rest of command
}
```

### CR-02: resolvePageToken silently falls back to user token without warning

**File:** `internal/cmd/posts/helpers.go:59-76`
**Issue:** When a page-specific token is not found in the keyring, `resolvePageToken` silently falls back to the user token. The user token may not have the `pages_manage_posts` permission that the page token carries, leading to permission errors at the API level with no diagnostic hint. Worse, if a user token has broader permissions than intended, the silent fallback could allow operations that should have been scoped to a specific page token.

**Fix:** At minimum, emit a warning to stderr when falling back:

```go
func resolvePageToken(cmd *cobra.Command, account, pageID string) (string, error) {
    cfg := configFromCmd(cmd)
    store, err := keyring.NewKeyringStore(cfg.KeyringBackend, cmd.ErrOrStderr())
    if err != nil {
        return "", fmt.Errorf("creating keyring store: %w", err)
    }

    token, err := store.GetPageToken(account, pageID)
    if err == nil {
        return token, nil
    }

    fmt.Fprintln(cmd.ErrOrStderr(), "Warning: page token not found, falling back to user token")
    token, err = store.GetUserToken(account)
    if err != nil {
        return "", fmt.Errorf("not authenticated: %w", err)
    }
    return token, nil
}
```

## Warnings

### WR-01: Schedule command accepts negative durations and past timestamps without warning

**File:** `internal/cmd/posts/schedule.go:61-74`
**Issue:** `time.ParseDuration` accepts negative values (e.g., `-2h`), and `time.Parse` accepts past RFC 3339 timestamps. The computed `publishTime` will be in the past, which the Facebook API will reject, but the error message will be a generic API error rather than an immediate client-side validation. A negative duration silently produces a past timestamp with no indication to the user.

**Fix:** Validate that the computed publish time is in the future:

```go
if publishTime <= time.Now().Unix() {
    return fmt.Errorf("scheduled publish time must be in the future")
}
```

### WR-02: Package-level variables for command flags are shared across all instances

**File:** `internal/cmd/posts/create.go:14`, `internal/cmd/posts/list.go:13-16`, `internal/cmd/posts/schedule.go:15-19`, `internal/cmd/posts/update.go:13`
**Issue:** Flag variables like `createMessage`, `listLimit`, `scheduleMessage`, `updateMessage`, etc. are package-level `var`s bound to command flags via `Flags().StringVar()`. If these commands are ever registered on multiple root commands (e.g., in tests), the variables will collide. The `newTestPostsServer` function creates servers that share nothing, but the Cobra command definitions are singletons. This is the standard Cobra pattern and acceptable for a CLI binary, but worth noting as it prevents safe concurrent test execution with real command instances.

**Fix:** This is the conventional Cobra pattern. No immediate fix needed, but if concurrent command testing is required in the future, commands would need to be instantiated per-test rather than using package-level `var`s.

### WR-03: checkDryRun helper is defined but never used

**File:** `internal/cmd/posts/helpers.go:78-91`
**Issue:** The `checkDryRun` function provides a reusable dry-run implementation, but none of the commands use it. Each command implements its own inline dry-run logic instead (e.g., `create.go:47-55`, `delete.go:45-53`, `schedule.go:76-88`, `update.go:52-60`). This is dead code that suggests an incomplete refactor.

**Fix:** Either adopt `checkDryRun` in all commands or remove it. If keeping inline implementations is preferred for flexibility, delete the unused helper:

```go
// Remove checkDryRun from helpers.go entirely
```

## Info

### IN-01: No command allowlist enforcement

**File:** `internal/cmd/posts/posts.go:5-17`
**Issue:** The CLI contract states commands should "Respect command allowlist in config." The `Config.Allowlist` field exists but no command checks it. This appears to be a planned V2 feature per the roadmap, so it may be intentionally deferred. Noting for completeness.

**Fix:** Implement when reaching V2 scope. Add an `isAllowed(cfg, commandPath)` check in each command's `RunE` or as a `PersistentPreRunE` on the posts command group.

### IN-02: createCmd exports package-level var but is only used internally

**File:** `internal/cmd/posts/create.go:16`
**Issue:** The command variables `createCmd`, `deleteCmd`, `getCmd`, `listCmd`, `scheduleCmd`, `updateCmd` are package-level but unexported. They are only referenced from `posts.go` via `cmd.AddCommand()`. This is correct Go convention for internal packages. No action needed.

### IN-03: Test helper newTestPostsServer returns an error that is always nil

**File:** `internal/cmd/posts/create_test.go:19-22`
**Issue:** `newTestPostsServer` returns `(*httptest.Server, error)` but never returns a non-nil error. Callers consistently discard the error with `srv, _ :=`. The error return is misleading.

**Fix:** Simplify the signature:

```go
func newTestPostsServer(handler http.HandlerFunc) *httptest.Server {
    return httptest.NewServer(handler)
}
```

Then update all callers to `srv := newTestPostsServer(...)`.

---

_Reviewed: 2026-04-12T00:00:00Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
