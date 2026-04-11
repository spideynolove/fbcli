# Phase 5: Post CRUD Commands - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-04-11
**Phase:** 05-post-crud-commands
**Areas discussed:** Post data model & fields, Dry-run & confirmation behavior, Page context & auth for posts, Update command scope

---

## Post Data Model & Fields

| Option | Description | Selected |
|--------|-------------|----------|
| Core fields only | id, message, created_time, updated_time, permalink_url | |
| Core + status & attachments | Core + is_published, scheduled_publish_time, attachments | |
| Full engagement data | All above + reactions, comments count, shares count | ✓ |

**User's choice:** Full engagement data
**Notes:** Also decided same field set for list and get commands. Include scheduled/published status.

---

## Dry-run & Confirmation Behavior

### Dry-run output format

| Option | Description | Selected |
|--------|-------------|----------|
| JSON payload preview | Exact JSON that would be sent to Meta API | ✓ |
| Human summary | "Would create post on Page X with message: Y" | |
| Both | JSON to stdout + summary to stderr | |

**User's choice:** JSON payload preview

### Confirmation for destructive commands

| Option | Description | Selected |
|--------|-------------|----------|
| Interactive when TTY, --confirm required when non-TTY | Matches R5.6, smart defaults | ✓ |
| Always require --confirm flag | Predictable, never prompts | |

**User's choice:** Interactive when TTY, --confirm required when non-TTY

### Confirmation for create/schedule

| Option | Description | Selected |
|--------|-------------|----------|
| No confirm for create | Publishing is the expected action | ✓ |
| Confirm for all writes | Maximum safety | |

**User's choice:** No confirm for create

---

## Page Context & Auth for Posts

### Page resolution

| Option | Description | Selected |
|--------|-------------|----------|
| Flag > env > config, error if unset | Deterministic, mirrors pages pattern | ✓ |
| Auto-select first page | Convenient but unpredictable for agents | |

**User's choice:** Flag > env > config, error if unset

### Token resolution

| Option | Description | Selected |
|--------|-------------|----------|
| Stored page token, derive if missing | Matches get.go pattern | ✓ |
| Always derive fresh | Always freshest, slower | |

**User's choice:** Stored page token, derive if missing

---

## Update Command Scope

### Update fields

| Option | Description | Selected |
|--------|-------------|----------|
| Message only | Matches Meta API capabilities for published posts | ✓ |
| Message + attachments | More capable but attachments API is complex | |

**User's choice:** Message only

### Schedule time format

| Option | Description | Selected |
|--------|-------------|----------|
| ISO 8601 + --in relative | Both absolute and relative time support | ✓ |
| ISO 8601 only | Simpler parsing, no ambiguity | |

**User's choice:** ISO 8601 + --in relative

---

## Claude's Discretion

- Exact Post struct field names and JSON tags
- Table column ordering for posts list output
- Error messages for missing page context
- How --in relative time parsing works (supported units, validation)

## Deferred Ideas

None — discussion stayed within phase scope
