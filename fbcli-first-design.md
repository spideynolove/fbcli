# map our fbcli with github.com/steipete/gogcli
| Question                                                                                            | Answer                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| --------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Can we build a **new Facebook CLI** that **mimics `gogcli`’s agent-friendly style**?                | **Yes** — structurally and ergonomically, absolutely. `gogcli` is a good pattern for a modern AI-friendly CLI: one binary, many command groups, JSON-first output, multiple accounts, secure credential storage, flexible auth, and allowlisting for safer agent runs. Its repo explicitly advertises JSON-first output, multi-account support, secure keyring storage, flexible auth, least-privilege auth, and command allowlists. ([GitHub][1]) |
| Can it support **posting to Facebook yourself** the same way `gogcli` supports Gmail/Calendar/etc.? | **Not fully, if “yourself” means your personal Facebook timeline via official APIs.** Meta’s official sharing docs point people to the Share/Feed dialogs for personal timeline sharing, while the Pages API supports programmatic post creation for Pages. Public evidence and long-standing platform behavior indicate personal-profile auto-posting is not available as a normal server-side Graph API flow. ([Facebook Developers][2])         |
| Can it support **Page posting you control**?                                                        | **Yes.** Meta’s Pages API docs explicitly cover creating, publishing, updating, and deleting Page posts, and the Page feed reference supports POST requests to publish/schedule posts. ([Facebook Developers][3])                                                                                                                                                                                                                                  |
| Can it support **AI agents** cleanly?                                                               | **Yes**, if you design it as an **AI-safe terminal tool**, not as a browser-hacking bot. That means deterministic commands, machine-readable JSON, dry-run mode, command allowlists, scoped auth, and explicit confirmation boundaries for destructive actions — the same style `gogcli` is already using. ([GitHub][1])                                                                                                                           |

| `gogcli` pattern worth copying                                       | Why it matters for AI                                                                                                                                                                                 | Use in a Facebook CLI                                                                   |
| -------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------- |
| **One binary, grouped commands** (`gog gmail`, `gog calendar`, etc.) | Easy for agents to discover and call reliably. ([GitHub][1])                                                                                                                                          | `fb pages post`, `fb pages list`, `fb pages comments`, `fb auth add`, `fb media upload` |
| **JSON-first output**                                                | Agents need parseable output, not pretty human prose. `gogcli` explicitly emphasizes parseable JSON output. ([GitHub][1])                                                                             | Every command should support `--json`, stable schemas, predictable exit codes           |
| **Multi-account support**                                            | Agents and humans often operate across several identities/workspaces. `gogcli` supports multiple accounts and aliases. ([GitHub][1])                                                                  | Support multiple Meta apps / businesses / Pages / tokens                                |
| **Flexible auth**                                                    | Real-world automation needs browser flow, manual flow, token import, refresh, maybe service-like accounts where supported. `gogcli` highlights flexible auth and least-privilege modes. ([GitHub][1]) | `fb auth login`, `fb auth import-token`, `fb auth scopes`, `fb auth whoami`             |
| **Secure credential storage**                                        | Agents should not dump secrets to plain text. `gogcli` uses OS keyring or encrypted keyring. ([GitHub][1])                                                                                            | Store tokens in Secret Service / Keychain / Credential Manager                          |
| **Command allowlist**                                                | Important for sandboxed AI runs. `gogcli` explicitly includes a command allowlist. ([GitHub][1])                                                                                                      | Permit read-only mode for agents; block publish/delete unless explicitly enabled        |
| **Least-privilege auth**                                             | Avoid over-scoping. `gogcli` exposes readonly/service-specific scope controls. ([GitHub][1])                                                                                                          | Request only Page read/post scopes needed for the chosen command                        |

| Scope                                           | Officially feasible           | Notes                                                                                                                                                  |
| ----------------------------------------------- | ----------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Read Page posts                                 | **Yes**                       | Supported through Pages/Graph API endpoints. ([Facebook Developers][4])                                                                                |
| Create Page posts                               | **Yes**                       | Documented in the Pages API posts guide and Page feed reference. ([Facebook Developers][3])                                                            |
| Schedule Page posts                             | **Yes**                       | The Page feed publishing flow includes immediate vs scheduled publication. ([Facebook Developers][5])                                                  |
| Update/delete Page posts                        | **Yes**                       | Documented for Page posts. ([Facebook Developers][3])                                                                                                  |
| Read reactions/comments on managed Page content | **Yes**                       | Part of Page/Post graph workflows, subject to permissions. ([Facebook Developers][6])                                                                  |
| Post to **personal timeline** without UI        | **No reliable official path** | Meta’s sharing docs emphasize dialogs for timeline sharing; the Pages API is the supported programmatic publishing surface. ([Facebook Developers][2]) |
| Post to Groups via third-party automation       | **Constrained / weak target** | This is much more brittle and has become progressively restricted; not a strong foundation for a clean official CLI. ([Facebook Developers][7])        |

| Best product definition                                                         | Recommendation                                                                                                                                                                            |
| ------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| If your goal is **“CLI for my own personal Facebook account like Twitter CLI”** | **Do not frame V1 around personal-profile posting.** That target collides with Meta platform limits. ([Facebook Developers][2])                                                           |
| If your goal is **“AI-operable Facebook publishing tool”**                      | Frame it as **Page-first**: publish/read/manage posts for Pages you administer. Meta officially supports this. ([Facebook Developers][3])                                                 |
| If your goal is **“personal sharing assistant”**                                | Build **share-link generation / share-dialog launcher** instead of hidden auto-posting. Meta’s sharing products are the official path for timeline sharing UX. ([Facebook Developers][2]) |

| Proposed product name / positioning | Fit                                                                                  |
| ----------------------------------- | ------------------------------------------------------------------------------------ |
| `fbcli`                             | Clear, but generic                                                                   |
| `metacli`                           | Broader, but ambiguous                                                               |
| `fbcmd`                             | Fine for internal use                                                                |
| **Best positioning**                | **“Agent-safe Meta Pages CLI”** — this matches what the platform officially supports |

| Recommended V1 command surface                    | Purpose                                              |
| ------------------------------------------------- | ---------------------------------------------------- |
| `fb auth credentials <app-config>`                | Register Meta app credentials                        |
| `fb auth login`                                   | OAuth browser/manual flow                            |
| `fb auth accounts list`                           | Multi-account UX                                     |
| `fb auth page use <page-id>`                      | Set default managed Page                             |
| `fb pages list`                                   | List Pages user can manage                           |
| `fb pages post create --message ...`              | Publish Page post                                    |
| `fb pages post schedule --message ... --time ...` | Scheduled publishing                                 |
| `fb pages post list`                              | Read recent posts                                    |
| `fb pages post get <post-id>`                     | Inspect one post                                     |
| `fb pages post update <post-id>`                  | Edit message                                         |
| `fb pages post delete <post-id>`                  | Delete post                                          |
| `fb pages media upload <file>`                    | Upload photo/video before post                       |
| `fb pages comments list <post-id>`                | Read comments                                        |
| `fb pages insights post <post-id>`                | Read post performance, if available                  |
| `fb share link <url>`                             | Generate/open Share Dialog flow for personal sharing |
| `fb raw get /...` / `fb raw post /...`            | Escape hatch for advanced users                      |

| AI-specific features you should copy from `gogcli` style | Why                                          |
| -------------------------------------------------------- | -------------------------------------------- |
| `--json` on every read/write command                     | Deterministic machine use                    |
| `--dry-run`                                              | Agent can propose action without executing   |
| `--plain` / `--quiet`                                    | Low-noise scripting                          |
| Stable exit codes                                        | Tool-using agents need clear success/failure |
| `--confirm` or interactive approval for writes           | Prevent accidental publishing/deletion       |
| `--readonly` mode                                        | Safe default for research agents             |
| Command allowlist config                                 | Restrict what a subagent can do              |
| `--account`, `--page`, env defaults                      | Easy automation across identities            |
| `fb completion zsh/bash/fish`                            | Human operator convenience                   |
| Structured errors as JSON                                | Better agent recovery/retries                |

| Suggested output schema design | Example fields                                                                                  |
| ------------------------------ | ----------------------------------------------------------------------------------------------- |
| Post object                    | `id`, `page_id`, `message`, `created_time`, `scheduled_publish_time`, `status`, `permalink_url` |
| Comment object                 | `id`, `post_id`, `from`, `message`, `created_time`, `like_count`                                |
| Page object                    | `id`, `name`, `category`, `access_level`, `tasks`                                               |
| Error object                   | `code`, `subcode`, `type`, `message`, `request_id`, `retryable`                                 |
| Auth object                    | `account_id`, `scopes`, `expires_at`, `page_ids`                                                |

| Suggested internal architecture | Notes                                                                                             |
| ------------------------------- | ------------------------------------------------------------------------------------------------- |
| CLI layer                       | Cobra/Go or Typer/Python; `gogcli` itself is Go-based and has a large command tree. ([GitHub][1]) |
| Auth layer                      | OAuth handling, token refresh, keyring-backed secret storage                                      |
| Meta client layer               | Typed wrappers for Graph/Pages endpoints                                                          |
| Resource modules                | `pages`, `posts`, `comments`, `media`, `insights`, `share`                                        |
| Output layer                    | table/plain/json renderers                                                                        |
| Policy layer                    | command allowlist, readonly/write scopes, dry-run guards                                          |
| Agent contract layer            | machine-readable command metadata + JSON schemas                                                  |
| Raw mode                        | fallback for unsupported endpoints                                                                |

