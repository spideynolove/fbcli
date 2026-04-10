# Phase 4: Page Discovery Commands - Research

**Researched:** 2026-04-10
**Domain:** Meta Graph API Pages discovery, CLI command implementation
**Confidence:** HIGH

## Summary

Phase 4 implements `fb pages list` and `fb pages get` commands to discover and inspect Facebook Pages the authenticated user can administer. The Meta Graph API provides the `/me/accounts` edge for listing pages with pagination support, and individual page fields for detailed inspection.

**Primary recommendation:** Use the existing `internal/meta` client with `GraphResponse` pagination structure, follow the `cmd/auth` command pattern, and leverage the existing `Page` struct from `internal/auth/types.go`.

## Standard Stack

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| resty.dev/v3 | v3.11.0+ | HTTP client | Already configured with retry, rate limits, auth |
| github.com/spf13/cobra | v1.10.1+ | CLI framework | Project standard, all commands use it |
| github.com/jedib0t/go-pretty/v6 | v6.6.0+ | Table output | Project standard, already wrapped in output package |

### Supporting
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| Existing `internal/meta` Client | - | API calls | All Meta Graph API interactions |
| Existing `internal/output` Renderer | - | Output formatting | JSON/table/plain rendering |
| Existing `internal/auth` Page struct | - | Page data | Already has correct field mappings |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `/me/accounts` edge | `/me?fields=accounts{...}` | More complex nested response, harder to paginate |
| Cursor pagination | Time-based pagination | Cursor is officially recommended for this endpoint |
| Single page fetch | Auto-fetch all pages | Hidden cost, user loses control over API quota |

**Installation:**
```bash
# No new packages required - all dependencies already in go.mod
```

**Version verification:** All packages are already in use from Phase 03, versions confirmed current via existing go.mod.

## Architecture Patterns

### Recommended Project Structure
```
internal/cmd/pages/
├── list.go          # fb pages list command
├── get.go           # fb pages get <id> command
└── pages.go         # Package initialization, command registration
```

### Pattern 1: Cobra Command Structure
**What:** Follow the existing `cmd/auth` package pattern for command organization
**When to use:** All new CLI commands
**Example:**
```go
// Source: internal/cmd/auth/auth.go
package pages

import (
    "github.com/spf13/cobra"
    "github.com/spideynolove/fbcli/internal/cli"
    "github.com/spideynolove/fbcli/internal/config"
)

func NewPagesCmd() *cobra.Command {
    cmd := &cobra.Command{
        Use:   "pages",
        Short: "Manage Facebook Pages",
    }
    cmd.AddCommand(NewListCmd())
    cmd.AddCommand(NewGetCmd())
    return cmd
}
```

### Pattern 2: API Client Usage
**What:** Use the existing meta client with context and error handling
**When to use:** All Meta Graph API calls
**Example:**
```go
// Source: internal/meta/client.go
func (c *Client) GetPages(ctx context.Context) ([]auth.Page, *GraphResponse, error) {
    params := url.Values{
        "fields": []string{"id,name,category,access_token,tasks"},
    }
    
    var result struct {
        Data []auth.Page `json:"data"`
        GraphResponse
    }
    
    if err := c.Get(ctx, "/me/accounts", params, &result); err != nil {
        return nil, nil, err
    }
    
    return result.Data, &result.GraphResponse, nil
}
```

### Pattern 3: Output Rendering
**What:** Use the output package for consistent formatting
**When to use:** All command output
**Example:**
```go
// Source: internal/output/renderer.go
renderer, err := output.NewRenderer("table", pages, headers, rows)
if err != nil {
    return err
}
return renderer.Render(cmd.OutOrStdout())
```

### Anti-Patterns to Avoid
- **Hardcoding field lists:** Use params map for flexibility, future field additions
- **Ignoring pagination:** Always check `Paging.Next` even for small datasets
- **Silent token refresh:** Let auth layer handle, don't retry auth errors in commands
- **Mixed output channels:** Use stdout for data, stderr for progress/errors

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Pagination parsing | Custom cursor/offset logic | `GraphResponse.Paging` struct | Already defined, handles Meta's paging.next format |
| Table formatting | Manual column alignment | `go-pretty/v6.Table` | Handles wrapping, alignment, borders |
| Error normalization | Manual HTTP status checking | `meta.NormalizeError()` | Centralized, handles Meta error codes |
| Flag handling | Manual env var parsing | `cobra.PersistentFlags()` + config | Consistent with rest of CLI |
| Token storage | Direct keyring calls | `internal/auth` package | Abstraction layer, handles file fallback |

