// Package main builds Caddy with the HostUp DNS provider plugin.
//
// This is the manual build procedure recommended in xcaddy's README:
// take Caddy's entry point, add a blank import for each plugin, and
// run `go build`. The go.mod in this directory pins the Caddy and
// plugin versions, so — unlike the module xcaddy generates at build
// time — everything that goes into the image binary is committed and
// reviewable.
package main

import (
	// Embed the IANA time zone database: the runtime image (alpine)
	// ships none of its own.
	_ "time/tzdata"

	caddycmd "github.com/caddyserver/caddy/v2/cmd"

	// Caddy's standard module set, plus the HostUp DNS provider.
	_ "github.com/caddy-dns/hostup"
	_ "github.com/caddyserver/caddy/v2/modules/standard"
)

func main() {
	caddycmd.Main()
}
