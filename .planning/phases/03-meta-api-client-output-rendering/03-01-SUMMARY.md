---
phase: 03-meta-api-client-output-rendering
plan: 01
subsystem: api
tags: [resty, http-client, retry, rate-limit, token-expiry, error-normalization, meta-api]

requires:
  - phase: 03-meta-api-client-output-rendering
    provides: wave 0 stub tests and resty dependency
provides:
  - Resty-based HTTP client with retry, rate limit detection, token expiry handling
  - Error normalizer mapping Meta API errors to CLI error schema with exit codes
  - Common API response types (MetaErrorResponse, GraphResponse)
affects: [04-pages-commands, 05-posts-commands]

tech-stack:
  added: [resty.dev/v3 v3.0.0-beta.6]
  patterns: [functional-options-client, error-normalizer-middleware, rate-limit-header-parsing]

key-files:
  created:
    - internal/meta/client.go
    - internal/meta/errors.go
    - internal/meta/types.go
  modified:
    - internal/meta/client_test.go
    - internal/meta/errors_test.go
    - go.mod
    - go.sum

key-decisions:
  - "Exported ParseRateUsageHeader for testability and future use in rate limit observability"
  - "Used resty AddResponseMiddleware (v3 API) instead of OnAfterResponse (v2 pattern)"
  - "Retry condition checks both HTTP status codes and normalized Meta error retryable flag"

patterns-established:
  - "Functional options pattern for Client configuration (WithBaseURL, WithVerbose, WithRetryCount)"
  - "Error normalizer as single point of Meta-to-CLI error mapping"
  - "Rate limit header parsing with max metric selection"

requirements-completed: [R7.1, R7.2, R7.3, R7.4, R4.4, R4.6]

duration: 10min
completed: 2026-04-10
---

# Phase 3 Plan 01: Meta API Client Summary

**Resty v3 HTTP client with exponential backoff retry, Meta rate limit header parsing at 80% threshold, token expiry detection (code 190/463), and error normalization with deterministic exit codes**

## Performance

- **Duration:** 10 min
- **Started:** 2026-04-10T11:58:38Z
- **Completed:** 2026-04-10T12:09:01Z
- **Tasks:** 2
- **Files modified:** 6

## Accomplishments
- Error normalizer maps all Meta API error codes to CLI error schema with code, message, retryable, and exit code
- HTTP client retries on 5xx/429/transient errors with exponential backoff (1s initial, 10s max)
- Rate limit headers (X-App-Usage, X-Page-Usage) parsed and trigger backoff above 80% usage
- Token expiry (190/463) detected and returns "please re-authenticate" message
- Permission errors (200) include missing scope context in message
- All 17 tests GREEN, go vet clean

## Task Commits

Each task was committed atomically:

1. **Task 1: Implement error normalizer and types** - `542eb92` (feat)
2. **Task 2: Implement resty HTTP client with retry and rate limits** - `456200c` (feat)

## Files Created/Modified
- `internal/meta/client.go` - Resty HTTP client with retry, rate limit, Get/Post/Delete methods
- `internal/meta/errors.go` - CLIError struct, NormalizeError, IsRetryableHTTPError, ParseRateUsageHeader
- `internal/meta/types.go` - MetaErrorResponse and GraphResponse types
- `internal/meta/client_test.go` - 11 tests: client creation, retry logic, backoff, rate limits, token expiry, permission errors, context cancellation
- `internal/meta/errors_test.go` - 6 tests: error code mapping, retryable flag, exit codes, token expired, permission denied, JSON output
- `go.mod` - Added resty.dev/v3 v3.0.0-beta.6

## Decisions Made
- Exported ParseRateUsageHeader for testability and future use in rate limit observability features
- Used resty v3 AddResponseMiddleware API instead of v2 OnAfterResponse pattern
- Retry condition checks both HTTP status codes (5xx, 429) and normalized Meta error retryable flag

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Re-added resty.dev/v3 dependency**
- **Found during:** Task 2 (client implementation)
- **Issue:** go.mod did not contain resty.dev/v3 despite 03-00 claiming to add it; `go mod tidy` had removed it since no code imported it at the time
- **Fix:** Ran `go get resty.dev/v3@latest` and `go mod tidy`
- **Files modified:** go.mod, go.sum
- **Verification:** All tests pass, `go vet` clean
- **Committed in:** 456200c (Task 2 commit)

**2. [Rule 1 - Bug] Exported parseRateUsageHeader function**
- **Found during:** Task 2 (client test implementation)
- **Issue:** Tests needed to call parseRateUsageHeader from external test package but function was unexported
- **Fix:** Renamed to ParseRateUsageHeader, updated all references in client.go and tests
- **Files modified:** internal/meta/errors.go, internal/meta/client.go
- **Verification:** All tests pass
- **Committed in:** 456200c (Task 2 commit)

---

**Total deviations:** 2 auto-fixed (1 blocking, 1 bug)
**Impact on plan:** Both auto-fixes necessary for functionality. No scope creep.

## Issues Encountered
None beyond documented deviations.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Meta API client ready for Pages and Posts command implementations
- Error normalization provides consistent error handling across all commands
- Rate limit detection prevents hitting Meta API limits
- Client functional options allow test server injection for unit tests
