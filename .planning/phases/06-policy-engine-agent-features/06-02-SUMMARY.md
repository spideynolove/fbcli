---
phase: 06-policy-engine-agent-features
plan: 02
subsystem: cli
tags: [jsonschema, shell-completion, policy-cli, cobra, invopop/jsonschema]

requires:
  - phase: 06-policy-engine-agent-features
    provides: Wave 0 test stubs and placeholder source files
  - phase: 06-policy-engine-agent-features
    provides: Policy checker with readonly guard and allowlist enforcement
provides:
  - JSON schema export command using invopop/jsonschema reflection on Post struct
  - Shell completion generation for bash, zsh, fish, powershell via Cobra built-ins
  - Policy CLI commands (show/allow/deny) for managing readonly and allowlist settings
  - All new commands registered in root.go
affects: [internal/cmd/schema, internal/cmd/completion, internal/cmd/policy, internal/cli]

tech-stack:
  added: []
  patterns: [cobra-rootcmd-injection, saveConfig-helper-pattern]

key-files:
  created: []
  modified:
    - internal/cmd/schema/export.go
    - internal/cmd/schema/export_test.go
    - internal/cmd/completion/completion.go
    - internal/cmd/completion/completion_test.go
    - internal/cmd/policy/policy.go
    - internal/cmd/policy/policy_test.go
    - internal/cli/root.go

key-decisions:
  - "NewCompletionCmd accepts rootCmd as parameter to avoid import cycle (cli -> completion -> cli)"
  - "Completion tests use local testRootCmd() instead of importing cli.RootCmd to avoid cycle"
  - "Policy saveConfig writes to ~/.fbcli/config.json with 0600 permissions"

patterns-established:
  - "RootCmd injection pattern: commands needing root reference receive it as parameter (avoids import cycles)"
  - "Direct function testing: runExport/runShowCommand tested via bytes.Buffer, no Cobra execution needed"

requirements-completed: [R5.3, R5.5, R6.2]

duration: 8min
completed: 2026-04-13
---

# Phase 6 Plan 02: Agent Features Summary

**JSON schema export via invopop/jsonschema reflection, shell completion for 4 shells via Cobra built-ins, and policy show/allow/deny CLI commands -- all registered in root**

## Performance

- **Duration:** 8 min
- **Started:** 2026-04-13T04:20:56Z
- **Completed:** 2026-04-13T04:29:49Z
- **Tasks:** 2 (4 commits: 2 RED + 2 GREEN)
- **Files modified:** 7

## Accomplishments
- JSON schema export generates valid Draft 2020-12 schemas for Post type and combined "all" definitions
- Shell completion generates valid scripts for bash, zsh, fish, and powershell
- Policy CLI provides show (display readonly/allowlist), allow (add command), deny (remove command)
- All 12 new tests pass (3 schema + 5 completion + 4 policy)
- Full test suite passes, go vet clean, binary builds

## Task Commits

Each task was committed atomically:

1. **Task 1 RED: Add failing tests for schema export and completion commands** - `aea3fc3` (test)
2. **Task 1 GREEN: Implement schema export and shell completion commands** - `7696018` (feat)
3. **Task 2 RED: Add failing tests for policy CLI commands** - `f845b01` (test)
4. **Task 2 GREEN: Implement policy CLI commands and register all new commands in root** - `c0331c8` (feat)

## Files Created/Modified
- `internal/cmd/schema/export.go` - Schema export command using invopop/jsonschema with runExport function
- `internal/cmd/schema/export_test.go` - 3 tests: valid JSON Schema, Post properties, combined "all" export
- `internal/cmd/completion/completion.go` - Completion command with runCompletion dispatching to Cobra Gen* methods
- `internal/cmd/completion/completion_test.go` - 5 tests: bash/zsh/fish/powershell generation + invalid shell error
- `internal/cmd/policy/policy.go` - Policy command with show/allow/deny subcommands and saveConfig helper
- `internal/cmd/policy/policy_test.go` - 4 tests: show with config, show empty, allow, deny
- `internal/cli/root.go` - Added imports and AddCommand calls for completion, policy, and schema commands

## Decisions Made
- Accepted rootCmd as parameter to NewCompletionCmd and NewSchemaExportCmd to avoid import cycle between cli and completion packages
- Used local testRootCmd() in completion tests instead of importing cli.RootCmd, keeping tests independent
- Policy saveConfig writes config to ~/.fbcli/config.json with 0600 permissions for security

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Fixed import cycle between cli and completion packages**
- **Found during:** Task 2 (full test suite run)
- **Issue:** Plan specified completion.go imports cli.RootCmd directly, creating cli -> completion -> cli cycle
- **Fix:** Changed NewCompletionCmd to accept rootCmd as parameter; tests use local testRootCmd()
- **Files modified:** internal/cmd/completion/completion.go, internal/cmd/completion/completion_test.go, internal/cli/root.go
- **Committed in:** c0331c8

**2. [Rule 1 - Bug] Fixed schema export test to match actual jsonschema output structure**
- **Found during:** Task 1 (TestSchemaExportPost failing)
- **Issue:** jsonschema uses $defs/$ref structure, not top-level properties
- **Fix:** Updated test to navigate $defs.Post.properties instead of top-level properties
- **Files modified:** internal/cmd/schema/export_test.go
- **Committed in:** 7696018

---

**Total deviations:** 2 auto-fixed (2 bugs)
**Impact on plan:** Both fixes necessary for correctness. The import cycle fix is a standard Go pattern. No scope creep.

## Issues Encountered
None beyond the deviations documented above.

## Next Phase Readiness
- Phase 6 complete: policy engine, schema export, shell completion, policy CLI all functional
- All agent-safety features implemented: readonly guard, allowlist with glob, dry-run, confirm prompts
- Schema export available for agent tooling introspection
- Ready for integration testing and any remaining milestone requirements

## Self-Check: PASSED

All 8 modified/created files verified present. All 4 task commits (aea3fc3, 7696018, f845b01, c0331c8) verified in git log. Full test suite passes, go vet clean, binary builds.

---
*Phase: 06-policy-engine-agent-features*
*Completed: 2026-04-13*
