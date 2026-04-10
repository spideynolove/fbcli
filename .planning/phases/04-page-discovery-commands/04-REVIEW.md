---
phase: 04-page-discovery-commands
reviewed: 2026-04-10T00:00:00Z
depth: standard
files_reviewed: 8
files_reviewed_list:
  - internal/cli/root.go
  - internal/cmd/pages/get.go
  - internal/cmd/pages/get_test.go
  - internal/cmd/pages/list.go
  - internal/cmd/pages/list_test.go
  - internal/cmd/pages/pages.go
  - internal/meta/pages.go
  - internal/meta/pages_test.go
findings:
  critical: 1
  warning: 2
  info: 3
  total: 6
status: issues_found
---

# Phase 4: Code Review Report

**Reviewed:** 2026-04-10T00:00:00Z
**Depth:** standard
**Files Reviewed:** 8
**Status:** issues_found

## Summary

Reviewed the page discovery command layer: `pages list`, `pages get`, the Meta API client methods, and associated tests. The code is well-structured, access tokens are properly sanitized before output, and test coverage is solid. However, one critical bug was found in `root.go` where the constructed CLI context is created but never attached to the cobra command's context, making downstream context-dependent operations impossible. Additionally, a path traversal risk exists in `GetPageByID` due to unsanitized `pageID`, and the `configFromCmd` helper always returns a default config rather than the one loaded in `PersistentPreRunE`.

## Critical Issues

### CR-01: CLI context created but never attached to command

**File:** `internal/cli/root.go:55-58`
**Issue:** In `PersistentPreRunE`, a new `Context` is created and populated with the loaded config, but `cmd.SetContext()` is called with `cmd.Context()` -- the original, unmodified context. The constructed `ctx` variable is never used. This means the config and any future context values loaded in `PersistentPreRunE` are silently discarded, so subcommands that call `configFromCmd(cmd)` cannot retrieve the actual resolved config from the command's context.

```go
ctx := NewContext()
ctx.Config = cfg
cmd.SetContext(cmd.Context()) // BUG: sets original context, not the new one
```

**Fix:**
```go
ctx := NewContext()
ctx.Config = cfg
cmd.SetContext(context.WithValue(cmd.Context(), ctxKey{}, ctx))
```

Or, minimally, to attach the context value so downstream code can retrieve it:
```go
ctx := NewContext()
ctx.Config = cfg
cmd.SetContext(context.WithValue(cmd.Context(), configContextKey{}, ctx))
```

This requires a corresponding update in `configFromCmd` to extract the config from the command's context rather than always returning `config.Default()`.

## Warnings

### WR-01: pageID passed directly into URL path without sanitization

**File:** `internal/meta/pages.go:56`
**Issue:** The `pageID` parameter is interpolated into the URL path via `fmt.Sprintf("/%s", pageID)`. If a caller passes a crafted value like `../me` or `me/accounts?limit=1000&access_token= stolen`, it becomes a path traversal that could hit unintended Graph API endpoints. While the current callers (Cobra commands with `ExactArgs(1)`) constrain input somewhat, the `Client.GetPageByID` method is exported and should be hardened.

**Fix:**
```go
func (c *Client) GetPageByID(ctx context.Context, pageID string) (*auth.Page, error) {
    if pageID == "" || strings.ContainsAny(pageID, "/?&=#") {
        return nil, fmt.Errorf("invalid page ID: %q", pageID)
    }
    params := url.Values{
        "fields": {pageDetailFields},
    }
    var page auth.Page
    if err := c.Get(ctx, "/"+url.PathEscape(pageID), params, &page); err != nil {
        return nil, err
    }
    return &page, nil
}
```

### WR-02: configFromCmd always returns default config, ignoring PersistentPreRunE

**File:** `internal/cmd/pages/list.go:98-100`
**Issue:** The `configFromCmd` function always returns `config.Default()` instead of reading the config that was loaded and resolved in `root.go`'s `PersistentPreRunE`. This means any config file values (keyring backend, default account, etc.) are ignored at runtime. This is the downstream effect of CR-01 -- since the context is never attached, the config cannot be retrieved from it.

```go
func configFromCmd(cmd *cobra.Command) *config.Config {
    return config.Default()
}
```

**Fix:** Extract config from the command's context after CR-01 is fixed:
```go
func configFromCmd(cmd *cobra.Command) *config.Config {
    if ctx, ok := cmd.Context().Value(configContextKey{}).(*cli.Context); ok && ctx.Config != nil {
        return ctx.Config
    }
    return config.Default()
}
```

## Info

### IN-01: NewTestPagesServer returns unused client value

**File:** `internal/cmd/pages/list_test.go:17`
**Issue:** `newTestPagesServer` returns both a `*meta.Client` and an `*httptest.Server`, but all callers in the same file discard the client (`_, srv := newTestPagesServer(...)`) and construct their own via `runPagesListCommand`. This is harmless but the returned client is wasted allocation.

**Fix:** Either use the returned client in tests or change the helper to only return the server.

### IN-02: Unused import "auth" in list.go sanitization

**File:** `internal/cmd/pages/list.go:9`
**Issue:** The `auth` import is used only for the `auth.Page` type in the sanitization loop. While technically used, the code manually clears `AccessToken` on each page. This is correct but could be simplified with a helper method on `auth.Page` that returns a sanitized copy, reducing duplication between `get.go` and `list.go`.

### IN-03: Global mutable variables for list flags

**File:** `internal/cmd/pages/list.go:17-20`
**Issue:** `listLimit` and `listAfter` are package-level `var` declarations bound to Cobra flags via `init()`. This pattern (Cobra recommended) works but makes the package untestable for concurrent flag registration. The same pattern is used for `getCmd` and `listCmd`. No action needed now, but consider localizing flags inside the command's `RunE` closure for future commands.

---

_Reviewed: 2026-04-10T00:00:00Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
