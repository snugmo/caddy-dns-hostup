HostUp module for Caddy
======================

This package contains a DNS provider module for [Caddy](https://github.com/caddyserver/caddy). It can be used to manage DNS records with [HostUp](https://hostup.se).

## Caddy module name

```
dns.providers.hostup
```

## Config examples

To use this module for the ACME DNS challenge, [configure the ACME issuer in your Caddy JSON](https://caddyserver.com/docs/json/apps/tls/automation/policies/issuer/acme/) like so:

```json
{
	"module": "acme",
	"challenges": {
		"dns": {
			"provider": {
				"name": "hostup",
				"api_token": "YOUR_HOSTUP_API_TOKEN"
			}
		}
	}
}
```

or with the Caddyfile:

```
# globally
{
	acme_dns hostup {
		api_token YOUR_HOSTUP_API_TOKEN
	}
}
```

```
# one site
tls {
	dns hostup {
		api_token YOUR_HOSTUP_API_TOKEN
	}
}
```

## Environment variable support

The `api_token` value supports Caddy's environment variable replacement syntax:

```
api_token {env.HOSTUP_API_TOKEN}
```

## Supported record types

A, AAAA, CNAME, MX, TXT, NS, SRV, CAA

## API details

- **Endpoint**: `https://cloud.hostup.se/api/v2`
- **Auth**: Bearer token via `api_token` directive
- **Rate limit**: 250 requests/minute (client handles 429 retries automatically)
- **TTL minimum**: 60 seconds on HostUp side

## Building

Pre-built Caddy images with this module included are published to the
GitHub Container Registry for each release (multi-arch,
`linux/amd64` and `linux/arm64`):

```bash
docker pull ghcr.io/snugmo/caddy-dns-hostup:v0.1.0
```

To build the module into your own Caddy instead, use `xcaddy`:

```bash
xcaddy build \
  --with github.com/caddy-dns/hostup=github.com/snugmo/caddy-dns-hostup@v0.1.0 \
  --replace github.com/libdns/hostup=github.com/snugmo/libdns-hostup@v0.3.0
```

The `--with` indirection is needed because the declared module path
`github.com/caddy-dns/hostup` has no repository of its own — the build
sources the plugin from this repo's GitHub mirror at the release tag
named (use the latest release tag). The `--replace` is needed because
the libdns module is only served from its `snugmo/libdns-hostup` fork.
Both are the same replaces this repo's `go.mod` files use, so a build
matches what the CI image contains.

Requires Go 1.27.4+.

## Testing

```bash
go test -v ./...
```

11 unit tests covering Caddy module registration, provisioning, and Caddyfile parsing.

## Integration tests

Integration tests (13 tests against the real HostUp API) live in the underlying `github.com/libdns/hostup` module (working repo: [r5t/libdns-hostup](https://codeberg.org/r5t/libdns-hostup)). Run them there with:

```bash
HOSTUP_API_TOKEN=your_token HOSTUP_TEST_DOMAIN=example.com go test -v -tags=integration ./...
```

Tests create records with unique names and clean up after themselves. The test domain can be configured via `HOSTUP_TEST_DOMAIN` (default: `peach-hat.se`).