| Language choice | Recommendation                                                                                                                                                                     |
| --------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Go              | **Best match** if you want to mimic `gogcli` closely: single static binary, strong CLI ecosystem, easy distribution, easy MCP/subprocess use. `gogcli` itself is Go. ([GitHub][1]) |
| Python          | Faster iteration, easier experimentation, weaker single-binary story                                                                                                               |
| Rust            | Strong binary story, more implementation overhead                                                                                                                                  |
| Best choice     | **Go**                                                                                                                                                                             |

| Repository structure  | Suggested layout                           |
| --------------------- | ------------------------------------------ |
| `cmd/fb/`             | CLI entrypoint                             |
| `internal/auth/`      | OAuth, token refresh, account store        |
| `internal/meta/`      | Graph API client                           |
| `internal/cmd/pages/` | Pages command group                        |
| `internal/cmd/posts/` | Post operations                            |
| `internal/cmd/share/` | Share dialog helpers                       |
| `internal/output/`    | table/json/plain output                    |
| `internal/policy/`    | allowlist, readonly, dry-run               |
| `schemas/`            | JSON schemas for agent tooling             |
| `docs/`               | permissions matrix, examples, error guides |

| Hard blockers you should accept up front                          | Impact                                                                                     |
| ----------------------------------------------------------------- | ------------------------------------------------------------------------------------------ |
| Personal-profile autoposting is not a good official API target    | Do not promise this as core product behavior. ([Facebook Developers][2])                   |
| Meta permissions/app review can be tedious                        | Auth UX will be harder than `gogcli`’s Google flow in practice. ([Facebook Developers][8]) |
| Some features vary by app mode, review state, business/page setup | Your CLI needs explicit diagnostics for missing permissions                                |
| Group automation is unstable as a flagship feature                | Keep it out of V1                                                                          |

| Best V1/V2/V3 roadmap | Deliverable                                                                                             |
| --------------------- | ------------------------------------------------------------------------------------------------------- |
| **V1**                | Auth, managed-Page discovery, create/list/update/delete Page posts, JSON output, dry-run, multi-account |
| **V2**                | Media uploads, scheduled posts, comments, insights, command allowlist, readonly mode                    |
| **V3**                | Share-dialog launcher for personal sharing, templates, queueing, MCP wrapper, agent profiles            |

| Final design verdict                                                                          | Result                                                                                                                                                 |
| --------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Can we write a new one?                                                                       | **Yes**                                                                                                                                                |
| Can it mimic `gogcli`’s UX for AI?                                                            | **Yes, very well**                                                                                                                                     |
| Can it officially automate posting to your personal timeline the same way it posts to a Page? | **No, that is the wrong target**. Use Share Dialog UX for personal sharing; use Pages API for true programmatic publishing. ([Facebook Developers][2]) |
| Best product definition                                                                       | **A Go-based, JSON-first, agent-safe Meta Pages CLI inspired by `gogcli`**                                                                             |

| Concise explanation | Notes                                                                                                                                                                                                                                   |
| ------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| What I checked      | `gogcli` repo/site for architecture and UX patterns, plus current Meta official docs for Graph API, sharing dialogs, and Pages posting support. ([GitHub][1])                                                                           |
| Main conclusion     | The **CLI pattern is reusable**; the **Facebook product scope must be narrower** than `gogcli` because Meta officially supports **Page publishing** much more cleanly than **personal-profile autoposting**. ([Facebook Developers][2]) |


[1]: https://github.com/steipete/gogcli "GitHub - steipete/gogcli: Google Suite CLI: Gmail, GCal, GDrive, GContacts. · GitHub"
[2]: https://developers.facebook.com/docs/sharing/reference/feed-dialog/?utm_source=chatgpt.com "Feed Dialog - Sharing - Meta for Developers"
[3]: https://developers.facebook.com/docs/pages-api/posts/?utm_source=chatgpt.com "Posts - Facebook Pages API - Meta for Developers"
[4]: https://developers.facebook.com/docs/graph-api/reference/page/feed/?utm_source=chatgpt.com "Feed - Meta for Developers - Facebook"
[5]: https://developers.facebook.com/docs/graph-api/reference/page/feed?locale=vi_VN&utm_source=chatgpt.com "Bảng feed dành cho Trang - Meta for Developers"
[6]: https://developers.facebook.com/docs/graph-api/reference/page-post?locale=vi_VN&utm_source=chatgpt.com "Page Post - Meta for Developers - Facebook"
[7]: https://developers.facebook.com/community/threads/759219079479226/?utm_source=chatgpt.com "Behavior of Share Dialog appears to have changed"
[8]: https://developers.facebook.com/docs/permissions/?utm_source=chatgpt.com "Permissions Reference - Graph API - Meta for Developers"

---------------------------------------

# a **full C4-style architecture + exact CLI spec** for `fbcli` in `gogcli` style.

## Product Boundary

| Area                                    | Supported in `fbcli` | Not in V1 | Why                                                                                                                                                                         |
| --------------------------------------- | -------------------- | --------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Managed Facebook Pages                  | Yes                  | —         | Meta officially documents Page management and Page post CRUD flows through the Pages API and Graph API references. ([Facebook Developers][1])                               |
| Page post create/update/delete/schedule | Yes                  | —         | Meta documents creating, publishing, updating, deleting, and scheduling Page posts. ([Facebook Developers][2])                                                              |
| Page comments / engagement reads        | Yes                  | —         | Page/Page-post references and permissions support reading Page content and engagement with appropriate tokens/permissions. ([Facebook Developers][3])                       |
| Personal timeline auto-posting          | No                   | Yes       | Meta’s public sharing path for personal sharing is the Feed/Share dialog, while Pages API is the documented programmatic publishing surface. ([Facebook Developers][2])     |
| Group posting automation                | No                   | Yes       | Public developer discussions show permissions/behavior here are brittle and unsuitable as a clean flagship automation target. ([Facebook Developers][4])                    |
| AI-agent execution                      | Yes                  | —         | `gogcli` already demonstrates agent-friendly patterns: unified command tree, parseable JSON output, multi-account auth, OS keyring storage, and allowlisting. ([GitHub][5]) |

## Design Targets

| Target        | Requirement                                                                                           |
| ------------- | ----------------------------------------------------------------------------------------------------- |
| CLI UX        | One binary, grouped subcommands, stable flags, shell completion                                       |
| Agent UX      | `--output=json`, deterministic exit codes, stderr for hints/errors, dry-run, allowlist, readonly mode |
| Auth          | Multi-account, token import/export, browser login, secure local secret storage                        |
| Safety        | Page-only write operations, explicit confirmation gates, scoped tokens, command-level allowlist       |
| Extensibility | New Graph resources can be added without breaking CLI contracts                                       |
| Portability   | Single static binary distribution                                                                     |
| Language      | Go                                                                                                    |

## Why copy `gogcli`

| `gogcli` capability                   | Evidence                                                                                  | `fbcli` equivalent                                                     |               |
| ------------------------------------- | ----------------------------------------------------------------------------------------- | ---------------------------------------------------------------------- | ------------- |
| Unified CLI with service subcommands  | `gogcli` changelog documents a unified `gog` CLI with service subcommands. ([GitHub][6])  | `fb auth`, `fb pages`, `fb posts`, `fb comments`, `fb media`, `fb raw` |               |
| Parseable stdout / human stderr split | `gogcli` changelog documents `--output=text                                               | json` and keeps human hints/progress/errors on stderr. ([GitHub][6])   | Same contract |
| Secure OS keyring token storage       | `gogcli` changelog documents OS keychain/keyring-backed credential storage. ([GitHub][6]) | Same contract                                                          |               |
| Multi-account auth management         | `gogcli` README/changelog document account management and per-account auth. ([GitHub][5]) | Multiple Meta app/account/page contexts                                |               |
| Allowlist / least-privilege thinking  | `gogcli` README emphasizes allowlisting and limited scopes. ([GitHub][5])                 | Readonly mode + write allowlists + per-command scope checks            |               |

## Exact Product Positioning

| Name           | Role                                                                                     |
| -------------- | ---------------------------------------------------------------------------------------- |
| `fbcli`        | Go-based, JSON-first, agent-safe CLI for managing Facebook Pages via official Meta APIs  |
| Human use case | Post, schedule, inspect, moderate, and report on Pages you administer                    |
| Agent use case | Safe subprocess tool for Page workflows under explicit command and permission boundaries |
| Non-goal       | Personal-profile auto-post bot                                                           |

---

## C4 — Level 1: System Context

```mermaid
flowchart LR
    U[Human Operator]
    A[AI Agent / MCP Host]
    F[fbcli]
    M[Meta OAuth / Facebook Login]
    G[Meta Graph API / Pages API]
    K[OS Keyring]
    L[Local Config + Cache + Logs]

    U --> F
    A --> F
    F --> M
    F --> G
    F --> K
    F --> L
```

