# Cross-compile Caddy with the plugin for the target platform.
# GO_VERSION matches the go directive in go.mod and is resolved from it
# in .github/workflows/build-image.yml.
ARG GO_VERSION=1.27.4
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION} AS builder
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY image-build/ .
# The plugin is built from the checkout, not fetched from the GitHub
# mirror: the committed image-build/go.mod's mirror replace is
# overridden with a local path, so the compiled plugin is exactly the
# reviewed code in this build context — no mutable tag, no
# mirror-sync assumption in the artifact's trust path. (The mirror
# replace stays in the committed go.mod for local development, where
# the checkout path does not exist.) The libdns replace is NOT
# overridden: replaces in non-main modules are ignored, so the
# image-build/go.mod one (libdns/hostup -> snugmo fork) is what
# resolves that dependency here, as it must.
COPY go.mod go.sum module.go /plugin/
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod edit -replace github.com/caddy-dns/hostup=/plugin \
    && go mod download \
    && GOOS=${TARGETOS} GOARCH=${TARGETARCH} CGO_ENABLED=0 \
        go build -trimpath -ldflags "-w -s" -tags nobadger,nomysql,nopgx -o /caddy .
# Final image: stock Caddy runtime per arch; only the binary is swapped.
# The caddy:2 reference is replaced by the build (build-contexts in
# .github/workflows/build-image.yml) with the version go.mod requires,
# pinned by multi-arch index digest — not by the mutable tag.
FROM caddy:2 AS install
COPY --from=builder /caddy /usr/bin/caddy
