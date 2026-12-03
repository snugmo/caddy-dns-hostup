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

To add this module to Caddy, build using `xcaddy` or `caddy add-package`:

```bash
# Using xcaddy
xcaddy build --with github.com/caddy-dns/hostup

# Using caddy add-package
caddy add-package github.com/caddy-dns/hostup
```

Requires Go 1.27+.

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
