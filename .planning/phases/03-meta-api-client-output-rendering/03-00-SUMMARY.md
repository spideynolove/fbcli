---
phase: 03-meta-api-client-output-rendering
plan: 00
subsystem: testing
tags: [resty, go-pretty, tdd, stub-tests, meta-api, output-rendering]

requires:
  - phase: 02-oauth-flow-token-management
    provides: test helper patterns from auth/testhelpers
provides:
  - resty v3 and go-pretty v6 dependencies in go.mod
  - 22 RED stub tests for meta client, error normalization, output rendering
affects: [03-meta-api-client-output-rendering]

tech-stack:
  added: [resty.dev/v3 v3.0.0-beta.6, github.com/jedib0t/go-pretty/v6 v6.7.9]
  patterns: [stub-test-pattern, red-state-tdd]

key-files:
  created:
    - internal/meta/client_test.go
    - internal/meta/errors_test.go
    - internal/output/renderer_test.go
  modified:
    - go.mod
    - go.sum

key-decisions:
  - "Used resty.dev/v3 as module path (not github.com/go-resty/resty/v3) -- Go module declares resty.dev/v3"
  - "Added dependencies directly to go.mod require block without importing -- tidy would remove unused deps"

patterns-established:
  - "Stub test pattern: t.Fatal('stub: not yet implemented') for RED-state TDD scaffolding"
  - "External test package pattern: package meta_test / package output_test for black-box testing"

requirements-completed: [R4.1, R4.2, R4.3, R4.4, R4.6, R7.1, R7.2, R7.3, R7.4]

duration: 4min
completed: 2026-04-03
---

# Phase 3 Plan 00: Wave 0 Dependencies and Test Stubs Summary

**resty v3 and go-pretty v6 dependencies installed; 22 RED stub tests created for meta client retry/rate-limit/token-expiry and output renderer JSON/table/plain**

## Performance

- **Duration:** 4 min
- **Started:** 2026-04-03T08:25:24Z
- **Completed:** 2026-04-03T08:30:00Z
- **Tasks:** 2
- **Files modified:** 5

## Accomplishments
- Added resty v3 (resty.dev/v3) and go-pretty v6 dependencies to go.mod
- Created 22 RED-state stub tests across 3 files covering meta HTTP client, error normalization, and output rendering

## Task Commits

Each task was committed atomically:

1. **Task 1: Install resty v3 and go-pretty v6 dependencies** - `016aa78` (chore)
2. **Task 2: Create test stubs for meta client, errors, and output renderer** - `b835138` (test)

## Files Created/Modified
- `go.mod` - Added resty.dev/v3 v3.0.0-beta.6 and github.com/jedib0t/go-pretty/v6 v6.7.9
- `go.sum` - Updated checksums for new dependencies
- `internal/meta/client_test.go` - 10 stub tests: retry logic, backoff, rate limit, token expiry, permission errors, context, client creation
- `internal/meta/errors_test.go` - 6 stub tests: error code mapping, retryable flag, exit codes, token expired, permission denied, JSON output
- `internal/output/renderer_test.go` - 6 stub tests: JSON render, stable schema, table render, plain render, format selection, stream separation

## Decisions Made
- Used `resty.dev/v3` as module path instead of `github.com/go-resty/resty/v3` because the Go module declares its canonical path as `resty.dev/v3`
- Added dependencies directly to go.mod require block since `go mod tidy` removes unused imports and the plan explicitly says not to import them yet

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Corrected resty v3 module import path**
- **Found during:** Task 1 (dependency installation)
- **Issue:** `go get github.com/go-resty/resty/v3` failed with "module declares its path as: resty.dev/v3"
- **Fix:** Used `go get resty.dev/v3@latest` instead of the GitHub path
- **Files modified:** go.mod, go.sum
- **Verification:** `go build ./...` and `go vet ./...` both exit 0
- **Committed in:** 016aa78 (Task 1 commit)

---

**Total deviations:** 1 auto-fixed (1 blocking)
**Impact on plan:** Corrected module path -- resty v3 functionality identical, only import path differs from plan assumption.

## Issues Encountered
- `go mod tidy` removes unused dependencies, so resty and go-pretty were added directly to go.mod require block rather than relying on `go get` + `go mod tidy` flow

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Dependencies ready for Plans 01 and 02 to import and implement
- 22 stub tests ready to be turned GREEN by implementation plans
- meta package needs Client struct, error types, and rate-limit logic (Plan 01)
- output package needs Renderer interface and JSON/table/plain implementations (Plan 02)

## Self-Check: PASSED

All files verified:
- FOUND: go.mod
- FOUND: go.sum
- FOUND: internal/meta/client_test.go
- FOUND: internal/meta/errors_test.go
- FOUND: internal/output/renderer_test.go
- FOUND: 03-00-SUMMARY.md

All commits verified:
- FOUND: 016aa78 (Task 1)
- FOUND: b835138 (Task 2)

---
*Phase: 03-meta-api-client-output-rendering*
*Completed: 2026-04-03*
