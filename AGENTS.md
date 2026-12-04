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

### Image build (`image-build/`)

A separate nested Go module — excluded from the root module's `./...`
patterns, so root builds and tests are unaffected. `main.go` is Caddy's
own entry point (`cmd/caddy/main.go` in the caddy repo) plus the blank
import of this plugin and the `time/tzdata` embed; its `go.mod` pins
`caddy/v2 v2.11.9` and the same two fork replaces as the root. The
`Containerfile` cross-compiles it natively per target architecture
(Caddy is pure Go — no QEMU) and drops the binary into the stock
`caddy:2` runtime image. Rationale, the drift check, and the bump
procedure: `docs/ci.md` → "The manual Caddy build".

### Dependency chain

```
Caddy (core)  →  this module (dns.providers.hostup)  →  github.com/libdns/hostup  →  libdns
```

This module provides Caddy integration (registration, config parsing, env var replacement). All DNS record CRUD is handled by `github.com/libdns/hostup`.

### Key types

- **`Provider`** — embeds `*libdns_hostup.Provider`, implements `caddy.Provisioner` and `caddyfile.Unmarshaler`
- **`libdns_hostup.Provider`** — standalone libdns provider with `APIToken` and lazy `ensureClient()` init

## Conventions & Gotchas

- **`caddy/v2` at `v2.11.9`** — bumped from v2.11.4 (previously v2.4.1). Requires Go 1.27.4+ (`go 1.27.4` directive).
- **`quic-go` at `v0.64.1`** — newest upstream is v0.66.0, but v0.65.0+ moved `qlog.DefaultConnectionTracer` out of `http3/qlog`, breaking caddy v2.11.9. Do not bump past v0.64.x until caddy does.
- **`github.com/libdns/hostup` at `v0.3.0`** — sourced from the GitHub fork `github.com/snugmo/libdns-hostup` (still declares module path `github.com/libdns/hostup`; canonical repo: codeberg `r5t/libdns-hostup`), wired up with `replace github.com/libdns/hostup => github.com/snugmo/libdns-hostup v0.3.0` in `go.mod` (and mirrored in the gitignored `go.work`). Do not remove the replace: the module path has no GitHub repository at all, so the fork is the only source.
- **`image-build/` mirrors the root pins** — its `go.mod` carries the same caddy require and both replaces; when bumping caddy or the libdns fork, bump them in *both* modules and re-run `go mod tidy` in `image-build/` (the build-image workflow fails if the caddy pin drifts). Note the local gitignored `go.work` does not list `image-build/`, so `go` commands run there execute in workspace mode and ignore the module-level `caddy-dns/hostup` replace (resolving it to the root module) — use `GOWORK=off` for builds in that directory; CI has no `go.work` and is unaffected.
- **`Provision()` does env var replacement** — uses `caddy.NewReplacer().ReplaceAll()` to resolve `{env.VAR}` syntax in `APIToken`.
- **Interface guards at bottom of `module.go`** — verify `Provider` implements `caddyfile.Unmarshaler` and `caddy.Provisioner`.
- **`UnmarshalCaddyfile` enforces single API token** — rejects extra args and duplicate `api_token` directives.
- **No integration tests in this repo** — integration tests (13 tests, `-tags=integration`) live in `github.com/libdns/hostup`.
- **LICENSE** — MIT, Copyright (c) 2026 Joakim Nohlgård.

## Cross-repo context

The module path follows the `caddy-dns` GitHub org's convention (30 sibling DNS provider plugins, each in its own repo), but this plugin's repo lives on Codeberg (`r5t/caddy-dns-hostup`) — there is no `hostup` repo in the org, so the declared path `github.com/caddy-dns/hostup` does not resolve, and the GitHub mirror `snugmo/caddy-dns-hostup` serves it to the Go proxy (which is why both `go.mod` files replace it). Each provider follows the same pattern: embed a `libdns` provider, implement `Provision()` + `UnmarshalCaddyfile()`, register with Caddy.

The underlying DNS provider logic lives in `github.com/libdns/hostup` — see its `AGENTS.md` for details on API client, record conversion, zone resolution, and integration tests.
