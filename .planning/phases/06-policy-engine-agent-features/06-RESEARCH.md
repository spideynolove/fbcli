# Phase 6: Policy Engine & Agent Features - Research

**Researched:** 2026-04-13
**Domain:** Policy enforcement, CLI safety features, shell completion, JSON schema generation
**Confidence:** HIGH

## Summary

Phase 6 implements the agent-safety layer that makes fbcli suitable for automation and AI agent usage. The policy engine provides command-level access control via allowlists, a global readonly mode that blocks all mutations, and shell completion for better UX. JSON schema export enables agents to understand command interfaces programmatically.

The primary challenge is designing a policy enforcement mechanism that works across Cobra's command tree without requiring changes to every command. Cobra's `PersistentPreRunE` hooks with `EnableTraverseRunHooks = true` (already enabled in root.go) provide the interception point for policy checks.

**Primary recommendation:** Use Cobra annotations to mark mutating commands, implement a policy checker in the root `PersistentPreRunE`, and use invopop/jsonschema for schema generation from Go structs.

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| Cobra | v1.10.2 | Shell completion generation | Built-in methods `GenBashCompletionV2`, `GenZshCompletion`, `GenFishCompletion`, `GenPowerShellCompletion` |
| invopop/jsonschema | v0.13.0 | JSON schema from Go structs | Reflection-based, supports struct tags, maintained (last release Dec 2025) |
| testify | v1.11.1 | Test assertions | Already in project, provides assert/require for policy tests |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| None | - | Policy engine logic | Pure Go, no external deps needed for allowlist/readonly checking |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| invopop/jsonschema | atombender/go-jsonschema | invopop is runtime reflection (simpler), atombender is codegen (more complex but type-safe) |
| Cobra built-in completion | custom completion scripts | Cobra built-in works across all shells, maintained, no maintenance burden |

**Installation:**
```bash
go get github.com/invopop/jsonschema@v0.13.0
```

**Version verification:**
```bash
go list -m -versions github.com/spf13/cobra
# v1.9.0 ... v1.10.2 (current in go.mod)

go list -m -versions github.com/invopop/jsonschema
# v0.1.0 ... v0.13.0 (latest as of 2026-04-13)
```

## Architecture Patterns

### Recommended Project Structure

```
internal/policy/
├── checker.go       # PolicyChecker struct with IsCommandAllowed, IsReadonly
├── annotations.go   # Constants for command annotations (mutating, readonly-safe)
├── checker_test.go  # Tests for allowlist matching, readonly blocking
internal/cmd/completion/
├── completion.go    # fb completion <shell> command
└── completion_test.go
internal/cmd/schema/
├── export.go        # fb schema export command
├── types.go         # Schema structs for API responses
└── export_test.go
internal/cmd/policy/
├── policy.go        # fb policy show/allow/deny commands
└── policy_test.go
schemas/
├── post.json        # Generated JSON schemas
├── page.json
└── README.md
```

### Pattern 1: Policy Enforcement via Cobra Annotations

**What:** Mark commands with annotations to indicate their mutation characteristics, then check these annotations in a central policy enforcement hook.

**When to use:** All commands that mutate state (create, update, delete, schedule) should be marked. Read-only commands (list, get, show) bypass readonly checks.

**Example:**

```go
// In command definition
var deleteCmd = &cobra.Command{
    Use:   "delete <post-id>",
    Short: "Delete a post",
    Annotations: map[string]string{
        policy.IsMutating: "true",  // Triggers readonly check
        policy.ConfirmPrompt: "This will permanently delete the post",
    },
    RunE: func(cmd *cobra.Command, args []string) error {
        // ... command logic
    },
}

// In root PersistentPreRunE
RootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
    if cmd.Name() == "version" || cmd.Name() == "help" || cmd.Name() == "__complete" {
        return nil
    }

    cfg, err := config.Load()
    if err != nil {
        return fmt.Errorf("failed to load config: %w", err)
    }

    ResolveFlags(cmd, cfg)
    cmd.SetContext(config.NewContext(cmd.Context(), cfg))

    // Policy checks
    checker := policy.NewChecker(cfg)
    if err := checker.CheckCommand(cmd); err != nil {
        return err
    }

    return nil
}
```

