# Cross-compile Caddy with the plugin for the target platform.
# GO_VERSION is resolved from go.mod by the workflow. Rationale: docs/ci.md.
ARG GO_VERSION=1.27.4
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION} AS builder
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY image-build/ .
# Build the plugin from the checkout: override the committed go.mod's
# mirror replace with this local path (the mirror replace stays for
# local development). The libdns replace is intentionally NOT
# overridden — replaces in non-main modules are ignored. Why: docs/ci.md.
COPY go.mod go.sum module.go /plugin/
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod edit -replace github.com/caddy-dns/hostup=/plugin \
    && go mod download \
    && GOOS=${TARGETOS} GOARCH=${TARGETARCH} CGO_ENABLED=0 \
        go build -trimpath -ldflags "-w -s" -tags nobadger,nomysql,nopgx -o /caddy .
# Final image: stock Caddy runtime, only the binary swapped. The
# caddy:2 reference is replaced via build-contexts with the
# digest-pinned runtime (build-image.yml).
FROM caddy:2 AS install
# Self-describing: assert the embedded Caddy version from the workflow's
# resolved go.mod pin, instead of inheriting the base image's metadata
# (which describes the base's binary, the one this build replaces).
ARG CADDY_VERSION
LABEL org.opencontainers.image.version=${CADDY_VERSION}
ENV CADDY_VERSION=${CADDY_VERSION}
COPY --from=builder /caddy /usr/bin/caddy
