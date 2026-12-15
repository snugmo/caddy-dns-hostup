# CI

`.github/workflows/ci.yaml` runs on every push to `main` and is the standing gate for the branch; on every tag push, `.github/workflows/build-image.yml` builds and pushes the Caddy image and `.github/workflows/release.yaml` publishes a GitHub Release for the tag. This document holds the rationale for all three; keep it in sync when any workflow changes.

## ci.yaml

### Jobs

| Job | What it runs | When |
|---|---|---|
| `test` | `go mod verify` + `go test ./...` (11 unit tests, no network) + advisory `govulncheck` | always |
| `lint` | golangci-lint v2.15.0 with the repo's `.golangci.yml` + `actionlint` | always |

The `test` job also runs `govulncheck` against `image-build/` — its module graph is what compiles into the shipped binary (the root module's is a subset). It is **advisory** (`continue-on-error`) while the baseline is established; flip it to blocking once clean and a new advisory should gate `main`. The `lint` job also runs `actionlint` over the workflows (config: `.github/actionlint.yaml`, declaring the `ubuntu-26.04` runner label — same file apse carries). Both tools are installed by version-pinned `go install` rather than third-party actions: the module proxy verifies via the checksum DB, so nothing unreviewed executes (same pattern as apse's CI).

## build-image.yml

### Jobs

| Job | What it runs | When |
|---|---|---|
| `test` | `go mod verify` + `go test ./...` | always |
| `lint` | golangci-lint v2.15.0 | always |
| `build-image` | native cross-compile of the committed `image-build/` module, pushed to `ghcr.io/${{ github.repository }}` as `:tag` and `:latest` for `linux/amd64` and `linux/arm64` | after `test` only: a tagged commit whose unit tests fail does not produce an image. `lint` runs in parallel but does not block, so a tag with a lint failure is still shipped — lint stays advisory at release time, matching the sibling repos' design |

The `test` and `lint` jobs mirror ci.yaml verbatim — same pinned actions, commands, and linter version — so a commit that passes here passes there. The image job logs in to GHCR explicitly (`docker/login-action` with the workflow token): build-push-action v7 has no auth handling of its own, so without the login step the push attempts an anonymous token and fails with a 403 — the same explicit login flue's image workflow runs.

### The manual Caddy build

The image is not built with xcaddy: the standalone xcaddy module no longer exists (the caddyserver/xcaddy repo stopped at v0.4.7 and its `github.com/caddyserver/xcaddy/v2` path is not on the Go proxy), and the only xcaddy left is baked into the per-arch `caddy:2-builder` images — building with it means the plugin compiles through a module xcaddy generates at build time, which is invisible to review. Instead the build follows the manual procedure xcaddy's README recommends: take Caddy's own entry point, add a blank import for each plugin, and run `go build`.

That procedure lives in the committed `image-build/` module. Its `main.go` is Caddy's entry point (`cmd/caddy/main.go` in the caddy repo) plus the blank import of this plugin and the `time/tzdata` embed the alpine runtime needs; its `go.mod` pins everything that lands in the binary — `github.com/caddyserver/caddy/v2 v2.11.9` as a require, and the two fork replaces (`github.com/caddy-dns/hostup` → this repo's GitHub mirror, `github.com/libdns/hostup` → `github.com/snugmo/libdns-hostup v0.3.1`). Being a nested module, `image-build/` is excluded from the root module's `./...` patterns, so the two coexist and the root's tests and builds are unaffected.

The Containerfile builds it in two stages. The first is a `golang:${GO_VERSION}` builder pinned to `--platform=$BUILDPLATFORM`, where `GO_VERSION` is the `go` directive from the root `go.mod`, resolved by the workflow. The plugin is compiled **from the checkout**: the stage copies the root module's `go.mod`/`go.sum`/`module.go` to `/plugin` and overrides image-build's mirror replace with that local path, so the compiled plugin is exactly the reviewed code in the build context — no fetch from the (mutable-tagged, sync-assumed) GitHub mirror in the artifact's trust path. (The mirror replace stays in the committed `image-build/go.mod` for local development; the libdns replace is *not* overridden — replaces in non-main modules are ignored, so image-build's own replace is what resolves `libdns/hostup` in the image build.) The build then cross-compiles for the target with `CGO_ENABLED=0` and caddy's own `nobadger,nomysql,nopgx` build tags. Caddy is pure Go, so every target architecture compiles natively on the build host — no QEMU emulation. The second stage is the stock `caddy:2` runtime for the target arch (multi-arch on Docker Hub) with only `/usr/bin/caddy` swapped. It asserts the embedded Caddy version itself — `org.opencontainers.image.version` LABEL and `CADDY_VERSION` ENV, fed from the same resolved go.mod pin — instead of inheriting the base image's metadata, which describes the base's binary, the one this build replaces.