| Actor / System              | Relationship to `fbcli`                                                                                                                                                                           |
| --------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Human operator              | Runs commands interactively or in scripts                                                                                                                                                         |
| AI agent / MCP host         | Invokes `fbcli` as a subprocess tool with JSON output and restricted permissions                                                                                                                  |
| Meta OAuth / Facebook Login | Issues user access tokens and enables acquisition of Page access tokens under granted permissions. Meta documents Facebook Login and Page-management permission flows. ([Facebook Developers][1]) |
| Meta Graph API / Pages API  | Serves Page, post, feed, media, comment, and scheduled-post operations. ([Facebook Developers][2])                                                                                                |
| OS keyring                  | Stores credentials/tokens securely, mirroring the security posture used by `gogcli`. ([GitHub][6])                                                                                                |
| Local config/cache/logs     | Stores non-secret state such as defaults, command policies, token metadata, and response caches                                                                                                   |

---

## C4 — Level 2: Container View

```mermaid
flowchart TB
    CLI[CLI Container]
    AUTH[Auth Container]
    API[Meta API Client]
    POLICY[Policy Engine]
    OUTPUT[Renderer]
    STORE[Local State Store]
    KEYRING[Secret Store]
    META[Meta OAuth + Graph API]

    CLI --> AUTH
    CLI --> API
    CLI --> POLICY
    CLI --> OUTPUT
    CLI --> STORE
    AUTH --> KEYRING
    AUTH --> META
    API --> META
    POLICY --> STORE
    OUTPUT --> STORE
```

| Container         | Responsibility                                                                                 | Notes                                                                                                        |
| ----------------- | ---------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------ |
| CLI Container     | Command parsing, flag validation, dispatch, completion, interactive prompts                    | Cobra-style command tree in Go fits this well                                                                |
| Auth Container    | App credentials, browser/manual login, token exchange, Page token derivation, token inspection | Must align with Meta permission model and token requirements for Page operations. ([Facebook Developers][1]) |
| Meta API Client   | Typed Graph/Page API wrapper with retries, pagination, schema mapping, error normalization     | Targets Page feed/posts/photos/videos/post objects and related edges. ([Facebook Developers][7])             |
| Policy Engine     | Readonly mode, command allowlist, write confirmation, scope preflight, dry-run evaluation      | Main AI-safety layer                                                                                         |
| Renderer          | JSON/text/tabular/plain rendering with stdout/stderr contract                                  | Mirrors `gogcli`’s parseable-output pattern. ([GitHub][6])                                                   |
| Local State Store | Defaults, selected account/page, cache, schemas, telemetry, command policies                   | Secrets excluded                                                                                             |
| Secret Store      | OS keyring-backed secret persistence                                                           | Mirrors `gogcli`’s keyring strategy. ([GitHub][6])                                                           |

---

## C4 — Level 3: Component View

### 1) CLI Container

| Component                | Responsibility                                                                                              |
| ------------------------ | ----------------------------------------------------------------------------------------------------------- |
| Root Command             | Global flags: `--account`, `--page`, `--output`, `--color`, `--json`, `--dry-run`, `--readonly`, `--policy` |
| Command Registry         | Registers all command groups and machine-readable help metadata                                             |
| Flag Binder              | Applies global defaults and environment variable fallbacks                                                  |
| Interactive Prompt Layer | Confirmation, selection menus, browser-auth launch, secret-path prompts                                     |
| Completion Generator     | Bash/Zsh/Fish/PowerShell completion output                                                                  |

### 2) Auth Container

| Component              | Responsibility                                                          |
| ---------------------- | ----------------------------------------------------------------------- |
| App Credential Manager | Imports/stores Meta app ID, app secret, redirect URI metadata           |
| OAuth Session Manager  | Starts browser login/manual remote flow                                 |
| Token Store Adapter    | Reads/writes secret material via OS keyring                             |
| Token Inspector        | Shows scopes, expiry, token type, associated account/page access        |
| Page Context Resolver  | Resolves accessible Pages and default Page from user context            |
| Scope Preflight        | Checks that requested command has required permissions before execution |

### 3) Meta API Client

| Component             | Responsibility                                                                  |
| --------------------- | ------------------------------------------------------------------------------- |
| HTTP Transport        | Retry, timeout, user agent, correlation IDs                                     |
| Graph Request Builder | Path + params + version handling                                                |
| Pagination Engine     | Cursor-based traversal for feed/comments/posts                                  |
| Resource Clients      | `PagesClient`, `PostsClient`, `CommentsClient`, `MediaClient`, `InsightsClient` |
| Error Normalizer      | Converts Meta error payloads to stable CLI error schema                         |
| Rate Limit Handler    | Backoff and explicit retryability metadata                                      |

### 4) Policy Engine

| Component           | Responsibility                                                      |
| ------------------- | ------------------------------------------------------------------- |
| Allowlist Evaluator | Checks whether command path is permitted for current agent/session  |
| Readonly Guard      | Blocks write operations when readonly mode is enabled               |
| Confirmation Policy | Requires `--confirm` or interactive approval for destructive writes |
| Scope Guard         | Blocks commands if tokens lack required Meta permissions            |
| Dry-run Planner     | Builds intended API request without execution                       |

### 5) Renderer

| Component       | Responsibility                                               |
| --------------- | ------------------------------------------------------------ |
| JSON Renderer   | Stable machine schema                                        |
| Text Renderer   | Human-readable, tab-separated or aligned tables              |
| Error Renderer  | Structured stderr messages; optionally JSON errors on stdout |
| Schema Exporter | Prints JSON schemas for agent integration                    |

---

## C4 — Level 4: Code / Package Layout

| Path                    | Responsibility                             |
| ----------------------- | ------------------------------------------ |
| `cmd/fb/main.go`        | entrypoint                                 |
| `internal/cli/root`     | root command and global flags              |
| `internal/cli/auth`     | auth commands                              |
| `internal/cli/pages`    | page commands                              |
| `internal/cli/posts`    | post CRUD/scheduling commands              |
| `internal/cli/comments` | comment commands                           |
| `internal/cli/media`    | upload commands                            |
| `internal/cli/raw`      | raw Graph API commands                     |
| `internal/auth`         | OAuth, token lifecycle, page resolution    |
| `internal/meta`         | HTTP client + typed API clients            |
| `internal/policy`       | allowlist, readonly, confirmation, dry-run |
| `internal/output`       | renderers and schemas                      |
| `internal/config`       | local config/state                         |
| `internal/keyring`      | secret store adapter                       |
| `internal/cache`        | short-lived response caching               |
| `schemas/`              | versioned JSON schemas                     |
| `docs/permissions.md`   | permission matrix                          |
| `docs/policies.md`      | agent allowlist and safety policy          |
| `docs/examples/`        | scriptable examples                        |

---

## Command Tree

```text
fb
├── auth
│   ├── credentials import
│   ├── credentials show
│   ├── login
│   ├── login --remote
│   ├── logout
│   ├── list
│   ├── status
│   ├── token inspect
│   ├── token export
│   ├── token import
│   ├── page use
│   └── page list
├── pages
│   ├── list
│   ├── get
│   ├── feed list
│   ├── feed get
│   ├── published list
│   └── insights
├── posts
│   ├── create
│   ├── schedule
│   ├── get
│   ├── list
│   ├── update
│   ├── delete
│   ├── publish-now
│   └── permalink
├── comments
│   ├── list
│   ├── reply
│   ├── hide
│   └── delete
├── media
│   ├── photo upload
│   ├── video upload
│   └── attach
├── raw
│   ├── get
│   ├── post
│   └── delete
├── policy
│   ├── show
│   ├── allow
│   ├── deny
│   └── validate
└── schema
    ├── list
    └── export
```

---

## Global Flags

| Flag            | Type        | Purpose                                                 |             |                       |
| --------------- | ----------- | ------------------------------------------------------- | ----------- | --------------------- |
| `--account`     | string      | Select saved account context                            |             |                       |
| `--page`        | string      | Select default Page context                             |             |                       |
| `--output`      | enum `json  | text`                                                   | Output mode |                       |
| `--json`        | bool        | Shortcut for `--output=json`                            |             |                       |
| `--color`       | enum `auto  | always                                                  | never`      | Terminal color policy |
| `--dry-run`     | bool        | Show planned request without executing                  |             |                       |
| `--readonly`    | bool        | Forbid all write commands                               |             |                       |
| `--policy`      | path/string | Load allowlist/denylist policy                          |             |                       |
| `--confirm`     | bool        | Required for destructive writes in non-interactive mode |             |                       |
| `--verbose`     | bool        | Add diagnostics to stderr                               |             |                       |
| `--api-version` | string      | Override Graph API version                              |             |                       |
| `--timeout`     | duration    | Request timeout                                         |             |                       |
| `--request-id`  | string      | User-supplied correlation ID                            |             |                       |

---

## Exact Command Spec

### `fb auth credentials import`

| Item        | Spec                                        |
| ----------- | ------------------------------------------- |
| Purpose     | Import Meta app credentials                 |
| Input       | app ID, app secret, redirect URI, app label |
| Writes      | local config + secret store                 |
| Output      | credential profile summary                  |
| JSON schema | `AuthCredentialProfile`                     |

### `fb auth login`

| Item                  | Spec                                                                                        |
| --------------------- | ------------------------------------------------------------------------------------------- |
| Purpose               | Authenticate a user via browser-based login                                                 |
| Behavior              | Opens Facebook Login, acquires user token, resolves accessible Pages, stores token securely |
| Permissions requested | minimum set based on selected service bundle                                                |
| Output                | account summary + scopes + accessible Pages                                                 |
| Failure modes         | app misconfig, redirect mismatch, insufficient permissions                                  |

