# AGENTS.md

## Project Overview

Caddy DNS provider plugin for **HostUp** (hostup.se). Thin Caddy wrapper around `github.com/libdns/hostup` that registers as `dns.providers.hostup`. All DNS record CRUD logic lives in the libdns module.

**Status**: Complete. 11 unit tests covering Caddy module registration, provisioning, and Caddyfile parsing.

## Commands

| Task | Command |
|------|---------|
| Build | `go build ./...` |
| Vet | `go vet ./...` |
| Format | `gofmt -w .` |
| Tidy deps | `go mod tidy` |
| Test | `go test -v ./...` (11 tests, ~0.1s) |
| Lint | `/go/bin/golangci-lint run` (v2.15.0, go1.27.4) |

## Architecture

Minimal Go module (~191 lines total, ~126 lines of tests):

| File | Lines | Purpose |
|------|-------|---------|
| `module.go` | 75 | Caddy module registration, `Provider` struct embedding `*libdns_hostup.Provider`, `Provision()` with env var replacement, `UnmarshalCaddyfile()`, interface guards |
| `module_test.go` | 126 | Unit tests for `Provision()` and `UnmarshalCaddyfile()` (11 tests total) |

### Dependency chain

```
Caddy (core)  →  this module (dns.providers.hostup)  →  github.com/libdns/hostup  →  libdns
```

This module provides Caddy integration (registration, config parsing, env var replacement). All DNS record CRUD is handled by `github.com/libdns/hostup`.

### Key types

- **`Provider`** — embeds `*libdns_hostup.Provider`, implements `caddy.Provisioner` and `caddyfile.Unmarshaler`
- **`libdns_hostup.Provider`** — standalone libdns provider with `APIToken` and lazy `ensureClient()` init

## Conventions & Gotchas

- **`caddy/v2` at `v2.11.9`** — bumped from v2.11.4 (previously v2.4.1). Requires Go 1.27+ (`go 1.27.3` directive).
- **`quic-go` at `v0.64.1`** — newest upstream is v0.66.0, but v0.65.0+ moved `qlog.DefaultConnectionTracer` out of `http3/qlog`, breaking caddy v2.11.9. Do not bump past v0.64.x until caddy does.
- **`github.com/libdns/hostup` at `v0.3.0`** — sourced from the GitHub fork `github.com/snugmo/libdns-hostup` (still declares module path `github.com/libdns/hostup`), wired up with `replace github.com/libdns/hostup => github.com/snugmo/libdns-hostup v0.3.0` in `go.mod` (and mirrored in the gitignored `go.work`). Do not remove the replace: upstream does not serve v0.3.0.
- **`Provision()` does env var replacement** — uses `caddy.NewReplacer().ReplaceAll()` to resolve `{env.VAR}` syntax in `APIToken`.
- **Interface guards at bottom of `module.go`** — verify `Provider` implements `caddyfile.Unmarshaler` and `caddy.Provisioner`.
- **`UnmarshalCaddyfile` enforces single API token** — rejects extra args and duplicate `api_token` directives.
- **No integration tests in this repo** — integration tests (13 tests, `-tags=integration`) live in `github.com/libdns/hostup`.
- **LICENSE** — MIT, Copyright (c) 2026 Joakim Nohlgård.

## Cross-repo context

This repo lives under the `caddy-dns` GitHub organization, which maintains DNS provider plugins for Caddy. Each provider follows the same pattern: embed a `libdns` provider, implement `Provision()` + `UnmarshalCaddyfile()`, register with Caddy.

The underlying DNS provider logic lives in `github.com/libdns/hostup` — see its `AGENTS.md` for details on API client, record conversion, zone resolution, and integration tests.