The rolling `caddy:2` reference in the Containerfile is replaced by the workflow via build-contexts with the version the root `go.mod` requires (leading `v` stripped for the Docker tag: `caddy:2.11.9`) — and pinned by **multi-arch index digest**, not by the mutable tag: `BASE_IMAGE_DIGEST` in the workflow (resolved from the registry API on 2026-12-15) is what the runtime stage consumes, and a verify step confirms `caddy:<version>` still resolves to that digest, failing the build if the tag moved upstream or the constant went stale. The Resolve step still fails the build if `image-build/go.mod`'s caddy pin has drifted from the root one. Bumping Caddy (or the libdns fork) means bumping the require/replace in both `go.mod` files, re-running `go mod tidy` in `image-build/`, and re-resolving the new caddy tag's index digest into `BASE_IMAGE_DIGEST` — the drift check and the digest verify are the guards against getting any of those wrong. The build pushes `linux/amd64` and `linux/arm64`, so the GHCR tag is a multi-arch manifest.

The image tags keep the leading `v` of the git tag (`...:v0.1.0`, plus `latest`).

### SLSA Build level

**Current claim: SLSA Build Level 2** (v1.2 spec — verified 2026-12-15 that v1.2 is the approved current version; the v1.0 requirements page is marked Retired). The image is built by a scripted, version-controlled workflow on GitHub-hosted runners — the producer duties: an appropriate build platform, a consistent build process, and provenance distributed to consumers via GitHub's attestation store and the registry referrers. The provenance attestation meets v1.2's "Authentic": it is generated and signed by GitHub's attestation service (control plane) under the workflow's OIDC identity — signing material no build step can reach — and consumers verify it with `gh attestation verify`; the only tenant-provided field is the subject digest, which L2/L3 explicitly allow. Isolation strength: "Hosted".

**Not claimed: Level 3.** The platform-side ingredients are in place — ephemeral hosted runners (no cross-build persistence; this repo uses no `actions/cache`, and the Containerfile's buildx cache mounts are per-run and empty on each fresh runner, so there is no cache-poisoning surface), and provenance signing entirely service-side. What is missing is GitHub's own L3 recipe ("Using artifact attestations and reusable workflows to achieve SLSA v1 Build Level 3"): the build and attestation-generating steps must live in a **reusable workflow in a separate, trusted repository**, so provenance generation sits in a different trust domain than the source repo, with consumers verifying via `--signer-workflow`. Here, build and attestation live in the same repo as the code. **We are aiming for L3, but are not there yet**: the path is extracting build-image.yml's build + attestation steps into a reusable workflow in a separate repo that this repo calls with the tag ref. Until that happens the claim stays at L2.

Scope footnotes: L3 does not require hermetic builds (the spec treats hermeticity as a future direction), so the build's network fetches do not preclude it — dependency integrity is covered by go.sum pinning and the digest-pinned base image. And SLSA's **Source track** is a separate claim, not made here (tag/branch protection rules are not yet configured on the repo).

### Attestations and signing on the image

The image is **signed** with Sigstore keyless cosign — the webhook-hostup pattern verbatim: `cosign sign --recursive` (manifest list plus each per-platform child) under the workflow's GitHub OIDC identity, then `cosign verify` against that identity's certificate-identity/issuer, so a signature that does not verify fails the run. The `sigstore/cosign-installer` SHA pin and `cosign-release` match webhook-hostup's (and apse's installer pin). The digest cosign signs is confirmed to be the manifest-list digest (build-push-action's output, with a tag-resolution fallback); note our image tags keep the leading `v`, unlike webhook-hostup's. Consumers verify with `cosign verify ghcr.io/<repo>:<tag> --certificate-identity-regexp 'https://github.com/<repo>/.*' --certificate-oidc-issuer 'https://token.actions.githubusercontent.com'`.

Three attestation layers, in two stores:

1. **Registry-side referrers (GHCR)** — the push attaches the provenance attestation (`provenance` defaults to `true` in build-push-action v4+) and an explicit `sbom: true` SBOM to the manifest, attached per platform by BuildKit. These ride the registry push and need only `packages: write`. Inspect with `docker buildx imagetools inspect --provenance ghcr.io/<repo>:<tag>` or the GHCR package page.
2. **GitHub's attestation store** — two statements from the same reviewed pin (`actions/attest` v4.2.2, the sibling repos' pin; v4 is the unified action superseding `attest-build-provenance`/`attest-sbom`, its mode picked by inputs): a **SLSA build provenance** statement (subject inputs, no `sbom-path` — auto-generated; on GitHub-hosted runners this backs an SLSA Build L3 claim), and the **SBOM** statement from the sibling-repo pattern: `anchore/sbom-action` (same pin apse and webhook-hostup use) scans the pushed image with syft into `sbom.spdx.json`, uploading nothing, and `actions/attest` attests it — both bound to the image's digest via `subject-name`/`subject-digest`, the image analogue of apse's binary-subject binding. Sigstore-keyless under the workflow's OIDC identity; queryable with `gh attestation verify`. Needs `id-token: write`, `attestations: write`, `artifact-metadata: write` on the job.
3. **Why the scan target is the image, not the checkout** — the requirement the SBOM must cover the Go dependencies that make up the newly built layer, not just base-image layers. Go embeds its full module list in the binary's `.go.buildinfo` section, which survives the Containerfile's `-trimpath -ldflags "-w -s"` (verified on a locally built binary: 165 `dep` entries). syft's Go cataloger reads that section from `/usr/bin/caddy` inside the image, so the SPDX output carries every `pkg:golang/...` dependency that was linked in, plus the base image's OS packages. The checkout scan the siblings use would instead describe the module graph (including unlinked test-only deps); the image is the honest subject for an image-only repo.

