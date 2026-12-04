ARG LIBDNS_PROVIDER_TAG=latest
ARG CADDY_DNS_PROVIDER_TAG=latest
FROM caddy:2-builder AS builder
ARG LIBDNS_PROVIDER_TAG
ARG CADDY_DNS_PROVIDER_TAG

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    xcaddy build \
    --with github.com/caddy-dns/hostup=github.com/snugmo/caddy-dns-hostup@${CADDY_DNS_PROVIDER_TAG} \
    --replace github.com/libdns/hostup=github.com/snugmo/libdns-hostup@${LIBDNS_PROVIDER_TAG}

FROM caddy:2 AS install

COPY --from=builder /usr/bin/caddy /usr/bin/caddy