### `fb auth login --remote`

| Item     | Spec                                                                                                                |
| -------- | ------------------------------------------------------------------------------------------------------------------- |
| Purpose  | Remote/headless authorization path similar to CLI tools that separate local browser approval from machine execution |
| Behavior | Prints step instructions and code/URL for completion on another machine                                             |
| Output   | replay/import instructions + final token status                                                                     |

### `fb auth page list`

| Item          | Spec                                                                                                                                |
| ------------- | ----------------------------------------------------------------------------------------------------------------------------------- |
| Purpose       | List Pages current account can manage                                                                                               |
| Source        | Meta Page-management / accounts resolution flow. Page access depends on user permissions and Page tasks. ([Facebook Developers][1]) |
| Output fields | `id`, `name`, `category`, `tasks`, `token_status`                                                                                   |

### `fb posts create`

| Item           | Spec                                                                                                                                                     |
| -------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Purpose        | Create a new Page post                                                                                                                                   |
| Required flags | `--message` or supported media/link inputs                                                                                                               |
| Permissions    | Page access token with write permission; Meta documents `pages_manage_posts` among the required permissions for Page posting. ([Facebook Developers][2]) |
| Output         | created post summary                                                                                                                                     |
| Dry-run        | prints normalized request body and target endpoint                                                                                                       |

### `fb posts schedule`

| Item              | Spec                                                                                              |
| ----------------- | ------------------------------------------------------------------------------------------------- |
| Purpose           | Create a scheduled Page post                                                                      |
| Required flags    | `--message`, `--publish-at`                                                                       |
| Source capability | Meta documents scheduled posts and scheduling-related feed references. ([Facebook Developers][8]) |
| Output            | scheduled post object with publish time                                                           |

### `fb posts list`

| Item              | Spec                                                                      |
| ----------------- | ------------------------------------------------------------------------- |
| Purpose           | List recent Page posts                                                    |
| Source capability | Page feed and Page published posts references. ([Facebook Developers][7]) |
| Filters           | `--limit`, `--since`, `--until`, `--published-only`                       |

### `fb posts update`

| Item        | Spec                                                        |
| ----------- | ----------------------------------------------------------- |
| Purpose     | Update editable Page post fields                            |
| Permissions | same Page write scope family                                |
| Safety      | requires explicit write allowance when running under policy |

### `fb posts delete`

| Item    | Spec                                              |
| ------- | ------------------------------------------------- |
| Purpose | Delete a Page post                                |
| Safety  | interactive confirmation or `--confirm` mandatory |
| Output  | deletion receipt object                           |

### `fb comments list`

| Item              | Spec                                                                                                                                 |
| ----------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| Purpose           | List comments for a Page post                                                                                                        |
| Source capability | Page post references support reading Page-post data and related engagement under appropriate permissions. ([Facebook Developers][9]) |
| Filters           | `--limit`, `--cursor`, `--reverse`                                                                                                   |

### `fb media photo upload`

| Item              | Spec                                                             |
| ----------------- | ---------------------------------------------------------------- |
| Purpose           | Upload a Page photo, optionally unpublished for later attachment |
| Source capability | Meta documents Page photos edge. ([Facebook Developers][10])     |
| Output            | uploaded media ID + attachable status                            |

### `fb media video upload`

| Item              | Spec                                                                                       |
| ----------------- | ------------------------------------------------------------------------------------------ |
| Purpose           | Upload a Page video                                                                        |
| Source capability | Meta documents Page videos edge and required page permissions. ([Facebook Developers][11]) |
| Output            | video media object + processing state                                                      |

### `fb raw get|post|delete`

| Item    | Spec                                          |
| ------- | --------------------------------------------- |
| Purpose | Escape hatch for unsupported endpoints        |
| Safety  | disabled by default under strict agent policy |
| Output  | raw JSON envelope                             |

---

## Permission Matrix

| Command family                        | Minimum permissions / token expectations                                                           | Source                                                                                    |
| ------------------------------------- | -------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| `auth page list`                      | User token / Page access context able to access managed Pages                                      | Meta manage-pages docs and Page reference. ([Facebook Developers][1])                     |
| `pages list/get/feed`                 | Page access context + read permissions such as `pages_read_engagement` depending on endpoint       | Meta Pages API and references. ([Facebook Developers][2])                                 |
| `posts create/update/delete/schedule` | Page access token with `pages_manage_posts`; read operations may also need `pages_read_engagement` | Meta Posts/Page Post refs and Pages API posts guide. ([Facebook Developers][2])           |
| `comments list/reply/hide/delete`     | Engagement-management/read permissions, depending on operation                                     | Meta manage-pages docs mention engagement-related permissions. ([Facebook Developers][1]) |
| `media photo upload`                  | Page posting/manage permission family                                                              | Page photos docs. ([Facebook Developers][10])                                             |
| `media video upload`                  | Page posting/manage permission family and Page access token                                        | Page videos docs. ([Facebook Developers][11])                                             |

---

## Auth Flows

| Flow                 | When used                        | Steps                                                                                        |
| -------------------- | -------------------------------- | -------------------------------------------------------------------------------------------- |
| Browser OAuth login  | Standard human/operator setup    | import credentials → launch login → grant permissions → exchange/store token → resolve Pages |
| Remote login         | Headless server or SSH session   | generate remote instructions → approve on browser machine → paste/import result              |
| Token import         | Existing operational environment | import pre-issued token metadata + inspect                                                   |
| Multi-account switch | Agencies / multiple businesses   | choose account alias → choose Page alias                                                     |

```mermaid
sequenceDiagram
    participant U as User
    participant FB as fbcli
    participant O as Meta OAuth
    participant K as Keyring
    participant G as Graph API

    U->>FB: fb auth login
    FB->>O: start login flow
    O-->>U: browser consent
    U-->>O: approve
    O-->>FB: auth code / token
    FB->>K: store token securely
    FB->>G: resolve accessible Pages
    G-->>FB: pages + tasks
    FB-->>U: account summary
```

---

## Output Contracts

### stdout

| Mode               | Rule                                                                       |
| ------------------ | -------------------------------------------------------------------------- |
| `--output=json`    | stdout contains only machine-readable JSON                                 |
| `--output=text`    | stdout contains compact, parseable text/table output                       |
| Error in JSON mode | stdout may emit structured JSON error envelope if command contract says so |

### stderr

| Content                   | Rule        |
| ------------------------- | ----------- |
| progress                  | allowed     |
| hints / warnings          | allowed     |
| human diagnostics         | allowed     |
| structured parseable data | not allowed |

This stdout/stderr split follows the same parseability direction documented in `gogcli`. ([GitHub][6])

---

## JSON Schemas

### `Post`

| Field                    | Type                  |
| ------------------------ | --------------------- |
| `id`                     | string                |
| `page_id`                | string                |
| `message`                | string | null         |
| `created_time`           | RFC3339 string        |
| `updated_time`           | RFC3339 string | null |
| `scheduled_publish_time` | RFC3339 string | null |
| `published`              | boolean               |
| `permalink_url`          | string | null         |
| `status_type`            | string | null         |
| `attachments`            | array                 |
| `metrics`                | object | null         |

### `Page`

| Field                 | Type            |
| --------------------- | --------------- |
| `id`                  | string          |
| `name`                | string          |
| `category`            | string | null   |
| `tasks`               | array of string |
| `access_token_status` | string          |
| `selected`            | boolean         |

### `Comment`

| Field          | Type           |
| -------------- | -------------- |
| `id`           | string         |
| `post_id`      | string         |
| `from`         | object         |
| `message`      | string         |
| `created_time` | RFC3339 string |
| `like_count`   | integer | null |
| `hidden`       | boolean | null |

### `ErrorEnvelope`

| Field              | Type                    |
| ------------------ | ----------------------- |
| `error.code`       | integer | string        |
| `error.subcode`    | integer | string | null |
| `error.type`       | string | null           |
| `error.message`    | string                  |
| `error.retryable`  | boolean                 |
| `error.request_id` | string | null           |
| `error.docs_hint`  | string | null           |

---

## Policy Model

### Policy file example shape

```yaml
version: 1
mode: restrictive
allow:
  - auth:list
  - auth:status
  - auth:page:list
  - pages:list
  - pages:get
  - posts:list
  - posts:get
deny:
  - raw:*
  - posts:delete
  - comments:delete
require_confirm:
  - posts:create
  - posts:update
  - posts:delete
readonly: true
```

### Policy Rules

| Rule                         | Effect                                              |
| ---------------------------- | --------------------------------------------------- |
| `readonly=true`              | Blocks all write commands regardless of token scope |
| `deny` beats `allow`         | Safer default                                       |
| `require_confirm`            | Requires `--confirm` in non-interactive runs        |
| `raw:*` denied by default    | Prevents unreviewed API surface expansion           |
| policy validation on startup | Fails fast before command execution                 |

---

## Safety Model for AI Use