**Key insight:** The project has already built these abstractions in Phase 02-03. Reuse them rather than rebuilding.

## Common Pitfalls

### Pitfall 1: Missing Page Access Token
**What goes wrong:** `/me/accounts` returns page-level access tokens in the `access_token` field. If you request fields without `access_token`, you can't perform page actions later.
**Why it happens:** Default field set varies by API version
**How to avoid:** Always explicitly request `access_token` in fields parameter: `fields=id,name,category,access_token,tasks`
**Warning signs:** Later API calls return "Requires page access token" errors

### Pitfall 2: Infinite Pagination Loop
**What goes wrong:** Some APIs return `paging.next` even when data is empty, causing infinite loops
**Why it happens:** Meta's pagination behavior varies by endpoint
**How to avoid:** Check both `len(Data) > 0` AND `Paging.Next != ""` before continuing
**Warning signs:** Command hangs, makes hundreds of API calls

### Pitfall 3: Rate Limit Throttling
**What goes wrong:** Rapid page fetching triggers rate limits (X-App-Usage, X-Page-Usage)
**Why it happens:** Pagination can trigger many API calls quickly
**How to avoid:** The meta client already handles this via AddResponseMiddleware, but respect rate limit headers
**Warning signs:** HTTP 429 responses, "Application request limit reached" errors

### Pitfall 4: Stale Access Tokens
**What goes wrong:** Page access tokens expire (60 days for long-lived tokens)
**Why it happens:** Tokens fetched from `/me/accounts` may be near expiry
**How to avoid:** Auth package handles refresh, commands should just pass token to meta client
**Warning signs:** OAuthException errors with code 190

### Pitfall 5: JSON Output Inconsistency
**What goes wrong:** JSON output includes extra fields, or missing fields in error cases
**Why it happens:** Manual JSON construction instead of using struct tags
**How to avoid:** Always use structs with json tags, pass to JSONRenderer directly
**Warning signs:** Agent tools can't parse response, breaking automation

## Code Examples

### List Pages with Pagination
```go
// Source: Meta Graph API documentation
func ListAllPages(ctx context.Context, client *meta.Client) ([]auth.Page, error) {
    var allPages []auth.Page
    
    // Initial fetch
    pages, graphResp, err := client.GetPages(ctx, "/me/accounts", nil)
    if err != nil {
        return nil, fmt.Errorf("failed to fetch pages: %w", err)
    }
    allPages = append(allPages, pages...)
    
    // Follow pagination cursor
    for graphResp.Paging != nil && graphResp.Paging.Next != "" {
        // Parse next URL or use cursor
        nextURL, err := url.Parse(graphResp.Paging.Next)
        if err != nil {
            break
        }
        
        pages, graphResp, err = client.GetPages(ctx, nextURL.RequestURI(), nil)
        if err != nil {
            return nil, fmt.Errorf("pagination failed: %w", err)
        }
        
        if len(pages) == 0 {
            break
        }
        
        allPages = append(allPages, pages...)
    }
    
    return allPages, nil
}
```

### Get Single Page by ID
```go
// Source: Meta Graph API documentation
func GetPage(ctx context.Context, client *meta.Client, pageID string) (*auth.Page, error) {
    params := url.Values{
        "fields": []string{"id,name,category,access_token,tasks,cover,picture"},
    }
    
    var result auth.Page
    if err := client.Get(ctx, fmt.Sprintf("/%s", pageID), params, &result); err != nil {
        return nil, fmt.Errorf("failed to fetch page %s: %w", pageID, err)
    }
    
    return &result, nil
}
```

