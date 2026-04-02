---
phase: 01-project-bootstrap-auth-infrastructure
plan: 03
subsystem: config
tags: [cobra, config, json, env-vars, precedence]

requires:
  - phase: 01-project-bootstrap-auth-infrastructure
    plan: 01
    provides: "Cobra root command, global flags, Context struct"
provides:
  - "Config struct with JSON tags matching D-07 schema"
  - "Config loader with file + env + flag precedence (D-15)"
  - "PersistentPreRunE integration loading config into command context"
affects: [auth, pages, posts, output, policy]

tech-stack:
  added: []
  patterns: [functional-options-for-load, overlay-merge-for-config]

key-files:
  created:
    - internal/config/types.go
    - internal/config/config.go
    - internal/config/config_test.go
  modified:
    - internal/cli/ctx.go
    - internal/cli/global_flags.go
    - internal/cli/root.go
    - internal/cli/root_test.go

key-decisions:
  - "Config merge uses overlay pattern to avoid zero-value overwrites from JSON unmarshal"
  - "PersistentPreRunE skips config loading for help and version commands"

patterns-established:
  - "Functional options pattern for Load() testing (WithGlobalDir, WithProjectDir)"
  - "Overlay merge: unmarshal into separate struct, copy only non-zero fields"

requirements-completed: [R6.5, R6.4, R6.3]

duration: 12min
completed: 2026-04-03
---

# Phase 1 Plan 03: Config Loader with Env Var Overrides and Cobra Integration Summary

**Config file loader at ~/.fbcli/config.json with project-local override, env var bindings (FB_ACCOUNT/FB_PAGE/FB_OUTPUT), and CLI flag precedence via PersistentPreRunE**

## Performance

- **Duration:** ~12 min
- **Started:** 2026-04-03
- **Completed:** 2026-04-03
- **Tasks:** 2
- **Files modified:** 7

## Accomplishments
- Config struct matching D-07 JSON schema with validation
- Load() reads global config, merges project-local overlay, applies env var overrides
- PersistentPreRunE wired into Cobra root command with help/version skip guard
- ResolveFlags uses cmd.Flags().Changed() for correct flag precedence detection

## Task Commits

1. **Task 1: Define config types and implement loader** - `ee03482` (feat)
2. **Task 2: Wire config loader into Cobra root command** - `cc2f3e7` (feat)

## Files Created/Modified
- `internal/config/types.go` - Config struct with JSON tags and Default() constructor
- `internal/config/config.go` - Load() with functional options, file merge, env var override, validation
- `internal/config/config_test.go` - 8 tests covering defaults, file loading, overlay, env vars, validation
- `internal/cli/ctx.go` - Context struct with Config field and NewContext constructor
- `internal/cli/global_flags.go` - ResolveFlags using cmd.Flags().Changed() for precedence
- `internal/cli/root.go` - PersistentPreRunE calling config.Load() with help/version guard
- `internal/cli/root_test.go` - Added tests for config loading, missing config, flag precedence, help

## Decisions Made
- Config merge uses overlay pattern to avoid zero-value overwrites from JSON unmarshal of partial configs
- PersistentPreRunE skips config loading for help and version commands to avoid blocking help output

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] JSON unmarshal zeroing default config values**
- **Found during:** Task 1 (config loader tests)
- **Issue:** json.Unmarshal into the Config pointer overwrote Default() values with zero values for fields not present in JSON file
- **Fix:** Changed mergeFile to unmarshal into a separate overlay struct, then copy only non-zero fields
- **Files modified:** internal/config/config.go
- **Verification:** All 8 config tests pass
- **Committed in:** ee03482

---

**Total deviations:** 1 auto-fixed (1 bug)
**Impact on plan:** Essential correctness fix. No scope creep.

## Issues Encountered
None beyond the deviation above.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Config loader ready for all subcommands to read defaults via context
- Env var bindings (FB_ACCOUNT, FB_PAGE, FB_OUTPUT) functional
- Precedence chain (CLI > env > config > defaults) verified

---
*Phase: 01-project-bootstrap-auth-infrastructure*
*Completed: 2026-04-03*