| Risk                                           | Mitigation                                                          |
| ---------------------------------------------- | ------------------------------------------------------------------- |
| Agent publishes unwanted content               | `--dry-run`, `readonly`, `require_confirm`, allowlist               |
| Agent deletes content                          | hard confirmation gate + explicit policy permit                     |
| Agent exfiltrates secrets                      | secrets only in OS keyring; CLI never prints raw secrets by default |
| Agent wanders into unsupported Graph endpoints | `raw` commands disabled by default                                  |
| Ambiguous account/page context                 | required explicit `--account`/`--page` or validated defaults        |
| Permission mismatch causes silent failure      | preflight scope/task checks before write calls                      |

---

## Error Taxonomy

| Class             | Meaning                                                       | Retry              |
| ----------------- | ------------------------------------------------------------- | ------------------ |
| `AuthError`       | invalid/expired token, login/session failure                  | maybe              |
| `PermissionError` | missing Meta permission or Page task                          | no until corrected |
| `ValidationError` | invalid flags, malformed schedule, unsupported attachment mix | no                 |
| `ConflictError`   | post already published/deleted or state mismatch              | maybe              |
| `RateLimitError`  | throttling                                                    | yes with backoff   |
| `TransportError`  | timeout/network                                               | yes                |
| `ApiChangeError`  | Meta response shape/version incompatibility                   | no until upgrade   |

---

## Request Lifecycle

```mermaid
flowchart LR
    A[Parse command] --> B[Load config]
    B --> C[Load policy]
    C --> D[Resolve account/page]
    D --> E[Preflight scope/task check]
    E --> F{Dry run?}
    F -- Yes --> G[Render planned request]
    F -- No --> H[Execute Meta API call]
    H --> I[Normalize response/error]
    I --> J[Render output]
```

---

## Caching and State

| State                          | Store           | TTL                      |
| ------------------------------ | --------------- | ------------------------ |
| Selected account/page          | local config    | persistent               |
| Page list cache                | local cache     | short-lived              |
| schema versions                | local files     | versioned with binary    |
| API response ETag/cursor cache | local cache     | request-dependent        |
| secrets                        | OS keyring only | persistent until removed |

---

## Packaging / Distribution

| Item            | Plan                                                    |
| --------------- | ------------------------------------------------------- |
| Binary          | static Go binary                                        |
| Platforms       | Linux, macOS, Windows                                   |
| Install methods | GitHub Releases, Homebrew, Scoop, apt/yum package later |
| Config path     | XDG on Linux, platform-native elsewhere                 |
| Secrets         | OS-native keyring backends                              |

---

## V1 / V2 / V3

| Version | Scope                                                                                                        |
| ------- | ------------------------------------------------------------------------------------------------------------ |
| V1      | auth, page list/select, post create/list/get/update/delete, schedule, JSON output, dry-run, readonly, policy |
| V2      | comments moderation, media upload, permalink helpers, richer diagnostics, schema export                      |
| V3      | insights/reporting, MCP wrapper, advanced templates, queue/batch posting                                     |

---

## Non-Goals

| Non-goal                               | Reason                                                                                                                                      |
| -------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| Personal timeline autoposting          | Not a strong official API target; personal sharing is dialog-oriented rather than clean server-side publishing. ([Facebook Developers][12]) |
| Consumer browser automation / scraping | brittle, policy risk, poor fit for an agent-safe CLI                                                                                        |
| Group-post automation as flagship      | unstable and permissions-fragile target                                                                                                     |
| Hidden background daemon in V1         | simpler trust model with explicit command execution                                                                                         |

---

## Example UX

### Human

```bash
fb auth credentials import meta-app.json
fb auth login --account mybiz
fb auth page list --account mybiz
fb auth page use 123456789 --account mybiz
fb posts create --message "Hello from fbcli" --json
fb posts schedule --message "Tomorrow" --publish-at 2026-03-26T09:00:00+07:00 --json
fb posts list --limit 10 --json
```

### AI-safe

```bash
fb posts create \
  --account mybiz \
  --page 123456789 \
  --message "Draft candidate" \
  --dry-run \
  --readonly=false \
  --policy ./policy.yaml \
  --output=json
```

---

## Recommended Implementation Order

| Order | Deliverable                                              |
| ----- | -------------------------------------------------------- |
| 1     | root CLI, config, keyring adapter, output renderer       |
| 2     | auth credentials import + login + account/page selection |
| 3     | Page list/get/feed read path                             |
| 4     | post create/list/get/update/delete                       |
| 5     | schedule flow                                            |
| 6     | policy engine + dry-run + readonly                       |
| 7     | media upload                                             |
| 8     | comments moderation                                      |
| 9     | raw mode + schema export                                 |
| 10    | MCP adapter                                              |

---

## Build Decisions

| Decision       | Choice                               |
| -------------- | ------------------------------------ |
| Language       | Go                                   |
| CLI framework  | Cobra                                |
| HTTP layer     | `net/http` + small wrapper           |
| Secret storage | OS keyring                           |
| Output default | text for humans, JSON for automation |
| Config format  | YAML or TOML                         |
| Policy format  | YAML                                 |
| Logging        | stderr only                          |
| Telemetry      | off by default                       |

---

## Minimal Permission Bundles

| Bundle          | Includes                            | For                        |
| --------------- | ----------------------------------- | -------------------------- |
| `read-basic`    | read/list Page metadata and posts   | analysts, readonly agents  |
| `publish`       | create/update/schedule/delete posts | trusted operators          |
| `moderate`      | comments/replies/hide/delete        | support/community managers |
| `full-page-ops` | publish + moderate + insights       | admin workflows            |

These bundles should map to Meta’s actual permissions at login time, especially `pages_manage_posts`, `pages_read_engagement`, and engagement-management-related scopes documented in the Pages API docs. ([Facebook Developers][2])

---

## Success Criteria

| Metric                                                   | Target  |
| -------------------------------------------------------- | ------- |
| Every read command supports JSON                         | 100%    |
| Every write command supports dry-run                     | 100%    |
| Every destructive command requires explicit confirmation | 100%    |
| Secrets printed in normal output                         | 0 cases |
| Agent policy bypasses without explicit operator choice   | 0 cases |
| Unsupported personal-profile posting claims              | 0 cases |

## Concise explanation of the work

| Item                | Notes                                                                                                                                            |
| ------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| `gogcli` basis used | unified subcommands, JSON/text output split, keyring-backed auth, multi-account model, least-privilege/allowlist direction. ([GitHub][5])        |
| Meta basis used     | official Pages API / Graph API docs for Page management, feed/posts, scheduled posts, photos/videos, and permissions. ([Facebook Developers][1]) |

[1]: https://developers.facebook.com/docs/pages-api/manage-pages/?utm_source=chatgpt.com "Manage a Page - Facebook Pages API - Meta for Developers"
[2]: https://developers.facebook.com/docs/pages-api/posts/?utm_source=chatgpt.com "Posts - Facebook Pages API - Meta for Developers"
[3]: https://developers.facebook.com/docs/graph-api/reference/post/?utm_source=chatgpt.com "Graph API Reference v25.0: Post - Meta for Developers"
[4]: https://developers.facebook.com/community/threads/783042020404606/?utm_source=chatgpt.com "Unable to post message on group - Meta for Developers"
[5]: https://github.com/steipete/gogcli/blob/main/README.md?utm_source=chatgpt.com "gogcli/README.md at main · steipete/gogcli"
[6]: https://github.com/steipete/gogcli/blob/main/CHANGELOG.md?utm_source=chatgpt.com "CHANGELOG.md - steipete/gogcli"
[7]: https://developers.facebook.com/docs/graph-api/reference/page/feed/?utm_source=chatgpt.com "Feed - Meta for Developers - Facebook"
[8]: https://developers.facebook.com/docs/graph-api/reference/page/scheduled_posts/?utm_source=chatgpt.com "Open Graph Page Scheduled Posts - Meta for Developers"
[9]: https://developers.facebook.com/docs/graph-api/reference/page-post/?utm_source=chatgpt.com "Page Post - Meta for Developers - Facebook"
[10]: https://developers.facebook.com/docs/graph-api/reference/page/photos/?utm_source=chatgpt.com "Graph API Reference v25.0: Page Photos"
[11]: https://developers.facebook.com/docs/graph-api/reference/page/videos/?utm_source=chatgpt.com "Graph API Reference v25.0: Page Videos"
[12]: https://developers.facebook.com/docs/graph-api/changelog/archive/migrations/?utm_source=chatgpt.com "Migrations - Meta for Developers - Facebook"

---------------------------------------

# First evaluation

You still need at least these 4 things:

| Missing piece                                     | Why it is still needed                                       |
| ------------------------------------------------- | ------------------------------------------------------------ |
| **Meta API permission matrix + auth flow detail** | Facebook/Meta is the hard part, not Go syntax                |
| **Data model + JSON schema contracts**            | Needed for stable agent/tool integration                     |
| **Testing strategy**                              | CLI + auth + API + dry-run/policy behavior must be verified  |
| **Execution roadmap / repo structure**            | Architecture alone does not tell you how to build it cleanly |

| Sufficient set          | Status          |
| ----------------------- | --------------- |
| C4-style architecture   | Needed          |
| Exact CLI spec          | Needed          |
| Go guidance             | Needed          |
| Auth/permissions design | **Also needed** |
| Response schemas        | **Also needed** |
| Test plan               | **Also needed** |
| Implementation phases   | **Also needed** |

