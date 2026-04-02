# Architecture Research: fbcli

**Project:** fbcli — Go-based, agent-safe Facebook Pages CLI
**Researched:** 2026-04-02
**Overall confidence:** HIGH

---

## Command Allowlist Design

### Config Format

Allowlist policy stored in `~/.fbcli/policy.json` (user-global) or `.fbcli/policy.json` (project-local):

```json
{
  "version": "1.0",
  "default": "deny",
  "allow": [
    "fb.pages.list",
    "fb.pages.get",
    "fb.posts.list",
    "fb.posts.get",
    "fb.auth.status"
  ],
  "deny": [
    "fb.posts.delete",
    "fb.pages.update"
  ],
  "readonly_commands": [
    "fb.pages.*",
    "fb.posts.list",
    "fb.posts.get"
  ]
}
```

### Enforcement Point

**Policy layer sits between command parsing and execution:**

```
CLI Parse → Policy Check → Auth Load → API Call → Render
```

Implementation via Cobra's `PersistentPreRunE` on the root command:

```go
func (p *PolicyEngine) PersistentPreRunE(cmd *Command, args []string) error {
    if p.IsDenied(cmd.CommandPath()) {
        return fmt.Errorf("command blocked by policy: %s", cmd.CommandPath())
    }
    if p.ReadonlyEnabled() && p.IsWriteCommand(cmd.CommandPath()) {
        return fmt.Errorf("write command blocked in readonly mode")
    }
    return nil
}
```

### Keyring Schema

No policy data in keyring — policies are non-sensitive config. Keyring stores only:

```
fbcli/{account-label}/user-token
fbcli/{account-label}/{page-id}/page-token
fbcli/{account-label}/app-credentials
```

---

## Multi-Account Store

### Storage Scheme

| Keyring Entry | Value | Purpose |
|---------------|-------|---------|
| `fbcli/accounts` | JSON list of account labels | Discover all accounts |
| `fbcli/{account}/user-token` | Encrypted user access token | Primary auth |
| `fbcli/{account}/{page-id}/page-token` | Encrypted page access token | Per-page operations |
| `fbcli/{account}/metadata` | App ID, scopes, expiry | Non-secret metadata |
| `fbcli/{account}/default-page` | Page ID string | Default page selection |

### Account Labeling scheme

Human-readable labels: `personal`, `work-client-a`, `work-client-b`

Stored as keyring prefix for clean separation.

### Selection Mechanism

Priority order:
1. `--account` flag
2. `FB_ACCOUNT` environment variable
3. Config file `default_account` field
4. First account in keyring (fallback with warning)

### Page Context

After account selection:
1. Load user token from keyring
2. Call `GET /me/accounts` to get accessible Pages
3. Resolve `--page` flag or `FB_PAGE` env var
4. Load corresponding page token

---

## Output Renderer Interface

### Go Interface Design

```go
package output

type OutputFormat string

const (
    FormatJSON   OutputFormat = "json"
    FormatTable  OutputFormat = "table"
    FormatPlain  OutputFormat = "plain"
)

type Renderer interface {
    RenderPost(post Post) error
    RenderPostList(posts []Post) error
    RenderPage(page Page) error
    RenderPageList(pages []Page) error
    RenderComment(comment Comment) error
    RenderCommentList(comments []Comment) error
    RenderError(err Error) error
}

func NewRenderer(w io.Writer, format OutputFormat) Renderer {
    switch format {
    case FormatJSON:
        return &JSONRenderer{Writer: w}
    case FormatTable:
        return &TableRenderer{Writer: w}
    case FormatPlain:
        return &PlainRenderer{Writer: w}
    }
}
```

### JSON Renderer Implementation

```go
type JSONRenderer struct {
    Writer io.Writer
}

func (j *JSONRenderer) RenderPost(post Post) error {
    return json.NewEncoder(j.Writer).Encode(post)
}

func (j *JSONRenderer) RenderError(err Error) error {
    return json.NewEncoder(j.Writer).Encode(map[string]any{
        "error": map[string]any{
            "code": err.Code,
            "message": err.Message,
            "retryable": err.Retryable,
        },
    })
}
```

### Table Renderer Implementation

Uses `github.com/jedib0t/go-pretty/v6/table`:

```go
type TableRenderer struct {
    Writer io.Writer
}

func (t *TableRenderer) RenderPostList(posts []Post) error {
    tbl := table.NewWriter()
    tbl.SetOutputMirror(t.Writer)
    tbl.AppendHeader(table.Row{"ID", "Message", "Created", "Status"})
    for _, p := range posts {
        tbl.AppendRow(table.Row{p.ID, truncate(p.Message, 50), p.CreatedTime, p.Status})
    }
    tbl.Render()
    return nil
}
```

