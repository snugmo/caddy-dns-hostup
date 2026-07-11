# AGENTS.md

## Project Overview

Caddy DNS provider plugin for **HostUp** (hostup.se). Multi-file Go module that wraps `libdns/template.Provider` and registers as `dns.providers.hostup`. Implements full DNS record CRUD via the HostUp API for ACME DNS challenges.

**Status**: Phases 1-6 complete (module setup, config, API client, record mapping, zone resolution, libdns methods). Phase 7 (build verification) passing. Phase 8 (integration tests) pending.

## Commands

| Task | Command |
|------|---------|
| Build | `go build ./...` |
| Vet | `go vet ./...` |
| Format | `gofmt -w .` |
| Tidy deps | `go mod tidy` |
| Test | `go test -v ./...` (48 tests, ~0.7s) |
| Lint | `golangci-lint run` (if installed) |

## Architecture

Multi-file Go module (~1932 lines total, ~962 lines of tests):

| File | Lines | Purpose |
|------|-------|---------|
| `module.go` | 76 | Caddy module registration, `Provider` struct, `Provision()`, `UnmarshalCaddyfile()` |
| `client.go` | 212 | `APIClient` — HTTP client with Bearer auth, JSON handling, retry logic (429/5xx), RFC 7807 errors |
| `records.go` | 101 | Record type mapping: `toLibdnsRecord()`, `toHostupRecord()`, MX value parsing, API structs |
| `zone.go` | 179 | Zone resolution (`getZoneID()` with in-memory cache), CRUD: `getRecords()`, `createRecord()`, `updateRecord()`, `deleteRecord()` |
| `provider.go` | 175 | libdns interface: `GetRecords`, `AppendRecords`, `SetRecords`, `DeleteRecords` |
| `*_test.go` | 962 | Unit tests with `httptest.Server` mocks (17 client, 8 records, 7 zone, 6 provider, 8 module) |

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

- **`caddy/v2` pinned to `v2.4.1`** — do NOT upgrade (per README developer instructions). Only upgrade `libdns` and non-Caddy deps.
- **`libdns` at `v0.2.0`** — uses simple `Record` struct (ID, Type, Name, Value, TTL). No type-specific structs.
- **MX priority encoded in Value** — format `"priority target"` (e.g., `"10 mail.example.com"`) since libdns v0.2.0 has no priority field.
- **HostUp uses zone IDs, not names** — every operation requires resolving zone name → ID first.
- **Zone cache is in-memory only** — no TTL or eviction; safe for single-process Caddy usage.
- **`Provision()` creates `APIClient`** — tests inject mock clients by setting `p.client` directly.
- **Interface guards at bottom of `module.go`** — verify `Provider` implements `caddyfile.Unmarshaler` and `caddy.Provisioner`.
- **`UnmarshalCaddyfile` enforces single API token** — rejects extra args and duplicate `api_token` directives.
- **LICENSE updated** — MIT, Copyright (c) 2026 caddy-dns.

## Cross-repo context

This repo lives under the `caddy-dns` GitHub organization, which maintains DNS provider plugins for Caddy. Each provider follows the same pattern: embed a `libdns` provider, implement `Provision()` + `UnmarshalCaddyfile()`, register with Caddy.
