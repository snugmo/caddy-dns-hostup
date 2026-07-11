# AGENTS.md

## Project Overview

Caddy DNS provider plugin for **HostUp**. Single-file Go module that wraps a `libdns` provider and registers it as a Caddy module (`dns.providers.hostup`).

## Commands

| Task | Command |
|------|---------|
| Build | `go build ./...` |
| Vet | `go vet ./...` |
| Format | `gofmt -w .` |
| Tidy deps | `go mod tidy` |
| Lint | `golangci-lint run` (if installed) |

No test suite exists. No Makefile, CI config, or build scripts.

## Architecture

- **`module.go`** — the entire codebase. Defines `Provider` which embeds `*libdns/template.Provider`.
- **`init()`** registers the module with Caddy's registry.
- **`CaddyModule()`** returns module ID `dns.providers.template` (TODO: rename to `hostup`).
- **`Provision()`** runs at startup — currently returns `TODO: not implemented`.
- **`UnmarshalCaddyfile()`** parses Caddyfile directives for the provider.

### Dependency chain

```
Caddy (core)  →  this module (dns.providers.hostup)  →  libdns/template (DNS provider logic)
```

The `libdns` package handles all DNS record CRUD. This module only provides Caddy integration (registration, config parsing, token replacement).

## Conventions & Gotchas

- **Module name in `go.mod` is still `github.com/caddy-dns/template`** — must be renamed to `github.com/caddy-dns/hostup`.
- **Package name is `template`** — should be `hostup`.
- **`CaddyModule().ID` is `dns.providers.template`** — should be `dns.providers.hostup`.
- **`Provision()` returns `fmt.Errorf("TODO: not implemented")`** — the module will fail at runtime until this is implemented.
- **`caddy/v2` version is pinned to `v2.4.1`** — do not upgrade it (per README developer instructions). Only upgrade `libdns` and other non-Caddy deps.
- **LICENSE has placeholder `<YEAR AND NAME>`** — must be updated before publishing.
- **Interface guards at bottom of `module.go`** verify `Provider` implements `caddyfile.Unmarshaler` and `caddy.Provisioner` — keep these when adding methods.
- **`UnmarshalCaddyfile` enforces single API token** — rejects extra args and duplicate `api_token` directives.

## Cross-repo context

This repo lives under the `caddy-dns` GitHub organization, which maintains DNS provider plugins for Caddy. Each provider follows the same pattern: embed a `libdns` provider, implement `Provision()` + `UnmarshalCaddyfile()`, register with Caddy.
