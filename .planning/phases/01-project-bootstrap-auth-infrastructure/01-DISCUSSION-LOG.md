# Phase 1: Project Bootstrap & Auth Infrastructure - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions captured in CONTEXT.md — this log preserves the discussion.

**Date:** 2026-04-02
**Phase:** 01-project-bootstrap-auth-infrastructure
**Mode:** discuss (skipped — used research recommendations)
**Areas discussed:** None (user skipped discussion)

## Discussion Skipped

User selected "Skip discussion" — all decisions derived from research findings in STACK.md, ARCHITECTURE.md, and REQUIREMENTS.md.

## Decisions Captured from Research

### Go Module & Package Structure
- Module path: github.com/spideynolove/fbcli
- Go 1.23 minimum (resty v3 requirement)
- Package layout follows ARCHITECTURE.md pattern
- Interface-based design for testability

### Config File
- Location: ~/.fbcli/config.json
- Schema includes default_account, default_page, output_format, keyring_backend, allowlist, readonly
- Environment variable overrides supported

### Keyring Storage
- Primary: zalando/go-keyring v0.2.8
- Fallback: encrypted file for headless CI
- Key pattern: fbcli/{account}/{key-type}

### Root Command & Global Flags
- Framework: Cobra v1.10+ with EnableTraverseRunHooks
- Global flags: --account, --page, --output, --dry-run, --readonly, --verbose
- Precedence: CLI flags > env vars > config > defaults

### Testing
- Standard Go test layout
- mockery v3 for interface mocks
- 80% coverage minimum

## External Research Applied

All research findings from `.planning/research/` were incorporated:
- STACK.md — Technology stack choices with rationale
- ARCHITECTURE.md — Internal architecture patterns
- PITFALLS.md — Known risks and mitigations

---
