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
