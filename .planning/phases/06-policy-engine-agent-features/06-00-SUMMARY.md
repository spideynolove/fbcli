---
phase: 06-policy-engine-agent-features
plan: 00
subsystem: testing
tags: [invopop/jsonschema, tdd, stub-tests, policy-engine, completion, schema-export]

requires:
  - phase: 05-post-crud-commands
    provides: config types, CLI command patterns, cobra framework
provides:
  - invopop/jsonschema v0.13.0 dependency in go.mod
  - 18 RED stub tests for policy checker, schema export, completion generation, policy CLI
  - Placeholder source files for 4 new packages (policy, schema, completion, policy cmd)
affects: [06-policy-engine-agent-features]

tech-stack:
  added: [github.com/invopop/jsonschema v0.13.0, github.com/bahlo/generic-list-go v0.2.0, github.com/buger/jsonparser v1.1.1, github.com/mailru/easyjson v0.7.7, github.com/wk8/go-ordered-map/v2 v2.1.8]
  patterns: [stub-test-pattern, red-state-tdd, internal-test-package]

key-files:
  created:
    - internal/policy/checker.go
    - internal/policy/checker_test.go
    - internal/cmd/schema/export.go
    - internal/cmd/schema/export_test.go
    - internal/cmd/completion/completion.go
    - internal/cmd/completion/completion_test.go
    - internal/cmd/policy/policy.go
    - internal/cmd/policy/policy_test.go
  modified:
    - go.mod
    - go.sum

key-decisions:
  - "Used internal test packages (package policy, package schema, etc.) for white-box access to unexported functions"
  - "Created minimal placeholder source files alongside test stubs so packages compile"

patterns-established:
  - "Internal test package pattern: same package name for access to unexported symbols"
  - "Placeholder source files: minimal stubs with type/function signatures needed for test compilation"

requirements-completed: [R5.2, R5.3, R5.5, R6.2]

duration: 23min
completed: 2026-04-13
---

# Phase 6 Plan 00: Wave 0 Test Stubs Summary

**18 RED-state stub tests across 4 new packages (policy checker, schema export, completion generation, policy CLI) with invopop/jsonschema dependency installed for upcoming JSON Schema generation**

## Performance

- **Duration:** 23 min
- **Started:** 2026-04-13T03:33:17Z
- **Completed:** 2026-04-13T03:56:20Z
- **Tasks:** 2
- **Files modified:** 10

## Accomplishments
- Installed invopop/jsonschema v0.13.0 and 4 transitive dependencies
- Created 4 new internal packages with placeholder source files and test stubs
- 18 total failing test functions all compile cleanly and fail with descriptive TODO messages
- Full project still builds and passes go vet

## Task Commits

Each task was committed atomically:

1. **Task 1: Install invopop/jsonschema and create test stubs for policy and schema packages** - `56ffaaf` (test)
2. **Task 2: Create test stubs for completion and policy CLI command packages** - `009260a` (test)

## Files Created/Modified
- `go.mod` - Added invopop/jsonschema v0.13.0 and transitive deps
- `go.sum` - Updated checksums
- `internal/policy/checker.go` - Minimal Checker type with CheckCommand, IsAllowed, IsMutating, matchGlob stubs
- `internal/policy/checker_test.go` - 7 test stubs for readonly guard, allowlist enforcement, glob patterns, combined checks
- `internal/cmd/schema/export.go` - Minimal Exporter type with Export, ExportAll, generateSchema stubs
- `internal/cmd/schema/export_test.go` - 3 test stubs for schema export validation, Post type, all-types export
- `internal/cmd/completion/completion.go` - Minimal completion command and GenerateCompletion stub
- `internal/cmd/completion/completion_test.go` - 5 test stubs for bash/zsh/fish/powershell generation and invalid shell
- `internal/cmd/policy/policy.go` - Minimal policy command with ShowPolicy, AllowCommand, DenyCommand stubs
- `internal/cmd/policy/policy_test.go` - 3 test stubs for show, allow, deny policy operations

## Decisions Made
- Used internal test packages (same package name) for white-box access to unexported functions like matchGlob and generateSchema
- Created minimal placeholder source files with type/function signatures to allow test stubs to compile
- Followed existing project convention of t.Fatal("TODO: ...") for RED-state stubs

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## Next Phase Readiness
- All 18 test stubs ready for GREEN-state implementation in plans 06-01 and 06-02
- invopop/jsonschema available for schema export implementation
- Policy checker stubs cover readonly guard, allowlist with glob support, and combined checks

## Self-Check: PASSED

All 9 created files verified present. Both task commits (56ffaaf, 009260a) verified in git log.

---
*Phase: 06-policy-engine-agent-features*
*Completed: 2026-04-13*