**Source:** [pkg.go.dev/github.com/spf13/cobra - Command.Annotations](https://pkg.go.dev/github.com/spf13/cobra#Command) `[CITED]`

### Pattern 2: Shell Completion Generation

**What:** Use Cobra's built-in completion generation methods to create shell-specific completion scripts.

**When to use:** Provide `fb completion <shell>` command that outputs completion script to stdout.

**Example:**

```go
var completionCmd = &cobra.Command{
    Use:   "completion [bash|zsh|fish|powershell]",
    Short: "Generate shell completion script",
    Args:  cobra.ExactValidArgs(1),
    ValidArgs: []string{"bash", "zsh", "fish", "powershell"},
    RunE: func(cmd *cobra.Command, args []string) error {
        var err error
        switch args[0] {
        case "bash":
            err = RootCmd.GenBashCompletionV2(cmd.OutOrStdout(), true)
        case "zsh":
            err = RootCmd.GenZshCompletion(cmd.OutOrStdout())
        case "fish":
            err = RootCmd.GenFishCompletion(cmd.OutOrStdout(), true)
        case "powershell":
            err = RootCmd.GenPowerShellCompletionWithDesc(cmd.OutOrStdout())
        }
        return err
    },
}
```

**Source:** [pkg.go.dev/github.com/spf13/cobra - GenBashCompletionV2](https://pkg.go.dev/github.com/spf13/cobra#Command.GenBashCompletionV2) `[CITED]`

### Pattern 3: JSON Schema Generation from Structs

**What:** Use reflection-based library to generate JSON Schema from Go structs that define API request/response types.

**When to use:** Export schemas for all API resource types (Post, Page, Comment, etc.) so agents can validate input and parse output.

**Example:**

```go
import "github.com/invopop/jsonschema"

type Post struct {
    ID          string `json:"id"`
    Message     string `json:"message"`
    CreatedTime string `json:"created_time"`
}

func generateSchema() (map[string]interface{}, error) {
    ref := jsonschema.Reflect(&Post{})
    schema := ref.Definitions["Post"]
    return schema, nil
}
```

**Source:** [github.com/invopop/jsonschema - reflection-based schema generation](https://github.com/invopop/jsonschema) `[VERIFIED: go list -m]`

### Anti-Patterns to Avoid

- **Policy checks in each command:** Don't scatter `if cfg.Readonly` checks across 20+ commands. Use central `PersistentPreRunE` hook.
- **Hardcoded command lists:** Don't maintain a separate list of mutating commands. Use Cobra annotations for single-source-of-truth.
- **Manual schema writing:** Don't hand-write JSON schemas. Generate from Go structs to stay in sync.
- **Completion in package main:** Don't put completion logic in main.go. Create `internal/cmd/completion` package.

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Shell completion parsing | Custom bash/zsh script parser | Cobra `GenBashCompletionV2`, `GenZshCompletion` | Handles all shells, maintained, handles flag completion |
| JSON schema generation | Manual schema.json files | `invopop/jsonschema` reflection | Stays in sync with structs, handles nested types, supports JSON Schema spec |
| Command traversal | Custom command tree walking | Cobra `VisitParents`, `CommandPath()` | Built-in traversal, handles aliases |
| Glob pattern matching | Custom wildcard allowlist parser | `filepath.Match()` for patterns | Standard library, handles shell globs |

**Key insight:** Cobra already solved completion generation. The annotation-based policy enforcement pattern is a thin wrapper around Cobra's existing hook system.

## Common Pitfalls

### Pitfall 1: Shadowing PersistentPreRunE in Subcommands

**What goes wrong:** A subcommand defines its own `PersistentPreRunE` without calling the parent's hook, bypassing policy checks.

**Why it happens:** Cobra allows shadowing - the nearest hook wins unless `EnableTraverseRunHooks = true` is set.

**How to avoid:** Root command already has `EnableTraverseRunHooks = true` in `init()`. Document that subcommands MUST NOT define `PersistentPreRunE` - use `PreRunE` instead.

**Warning signs:** Policy checks stop working for certain commands but work for others.

### Pitfall 2: Allowlist Pattern Matching Edge Cases

**What goes wrong:** Allowlist patterns like `posts:*` don't match `posts create` (space vs colon confusion).

**Why it happens:** Inconsistent command path representation. Cobra uses spaces: `posts create`, not `posts:create`.

**How to avoid:** Standardize on space-separated full command paths. Use `cmd.CommandPath()` which returns the full path.

**Warning signs:** Allowlist blocks commands that should be allowed.

### Pitfall 3: JSON Schema vs Go Struct Drift

**What goes wrong:** Schema is regenerated manually, out of sync with actual struct changes.

**Why it happens:** Manual schema export step forgotten during struct updates.

**How to avoid:** Make `fb schema export` part of the build process. Add CI check that schemas are up-to-date.

**Warning signs:** Agent validation fails against actual API responses.

### Pitfall 4: Completion Script Installation

**What goes wrong:** Users don't know how to install the completion script after generating it.

**Why it happens:** `fb completion bash` outputs to stdout but doesn't install.

**How to avoid:** Include installation instructions in command help text. Document common paths:
- bash: `~/.local/share/bash-completion/completions/fb`
- zsh: `~/.zfunc/_fb` or `${fpath}/_fb`
- fish: `~/.config/fish/completions/fb.fish`

**Warning signs:** Users complain completion doesn't work.

## Code Examples

Verified patterns from official sources:

### Cobra Completion Generation

```go
// Source: https://pkg.go.dev/github.com/spf13/cobra#Command.GenBashCompletionV2
func (c *Command) GenBashCompletionV2(w io.Writer, includeDesc bool) error
// Generates Bash completion version 2 with descriptions

func (c *Command) GenZshCompletion(w io.Writer) error
// Generates zsh completion with descriptions

func (c *Command) GenFishCompletion(w io.Writer, includeDesc bool) error
// Generates fish completion with descriptions
```

### Command Annotations for Metadata

```go
// Source: https://pkg.go.dev/github.com/spf13/cobra#Command
cmd := &cobra.Command{
    Use:   "delete",
    Short: "Delete a resource",
    Annotations: map[string]string{
        "mutating": "true",  // Custom annotation for policy
        "confirm":  "true",  // Requires confirmation
    },
}
```

### JSON Schema Reflection

```go
// Source: https://github.com/invopop/jsonschema
import "github.com/invopop/jsonschema"

type Post struct {
    ID      string `json:"id" jsonschema:"required,description=Post ID"`
    Message string `json:"message" jsonschema:"required,min=1"`
}

func main() {
    ref := jsonschema.Reflect(&Post{})
    schema, _ := json.Marshal(ref)
    fmt.Println(string(schema))
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Bash v1 completion (deprecated) | Bash v2 with descriptions | Cobra v1.2+ | Better UX, descriptions shown |
| Manual completion scripts | Cobra-generated completion | Cobra v1.0+ | Less maintenance, cross-shell |
| Hand-written JSON schemas | Reflection-based generation | Modern Go tooling | Stays in sync, type-safe |

**Deprecated/outdated:**
- `GenBashCompletion()` (v1): Use `GenBashCompletionV2()` for descriptions
- `GenZshCompletionNoDesc()`: Use `GenZshCompletion()` for descriptions
- Manual completion functions: Use Cobra's `ValidArgsFunction` instead

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | `EnableTraverseRunHooks = true` prevents shadowing | Architecture Patterns | LOW - already verified in root.go |
| A2 | invopop/jsonschema v0.13.0 works with Go 1.25 | Standard Stack | LOW - library is pure Go, no CGO |
| A3 | Space-separated command paths (`posts create`) vs colon-separated | Common Pitfalls | LOW - verified by checking Cobra docs |

**If this table is empty:** All claims in this research were verified or cited — no user confirmation needed.

## Open Questions

1. **Schema export format:**
   - What we know: Need to export schemas for Post, Page, and other API types
   - What's unclear: Should schemas be exported as individual files or a combined schema registry?
   - Recommendation: Start with individual files (`fb schema export post`), add combined export later if needed

2. **Allowlist syntax:**
   - What we know: Users need to specify allowed/denied commands
   - What's unclear: Support wildcards (`posts:*`) or explicit paths only?
   - Recommendation: Support both - explicit paths and glob patterns using `filepath.Match()`

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go | All | ✓ | 1.25.0 | — |
| Cobra (in go.mod) | Shell completion | ✓ | v1.10.2 | — |
| testify (in go.mod) | Tests | ✓ | v1.11.1 | — |
| invopop/jsonschema | Schema export | ✗ | — | Need to add |
| bash | Completion testing | ✓ | 5.2.37 | — |
| zsh | Completion testing | ✓ | 5.9 | — |
| fish | Completion testing | ✗ | — | Skip fish tests, verify generation only |

**Missing dependencies with no fallback:**
- `invopop/jsonschema` - MUST add to go.mod

**Missing dependencies with fallback:**
- fish shell - Skip interactive tests, verify script generation only

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go testing + testify v1.11.1 |
| Config file | None — standard Go test layout |
| Quick run command | `go test ./internal/policy/... -run TestPolicy -v` |
| Full suite command | `go test ./... -cover` |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| R5.2 | `--readonly` blocks all write commands | unit | `go test ./internal/policy/... -run TestReadonlyBlocksMutating` | ❌ Wave 0 |
| R5.3 | Command allowlist blocks denied commands | unit | `go test ./internal/policy/... -run TestAllowlistBlocksDenied` | ❌ Wave 0 |
| R5.5 | `fb schema export` outputs valid JSON schemas | unit | `go test ./internal/cmd/schema/... -run TestSchemaExportValid` | ❌ Wave 0 |
| R6.2 | Shell completion works for bash/zsh/fish | integration | `go test ./internal/cmd/completion/... -run TestCompletionGeneration` | ❌ Wave 0 |

### Sampling Rate

- **Per task commit:** `go test ./internal/policy/... ./internal/cmd/schema/... ./internal/cmd/completion/... ./internal/cmd/policy/... -run TestNew -v`
- **Per wave merge:** `go test ./... -cover`
- **Phase gate:** Full suite green before `/gsd-verify-work`

### Wave 0 Gaps

- [ ] `internal/policy/checker_test.go` — covers R5.2, R5.3 (readonly, allowlist enforcement)
- [ ] `internal/cmd/completion/completion_test.go` — covers R6.2 (completion generation)
- [ ] `internal/cmd/schema/export_test.go` — covers R5.5 (schema export)
- [ ] `internal/cmd/policy/policy_test.go` — covers policy CLI commands
- [ ] Framework install: None — testify and Go testing already in project

## Security Domain

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V1 Architecture | yes | Policy engine enforces least privilege via allowlist |
| V5 Input Validation | yes | JSON schemas validate agent input/output |
| V7 Authorization | yes | Allowlist = command-level authorization |
| V8 Security Verification | yes | Readonly mode prevents accidental mutations |

### Known Threat Patterns for Go CLI

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| Allowlist bypass via command aliases | Tampering | Normalize command path with `cmd.CommandPath()`, check aliases |
| Config file injection (allowlist manipulation) | Tampering | Validate config paths, restrict to `~/.fbcli/` |
| Readonly bypass via environment variable injection | Tampering | Resolve env vars before policy check, validate config schema |
| Schema poisoning (invalid JSON Schema) | Information Disclosure | Validate generated schemas against JSON Schema meta-schema |

## Sources

### Primary (HIGH confidence)

- [pkg.go.dev/github.com/spf13/cobra](https://pkg.go.dev/github.com/spf13/cobra) - Complete API reference for completion generation methods `[CITED]`
- [pkg.go.dev/github.com/spf13/cobra#Command](https://pkg.go.dev/github.com/spf13/cobra#Command) - Command struct with Annotations field `[CITED]`
- [github.com/invopop/jsonschema](https://github.com/invopop/jsonschema) - JSON schema reflection library documentation `[VERIFIED: go list -m]`
- [pkg.go.dev/github.com/spf13/cobra#Command.GenBashCompletionV2](https://pkg.go.dev/github.com/spf13/cobra#Command.GenBashCompletionV2) - Bash v2 completion generation `[CITED]`
- Go 1.25 testing - `go test -v` for verbose output `[VERIFIED: go version]`

### Secondary (MEDIUM confidence)

- None - all critical claims verified via official docs

### Tertiary (LOW confidence)

- None - no WebSearch-only claims

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - All versions verified via `go list -m -versions` or installed commands
- Architecture: HIGH - Based on verified Cobra APIs from pkg.go.dev
- Pitfalls: HIGH - Based on verified Cobra behavior (shadowing, CommandPath) and standard library

**Research date:** 2026-04-13
**Valid until:** 2026-05-13 (30 days - stable ecosystem, Go tooling evolves slowly)