### Plain Renderer Implementation

TSV/CSV for scripting:

```go
func (p *PlainRenderer) RenderPostList(posts []Post) error {
    w := csv.NewWriter(p.Writer)
    w.Write([]string{"id", "message", "created_time", "status"})
    for _, post := range posts {
        w.Write([]string{post.ID, post.Message, post.CreatedTime, post.Status})
    }
    w.Flush()
    return nil
}
```

---

## Dry-Run Enforcement

### Where in the Stack

**Dry-run checked at TWO levels:**

1. **Policy layer** (`PersistentPreRunE`): Sets context-wide dry-run flag
2. **API client layer**: Before every HTTP request, checks flag and returns mock response

### Implementation Pattern

```go
type DryRunClient struct {
    inner *resty.Client
    dryRun bool
}

func (d *DryRunClient) CreatePost(ctx context.Context, req CreatePostRequest) (*Post, error) {
    if d.dryRun {
        return &Post{
            ID: "dry-run-id",
            Message: req.Message,
            Status: "dry-run",
        }, nil
    }
    return d.inner.R().SetBody(req).SetResult(&Post{}).Post("/{page-id}/feed")
}
```

### Dry-Run Output

Dry-run mode should print to **stderr** (not stdout):

```
DRY-RUN: Would POST /{page-id}/feed
Body: {"message": "...", "published": true}
Add --confirm to execute.
```

---

## JSON Schema Generation

### How to Expose Machine-Readable Metadata

**Two approaches:**

1. **Struct tags → JSON Schema** via `github.com/atombender/go-jsonschema`
   - Annotate Go structs with JSON schema tags
   - Generate schemas at build time to `schemas/` directory

2. **Runtime schema generation** via `fb schema export`
   - Command serializes empty structs to JSON
   - Uses `github.com/alecthomas/jsonschema` to generate schema

### Recommended: Build-Time Generation

```go
//go:generate go run github.com/atombender/go-jsonschema -p schemas \
//    internal/meta/types/post.go \
//    internal/meta/types/page.go \
//    internal/meta/types/comment.go
```

Output: `schemas/post.schema.json`, `schemas/page.schema.json`, etc.

### Schema Directory Structure

```
schemas/
├── v1/
│   ├── post.schema.json
│   ├── page.schema.json
│   ├── comment.schema.json
│   └── error.schema.json
└── index.json  # lists all schema versions
```

### `fb schema export` Command

```bash
fb schema export --format json > /tmp/fbcli-schemas.json
fb schema export --format graphql > /tmp/fbcli.graphql
```

---

## Patterns from gogcli

### What to Copy Directly

| Pattern | gogcli Implementation | fbcli Adaptation |
|---------|---------------------|------------------|
| **Unified binary with command groups** | `gog gmail`, `gog calendar` | `fb auth`, `fb pages`, `fb posts` |
| **JSON-first output contract** | `--output=json|text` flag | `--output=json|table|plain` |
| **OS keyring storage** | Uses platform keychains | Same with `zalando/go-keyring` |
| **Multi-account via flag/env** | `--account` flag + `GOGCLI_ACCOUNT` env | `--account` + `FB_ACCOUNT` |
| **Command allowlist in config** | `allowlist` config section | Same JSON config format |
| **stdout data / stderr hints split** | Structured output to stdout, messages to stderr | Same contract |
| **Exit code determinism** | 0=success, 1=data error, 2=usage error | Same exit codes |
| **Completion generation** | `gog completion zsh` | `fb completion zsh|bash|fish|powershell` |

### gogcli Package Structure (Reference)

```
cmd/gog/
├── cmd.go           # Root command
├── cmd_gmail.go     # Gmail subcommand
├── cmd_calendar.go  # Calendar subcommand
└── completion.go

internal/
├── auth/            # OAuth, token storage
├── api/             # Google API clients
├── output/          # Renderers
└── config/          # Config file parsing
```

**fbcli should mirror this structure** for consistency.

---

## Sources

- gogcli GitHub: https://github.com/steipete/gogcli
- Cobra Command Pattern: https://github.com/spf13/cobra/blob/main/user_guide.md
- go-pretty tables: https://github.com/jedib0t/go-pretty
- go-jsonschema: https://github.com/atombender/go-jsonschema
- alecthomas/jsonschema: https://github.com/alecthomas/jsonschema
