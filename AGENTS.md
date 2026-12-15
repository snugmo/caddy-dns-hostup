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
| Workflow lint | `actionlint` (config: `.github/actionlint.yaml`) |
| Vuln check | `cd image-build && govulncheck ./...` (advisory in CI) |

## Architecture

Minimal Go module (~198 lines total, ~123 lines of tests):

| File | Lines | Purpose |
|------|-------|---------|
| `module.go` | 75 | Caddy module registration, `Provider` struct embedding `*libdns_hostup.Provider`, `Provision()` with env var replacement, `UnmarshalCaddyfile()`, interface guards |
| `module_test.go` | 123 | Unit tests for `Provision()` and `UnmarshalCaddyfile()` (11 tests total) |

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
- **`github.com/nlnwa/whatwg-url` is frozen at `v0.6.2`** — v0.7.0+ renamed the module to `github.com/nationallibraryofnorway/whatwg-url`; the old path still *serves* v0.7.0+ from the proxy, but those versions declare the new module path, so they cannot be required under the old path (`module declares its path as ... but was required as ...`). v0.6.2 is the last version usable at the old path, and a `replace` to the new path is rejected (same version used for two module paths). Harmless: `dunglas/go-urlpattern` (a caddy dep) already imports the renamed module, so the build uses the newest code under the new path and tidy drops the old-path require.
- **`go.step.sm/crypto` capped at `v0.91.0`, `smallstep/cli-utils` at `v0.12.2`** — crypto v0.92.0+ changes the jose API (drops `jwt.Builder.CompactSerialize`, changes `jose.Expected.Audience`), breaking `smallstep/certificates v0.30.2` — which is the newest release, so there is no upgrade path until caddy moves. cli-utils v0.13.0 requires crypto v0.92.0, so it is capped with it. Same class of pin as quic-go above: verify with `GOWORK=off go build ./...` in `image-build/` before bumping.
- **`github.com/libdns/hostup` at `v0.3.1`** — sourced from the GitHub fork `github.com/snugmo/libdns-hostup` (still declares module path `github.com/libdns/hostup`; canonical repo: codeberg `r5t/libdns-hostup`), wired up with `replace github.com/libdns/hostup => github.com/snugmo/libdns-hostup v0.3.1` in `go.mod` (and mirrored in the gitignored `go.work`). Do not remove the replace: the module path has no GitHub repository at all, so the fork is the only source.
- **`image-build/` mirrors the root pins** — its `go.mod` carries the same caddy require and both replaces; when bumping caddy or the libdns fork, bump them in *both* modules and re-run `go mod tidy` in `image-build/` (the build-image workflow fails if the caddy pin drifts). The image build overrides the `caddy-dns/hostup` replace with the checkout path (`/plugin` — the compiled plugin is the reviewed code, not a mirror-tag fetch); the runtime base is pinned by `BASE_IMAGE_DIGEST` (index digest of the caddy tag) in build-image.yml — re-resolve it when bumping caddy. Note the local gitignored `go.work` does not list `image-build/`, so `go` commands run there execute in workspace mode and ignore the module-level `caddy-dns/hostup` replace (resolving it to the root module) — use `GOWORK=off` for builds in that directory; CI has no `go.work` and is unaffected.
- **`Provision()` does env var replacement** — uses `caddy.NewReplacer().ReplaceAll()` to resolve `{env.VAR}` syntax in `APIToken`.
- **Interface guards at bottom of `module.go`** — verify `Provider` implements `caddyfile.Unmarshaler` and `caddy.Provisioner`.
- **`UnmarshalCaddyfile` enforces single API token** — rejects extra args and duplicate `api_token` directives.
- **SLSA Build L2 claim, aiming for L3** — the image build (hosted runners, control-plane-signed provenance via GitHub's attestation store) meets v1.2's L2 requirements; L3 is *not* claimed because GitHub's L3 recipe requires the build + attestation steps to live in a reusable workflow in a separate repo (docs/ci.md → "SLSA Build level" for the full reasoning and the path there).
- **CI supply-chain gates** — `govulncheck` (advisory, `continue-on-error`, against `image-build/`) and `actionlint` run in ci.yaml; both installed by version-pinned `go install`, no third-party actions. Dependabot (`.github/dependabot.yml`) proposes weekly gomod + github-actions PRs; it will propose the manually pinned deps above, which fail CI by design — close those PRs with a pointer here.
- **No integration tests in this repo** — integration tests (13 tests, `-tags=integration`) live in `github.com/libdns/hostup`.
- **LICENSE** — MIT, Copyright (c) 2026 Joakim Nohlgård.

## Cross-repo context

The module path follows the `caddy-dns` GitHub org's convention (100+ sibling DNS provider plugins, each in its own repo), but this plugin's repo lives on Codeberg (`r5t/caddy-dns-hostup`) — there is no `hostup` repo in the org, so the declared path `github.com/caddy-dns/hostup` does not resolve, and the GitHub mirror `snugmo/caddy-dns-hostup` serves it to the Go proxy (which is why both `go.mod` files replace it). Each provider follows the same pattern: embed a `libdns` provider, implement `Provision()` + `UnmarshalCaddyfile()`, register with Caddy.

The underlying DNS provider logic lives in `github.com/libdns/hostup` — see its `AGENTS.md` for details on API client, record conversion, zone resolution, and integration tests.
