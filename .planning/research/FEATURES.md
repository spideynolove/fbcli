# Features Research: fbcli

**Project:** fbcli — Go-based, agent-safe Facebook Pages CLI
**Researched:** 2026-04-02
**Overall confidence:** HIGH (backed by Meta official docs)

---

## Meta API Capabilities

### Page Post CRUD Operations

The Meta Graph/Pages API v21+ supports full post lifecycle operations for Pages you administer:

| Operation | Endpoint | Capability |
|-----------|----------|------------|
| **Create** | `POST /{page-id}/feed` | Create published or scheduled posts with message, link, photo |
| **Read** | `GET /{page-id}/feed` or `GET /{page-id}/published` | List recent posts with pagination |
| **Get** | `GET /{post-id}` | Fetch single post with full metadata |
| **Update** | `POST /{post-id}` | Update message field of existing posts |
| **Delete** | `DELETE /{post-id}` | Delete posts you created |
| **Schedule** | `POST /{page-id}/feed` with `published=false` + `scheduled_publish_time` | Schedule future publication |

### Available Fields on Post Objects

| Field | Description | Present In |
|-------|-------------|------------|
| `id` | Post identifier | All responses |
| `from` | Page that created the post | All responses |
| `message` | Post text content | Create, update, read |
| `created_time` | ISO 8601 timestamp | Read |
| `updated_time` | ISO 8601 timestamp | Read |
| `permalink_url` | Public URL to the post | Read |
| `status` | Publishing status (published, scheduled) | Read |
| `scheduled_publish_time` | Unix timestamp for scheduled posts | Create, read |
| `full_picture` | URL to featured image | Read |
| `shares` | Share count | Read (insights) |
| `likes.summary(true)` | Aggregated like count | Read |

### Pagination Pattern

Meta uses **cursor-based pagination**:

```json
{
  "data": [...],
  "paging": {
    "cursors": {
      "before": "...",
      "after": "..."
    },
    "next": "https://graph.facebook.com/v21.0/...&after=..."
  }
}
```

The CLI should implement `--limit` (default 25, max 100) and expose `--after` cursor for continuation.

### Comment/Engagement Reading

| Endpoint | Capability |
|----------|------------|
| `GET /{post-id}/comments` | List comments with paging |
| `GET /{post-id}/likes` | List likes/reactions |
| `GET /{post-id}/shares` | Share count (requires specific permissions) |

---

## Required OAuth Scopes

### Read-Only Operations

| Scope | Purpose |
|-------|---------|
| `pages_read_engagement` | Read Page content, posts, comments, engagement metrics |

### Read-Write Operations

| Scope | Purpose |
|-------|---------|
| `pages_manage_posts` | Create, edit, delete Page posts |
| `pages_read_engagement` | Read posts (required alongside) |
| `pages_manage_metadata` | Update Page properties (optional) |

### Minimal Scope Strategy

Request **minimum required scopes** per command:

- `fb pages list`, `fb posts list` → `pages_read_engagement`
- `fb posts create`, `fb posts update`, `fb posts delete` → `pages_manage_posts` + `pages_read_engagement`

CLI should verify token has required scopes before execution via `GET /debug_token`.

---

## Token Handling

### User Access Token vs Page Access Token

| Token Type | Use Case | Acquisition | Expiry |
|------------|----------|-------------|--------|
| **User Access Token** | OAuth login, fetch accessible Pages | Browser OAuth flow | 60 days (long-lived) |
| **Page Access Token** | Perform operations on a specific Page | Exchange from user token via `/{user-id}/accounts` | 60 days (long-lived), may differ from user token |

### Token Exchange Flow

```
1. User authenticates → receives User Access Token
2. CLI calls GET /{user-id}/accounts with User Access Token
3. Response includes Page objects with access_token field
4. CLI stores each Page Access Token separately: fbcli/{account}/{page-id}/token
```

### Long-Lived Token Refresh

**Critical gotcha:** Facebook does **NOT** use standard OAuth 2.0 refresh tokens. Instead:

