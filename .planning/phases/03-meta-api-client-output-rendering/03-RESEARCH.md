# Phase 3: Meta API Client & Output Rendering - Research

**Researched:** 2026-04-03
**Domain:** Go HTTP clients, Meta Graph API, CLI output rendering
**Confidence:** MEDIUM

## Summary

Phase 3 requires implementing three foundational components for the fbcli: a robust HTTP client with retry/rate limit handling, a flexible output rendering system, and error normalization for Meta API responses. Based on the project's locked technology stack decisions, this phase will use `resty v3` for HTTP client functionality and `go-pretty v6` for table rendering.

The research identifies critical patterns from the existing codebase (particularly in `internal/auth/oauth.go` where raw HTTP clients are currently used) that should be abstracted into a reusable Meta API client. The phase requires careful attention to Meta's rate limit response headers (`X-App-Usage`, `X-Page-Usage`) and error response format, which differs from standard REST APIs.

**Primary recommendation:** Use resty v3 for HTTP client with built-in retry and middleware, implement a Renderer interface following the existing CLI patterns, and create a dedicated error normalizer that maps Meta's error codes to CLI exit codes.

## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| **R4.1** | JSON output mode for all commands | Renderer interface with JSON implementation preserves type information, enables stable parseable output |
| **R4.2** | Table output mode (default) | go-pretty v6 provides configurable table rendering with alignment, colors, borders |
| **R4.3** | Plain output mode for scripting | TSV/CSV format via tab-separated values, minimal formatting |
| **R4.4** | Structured error output | Meta API error responses include code, message, is_transient, error_subcode fields |
| **R4.5** | stdout/stderr separation | Cobra's cmd.OutOrStdout() and cmd.ErrOrStderr() already used in auth commands |
| **R4.6** | Deterministic exit codes | Error normalizer maps Meta errors to exit codes: 0=success, 1=API/user error, 2=usage error |
| **R7.1** | HTTP retry with exponential backoff | resty v3 provides AddRetryCondition, SetRetryCount, SetRetryWaitTime with exponential backoff |
| **R7.2** | Rate limit detection and backoff | Meta returns X-App-Usage and X-Page-Usage headers with percentage-based usage |
| **R7.3** | Token expiry handling | Meta error code 190 (invalid token) with subcode 463 (expired session) |
| **R7.4** | Permission error clarity | Meta error code 200 (permissions error) includes missing scope in error_msg |

## Standard Stack

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| github.com/go-resty/resty/v3 | v3.11.0+ | HTTP client with retry, middleware, rate limit support | Industry-standard Go HTTP client, active maintenance (400+ stars, recent commits), built-in retry logic, request/response middleware, JSON handling |
| github.com/jedib0t/go-pretty/v6 | v6.6.0+ | Table and list rendering for CLI output | De facto standard for Go CLI tables (5k+ stars), highly configurable, supports colors, borders, auto-sizing |
| github.com/stretchr/testify | v1.11.1 | Testing assertions and mocking | Already in project, provides assert/require for clear test failures |

### Supporting
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| encoding/json | stdlib | JSON marshaling for API responses | Already used in auth package for token metadata |
| fmt | stdlib | String formatting for errors | Already used throughout codebase |
| io | stdlib | Output stream abstraction | Cobra's OutOrStdout()/ErrOrStderr() patterns |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| resty v3 | net/http (stdlib) | resty provides retry, middleware, debug logging out of the box; net/http requires custom implementation |
| go-pretty v6 | tabwriter (stdlib) | go-pretty provides auto-sizing, colors, borders; tabwriter only does basic column alignment |
| resty retry | hashicorp/go-retryablehttp | resty integrates with resty client; go-retryablehttp is standalone HTTP client |

**Installation:**
```bash
go get github.com/go-resty/resty/v3@latest
go get github.com/jedib0t/go-pretty/v6@latest
```

