# Phase 5: Post CRUD Commands - Context

**Gathered:** 2026-04-11
**Status:** Ready for planning

<domain>
## Phase Boundary

Implement full post CRUD for Facebook Pages: create, schedule, list, get, update, and delete posts. Includes dry-run mode for write commands and confirmation prompts for destructive operations. Post rendering in JSON/table/plain formats. Page context resolution for post targeting.

This phase does NOT include: media uploads (V2), comments (V2), insights (V2), policy engine (Phase 6), shell completion (Phase 6).

</domain>

<decisions>
## Implementation Decisions

### Post Data Model & Fields
- **D-01:** Post type includes full engagement data: id, message, created_time, updated_time, permalink_url, is_published, scheduled_publish_time, attachments, reactions summary, comments count, shares count
- **D-02:** Same field set for both `posts list` and `posts get` — consistent output, simpler code
- **D-03:** Post type distinguishes published vs scheduled status via `is_published` and `scheduled_publish_time` fields

### Dry-run & Confirmation Behavior
- **D-04:** `--dry-run` outputs the exact JSON payload that would be sent to the Meta API to stdout — agent-friendly, deterministic, follows JSON-first philosophy
- **D-05:** Destructive commands (update, delete) require confirmation: interactive prompt when TTY present, `--confirm` flag required when non-TTY (satisfies R5.6)
- **D-06:** `posts create` and `posts schedule` execute without confirmation — publishing is the expected action
- **D-07:** Dry-run exits with code 0 and does not call the API — no side effects

### Page Context & Auth for Posts
- **D-08:** Page resolution order: `--page` flag > `FB_PAGE` env var > config `default_page` — error if none set: "No page selected. Use --page or set FB_PAGE."
- **D-09:** Token resolution: try stored page token from keyring (`GetPageToken`), derive from user token via `/me/accounts` if not found — matches existing pages/get.go pattern
- **D-10:** All post commands use the resolved Page ID to construct API paths (e.g., `/{page-id}/feed` for list, `/{post-id}` for get/update/delete)

### Update Command Scope
- **D-11:** `fb posts update <post-id> --message "..."` supports only updating the message field — matches Meta API capabilities for published posts
- **D-12:** `fb posts schedule --message "..." --publish-at "2025-12-31T23:59:59Z"` for absolute scheduling, `--in "2h"` or `--in "30m"` for relative scheduling — both resolve to ISO 8601 for the API

### Claude's Discretion
- Exact Post struct field names and JSON tags
- Table column ordering for `posts list` output
- Error messages for missing page context
- How `--in` relative time parsing works (supported units, validation)

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Post API Requirements
- `.planning/REQUIREMENTS.md` § R3 — Post CRUD operations (R3.1-R3.7): create, schedule, list, get, update, delete with success criteria
- `.planning/REQUIREMENTS.md` § R5 — Agent safety: dry-run (R5.1), confirm (R5.4), non-TTY safe (R5.6)
- `.planning/ROADMAP.md` § Phase 5 — Full phase description with deliverables and validation criteria

### Meta API & Architecture
- `.planning/research/FEATURES.md` — Meta API capabilities, post endpoints, field support, scheduling API details
- `.planning/research/ARCHITECTURE.md` — Internal architecture patterns including command structure, multi-account store, output renderer interface
- `.planning/research/PITFALLS.md` — Known risks including rate limits, token handling

### Existing Patterns (must follow)
- `internal/cmd/pages/pages.go` — Command group pattern (parent + sub-commands)
- `internal/cmd/pages/list.go` — List command pattern: configFromCmd, resolveAccount, pagination, rendering
- `internal/cmd/pages/get.go` — Get command pattern: token resolution (page token > user token)
- `internal/meta/pages.go` — API client methods pattern: typed methods on Client struct
- `internal/meta/client.go` — HTTP helpers: Get, Post, Delete with error handling
- `internal/output/renderer.go` — Renderer interface: JSON (data-only), table (headers+rows), plain

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `internal/meta/client.go`: Post, Get, Delete methods already implemented — post commands just add typed methods to Client
- `internal/output/renderer.go`: Renderer interface ready — posts use same JSON/table/plain pattern
- `internal/cmd/pages/` helpers: `configFromCmd`, `resolveAccount`, `accountFromFlags`, `outputFromCmd` — directly reusable for posts commands
- `internal/meta/pages.go`: `PagesResult` with paging cursor pattern — posts need equivalent `PostsResult`
- `internal/keyring/`: `GetPageToken`, `GetUserToken` — token resolution chain already built

### Established Patterns
- Command structure: NewPostsCmd returns parent with sub-commands (create, schedule, list, get, update, delete)
- API client methods: typed method on Client struct, params via url.Values, result via typed struct
- Rendering: JSON uses data-only (no headers/rows), table uses headers+rows, plain uses headers+rows
- Token sanitization: clear AccessToken before rendering (already done in pages commands)
- Pagination: --limit and --after flags with cursor-based pagination

### Integration Points
- `cmd/fb/main.go`: root command needs `posts` command group registered
- `internal/meta/client.go`: new typed methods (CreatePost, GetPosts, GetPost, UpdatePost, DeletePost)
- `internal/cmd/posts/`: new package mirroring pages command structure
- `internal/auth/types.go`: Post type likely goes here or in `internal/meta/types.go`

</code_context>

<specifics>
## Specific Ideas

- Post commands should feel like the pages commands — consistent patterns for flag names, output, error handling
- Schedule command should support both absolute and relative time for convenience
- Engagement data (reactions, comments, shares) makes the CLI useful for monitoring, not just publishing

</specifics>

<deferred>
## Deferred Ideas

None — discussion stayed within phase scope

</deferred>

---

*Phase: 05-post-crud-commands*
*Context gathered: 2026-04-11*