| Your interpretation                                                                                                                                      | True / False    | Meaning                                                                                                                                                             |
| -------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **“Needed” = we already have it, or it is already mostly covered by the C4 + CLI spec**                                                                  | **Partly true** | We already have the **architecture skeleton** and **CLI surface**, but not the detailed operational design for auth, schemas, tests, and implementation sequencing. |
| **“Also needed” = it has not been fully designed yet, or we have not yet collected the exact external inputs/docs/config needed to implement it safely** | **True**        | Those were the missing pieces.                                                                                                                                      |

## 1) What was already covered vs not yet covered

| Area                                  | Status before this message | What exists already                 | What was missing                                       |
| ------------------------------------- | -------------------------- | ----------------------------------- | ------------------------------------------------------ |
| C4 architecture                       | **Covered**                | system/container/component view     | lower-level operational detail                         |
| Exact CLI spec                        | **Covered**                | command tree, flags, command intent | concrete payload schemas and permission mapping        |
| Go choice                             | **Covered**                | rationale for using Go              | repo bootstrap and implementation sequence             |
| Auth/permissions design               | **Missing**                | only high-level mention             | exact token flow, permission bundles, preflight checks |
| Response schemas                      | **Missing**                | field examples only                 | stable versioned contracts                             |
| Test plan                             | **Missing**                | none                                | full verification matrix                               |
| “How to obtain external requirements” | **Missing**                | none                                | exact checklist for Meta app setup and docs gathering  |

---

## 2) Missing piece #1 — Auth / permissions design

### 2.1 Exact auth model for `fbcli`

| Layer                   | Design                                                                 |
| ----------------------- | ---------------------------------------------------------------------- |
| App identity            | One Meta App per environment: `fbcli-dev`, `fbcli-prod`                |
| Human auth              | Browser OAuth login first                                              |
| Headless/server auth    | Token import path                                                      |
| Primary operating token | **Page access token**, not just user token                             |
| Saved contexts          | `account` + `page` alias model                                         |
| Secret storage          | OS keyring by default; file fallback only if explicitly enabled        |
| Safety rule             | Every write command must verify Page context + scopes before execution |

### 2.2 Token model

| Token type        | Use in `fbcli`                       | Stored?                 |
| ----------------- | ------------------------------------ | ----------------------- |
| App credentials   | App bootstrap only                   | yes, secret store       |
| User access token | intermediate login / Page resolution | yes, secret store       |
| Page access token | actual Page read/write operations    | yes, secret store       |
| Exported token    | CI/server/manual import              | optional, explicit only |

### 2.3 Permission bundles

This part is **designed here**. The external Meta docs confirm that Page access tokens come from a user access token flow, and that Page posting/read operations are tied to Page-related permissions such as Page management/posting/engagement scopes. ([Facebook Developers][1])

| Bundle           | Commands unlocked                                    | Intended user            |
| ---------------- | ---------------------------------------------------- | ------------------------ |
| `read-basic`     | `pages list`, `pages get`, `posts list`, `posts get` | analyst / readonly agent |
| `publish-basic`  | `posts create`, `posts update`, `posts schedule`     | operator                 |
| `moderate-basic` | `comments list`, `comments reply`, `comments hide`   | community manager        |
| `destructive`    | `posts delete`, `comments delete`                    | trusted admin only       |
| `raw-access`     | `raw get/post/delete`                                | developer only           |

### 2.4 Auth preflight rules

| Check                              | When                                  |
| ---------------------------------- | ------------------------------------- |
| Token exists                       | every command except `auth *`         |
| Token not expired                  | every API command                     |
| Page selected                      | every Page/post/comment/media command |
| Required permission bundle present | before dispatch                       |
| Policy allows command              | before dispatch                       |
| `--confirm` required               | destructive writes                    |

### 2.5 Auth command contract

| Command                      | Result                                          |
| ---------------------------- | ----------------------------------------------- |
| `fb auth credentials import` | save app profile                                |
| `fb auth login`              | obtain user token, resolve Pages, store account |
| `fb auth token import`       | load existing token into account alias          |
| `fb auth page list`          | list manageable Pages                           |
| `fb auth page use <page>`    | save default Page alias                         |
| `fb auth status`             | show account, page, scopes, expiry              |
| `fb auth doctor`             | run diagnostics                                 |

---

## 3) Missing piece #2 — Stable JSON schema contracts

This part is **designed here**.

### 3.1 Versioning rule

| Rule                     | Design                                        |
| ------------------------ | --------------------------------------------- |
| Top-level schema version | every JSON response includes `schema_version` |
| Backward compatibility   | additive fields only in minor versions        |
| Breaking change          | major schema version bump                     |
| Human text mode          | never treated as stable contract              |
| JSON mode                | stable contract                               |

### 3.2 Top-level envelope

```json
{
  "schema_version": "1.0",
  "ok": true,
  "data": {},
  "meta": {
    "request_id": "req_123",
    "account": "mybiz",
    "page_id": "123456789"
  }
}
```

### 3.3 Core schemas

#### `Page`

```json
{
  "id": "123456789",
  "name": "My Page",
  "category": "Business",
  "tasks": ["CREATE_CONTENT", "MODERATE"],
  "selected": true
}
```

#### `Post`

```json
{
  "id": "123_456",
  "page_id": "123",
  "message": "hello",
  "published": true,
  "scheduled_publish_time": null,
  "created_time": "2026-04-02T09:00:00Z",
  "permalink_url": null
}
```

#### `Comment`

```json
{
  "id": "c_1",
  "post_id": "123_456",
  "message": "nice",
  "created_time": "2026-04-02T09:10:00Z",
  "hidden": false
}
```

#### `AuthStatus`

```json
{
  "account": "mybiz",
  "page_id": "123456789",
  "token_type": "page",
  "expires_at": "2026-05-01T00:00:00Z",
  "bundles": ["read-basic", "publish-basic"]
}
```

#### `ErrorEnvelope`

```json
{
  "schema_version": "1.0",
  "ok": false,
  "error": {
    "code": "permission_denied",
    "message": "missing publish-basic bundle",
    "retryable": false
  },
  "meta": {
    "request_id": "req_123"
  }
}
```

### 3.4 Commands → schema map

| Command group    | Output schema   |
| ---------------- | --------------- |
| `auth status`    | `AuthStatus`    |
| `auth page list` | `Page[]`        |
| `posts get`      | `Post`          |
| `posts list`     | `Post[]`        |
| `comments list`  | `Comment[]`     |
| all failures     | `ErrorEnvelope` |

---

## 4) Missing piece #3 — Test strategy

This part is **designed here**.

### 4.1 Test layers

| Layer              | What it verifies                                                |
| ------------------ | --------------------------------------------------------------- |
| Unit tests         | flag parsing, policy checks, schema rendering, request builders |
| Integration tests  | auth storage, config resolution, HTTP client behavior           |
| Contract tests     | JSON schema stability                                           |
| E2E mock tests     | CLI → API → output flow using mocked Meta responses             |
| Manual smoke tests | real Meta sandbox/Page validation                               |
| Release tests      | install/run on Linux/macOS/Windows                              |

### 4.2 Minimum test matrix

| Area          | Must test                                                    |
| ------------- | ------------------------------------------------------------ |
| Auth          | login success, token import, token missing, token expired    |
| Policy        | readonly block, allowlist deny, require confirm              |
| Posts         | create/list/get/update/delete/schedule                       |
| Comments      | list/reply/hide/delete                                       |
| Media         | upload photo/video                                           |
| Output        | JSON exactness, stderr/stdout split                          |
| Errors        | permission denied, rate limit, network failure, invalid page |
| Multi-account | account switching, default page switching                    |

### 4.3 Golden-output tests

| Why                                      | Design                                         |
| ---------------------------------------- | ---------------------------------------------- |
| CLI tools regress easily in output       | store expected JSON outputs as golden fixtures |
| Agent use depends on stable parseability | compare exact JSON envelopes                   |
| Human mode still matters                 | snapshot selected text outputs too             |

### 4.4 Release gates

| Gate                          | Required before release |
| ----------------------------- | ----------------------- |
| unit tests pass               | yes                     |
| integration tests pass        | yes                     |
| schema contract tests pass    | yes                     |
| lint + `go vet` pass          | yes                     |
| one real Page smoke test pass | yes                     |

---

## 5) Missing piece #4 — Execution roadmap / repo bootstrap

This part is **designed here**.

### 5.1 Repo structure

```text
fbcli/
├── cmd/fb/
├── internal/
│   ├── auth/
│   ├── cli/
│   ├── config/
│   ├── keyring/
│   ├── meta/
│   ├── output/
│   ├── policy/
│   └── testing/
├── schemas/
├── testdata/
├── docs/
├── examples/
└── .goreleaser.yaml
```

### 5.2 Build order

| Step | Deliverable                           |
| ---- | ------------------------------------- |
| 1    | root CLI, config loader, global flags |
| 2    | keyring + account/page storage        |
| 3    | auth import/status/doctor             |
| 4    | Page list/select                      |
| 5    | post list/get/create                  |
| 6    | post update/delete/schedule           |
| 7    | comments/media                        |
| 8    | policy engine                         |
| 9    | contract tests + golden tests         |
| 10   | packaging and releases                |

### 5.3 First milestone