## release.yaml

### Jobs

| Job | What it runs | When |
|---|---|---|
| `test` | `go mod verify` + `go test ./...` | always |
| `lint` | golangci-lint v2.15.0 | always |
| `release` | publishes a GitHub Release for the tag (softprops/action-gh-release) | after `test` only |

Only `release` waits on `test`: the unit tests are what must pass before a tagged commit becomes a release. `lint` runs in parallel and does not block, so a tag push gets the same full picture as a push to `main` — without blocking the publish. (On a tag push, build-image.yml runs its own copies of `test` and `lint` in parallel: workflows cannot depend across each other, so the duplication is deliberate and costs a few seconds.)

The release carries no assets: this repo's artifacts are the Caddy image (pushed to GHCR by build-image.yml) and the Go module itself (consumed via `go get`/`go.mod`), so the release is a versioned marker with notes. The body is the annotated tag's message — the curated release notes; a lightweight tag (no message of its own) falls back to GitHub's auto-generated notes, a fallback rather than a substitute. In both cases the notes lead with the image reference in a code block (`ghcr.io/<repo>:<tag>`) so a reader can copy-paste it into a pull: the notes file starts with that block, and softprops places the body before the auto-generated notes, so the same file works prepended for a lightweight tag and as the whole body for an annotated one — the one position a single publish can guarantee for both tag types. One gotcha when authoring the tag: git ≥ 2.52 cleans annotated tag messages with `--cleanup=strip` by default, which drops every `#`-prefixed line — so markdown headings written into a tag message are lost unless the tag is created with `--cleanup=verbatim`. The `softprops/action-gh-release` pin is the repo's `v3.0.6` (re-pinned 2026-12-15 from v3.0.3 — the floating `v3` tag has moved on since the pin was reviewed, which is why the SHA is what binds).

## Configuration choices

- **Runners pinned to `ubuntu-26.04`** — `ubuntu-latest` is a moving target (it migrated to 26.04 in stages from 2026-10-19; github.com/actions/runner-images#14748). The OS/kernel/toolchain under the build should be a reviewed, dated change rather than a silent one; adopt a newer runner deliberately in a later change.
- **Actions pinned to commit SHAs** — a mutable tag on a third-party repo is a supply-chain hole; the SHA makes each run auditable down to the exact action code that ran. The tag each SHA came from is kept in the trailing `# vN` comment next to it in the workflow. Re-pinning is a deliberate, reviewed change. The pins were last re-reviewed against each action's newest release on 2026-12-15: eight of ten already sat at the newest commit; `docker/login-action` (→ v4.8.0) and `softprops/action-gh-release` (→ v3.0.6) were bumped.
- **`persist-credentials: false` on every checkout** — nothing in the workflows pushes to the git remote, and the image job's build context is the workspace itself, so the GITHUB_TOKEN never sits in `.git/config` inside a directory that gets tarred into the image.
- **`permissions: {}` at the top level (deny-all)** — no job inherits a default grant, present or future; each job lists exactly what it needs (the image job: `contents: read`, `packages: write` for the GHCR push and its attestation referrers, plus `id-token`/`attestations`/`artifact-metadata: write` for the `actions/attest` SBOM attestation). A job-level block *replaces* the empty top-level one.
- **Dependabot proposes, humans merge** — `.github/dependabot.yml` opens weekly PRs for `gomod` (root and `image-build/` separately; the image workflow's caddy-pin drift check makes a one-sided caddy bump unmergeable) and `github-actions` (SHA + `# vN` comment together). The manually pinned deps with verified breakage paths (quic-go, go.step.sm/crypto, cli-utils, whatwg-url — AGENTS.md) will be proposed and fail CI by design; closing those PRs with a pointer to AGENTS.md is the intended interaction. Fork replaces stay manual.
- **`go-version-file: go.mod`** — the toolchain follows the module's `go` directive instead of a version hardcoded in the workflow. The image workflow's Resolve step reads the same directive as the builder stage's `golang:` version, so the compiler the image is built with is a pinned, reviewable value too.
