---
phase: 01
plan: 02
subsystem: keyring-storage
tags: [keyring, encryption, os-keyring, fallback, multi-account]
dependency_graph:
  requires: [root-command, global-flags]
  provides: [keyring-backend-interface, keyring-store, encrypted-file-backend, secret-service-backend]
  affects: [internal/keyring]
tech_stack:
  added: [go-keyring@v0.2.8, crypto/aes, crypto/cipher, crypto/rand]
  patterns: [backend-abstraction, aes-256-gcm, auto-fallback-detection]
key_files:
  created: [internal/keyring/types.go, internal/keyring/secret_service.go, internal/keyring/file.go, internal/keyring/keyring.go, internal/keyring/keyring_test.go, internal/keyring/mocks/KeyringBackend.go, internal/keyring/mocks/Store.go]
  modified: [.mockery.yaml, go.mod, go.sum]
decisions:
  - SecretServiceBackend wraps zalando/go-keyring with ErrBackendUnavailable detection for D-Bus failures
  - EncryptedFileBackend uses AES-256-GCM with random 32-byte key stored at ~/.fbcli/keyring-key (0600 perms)
  - NewKeyringStore probes SecretService with a test Get; falls back to encrypted file on connection error
  - Key pattern fbcli/{account}/{key-type} sanitized to dashes for file paths to prevent directory traversal
  - mockery config updated from v2 format to v3 package-based format
metrics:
  duration: 9m
  completed: 2026-04-02
  tasks: 3
  files: 10
---

# Phase 01 Plan 02: Keyring Storage with OS Backend and Encrypted File Fallback Summary

OS keyring storage with zalando/go-keyring primary backend and AES-256-GCM encrypted file fallback for headless/CI environments. KeyringStore provides multi-account credential management with fbcli/{account}/{key-type} key namespacing.

## Tasks Completed

| Task | Name | Commit | Files |
|------|------|--------|-------|
| 01-02-01 | Define keyring types and interfaces | 833b0f1 | internal/keyring/types.go |
| 01-02-02 | Implement SecretServiceBackend and EncryptedFileBackend | dbac9b7 | internal/keyring/secret_service.go, internal/keyring/file.go, go.mod, go.sum |
| 01-02-03 | Implement KeyringStore with backend selection and tests | d8b51b0 | internal/keyring/keyring.go, internal/keyring/keyring_test.go, internal/keyring/mocks/KeyringBackend.go, internal/keyring/mocks/Store.go, .mockery.yaml |

## What Was Built

### KeyringBackend Interface
- `Get(service, key string) (string, error)` - retrieve value
- `Set(service, key, value string) error` - store value
- `Delete(service, key string) error` - remove value
- Service constant: `fbcli`

### SecretServiceBackend
- Wraps `github.com/zalando/go-keyring` for OS keyring access
- Pure Go, no CGO - works with CGO_ENABLED=0
- Detects D-Bus connection errors and returns `ErrBackendUnavailable`
- Distinguishes "not found" from "backend unavailable" errors

### EncryptedFileBackend
- AES-256-GCM authenticated encryption for values at rest
- Encryption key auto-generated at `~/.fbcli/keyring-key` (32 bytes, 0600 perms)
- Encrypted values stored at `~/.fbcli/keys/{service}-{key}.enc` (0600 perms)
- Nonce generated with `crypto/rand`, prepended to ciphertext
- Key names sanitized (slashes to dashes) to prevent directory traversal

### KeyringStore
- Store interface with GetUserToken, SetUserToken, GetPageToken, SetPageToken, ListAccounts, AddAccount, RemoveAccount
- Auto-detection: probes SecretService first, falls back to encrypted file on D-Bus error
- Explicit override: `NewKeyringStore("file", nil)` skips SecretService entirely
- Account list stored as JSON array at key `fbcli/accounts`
- Key pattern: `{account}/user-token`, `{account}/{pageID}/page-token`

### Error Types
- `ErrBackendUnavailable` - Secret Service D-Bus connection failure
- `ErrKeyNotFound` - requested key does not exist
- `ErrInvalidKey` - malformed key format

### Mocks
- `mocks/KeyringBackend.go` - mock for KeyringBackend interface
- `mocks/Store.go` - mock for Store interface

## Encryption Scheme

AES-256-GCM (Galois/Counter Mode) provides both confidentiality and authenticity:
- 256-bit key stored at `~/.fbcli/keyring-key`
- 96-bit random nonce per encryption (crypto/rand)
- Nonce prepended to ciphertext: `[nonce][ciphertext][auth-tag]`
- Base64 encoded before writing to disk
- No plaintext credentials ever written to disk

## Test Coverage

30 tests, 71% coverage. The 29% uncovered is the SecretServiceBackend's Get/Set/Delete methods that call the real OS keyring via `go-keyring` - these cannot be unit-tested without a running keyring daemon. The KeyringBackend interface allows consumers to use generated mocks instead.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] mockery v2 config incompatible with v3**
- Found during: Task 01-02-03
- Issue: `.mockery.yaml` used v2 keys (`with-expecter`, `outpkg`) which v3 rejects
- Fix: Rewrote config in v3 package-based format
- Files modified: .mockery.yaml
- Commit: d8b51b0

**2. [Rule 3 - Blocking] go-keyring not actually in go.mod**
- Found during: Task 01-02-02
- Issue: 01-01 summary listed go-keyring as added but it was not in go.mod
- Fix: `go get github.com/zalando/go-keyring@v0.2.8`
- Files modified: go.mod, go.sum
- Commit: dbac9b7

**3. [Rule 1 - Bug] Unused import in keyring.go**
- Found during: Task 01-02-03
- Issue: `"os"` imported but not used in keyring.go
- Fix: Removed unused import
- Commit: d8b51b0

## Known Stubs

None - all functionality is fully implemented.

## Self-Check: PASSED

- All 7 created files verified present
- All 3 commits verified in git log (833b0f1, dbac9b7, d8b51b0)
- CGO_ENABLED=0 build passes
- No CGO imports in keyring package
- No plaintext credential storage