### Command Output Formatting
```go
// Source: internal/cmd/auth/auth.go (pattern)
func NewListCmd() *cobra.Command {
    cmd := &cobra.Command{
        Use:   "list",
        Short: "List all Facebook Pages you can administer",
        RunE: func(cmd *cobra.Command, args []string) error {
            ctx := cmd.Context()
            cfg := cli.ConfigFromContext(ctx)
            
            client := meta.NewClient(cfg.AccessToken, meta.WithVerbose(cfg.Verbose))
            pages, err := ListAllPages(ctx, client)
            if err != nil {
                return err
            }
            
            // Build table data
            headers := []string{"ID", "Name", "Category"}
            rows := make([][]string, len(pages))
            for i, p := range pages {
                rows[i] = []string{p.ID, p.Name, p.Category}
            }
            
            renderer, err := output.NewRenderer(cfg.Output, pages, headers, rows)
            if err != nil {
                return err
            }
            
            return renderer.Render(cmd.OutOrStdout())
        },
    }
    
    return cmd
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Offset-based pagination | Cursor-based pagination | Graph API v2.0 | Cursor is more efficient, handles data changes |
| User access token for all operations | Page-scoped access tokens | Long-standing | Required for page actions, better security |
| Fixed field responses | Field selection (partial response) | Graph API v4.0 | Reduces payload size, improves performance |

**Deprecated/outdated:**
- Offset pagination: Still works but discouraged, may be removed in future API versions
- Implicit field lists: Always specify fields explicitly for forward compatibility

## Open Questions

1. **Page cover image and picture URLs**
   - What we know: Meta API returns cover and picture objects
   - What's unclear: Should we fetch these by default or make them opt-in via flags
   - Recommendation: Add `--with-media` flag, default to false to reduce API cost

2. **Page tasks/permissions enumeration**
   - What we know: `tasks` field returns array like ["MANAGE", "MODERATE", "CREATE_CONTENT"]
   - What's unclear: Should we display these in table output or JSON only
   - Recommendation: Table shows abbreviated task count, JSON shows full array

3. **Pagination limit behavior**
   - What we know: Default limit varies (25-100), can override with `limit` param
   - What's unclear: Should we expose `--limit` flag or use sensible default
   - Recommendation: Default to 25, expose `--limit` with max 100 for power users

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go 1.23+ | Build toolchain | ✓ | 1.23.1 | — |
| Cobra | CLI framework | ✓ | v1.10.1 | — |
| resty v3 | HTTP client | ✓ | v3.11.0 | — |
| go-pretty v6 | Table output | ✓ | v6.6.0 | — |

**Missing dependencies with no fallback:**
- None

**Missing dependencies with fallback:**
- None

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | testify + mockery v3 |
| Config file | none (Go standard layout) |
| Quick run command | `go test -run TestPagesList ./internal/cmd/pages/...` |
| Full suite command | `go test ./internal/cmd/pages/...` |

### Phase Requirements → Test Map
| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| R2.2 | List all pages with pagination | integration | `go test -run TestPagesList ./internal/cmd/pages/...` | ❌ Wave 0 |
| R2.4 | Get single page by ID | unit | `go test -run TestPagesGet ./internal/cmd/pages/...` | ❌ Wave 0 |
| R3.7 | JSON output format | unit | `go test -run TestPagesListJSON ./internal/cmd/pages/...` | ❌ Wave 0 |
| R3.1 | Table output default | unit | `go test -run TestPagesListTable ./internal/cmd/pages/...` | ❌ Wave 0 |
| R3.3 | Plain text output | unit | `go test -run TestPagesListPlain ./internal/cmd/pages/...` | ❌ Wave 0 |

### Sampling Rate
- **Per task commit:** `go test -run TestPagesList ./internal/cmd/pages/...`
- **Per wave merge:** `go test ./internal/cmd/pages/...`
- **Phase gate:** Full suite green before `/gsd:verify-work`

### Wave 0 Gaps
- [ ] `internal/cmd/pages/list_test.go` — command behavior tests
- [ ] `internal/cmd/pages/get_test.go` — single page fetch tests
- [ ] `internal/cmd/pages/pages_test.go` — shared fixtures (mock client, test data)
- [ ] Framework install: Already installed (testify v1.9.0, mockery v2.46.0)

## Sources

### Primary (HIGH confidence)
- Meta Graph API - Page Object Reference (https://developers.facebook.com/docs/pages/reference)
- Meta Graph API - User Accounts Edge (https://developers.facebook.com/docs/graph-api/reference/user/accounts)
- Meta Graph API - Pagination (https://developers.facebook.com/docs/graph-api/using-graph-api/pagination)
- resty.dev v3 Documentation (https://resty.dev)
- Project codebase - `internal/meta/client.go`, `internal/auth/types.go`, `internal/output/renderer.go`

### Secondary (MEDIUM confidence)
- Cobra Documentation (https://github.com/spf13/cobra/blob/main/site/user_guide.md)
- go-pretty Documentation (https://github.com/jedib0t/go-pretty)

### Tertiary (LOW confidence)
- None (all findings verified against official sources or codebase)

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - all packages already in use, verified via go.mod
- Architecture: HIGH - patterns verified against existing cmd/auth implementation
- Pitfalls: HIGH - all issues documented in official Meta API docs

**Research date:** 2026-04-10
**Valid until:** 2026-05-10 (30 days - Meta API updates are infrequent)