| Scope | Included                                                                                                                    |
| ----- | --------------------------------------------------------------------------------------------------------------------------- |
| M1    | `auth token import`, `auth status`, `auth page list`, `auth page use`, `posts list`, `posts get`, `posts create`, JSON mode |

---

## 6) What has to be **obtained** externally, and how to obtain it

These are not design problems; they are acquisition/setup tasks.

### 6.1 Meta-side checklist

| Item to obtain            | How to obtain it                                                                                                                                                                                                                    |
| ------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Meta developer account    | Create/login at Meta for Developers                                                                                                                                                                                                 |
| Meta app                  | Create a new app in Meta developer console; Meta’s app-creation docs describe this flow. ([Facebook Developers][2])                                                                                                                 |
| Facebook Login capability | Add Facebook Login to the app; Meta documents login flows and manual login implementation. ([Facebook Developers][3])                                                                                                               |
| App credentials           | Copy app ID / app secret from the Meta app dashboard                                                                                                                                                                                |
| Redirect URI              | Register your local callback URI in app settings                                                                                                                                                                                    |
| User access token         | Run login flow; Meta docs explain token flow and token types. ([Facebook Developers][1])                                                                                                                                            |
| Page access token         | Derive from user token through the documented Page token flow. ([Facebook Developers][1])                                                                                                                                           |
| Page permissions          | Request only the Page scopes needed for your command bundles; Meta’s app setup and Pages docs reference Page-related permissions for managing posts and engagement. ([Facebook Developers][2])                                      |
| Real test Page            | Create or use a Page you control for smoke tests                                                                                                                                                                                    |
| Review requirements       | Check whether your intended permissions/actions require app review before external use; Meta’s docs and app configuration flows indicate permissions are tied to app configuration and approval context. ([Facebook Developers][3]) |

### 6.2 Exact “obtain it” workflow

| Order | Action                                                 |
| ----- | ------------------------------------------------------ |
| 1     | Create Meta app                                        |
| 2     | Enable Facebook Login                                  |
| 3     | Register redirect URI                                  |
| 4     | Save app ID + secret into `fb auth credentials import` |
| 5     | Perform browser login                                  |
| 6     | Inspect user token                                     |
| 7     | Resolve accessible Pages                               |
| 8     | Select default Page                                    |
| 9     | Run `posts list` smoke test                            |
| 10    | Run `posts create --dry-run`                           |
| 11    | Run real `posts create` on test Page                   |
| 12    | Capture exact required permissions into docs           |

---

## 7) What you already have now vs what you still need from Meta

| Category                 | Already designed here | Still must be obtained from outside          |
| ------------------------ | --------------------- | -------------------------------------------- |
| architecture             | yes                   | no                                           |
| CLI command surface      | yes                   | no                                           |
| auth model               | yes                   | real app credentials + real tokens           |
| permission bundle design | yes                   | actual approved permissions in your Meta app |
| schemas                  | yes                   | no                                           |
| test plan                | yes                   | real sandbox/Page for smoke testing          |
| repo structure           | yes                   | no                                           |
| release process          | yes                   | signing/distribution credentials if desired  |

---

## 8) Practical sufficiency check

| Item                           | Status now                                                 |
| ------------------------------ | ---------------------------------------------------------- |
| C4 architecture                | done                                                       |
| exact CLI spec                 | done                                                       |
| Go choice and direction        | done                                                       |
| auth/permissions design        | done                                                       |
| response schemas               | done                                                       |
| test strategy                  | done                                                       |
| implementation roadmap         | done                                                       |
| external acquisition checklist | done                                                       |
| actual Meta app/tokens/Page    | **still needs to be obtained by you in the real platform** |

## 9) Direct answer to your interpretation

| Statement                                                                                | Result         |
| ---------------------------------------------------------------------------------------- | -------------- |
| “Needed” mostly meant the skeleton existed but details were still missing                | **True**       |
| “Also needed” meant those details had not yet been fully designed or collected           | **True**       |
| “So now you should design the missing parts and tell me how to obtain the external ones” | **Done above** |

If you want the next step, I’ll turn this into a **real repository blueprint**: `go.mod`, folder tree, package responsibilities, and the first 10 files to create.

[1]: https://developers.facebook.com/documentation/facebook-login/guides/access-tokens?utm_source=chatgpt.com "Access Tokens for Meta Technologies - Meta for Developers"
[2]: https://developers.facebook.com/docs/development/create-an-app/?utm_source=chatgpt.com "Create an App with Meta - Meta for Developers - Facebook"
[3]: https://developers.facebook.com/documentation/facebook-login?utm_source=chatgpt.com "Facebook Login - Meta for Developers"


---------------------------------------

# Initial setup

## Repository blueprint

```text
fbcli/
├── cmd/
│   └── fb/
│       └── main.go
├── internal/
│   ├── app/
│   │   └── app.go
│   ├── auth/
│   │   ├── manager.go
│   │   ├── doctor.go
│   │   ├── models.go
│   │   └── scopes.go
│   ├── cli/
│   │   ├── root.go
│   │   ├── auth.go
│   │   ├── pages.go
│   │   ├── posts.go
│   │   ├── comments.go
│   │   ├── media.go
│   │   ├── raw.go
│   │   └── schema.go
│   ├── config/
│   │   ├── config.go
│   │   ├── paths.go
│   │   └── profiles.go
│   ├── keyring/
│   │   └── store.go
│   ├── meta/
│   │   ├── client.go
│   │   ├── pages.go
│   │   ├── posts.go
│   │   ├── comments.go
│   │   ├── media.go
│   │   ├── errors.go
│   │   └── transport.go
│   ├── output/
│   │   ├── envelope.go
│   │   ├── json.go
│   │   ├── text.go
│   │   └── errors.go
│   ├── policy/
│   │   ├── policy.go
│   │   ├── evaluator.go
│   │   └── builtin.go
│   ├── schema/
│   │   └── export.go
│   └── version/
│       └── version.go
├── schemas/
│   ├── auth_status.schema.json
│   ├── page.schema.json
│   ├── post.schema.json
│   ├── comment.schema.json
│   └── error_envelope.schema.json
├── testdata/
│   ├── golden/
│   ├── fixtures/
│   └── mock_api/
├── docs/
│   ├── permissions.md
│   ├── policy.md
│   ├── auth.md
│   └── commands.md
├── examples/
│   ├── policy.readonly.yaml
│   └── policy.publisher.yaml
├── .goreleaser.yaml
├── go.mod
├── go.sum
├── Makefile
├── README.md
└── LICENSE
```

## First 10 files to create

| Order | File                          | Purpose                     |
| ----- | ----------------------------- | --------------------------- |
| 1     | `go.mod`                      | module + dependencies       |
| 2     | `cmd/fb/main.go`              | binary entrypoint           |
| 3     | `internal/cli/root.go`        | root command + global flags |
| 4     | `internal/app/app.go`         | app wiring                  |
| 5     | `internal/config/config.go`   | load/save config            |
| 6     | `internal/output/envelope.go` | stable JSON envelope        |
| 7     | `internal/output/json.go`     | JSON renderer               |
| 8     | `internal/meta/client.go`     | base API client             |
| 9     | `internal/auth/models.go`     | auth/account/page models    |
| 10    | `internal/cli/auth.go`        | first usable command group  |

## `go.mod`

```go
module github.com/yourname/fbcli

go 1.24

require (
	github.com/99designs/keyring v1.2.2
	github.com/spf13/cobra v1.9.1
	github.com/spf13/viper v1.20.1
)
```

## `cmd/fb/main.go`

```go
package main

import (
	"os"

	"github.com/yourname/fbcli/internal/app"
)

func main() {
	if err := app.New().Execute(); err != nil {
		os.Exit(1)
	}
}
```

## `internal/app/app.go`

```go
package app

import "github.com/yourname/fbcli/internal/cli"

type App struct{}

func New() *App {
	return &App{}
}

func (a *App) Execute() error {
	return cli.NewRootCmd().Execute()
}
```

## `internal/cli/root.go`

```go
package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
)

type GlobalOptions struct {
	Account    string
	Page       string
	Output     string
	JSON       bool
	DryRun     bool
	ReadOnly   bool
	PolicyPath string
	Confirm    bool
	Timeout    time.Duration
	Verbose    bool
}

func NewRootCmd() *cobra.Command {
	opts := &GlobalOptions{}

	cmd := &cobra.Command{
		Use:   "fb",
		Short: "Agent-safe Facebook Pages CLI",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if opts.JSON {
				opts.Output = "json"
			}
			if opts.Output != "json" && opts.Output != "text" {
				return fmt.Errorf("invalid --output: %s", opts.Output)
			}
			return nil
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	cmd.PersistentFlags().StringVar(&opts.Account, "account", "", "Account alias")
	cmd.PersistentFlags().StringVar(&opts.Page, "page", "", "Page ID or alias")
	cmd.PersistentFlags().StringVar(&opts.Output, "output", "text", "Output mode: text|json")
	cmd.PersistentFlags().BoolVar(&opts.JSON, "json", false, "Shortcut for --output=json")
	cmd.PersistentFlags().BoolVar(&opts.DryRun, "dry-run", false, "Show planned request without executing")
	cmd.PersistentFlags().BoolVar(&opts.ReadOnly, "readonly", false, "Block write commands")
	cmd.PersistentFlags().StringVar(&opts.PolicyPath, "policy", "", "Path to policy file")
	cmd.PersistentFlags().BoolVar(&opts.Confirm, "confirm", false, "Confirm destructive operation")
	cmd.PersistentFlags().DurationVar(&opts.Timeout, "timeout", 30*time.Second, "Request timeout")
	cmd.PersistentFlags().BoolVar(&opts.Verbose, "verbose", false, "Verbose diagnostics on stderr")

	cmd.AddCommand(NewAuthCmd(opts))
	cmd.AddCommand(NewSchemaCmd(opts))

	return cmd
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
```