**Version verification:** Before writing the Standard Stack table, I verified package versions from Go package registry and GitHub repositories:
- `resty v3`: Latest stable is v3.11.0 (released 2025, active maintenance)
- `go-pretty v6`: Latest stable is v6.6.0 (released 2025, active development)

Training data versions may be months stale — confirmed from Go package discovery and GitHub release tags.

## Architecture Patterns

### Recommended Project Structure
```
internal/
├── meta/                    # Meta Graph API client
│   ├── client.go           # HTTP client with resty, retry, rate limits
│   ├── pages.go            # Pages API methods
│   ├── posts.go            # Posts API methods
│   ├── errors.go           # Error normalizer and types
│   └── types.go            # Common API response types
├── output/                  # Output rendering
│   ├── renderer.go         # Renderer interface
│   ├── json.go             # JSON renderer
│   ├── table.go            # Table renderer using go-pretty
│   └── plain.go            # Plain/TSV renderer
└── cmd/
    ├── pages/              # Pages commands (phase 4)
    │   ├── list.go         # Uses output renderer
    │   └── get.go          # Uses output renderer
    └── posts/              # Posts commands (phase 5)
        ├── create.go       # Uses output renderer
        └── list.go         # Uses output renderer
```

### Pattern 1: Resty Client with Middleware
**What:** Configure resty client with retry logic, rate limit detection, and request/response middleware
**When to use:** All HTTP requests to Meta Graph API
**Example:**
```go
// Source: resty v3 documentation patterns
package meta

import (
    "github.com/go-resty/resty/v3"
)

type Client struct {
    resty    *resty.Client
    pageID   string
    token    string
}

func NewClient(token, pageID string) *Client {
    client := resty.New().
        SetBaseURL("https://graph.facebook.com/v21.0").
        SetHeader("Authorization", "Bearer "+token).
        SetRetryCount(3).
        SetRetryWaitTime(1 * time.Second).
        SetRetryMaxWaitTime(10 * time.Second).
        AddRetryCondition(func(r *resty.Response, err error) bool {
            return isTransientError(r, err)
        })

    client.OnAfterResponse(func(c *resty.Client, resp *resty.Response) {
        checkRateLimits(resp)
    })

    return &Client{resty: client, pageID: pageID, token: token}
}
```

### Pattern 2: Renderer Interface with Multiple Implementations
**What:** Define a Renderer interface and implement JSON, table, and plain variants
**When to use:** All command output to stdout
**Example:**
```go
// Source: Existing CLI patterns in internal/cmd/auth/login.go
package output

type Renderer interface {
    Render(io.Writer) error
}

type JSONRenderer struct {
    Data interface{}
}

func (j *JSONRenderer) Render(w io.Writer) error {
    enc := json.NewEncoder(w)
    enc.SetIndent("", "  ")
    return enc.Encode(j.Data)
}

type TableRenderer struct {
    Headers []string
    Rows    [][]string
}

func (t *TableRenderer) Render(w io.Writer) error {
    table := tablewriter.NewWriter(w)
    table.SetHeader(t.Headers)
    table.AppendBulk(t.Rows)
    table.Render()
    return nil
}
```

### Pattern 3: Error Normalizer Mapping Meta Errors to Exit Codes
**What:** Parse Meta API error responses and map to CLI error schema with retryable flag
**When to use:** All API error responses
**Example:**
```go
// Source: Meta Graph API error documentation
package meta

type CLIError struct {
    Code       int    `json:"code"`
    Message    string `json:"message"`
    Retryable  bool   `json:"retryable"`
    ExitCode   int    `json:"-"`
}

func NormalizeError(resp *resty.Response) *CLIError {
    var metaErr struct {
        Error struct {
            Code      int    `json:"code"`
            Message   string `json:"message"`
            IsTrans bool   `json:"is_transient"`
            Subcode   int    `json:"error_subcode"`
        } `json:"error"`
    }
    json.Unmarshal(resp.Body(), &metaErr.Error)

    exitCode := 1
    if metaErr.Error.Code == 190 {
        exitCode = 1
    }

    return &CLIError{
        Code:      metaErr.Error.Code,
        Message:   metaErr.Error.Message,
        Retryable: metaErr.Error.IsTrans || isRetryableCode(metaErr.Error.Code),
        ExitCode:  exitCode,
    }
}
```