- Long-lived user tokens expire after 60 days
- Extend by calling the token exchange endpoint: `GET /oauth/access_token?grant_type=fb_exchange_token&client_id={app-id}&client_secret={app-secret}&fb_exchange_token={short-lived-token}`
- This extends the token but does **not** provide a refresh_token field

**Implementation strategy:**
- Check token expiry on every command load
- If token expires within 7 days, proactively call exchange endpoint
- Store updated expiry in keyring metadata

---

## AI-Agent Design Patterns

Based on `gogcli` analysis and general CLI agent-safety patterns:

### Must-Have Flags

| Flag | Purpose |
|------|---------|
| `--output=json` | Machine-readable structured output |
| `--dry-run` | Show intended action without executing |
| `--readonly` | Block all write operations |
| `--confirm` | Interactive approval before destructive actions |
| `--account`, `--page` | Multi-context selection via flags or env vars |
| `--verbose` | Diagnostics to stderr (not stdout) |

### Output Contract

```
stdout → structured data (JSON/table/plain)
stderr → human hints, progress, errors
exit codes → 0 = success, 1 = API/user error, 2 = usage error
```

### Command Allowlist

Config-based allowlist pattern (e.g., `~/.fbcli/policy.json`):

```json
{
  "allow": ["fb.pages.list", "fb.posts.list", "fb.posts.get"],
  "deny": ["fb.posts.delete", "fb.pages.update"]
}
```

Commands not in allowlist return exit code 1 with error message before execution.

### Stable JSON Schemas

All read commands must output stable, versioned JSON schemas:

- Post object schema
- Page object schema
- Comment object schema
- Error object schema

Schemas stored in `schemas/` directory and accessible via `fb schema export`.

---

## Rate Limits

### Meta Graph API Rate Limits

| Limit Type | Threshold | Notes |
|------------|-----------|-------|
| **App-level** | 200 calls per user per hour | Per access token |
| **Page-level** | 4800 calls per 24 hours | Per Page |
| **Burst limit** | 600 calls per minute | Per app |

### Rate Limit Headers

Every API response includes rate limit headers:

```
X-App-Usage: call_count=NN,total_cputime=NN,total_time=NN
X-Page-Usage: call_count=NN,total_cputime=NN,total_time=NN
```

The CLI should:
- Parse these headers on every response
- Warn when usage exceeds 80%
- Implement backoff when approaching limits
- Expose utilization via `fb auth status --verbose`

---

## Error Schema

### Meta API Error Format

```json
{
  "error": {
    "code": 190,
    "subcode": 463,
    "type": "OAuthException",
    "message": "Session has expired",
    "error_subcode": 463,
    "is_transient": false,
    "error_user_title": "Session Expired",
    "error_user_msg": "Please log in again."
  }
}
```

### CLI Error JSON Schema

```json
{
  "error": {
    "code": "TOKEN_EXPIRED",
    "meta_code": 190,
    "message": "Session has expired",
    "retryable": false,
    "request_id": "..."
  }
}
```

### Key Error Codes

| Meta Code | CLI Code | Retryable | Action |
|-----------|----------|-----------|--------|
| 190 | TOKEN_EXPIRED | false | Refresh token via re-auth |
| 4 | APP_RATE_LIMIT | true | Backoff and retry |
| 17 | USER_RATE_LIMIT | true | Backoff and retry |
| 32 | PAGE_RATE_LIMIT | true | Backoff and retry |
| 100 | INVALID_PARAM | false | Show usage error |
| 200 | PERMISSION_DENIED | false | Show missing permission |

---

## Sources

- Meta Pages API Posts: https://developers.facebook.com/docs/pages-api/posts/
- Meta Graph API Page Feed: https://developers.facebook.com/docs/graph-api/reference/page/feed/
- Meta Graph API Page Post: https://developers.facebook.com/docs/graph-api/reference/page-post/
- Meta Permissions Reference: https://developers.facebook.com/docs/permissions/
- Meta Rate Limiting: https://developers.facebook.com/docs/graph-api/overview/rate-limiting/
- gogcli GitHub: https://github.com/steipete/gogcli
