// Package main builds Caddy with the HostUp DNS provider plugin.
// The manual-build rationale (vs. xcaddy) lives in docs/ci.md.
package main

import (
	// Embed the IANA time zone database: the runtime image (alpine)
	// ships none of its own.
	_ "time/tzdata"

	caddycmd "github.com/caddyserver/caddy/v2/cmd"

	_ "github.com/caddy-dns/hostup"
	_ "github.com/caddyserver/caddy/v2/modules/standard"
)

func main() {
	caddycmd.Main()
}