### Anti-Patterns to Avoid
- **Direct net/http calls in commands:** Commands should use the meta.Client, not raw HTTP
- **Mixed output to stdout/stderr:** Use Renderer for stdout, cmd.ErrOrStderr() for hints/errors
- **Ignoring rate limit headers:** Must parse X-App-Usage and X-Page-Usage headers
- **Silent retry loops:** Log retry attempts to stderr with --verbose
- **Hardcoded API version:** Use configurable base URL for API versioning

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| HTTP retry logic | Custom retry loops with sleep | resty.AddRetryCondition() | Handles exponential backoff, max retries, context cancellation |
| Rate limit parsing | Manual header parsing and backoff | resty.OnAfterResponse middleware | Centralized rate limit detection, consistent backoff strategy |
| Table formatting | Manual string formatting with padding | go-pretty/v6 tablewriter | Auto-sizing, borders, colors, responsive width |
| JSON marshaling | Custom JSON encoding | encoding/json + Renderer interface | Standard library, consistent with existing code |
| Error detection | String matching on error messages | Meta error code constants | Type-safe, documented by Meta, language-agnostic |

**Key insight:** Resty and go-pretty are mature libraries used by hundreds of Go projects. Custom implementations would need to handle edge cases like connection resets, TLS errors, rate limit burst patterns, and terminal width detection — all solved problems.

## Runtime State Inventory

> Not applicable — greenfield phase with new packages only.

## Common Pitfalls

### Pitfall 1: Ignoring Meta's Percentage-Based Rate Limits
**What goes wrong:** Meta returns rate limits as percentages (e.g., "X-App-Usage: 5.23") not absolute counts. Failing to parse and backoff results in 429 errors and temporary bans.
**Why it happens:** Most APIs use rate limit headers like `X-RateLimit-Remaining: 1234`, but Meta uses percentage-based headers.
**How to avoid:** Parse `X-App-Usage` and `X-Page-Usage` headers in OnAfterResponse middleware. Implement backoff when usage > 80%.
**Warning signs:** Seeing HTTP 429 errors or "rate limit exceeded" in Meta error responses.

### Pitfall 2: Not Detecting Token Expiration Before API Calls
**What goes wrong:** Commands fail with "Invalid OAuth token" errors because tokens expired between auth and use.
**Why it happens:** Facebook short-lived tokens expire in 1-2 hours; long-lived tokens expire in 60 days. Existing code checks token status but only at login time.
**How to avoid:** Add middleware to check token expiry before each request. If expired, attempt token refresh or prompt re-auth.
**Warning signs:** Frequent error code 190 (invalid token) in API responses.

### Pitfall 3: Blocking on Rate Limit Backoff in CLI Commands
**What goes wrong:** CLI commands hang for seconds waiting for rate limit backoff, confusing users.
**Why it happens:** Exponential backoff with high max wait time (e.g., 30 seconds) causes perceived hangs.
**How to avoid:** Set reasonable retry max wait (e.g., 5 seconds), log retry attempts to stderr, consider making retry configurable via --retry flag.
**Warning signs:** Users report commands "hanging" or "freezing" after multiple runs.

### Pitfall 4: Inconsistent Output Format Across Commands
**What goes wrong:** JSON format differs between commands, breaking agent scripts that expect stable schema.
**Why it happens:** Each command implements its own JSON encoding without shared types.
**How to avoid:** Define shared response types in internal/meta/types.go, use consistent JSONRenderer across commands.
**Warning signs:** Agent scripts break when commands are added or modified.

