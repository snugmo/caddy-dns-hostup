package hostup

import (
	"testing"
	"time"

	"github.com/libdns/libdns"
)

func TestToLibdnsRecord(t *testing.T) {
	tests := []struct {
		name     string
		input    hostupRecord
		zoneName string
		want     libdns.Record
	}{
		{
			name: "A record",
			input: hostupRecord{
				ID:    "drr_123",
				Type:  "A",
				Name:  "www.example.com",
				Value: "192.0.2.1",
				TTL:   3600,
			},
			zoneName: "example.com",
			want: libdns.Record{
				ID:    "drr_123",
				Type:  "A",
				Name:  "www",
				Value: "192.0.2.1",
				TTL:   3600 * time.Second,
			},
		},
		{
			name: "TXT record",
			input: hostupRecord{
				ID:    "drr_456",
				Type:  "TXT",
				Name:  "example.com",
				Value: "v=spf1 include:_spf.google.com ~all",
				TTL:   300,
			},
			zoneName: "example.com",
			want: libdns.Record{
				ID:    "drr_456",
				Type:  "TXT",
				Name:  "",
				Value: "v=spf1 include:_spf.google.com ~all",
				TTL:   300 * time.Second,
			},
		},
		{
			name: "CNAME record",
			input: hostupRecord{
				ID:    "drr_789",
				Type:  "CNAME",
				Name:  "blog.example.com",
				Value: "blog.hostup.se",
				TTL:   3600,
			},
			zoneName: "example.com",
			want: libdns.Record{
				ID:    "drr_789",
				Type:  "CNAME",
				Name:  "blog",
				Value: "blog.hostup.se",
				TTL:   3600 * time.Second,
			},
		},
		{
			name: "MX record with priority",
			input: hostupRecord{
				ID:    "drr_mx",
				Type:  "MX",
				Name:  "example.com",
				Value: "mail.example.com",
				TTL:   3600,
			},
			zoneName: "example.com",
			want: libdns.Record{
				ID:    "drr_mx",
				Type:  "MX",
				Name:  "",
				Value: "10 mail.example.com", // priority encoded in value
				TTL:   3600 * time.Second,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set priority for MX test
			if tt.input.Type == "MX" {
				p := 10
				tt.input.Priority = &p
			}

			got := toLibdnsRecord(tt.input, tt.zoneName)

			if got.ID != tt.want.ID {
				t.Errorf("ID = %q, want %q", got.ID, tt.want.ID)
			}
			if got.Type != tt.want.Type {
				t.Errorf("Type = %q, want %q", got.Type, tt.want.Type)
			}
			if got.Name != tt.want.Name {
				t.Errorf("Name = %q, want %q", got.Name, tt.want.Name)
			}
			if got.Value != tt.want.Value {
				t.Errorf("Value = %q, want %q", got.Value, tt.want.Value)
			}
			if got.TTL != tt.want.TTL {
				t.Errorf("TTL = %v, want %v", got.TTL, tt.want.TTL)
			}
		})
	}
}

func TestToHostupRecord(t *testing.T) {
	priority := 10
	tests := []struct {
		name  string
		input libdns.Record
		want  hostupRecord
	}{
		{
			name: "A record",
			input: libdns.Record{
				ID:    "drr_123",
				Type:  "A",
				Name:  "www",
				Value: "192.0.2.1",
				TTL:   3600 * time.Second,
			},
			want: hostupRecord{
				ID:    "drr_123",
				Type:  "A",
				Name:  "www",
				Value: "192.0.2.1",
				TTL:   3600,
			},
		},
		{
			name: "TXT record",
			input: libdns.Record{
				ID:    "drr_456",
				Type:  "TXT",
				Name:  "_acme-challenge",
				Value: "abcd1234",
				TTL:   120 * time.Second,
			},
			want: hostupRecord{
				ID:    "drr_456",
				Type:  "TXT",
				Name:  "_acme-challenge",
				Value: "abcd1234",
				TTL:   120,
			},
		},
		{
			name: "MX record with priority in value",
			input: libdns.Record{
				ID:    "drr_mx",
				Type:  "MX",
				Name:  "@",
				Value: "10 mail.example.com",
				TTL:   3600 * time.Second,
			},
			want: hostupRecord{
				ID:       "drr_mx",
				Type:     "MX",
				Name:     "@",
				Value:    "mail.example.com",
				TTL:      3600,
				Priority: &priority,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toHostupRecord(tt.input)

			if got.ID != tt.want.ID {
				t.Errorf("ID = %q, want %q", got.ID, tt.want.ID)
			}
			if got.Type != tt.want.Type {
				t.Errorf("Type = %q, want %q", got.Type, tt.want.Type)
			}
			if got.Name != tt.want.Name {
				t.Errorf("Name = %q, want %q", got.Name, tt.want.Name)
			}
			if got.Value != tt.want.Value {
				t.Errorf("Value = %q, want %q", got.Value, tt.want.Value)
			}
			if got.TTL != tt.want.TTL {
				t.Errorf("TTL = %d, want %d", got.TTL, tt.want.TTL)
			}
			if tt.want.Priority != nil {
				if got.Priority == nil {
					t.Error("Priority is nil, want non-nil")
				} else if *got.Priority != *tt.want.Priority {
					t.Errorf("Priority = %d, want %d", *got.Priority, *tt.want.Priority)
				}
			}
		})
	}
}

func TestParseMXValue(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantPrio int
		wantTgt  string
		wantOK   bool
	}{
		{
			name:     "valid MX value",
			input:    "10 mail.example.com",
			wantPrio: 10,
			wantTgt:  "mail.example.com",
			wantOK:   true,
		},
		{
			name:     "MX with priority 0",
			input:    "0 mail.example.com",
			wantPrio: 0,
			wantTgt:  "mail.example.com",
			wantOK:   true,
		},
		{
			name:     "MX with high priority",
			input:    "65535 backup.example.com",
			wantPrio: 65535,
			wantTgt:  "backup.example.com",
			wantOK:   true,
		},
		{
			name:     "no priority (plain target)",
			input:    "mail.example.com",
			wantPrio: 0,
			wantTgt:  "mail.example.com",
			wantOK:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prio, tgt, ok := parseMXValue(tt.input)
			if ok != tt.wantOK {
				t.Errorf("ok = %v, want %v", ok, tt.wantOK)
			}
			if prio != tt.wantPrio {
				t.Errorf("priority = %d, want %d", prio, tt.wantPrio)
			}
			if tgt != tt.wantTgt {
				t.Errorf("target = %q, want %q", tgt, tt.wantTgt)
			}
		})
	}
}
