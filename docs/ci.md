# CI

`.github/workflows/ci.yaml` runs on every push to `main` and is the standing gate for the branch; on every tag push, `.github/workflows/build-image.yml` builds and pushes the Caddy image and `.github/workflows/release.yaml` publishes a GitHub Release for the tag. This document holds the rationale for all three; keep it in sync when any workflow changes.

## ci.yaml

### Jobs

| Job | What it runs | When |
|---|---|---|
| `test` | `go test ./...` (11 unit tests, no network) | always |
| `lint` | golangci-lint v2.15.0 with the repo's `.golangci.yml` | always |

## build-image.yml

### Jobs

| Job | What it runs | When |
|---|---|---|
| `test` | `go test ./...` | always |
| `lint` | golangci-lint v2.15.0 | always |
| `build-image` | xcaddy build of the Containerfile, pushed to `ghcr.io/${{ github.repository }}` as `:tag` and `:latest` | after `test` only: a tagged commit whose unit tests fail does not produce an image. `lint` runs in parallel but does not block, so a tag with a lint failure is still shipped — lint stays advisory at release time, matching the sibling repos' design |

The `test` and `lint` jobs mirror ci.yaml verbatim — same pinned actions, commands, and linter version — so a commit that passes here passes there. The image job logs in to GHCR explicitly (`docker/login-action` with the workflow token): build-push-action v7 has no auth handling of its own, so without the login step the push attempts an anonymous token and fails with a 403 — the same explicit login flue's image workflow runs.

### The Caddy version pin

The Containerfile references the rolling `caddy:2` / `caddy:2-builder` images; the workflow replaces those references via build contexts with the version `go.mod` requires, stripping the leading `v` of the Go module version for the Docker tag form (`caddy:2.11.9`, `caddy:2.11.9-builder`). The pinned builder image carries the matching `CADDY_VERSION` env var, which is what pins the bare `xcaddy build` — so the compiled Caddy core is the go.mod version, not whatever `caddy:2` resolves to on build day.

The two build args follow the same source-of-truth pattern: `LIBDNS_PROVIDER_TAG` is read from `go.mod`'s replace directive (`github.com/libdns/hostup => github.com/snugmo/libdns-hostup v0.3.0`), so the libdns fork version in the image always matches the module's; `CADDY_DNS_PROVIDER_TAG` is the triggering tag, which the Containerfile's `--with github.com/caddy-dns/hostup=github.com/snugmo/caddy-dns-hostup@...` form fetches from the GitHub mirror of this repo — the module path `github.com/caddy-dns/hostup` does not exist on GitHub, so the indirection through the mirror is how the xcaddy build sources the plugin from this exact tagged commit.

The image tags keep the leading `v` of the git tag (`...:v0.1.0`, plus `latest`).

## release.yaml

### Jobs

| Job | What it runs | When |
|---|---|---|
| `test` | `go test ./...` | always |
| `lint` | golangci-lint v2.15.0 | always |
| `release` | publishes a GitHub Release for the tag (softprops/action-gh-release) | after `test` only |

Only `release` waits on `test`: the unit tests are what must pass before a tagged commit becomes a release. `lint` runs in parallel and does not block, so a tag push gets the same full picture as a push to `main` — without blocking the publish. (On a tag push, build-image.yml runs its own copies of `test` and `lint` in parallel: workflows cannot depend across each other, so the duplication is deliberate and costs a few seconds.)

The release carries no assets: this repo's artifacts are the Caddy image (pushed to GHCR by build-image.yml) and the Go module itself (consumed via `go get`/`go.mod`), so the release is a versioned marker with notes. The body is the annotated tag's message — the curated release notes; a lightweight tag (no message of its own) falls back to GitHub's auto-generated notes, a fallback rather than a substitute. In both cases the notes lead with the image reference in a code block (`ghcr.io/<repo>:<tag>`) so a reader can copy-paste it into a pull: the notes file starts with that block, and softprops places the body before the auto-generated notes, so the same file works prepended for a lightweight tag and as the whole body for an annotated one — the one position a single publish can guarantee for both tag types. One gotcha when authoring the tag: git ≥ 2.52 cleans annotated tag messages with `--cleanup=strip` by default, which drops every `#`-prefixed line — so markdown headings written into a tag message are lost unless the tag is created with `--cleanup=verbatim`. The `softprops/action-gh-release` pin is the same commit flue's and libdns-hostup's release workflows use; that commit is the repo's `v3.0.3` (verified 2026-12-04 — the floating `v3` tag has moved on since the pin was reviewed, which is why the SHA is what binds).

## Configuration choices

- **Runners pinned to `ubuntu-26.04`** — `ubuntu-latest` is a moving target (it migrated to 26.04 in stages from 2026-10-19; github.com/actions/runner-images#14748). The OS/kernel/toolchain under the build should be a reviewed, dated change rather than a silent one; adopt a newer runner deliberately in a later change.
- **Actions pinned to commit SHAs** — a mutable tag on a third-party repo is a supply-chain hole; the SHA makes each run auditable down to the exact action code that ran. The tag each SHA came from is kept in the trailing `# vN` comment next to it in the workflow. Re-pinning is a deliberate, reviewed change. The `checkout`, `setup-go`, `golangci-lint-action`, and `softprops/action-gh-release` pins match the sibling repos (flue, libdns-hostup); the `setup-buildx-action`, `login-action`, and `build-push-action` pins match flue's image workflow — the shared, reviewed pins are the provenance.
- **`persist-credentials: false` on every checkout** — nothing in the workflows pushes to the git remote, and the image job's build context is the workspace itself, so the GITHUB_TOKEN never sits in `.git/config` inside a directory that gets tarred into the image.
- **`permissions: contents: read` at the top level** — least privilege. A job that needs more gets an explicit job-level block, which *replaces* the top-level one, so it must re-list everything the job needs (the image job: `contents: read` plus `packages: write` for the GHCR push).
- **`go-version-file: go.mod`** — the toolchain follows the module's `go` directive instead of a version hardcoded in the workflow.