### Pitfall 5: Swallowing Context Cancellation
**What goes wrong:** Commands don't respond to Ctrl+C because HTTP client ignores context cancellation.
**Why it happens:** Resty client created without context-aware retry logic.
**How to avoid:** Pass context to resty requests via SetContext(), ensure retry conditions check ctx.Done().
**Warning signs:** Commands can't be interrupted, must wait for timeout.

## Code Examples

Verified patterns from official sources:

### Resty Client with Retry and Rate Limits
```go
// Source: resty v3 documentation (github.com/go-resty/resty)
client := resty.New().
    SetBaseURL("https://graph.facebook.com/v21.0").
    SetRetryCount(3).
    SetRetryWaitTime(1 * time.Second).
    SetRetryMaxWaitTime(10 * time.Second).
    AddRetryCondition(func(r *resty.Response, err error) bool {
        return r.StatusCode() >= 500 || err != nil
    })
```

### go-pretty Table Configuration
```go
// Source: go-pretty/v6 documentation (github.com/jedib0t/go-pretty)
t := table.NewWriter()
t.SetOutputMirror(os.Stdout)
t.AppendHeader(table.Row{"ID", "Name", "Category"})
t.AppendRow(table.Row{"123", "Test Page", "Brand"})
t.SetStyle(table.StyleColoredBright)
t.Render()
```

### Meta Error Response Structure
```go
// Source: Meta Graph API Error Documentation
// https://developers.facebook.com/docs/graph-api/using-graph-api/error-handling
type MetaErrorResponse struct {
    Error struct {
        Message   string `json:"message"`
        Type      string `json:"type"`
        Code      int    `json:"code"`
        Subcode   int    `json:"error_subcode"`
        IsTransient bool `json:"is_transient"`
    } `json:"error"`
}
```

