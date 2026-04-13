# fbcli

A Go-based, JSON-first, agent-safe CLI for managing Facebook Pages via the Meta Graph/Pages API.

Built for both human operators and AI agents. Every command produces structured output, supports dry-run mode, and respects policy guardrails.

## Install

```bash
go build -o bin/fb ./cmd/fb/...
```

Or with the Makefile:

```bash
make build
```

## Quick Start

```bash
# Authenticate with Facebook
fb auth login

# List pages you manage
fb pages list

# Set a default page
fb auth page use <page-id>

# Create a post
fb posts create --message "Hello from fbcli"

# Get JSON output (for scripts and agents)
fb pages list --output=json

# Preview without executing
fb posts create --message "test" --dry-run
```

## Authentication

fbcli stores credentials in your OS keyring (Linux Secret Service, macOS Keychain, Windows Credential Manager). Headless/CI environments fall back to AES-256-GCM encrypted files. No plaintext credentials, ever.

```bash
# Browser-based OAuth flow
fb auth login --app-id <id> --app-secret <secret>

# Remote/headless flow (manual token import)
fb auth login --remote

# Check token status and expiry
fb auth status

# Switch accounts
fb auth status --account work

# Log out
fb auth logout
```

### Environment Variables

```bash
export FB_ACCOUNT=default     # Default account context
export FB_PAGE=123456789      # Default page context
export FB_OUTPUT=json         # Default output format
```

Or configure permanently in `~/.fbcli/config.json`:

```json
{
  "default_account": "work",
  "default_page": "123456789",
  "output_format": "json"
}
```

## Commands

### Pages

```bash
fb pages list                        # List pages you administer
fb pages list --limit 5              # Limit results
fb pages list --after <cursor>       # Paginate
fb pages get <page-id>               # Get page details
```

### Posts

```bash
fb posts create --message "Hello"                     # Publish immediately
fb posts schedule --message "Later" --in "2h"         # Schedule relative time
fb posts schedule --message "Later" --publish-at "2026-06-01T09:00:00Z"
fb posts list                                         # List recent posts
fb posts get <post-id>                                # Get post details
fb posts update <post-id> --message "Updated"         # Update post (requires confirmation)
fb posts delete <post-id>                             # Delete post (requires confirmation)
```

### Policy & Safety

```bash
fb policy show                    # View current policy
fb policy allow "posts:list"      # Allowlist a command
fb policy allow "posts:*"         # Glob patterns supported
fb policy deny "posts:delete"     # Remove from allowlist

# Readonly mode — blocks all mutating operations
fb --readonly posts create --message "blocked"

# Dry-run — preview without executing
fb posts create --message "test" --dry-run
```

### Schema Export

```bash
fb export post    # JSON Schema for Post type
fb export all     # All schemas combined
```

### Shell Completion

```bash
fb completion bash       # Bash
fb completion zsh        # Zsh
fb completion fish       # Fish
fb completion powershell # PowerShell
```

## Output Formats

Every command supports three output formats via `--output` (or `-o`):

| Format | Flag | Use case |
|--------|------|----------|
| Table | `-o table` (default) | Human reading |
| JSON | `-o json` | Scripts and AI agents |
| Plain | `-o plain` | Pipe to awk/cut/grep |

```bash
fb pages list -o json
fb posts list -o plain | cut -f1,2
```

Data goes to stdout. Hints, progress, and errors go to stderr.

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | API or user error |
| 2 | Usage error |

## Agent Safety Features

Designed for safe automation by AI agents:

- `--dry-run` — Show what would happen without executing
- `--readonly` — Block all mutating operations at the policy layer
- `--confirm` — Required for destructive operations (delete, update) in non-TTY mode
- Command allowlist — Restrict which commands an agent can run via config
- Glob patterns — `posts:*` matches all post subcommands

## Development

```bash
make build          # Build binary
make test           # Run tests
make test-cover     # Coverage report
make vet            # Lint
make mocks          # Regenerate mocks
```

## Requirements

- Go 1.25+
- OS keyring (optional — encrypted file fallback available)

## License

MIT
