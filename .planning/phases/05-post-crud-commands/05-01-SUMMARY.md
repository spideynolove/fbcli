---
phase: 05-post-crud-commands
plan: 01
subsystem: cmd/posts
tags: [cli, posts, crud, dry-run, confirmation, scheduling]
dependency_graph:
  requires: [05-00]
  provides: [posts-cli-commands]
  affects: [internal/cli/root.go, internal/cli/global_flags.go]
tech_stack:
  added: [golang.org/x/term]
  patterns: [extracted-run-functions, httptest-mock-servers, isTerminalFunc-override]
key_files:
  created:
    - internal/cmd/posts/helpers.go
    - internal/cmd/posts/posts.go
    - internal/cmd/posts/create.go
    - internal/cmd/posts/schedule.go
    - internal/cmd/posts/list.go
    - internal/cmd/posts/get.go
    - internal/cmd/posts/update.go
    - internal/cmd/posts/delete.go
    - internal/cmd/posts/create_test.go
    - internal/cmd/posts/schedule_test.go
    - internal/cmd/posts/list_test.go
    - internal/cmd/posts/get_test.go
    - internal/cmd/posts/update_test.go
    - internal/cmd/posts/delete_test.go
    - internal/meta/posts.go
  modified:
    - internal/meta/types.go
    - internal/cli/root.go
    - internal/cli/global_flags.go
decisions:
  - Added --confirm as global persistent flag (not per-command) for consistent destructive action confirmation
  - Post types and meta API methods included inline (05-00 dependency was not executed)
  - isTerminalFunc package variable for test override rather than interface injection
  - Dry-run handled inline in run*Command functions rather than via checkDryRun helper to support test injection
metrics:
  duration: 69m
  completed: "2026-04-11"
  tasks: 3
  files: 15
  tests: 35
---

# Phase 05 Plan 01: Post CRUD Commands Summary

Post CLI commands with create, schedule, list, get, update, delete; dry-run JSON payload output; interactive/non-TTY confirmation; page token resolution with user token fallback; RFC 3339 and Go duration schedule parsing.

## What Changed

### Post API Client Layer (Rule 3 Deviation)
- Added Post, PostFrom, PostAttachments, PostReactions types to `internal/meta/types.go`
- Added PostsResult with cursor-based paging matching PagesResult pattern
- Added 6 API client methods in `internal/meta/posts.go`: CreatePost, SchedulePost, GetPosts, GetPost, UpdatePost, DeletePost
- Added validatePostID matching validatePageID pattern (blocks path traversal, query injection, encoded slashes)

### Post CLI Commands
- `internal/cmd/posts/helpers.go`: resolvePageID (--page > FB_PAGE > config), resolvePageToken (page token > user token fallback), confirmAction (TTY prompt or --confirm required), isTerminalFunc (overridable for tests)
- `internal/cmd/posts/posts.go`: NewPostsCmd parent with 6 subcommands
- `internal/cmd/posts/create.go`: --message flag, dry-run JSON payload, no confirmation per D-06
- `internal/cmd/posts/schedule.go`: --message, --publish-at (RFC 3339), --in (Go duration), mutual exclusion validation
- `internal/cmd/posts/list.go`: --limit, --after flags, pagination hint to stderr, message truncation at 50 chars, published/scheduled status
- `internal/cmd/posts/get.go`: ExactArgs(1), key-value table with full post details (reactions, comments, shares)
- `internal/cmd/posts/update.go`: --message flag, confirmAction before execution, dry-run after confirmation per plan flow order
- `internal/cmd/posts/delete.go`: ExactArgs(1), confirmAction, dry-run, success hint to stderr

### Global Changes
- Added --confirm persistent flag to global flags for destructive action prompts
- Registered posts command group in root.go

### Tests (35 passing)
- create_test: table/JSON output, dry-run without API call, no-page error, API error, payload verification
- schedule_test: publish-at parsing, relative --in parsing, both/neither flag errors, invalid duration, dry-run, table output
- list_test: table/JSON/plain output, pagination hint, empty result, scheduled status display
- get_test: key-value table, JSON output, reactions display, ExactArgs validation
- update_test: --confirm bypass, dry-run payload, non-TTY confirmation guard, API error
- delete_test: --confirm bypass, dry-run payload, non-TTY confirmation guard, API error

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Implemented 05-00 meta layer inline**
- **Found during:** Task 1 startup -- Plan 05-01 depends on 05-00 but 05-00 was not executed (no Post types or API methods existed)
- **Issue:** Missing Post struct, PostsResult, and all 6 meta.Client methods required by CLI commands
- **Fix:** Implemented all 05-00 deliverables (types.go additions, posts.go with CreatePost/SchedulePost/GetPosts/GetPost/UpdatePost/DeletePost) as part of Task 1
- **Files modified:** internal/meta/types.go, internal/meta/posts.go
- **Commit:** ae99fda

**2. [Rule 2 - Critical] Added --confirm global flag**
- **Found during:** Task 1 -- Plan specifies confirmAction checks --confirm flag but no such flag existed
- **Issue:** The --confirm flag was not registered as a global persistent flag, required for non-TTY destructive operations per R5.6
- **Fix:** Added Confirm bool to global flags in global_flags.go
- **Files modified:** internal/cli/global_flags.go
- **Commit:** ae99fda

## Verification Results

```
go build ./cmd/fb/...  # OK
go vet ./...           # OK
go test ./... -count=1 # ALL PASS (35 post tests + all existing tests)
fb posts --help        # Shows 6 subcommands
fb posts create --help # Shows --message flag
fb posts schedule --help # Shows --message, --publish-at, --in flags
fb posts list --help   # Shows --limit, --after flags
```

## Commits

| Commit | Message |
|--------|---------|
| ae99fda | feat(05-01): add post CLI commands with CRUD, dry-run, confirmation, and scheduling |
| acd7bd0 | test(05-01): add command tests for all post CRUD commands |

## Self-Check: PASSED

All 15 created files verified present. Both commits verified in git log.
