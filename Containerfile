# Cross-compile Caddy with the plugin for the target platform.
# GO_VERSION matches the go directive in go.mod and is resolved from it
# in .github/workflows/build-image.yml.
ARG GO_VERSION=1.27.4
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION} AS builder
ARG TARGETOS
ARG TARGETARCH
ARG CADDY_DNS_PROVIDER_TAG=latest
WORKDIR /src
COPY image-build/ .
# The committed go.mod pins the plugin to this repo's mirror at the last
# release; re-point the replace at the tag being built and refresh go.sum,
# then cross-compile for the target. Caddy is pure Go, so the builder
# runs natively on the build host for every target architecture — no QEMU
# or multi-arch compiler toolchain is involved.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod edit -replace github.com/caddy-dns/hostup=github.com/snugmo/caddy-dns-hostup@${CADDY_DNS_PROVIDER_TAG} \
    && go mod download \
    && GOOS=${TARGETOS} GOARCH=${TARGETARCH} CGO_ENABLED=0 \
        go build -trimpath -ldflags "-w -s" -tags nobadger,nomysql,nopgx -o /caddy .
# Final image: stock Caddy runtime per arch; only the binary is swapped.
# The caddy:2 reference is replaced by the build with the version go.mod
# requires (build-contexts in .github/workflows/build-image.yml).
FROM caddy:2 AS install
COPY --from=builder /caddy /usr/bin/caddy
