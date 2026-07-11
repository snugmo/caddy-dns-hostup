package hostup

import (
	"testing"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	libdnstemplate "github.com/libdns/template"
)

func TestProvision(t *testing.T) {
	tests := []struct {
		name      string
		token     string
		wantError bool
	}{
		{
			name:      "valid token",
			token:     "test-api-token-123",
			wantError: false,
		},
		{
			name:      "empty token",
			token:     "",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &Provider{Provider: &libdnstemplate.Provider{}}
			p.Provider.APIToken = tt.token

			ctx := caddy.Context{}
			err := p.Provision(ctx)

			if (err != nil) != tt.wantError {
				t.Errorf("Provision() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestProvisionEnvReplacement(t *testing.T) {
	p := &Provider{Provider: &libdnstemplate.Provider{}}
	p.Provider.APIToken = "{env.HOSTUP_API_TOKEN}"

	// Note: Caddy's replacer resolves env vars at runtime
	// This test verifies the Provision method uses ctx.Replacer()
	ctx := caddy.Context{}
	err := p.Provision(ctx)

	// Should error because env var is not set in test context
	if err == nil {
		t.Error("Provision() should error when env var is not set")
	}
}

func TestUnmarshalCaddyfile(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantError bool
		wantToken string
	}{
		{
			name:      "token on directive line",
			input:     `hostup my-api-token`,
			wantError: false,
			wantToken: "my-api-token",
		},
		{
			name: "token in block",
			input: `hostup {
				api_token block-token-123
			}`,
			wantError: false,
			wantToken: "block-token-123",
		},
		{
			name:      "missing token",
			input:     `hostup`,
			wantError: false, // Validation happens in Provision, not UnmarshalCaddyfile
			wantToken: "",
		},
		{
			name: "duplicate token",
			input: `hostup {
				api_token first
				api_token second
			}`,
			wantError: true,
			wantToken: "",
		},
		{
			name:      "too many args on directive",
			input:     `hostup token1 token2`,
			wantError: true,
			wantToken: "",
		},
		{
			name: "unknown subdirective",
			input: `hostup {
				unknown_directive value
			}`,
			wantError: true,
			wantToken: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &Provider{Provider: &libdnstemplate.Provider{}}
			d := caddyfile.NewTestDispenser(tt.input)
			err := p.UnmarshalCaddyfile(d)

			if (err != nil) != tt.wantError {
				t.Errorf("UnmarshalCaddyfile() error = %v, wantError %v", err, tt.wantError)
			}

			if !tt.wantError && p.Provider.APIToken != tt.wantToken {
				t.Errorf("APIToken = %q, want %q", p.Provider.APIToken, tt.wantToken)
			}
		})
	}
}
