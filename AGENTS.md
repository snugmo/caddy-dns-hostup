# AGENTS.md

## Project Overview

Caddy DNS provider plugin for **HostUp** (hostup.se). Multi-file Go module that wraps `libdns/template.Provider` and registers as `dns.providers.hostup`. Implements full DNS record CRUD via the HostUp API for ACME DNS challenges.

**Status**: Phases 1-8 complete. Phase 8 (integration tests) — 13 tests against real HostUp API via `-tags=integration`.

## Commands

| Task | Command |
|------|---------|
| Build | `go build ./...` |
| Vet | `go vet ./...` |
| Format | `gofmt -w .` |
| Tidy deps | `go mod tidy` |
| Test | `go test -v ./...` (30 tests, ~0.7s) |
| Integration | `HOSTUP_API_TOKEN=xxx go test -v -tags=integration -run TestIntegration ./...` (13 tests, ~60s) |
| Lint | `/go/bin/golangci-lint run` (v2.12.2, go1.26.3) |

## Architecture

Multi-file Go module (~2327 lines total, ~1630 lines of tests):

| File | Lines | Purpose |
|------|-------|---------|
| `module.go` | 76 | Caddy module registration, `Provider` struct, `Provision()`, `UnmarshalCaddyfile()` |
| `client.go` | 210 | `APIClient` — HTTP client with Bearer auth, JSON handling, retry logic (429/5xx), RFC 7807 errors |
| `records.go` | 100 | Record type mapping: `toLibdnsRecord()`, `toHostupRecord()`, MX value parsing, API structs |
| `zone.go` | 154 | Zone resolution (`getZoneID()` with in-memory cache), CRUD: `getRecords()`, `createRecord()`, `updateRecord()`, `deleteRecord()` |
| `provider.go` | 157 | libdns interface: `GetRecords`, `AppendRecords`, `SetRecords`, `DeleteRecords` |
| `*_test.go` | 1166 | Unit tests with `httptest.Server` mocks (30 tests total) |
| `integration_test.go` | 464 | Integration tests against real HostUp API (13 tests, `-tags=integration`) |

### Dependency chain

```
Caddy (core)  →  this module (dns.providers.hostup)  →  libdns/template  →  libdns
```

This module provides Caddy integration (registration, config parsing, env var replacement). The `libdns` package defines the DNS provider interfaces. All DNS record CRUD is handled by this module's `APIClient`.

### Key types

- **`Provider`** — embeds `*libdnstemplate.Provider`, holds `*APIClient`, implements Caddy interfaces
- **`APIClient`** — HTTP client with retry logic, zone cache, JSON request/response handling
- **`hostupRecord`** — API record struct matching HostUp JSON format
- **`zoneCache`** — thread-safe in-memory cache for zone name → ID mappings

## Conventions & Gotchas

- **`caddy/v2` at `v2.11.4`** — bumped from v2.4.1. Fully compatible with Go 1.25+.
- **`libdns` at `v1.1.1`** — `Record` is now an interface with `RR() RR` method. `RR` struct has `Name`, `TTL`, `Type`, `Data` fields (no `ID`, no `Value`).
- **`libdns/template` at `v1.0.0`** — updated for libdns v1.x Record interface.
- **HostUp uses zone IDs, not names** — every operation requires resolving zone name → ID first.
- **Zone cache is in-memory only** — no TTL or eviction; safe for single-process Caddy usage.
- **`Provision()` creates `APIClient`** — tests inject mock clients by setting `p.client` directly.
- **Interface guards at bottom of `module.go`** — verify `Provider` implements `caddyfile.Unmarshaler` and `caddy.Provisioner`.
- **`UnmarshalCaddyfile` enforces single API token** — rejects extra args and duplicate `api_token` directives.
- **LICENSE updated** — MIT, Copyright (c) 2026 caddy-dns.
- **Integration tests** — require `HOSTUP_API_TOKEN` env var and `-tags=integration` build tag. Tests use `peach-hat.se` domain and clean up after themselves (unique record names with nanosecond timestamps).

## Cross-repo context

This repo lives under the `caddy-dns` GitHub organization, which maintains DNS provider plugins for Caddy. Each provider follows the same pattern: embed a `libdns` provider, implement `Provision()` + `UnmarshalCaddyfile()`, register with Caddy.