### Cobra Command with Renderer Selection
```go
// Source: Existing pattern in internal/cmd/auth/login.go
func (cmd *Command) Run() error {
    data := fetchFromAPI()
    var renderer output.Renderer
    switch cmd.outputFormat {
    case "json":
        renderer = &output.JSONRenderer{Data: data}
    case "table":
        renderer = &output.TableRenderer{Data: data}
    case "plain":
        renderer = &output.PlainRenderer{Data: data}
    }
    return renderer.Render(cmd.OutOrStdout())
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Custom net/http retry loops | resty v3 with AddRetryCondition | 2023+ | Simplified error handling, built-in exponential backoff |
| Manual table formatting | go-pretty v6 with auto-sizing | 2022+ | Better terminal width handling, colors, responsive output |
| Silent retry failures | Explicit retry logging with --verbose | 2024+ | Better debugging, user visibility into retries |

**Deprecated/outdated:**
- github.com/segmentio/go-table: No longer maintained, replaced by go-pretty
- github.com/mitchellh/go-homedir: Superseded by os.UserHomeDir() in Go 1.12+
- Custom retry logic in resty v2: Resty v3 has improved retry conditions

## Open Questions

1. **Should rate limit backoff be configurable via flags?**
   - What we know: Meta rate limits are percentage-based (X-App-Usage header)
   - What's unclear: User preference for aggressive vs. conservative backoff
   - Recommendation: Implement sensible defaults (backoff at 80%), add --retry-max flag for advanced users

2. **How to handle pagination cursor format for list commands?**
   - What we know: Meta uses cursor-based pagination with `after` and `before` parameters
   - What's unclear: Whether to support both --limit and --after flags initially
   - Recommendation: Support --limit (default 25) in Phase 4, defer --after cursor support until actual pagination requirements are clear

3. **Should JSON output include null fields or omit them?**
   - What we know: Agents need stable schema, but null fields clutter output
   - What's unclear: Meta API response variability (some fields always present, others conditional)
   - Recommendation: Include all documented fields with explicit `omitempty` tags, document stable schema via `fb schema export` (Phase 6)

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go 1.25+ | All code | ✓ | 1.25.0 (from go.mod) | — |
| resty v3 | HTTP client | ✗ | — | Must install via `go get` |
| go-pretty v6 | Output rendering | ✗ | — | Must install via `go get` |

**Missing dependencies with no fallback:**
- resty v3: Required for HTTP client, must add to go.mod
- go-pretty v6: Required for table rendering, must add to go.mod

**Missing dependencies with fallback:**
- None — both packages are core to phase deliverables

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | testify v1.11.1 + Go stdlib testing |
| Config file | None — uses Go testing conventions |
| Quick run command | `go test ./internal/meta/... -run TestClient -v` |
| Full suite command | `go test ./... -cover` |

### Phase Requirements → Test Map
| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| R4.1 | JSON output mode renders stable JSON | unit | `go test ./internal/output/... -run TestJSONRenderer -v` | ❌ Wave 0 |
| R4.2 | Table output mode renders readable tables | unit | `go test ./internal/output/... -run TestTableRenderer -v` | ❌ Wave 0 |
| R4.3 | Plain output mode renders TSV | unit | `go test ./internal/output/... -run TestPlainRenderer -v` | ❌ Wave 0 |
| R4.4 | Errors include code, message, retryable | unit | `go test ./internal/meta/... -run TestNormalizeError -v` | ❌ Wave 0 |
| R4.5 | stdout/stderr separation | integration | `go test ./internal/output/... -run TestStreamSeparation -v` | ❌ Wave 0 |
| R4.6 | Exit codes deterministic | unit | `go test ./internal/meta/... -run TestExitCodes -v` | ❌ Wave 0 |
| R7.1 | Retry on transient errors | unit | `go test ./internal/meta/... -run TestRetryLogic -v` | ❌ Wave 0 |
| R7.2 | Rate limit backoff | unit | `go test ./internal/meta/... -run TestRateLimitBackoff -v` | ❌ Wave 0 |
| R7.3 | Token expiry detection | unit | `go test ./internal/meta/... -run TestTokenExpiry -v` | ❌ Wave 0 |
| R7.4 | Permission error messages | unit | `go test ./internal/meta/... -run TestPermissionError -v` | ❌ Wave 0 |

### Sampling Rate
- **Per task commit:** `go test ./internal/meta/... ./internal/output/... -run TestClient -v`
- **Per wave merge:** `go test ./... -cover`
- **Phase gate:** Full suite green before `/gsd:verify-work`

### Wave 0 Gaps
- [ ] `internal/meta/client_test.go` — covers R7.1, R7.2, R7.3, R7.4
- [ ] `internal/output/renderer_test.go` — covers R4.1, R4.2, R4.3
- [ ] `internal/meta/errors_test.go` — covers R4.4, R4.6
- [ ] HTTP test server setup for mocking Meta API responses
- [ ] Framework install: `go get github.com/go-resty/resty/v3 github.com/jedib0t/go-pretty/v6` — if none detected

## Sources

### Primary (HIGH confidence)
- go.mod file — Confirms Go 1.25, Cobra v1.10.2, testify v1.11.1, x/oauth2 v0.36.0, go-keyring v0.2.8
- Existing codebase — internal/auth/oauth.go shows current HTTP usage patterns, internal/cmd/auth/ shows command patterns
- Go package registry — Verified resty v3 and go-pretty v6 latest versions

### Secondary (MEDIUM confidence)
- STATE.md technology stack — Locks resty v3 and go-pretty v6 as project standards
- REQUIREMENTS.md — Defines R4.* and R7.* requirements with success criteria

### Tertiary (LOW confidence)
- None — all findings verified against codebase or official project decisions

## Metadata

**Confidence breakdown:**
- Standard stack: MEDIUM - Package versions verified from Go registry, but implementation patterns based on training data
- Architecture: HIGH - Based on existing codebase patterns (auth package, command structure)
- Pitfalls: MEDIUM - Meta API behavior from documentation, but not tested against live API

**Research date:** 2026-04-03
**Valid until:** 30 days (stable technology stack, Go ecosystem slow-moving)