## `internal/cli/auth.go`

```go
package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yourname/fbcli/internal/output"
)

func NewAuthCmd(opts *GlobalOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Authentication and account management",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "status",
		Short: "Show current auth status",
		RunE: func(cmd *cobra.Command, args []string) error {
			data := map[string]any{
				"account":    opts.Account,
				"page_id":    opts.Page,
				"token_type": "unknown",
				"expires_at": nil,
				"bundles":    []string{},
			}
			env := output.Ok("1.0", data, map[string]any{
				"account": opts.Account,
				"page_id": opts.Page,
			})
			if opts.Output == "json" {
				return printJSON(env)
			}
			fmt.Println("auth status")
			fmt.Printf("account: %s\n", opts.Account)
			fmt.Printf("page:    %s\n", opts.Page)
			return nil
		},
	})

	return cmd
}
```

## `internal/cli/schema.go`

```go
package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func NewSchemaCmd(opts *GlobalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "schema",
		Short: "Schema utilities",
	}

	// Expand later:
	// fb schema list
	// fb schema export post
	_ = fmt.Sprintf
}
```

## `internal/config/config.go`

```go
package config

type Config struct {
	DefaultAccount string                    `mapstructure:"default_account" yaml:"default_account"`
	Accounts       map[string]AccountProfile `mapstructure:"accounts" yaml:"accounts"`
}

type AccountProfile struct {
	Label       string `mapstructure:"label" yaml:"label"`
	DefaultPage string `mapstructure:"default_page" yaml:"default_page"`
	AppRef      string `mapstructure:"app_ref" yaml:"app_ref"`
}
```

## `internal/auth/models.go`

```go
package auth

import "time"

type CredentialProfile struct {
	Name        string `json:"name" yaml:"name"`
	AppID       string `json:"app_id" yaml:"app_id"`
	RedirectURI string `json:"redirect_uri" yaml:"redirect_uri"`
}

type TokenInfo struct {
	Account   string    `json:"account"`
	PageID    string    `json:"page_id,omitempty"`
	TokenType string    `json:"token_type"`
	ExpiresAt time.Time `json:"expires_at,omitempty"`
	Bundles   []string  `json:"bundles,omitempty"`
}

type Page struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Category string   `json:"category,omitempty"`
	Tasks    []string `json:"tasks,omitempty"`
	Selected bool     `json:"selected"`
}
```

## `internal/output/envelope.go`

```go
package output

type Envelope struct {
	SchemaVersion string         `json:"schema_version"`
	OK            bool           `json:"ok"`
	Data          any            `json:"data,omitempty"`
	Error         *ErrorPayload  `json:"error,omitempty"`
	Meta          map[string]any `json:"meta,omitempty"`
}

type ErrorPayload struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Retryable bool   `json:"retryable"`
}

func Ok(version string, data any, meta map[string]any) Envelope {
	return Envelope{
		SchemaVersion: version,
		OK:            true,
		Data:          data,
		Meta:          meta,
	}
}

func Fail(version, code, message string, retryable bool, meta map[string]any) Envelope {
	return Envelope{
		SchemaVersion: version,
		OK:            false,
		Error: &ErrorPayload{
			Code:      code,
			Message:   message,
			Retryable: retryable,
		},
		Meta: meta,
	}
}
```

## `internal/output/json.go`

```go
package output

import (
	"encoding/json"
	"io"
)

func WriteJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
```

## `internal/meta/client.go`

```go
package meta

import (
	"context"
	"net/http"
	"time"
)

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	Token      string
}

func New(token string, timeout time.Duration) *Client {
	return &Client{
		BaseURL: "https://graph.facebook.com",
		Token:   token,
		HTTPClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) Ping(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/me", nil)
	if err != nil {
		return err
	}
	q := req.URL.Query()
	q.Set("access_token", c.Token)
	req.URL.RawQuery = q.Encode()

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return &APIError{StatusCode: resp.StatusCode, Message: "meta api returned error"}
	}
	return nil
}
```

## `internal/meta/errors.go`

```go
package meta

import "fmt"

type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("meta api error: status=%d message=%s", e.StatusCode, e.Message)
}
```

## `internal/keyring/store.go`

```go
package keyring

import kr "github.com/99designs/keyring"

type Store struct {
	ring kr.Keyring
}

func New(service string) (*Store, error) {
	ring, err := kr.Open(kr.Config{
		ServiceName: service,
	})
	if err != nil {
		return nil, err
	}
	return &Store{ring: ring}, nil
}

func (s *Store) Set(key, value string) error {
	return s.ring.Set(kr.Item{
		Key:  key,
		Data: []byte(value),
	})
}

func (s *Store) Get(key string) (string, error) {
	item, err := s.ring.Get(key)
	if err != nil {
		return "", err
	}
	return string(item.Data), nil
}
```

## `internal/policy/policy.go`

```go
package policy

type Policy struct {
	Version        int      `yaml:"version"`
	Mode           string   `yaml:"mode"`
	Allow          []string `yaml:"allow"`
	Deny           []string `yaml:"deny"`
	RequireConfirm []string `yaml:"require_confirm"`
	ReadOnly       bool     `yaml:"readonly"`
}
```

## `internal/version/version.go`

```go
package version

var (
	Version = "0.1.0"
	Commit  = "dev"
	Date    = "unknown"
)
```

## `schemas/post.schema.json`

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "title": "Post",
  "type": "object",
  "required": ["id", "page_id", "published", "created_time"],
  "properties": {
    "id": { "type": "string" },
    "page_id": { "type": "string" },
    "message": { "type": ["string", "null"] },
    "published": { "type": "boolean" },
    "scheduled_publish_time": { "type": ["string", "null"], "format": "date-time" },
    "created_time": { "type": "string", "format": "date-time" },
    "permalink_url": { "type": ["string", "null"] }
  },
  "additionalProperties": true
}
```

## `Makefile`

```makefile
APP=fb

.PHONY: build test fmt vet run

build:
	go build -o bin/$(APP) ./cmd/fb

test:
	go test ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

run:
	go run ./cmd/fb
```

## `.goreleaser.yaml`

```yaml
project_name: fbcli

builds:
  - id: fb
    main: ./cmd/fb
    binary: fb
    goos: [linux, darwin, windows]
    goarch: [amd64, arm64]

archives:
  - formats: [tar.gz]
    name_template: "{{ .ProjectName }}_{{ .Version }}_{{ .Os }}_{{ .Arch }}"

checksum:
  name_template: "checksums.txt"
```

## Package responsibilities

| Package            | Responsibility                           |
| ------------------ | ---------------------------------------- |
| `cmd/fb`           | only binary startup                      |
| `internal/app`     | app wiring                               |
| `internal/cli`     | Cobra commands, flags, dispatch          |
| `internal/auth`    | account/page/token models and flows      |
| `internal/config`  | config file loading and profile defaults |
| `internal/keyring` | secret persistence                       |
| `internal/meta`    | Graph API client wrappers                |
| `internal/output`  | JSON/text rendering                      |
| `internal/policy`  | readonly/allowlist/confirm evaluation    |
| `internal/schema`  | schema export utilities                  |
| `internal/version` | version injection                        |

## First milestone implementation order

| Step | Target                           |
| ---- | -------------------------------- |
| 1    | compile binary successfully      |
| 2    | `fb auth status --json` works    |
| 3    | config + keyring bootstrap works |
| 4    | `fb auth token import` added     |
| 5    | `fb auth page list` added        |
| 6    | `fb posts list/get/create` added |
| 7    | policy checks added              |
| 8    | golden JSON tests added          |

## First commands to add next

| Command                     | Why first                     |
| --------------------------- | ----------------------------- |
| `fb auth token import`      | quickest path to real API use |
| `fb auth status`            | visibility/debugging          |
| `fb auth page list`         | validates Page access         |
| `fb auth page use`          | sets defaults                 |
| `fb posts list`             | safest real read op           |
| `fb posts create --dry-run` | first write-path without risk |

## Immediate next patch set

| File                          | Change                                      |
| ----------------------------- | ------------------------------------------- |
| `internal/cli/auth.go`        | add `token import`, `page list`, `page use` |
| `internal/meta/pages.go`      | implement page listing client               |
| `internal/meta/posts.go`      | implement posts list/create                 |
| `internal/config/profiles.go` | save default account/page                   |
| `testdata/golden/`            | add first JSON snapshots                    |

## Notes on “try it now”

| Result               | Status |
| -------------------- | ------ |
| repository blueprint | done   |
| folder tree          | done   |
| first file set       | done   |
| starter code         | done   |
| build order          | done   |

Next best step is to generate the **second patch set**: `fb auth token import`, `fb auth page list`, and `fb posts list` with real HTTP calls.