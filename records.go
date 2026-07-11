package hostup

import (
	"fmt"
	"time"

	"github.com/libdns/libdns"
)

// hostupRecord represents a DNS record in HostUp API format.
type hostupRecord struct {
	ID       string `json:"id,omitempty"`
	Type     string `json:"type"`
	Name     string `json:"name"`
	Value    string `json:"value"`
	TTL      int    `json:"ttl,omitempty"`
	Priority *int   `json:"priority,omitempty"`
	Weight   *int   `json:"weight,omitempty"`
	Port     *int   `json:"port,omitempty"`
}

// hostupRecordsResponse represents the response from GET /dns-zones/{id}/records.
type hostupRecordsResponse struct {
	Zone    hostupZone     `json:"zone"`
	Records []hostupRecord `json:"records"`
}

// hostupZone represents a DNS zone in HostUp API format.
type hostupZone struct {
	ID                     string `json:"id"`
	Name                   string `json:"name"`
	Status                 string `json:"status"`
	RecordCount            int    `json:"recordCount"`
	TotalRecordCount       int    `json:"totalRecordCount"`
	ExceedsLiveRecordLimit bool   `json:"exceedsLiveRecordLimit"`
}

// hostupZonesResponse represents the response from GET /dns-zones.
type hostupZonesResponse struct {
	Data       []hostupZone `json:"data"`
	HasMore    bool         `json:"hasMore"`
	NextCursor *string      `json:"nextCursor"`
}

// toLibdnsRecord converts a HostUp record to a libdns Record.
// zoneName is the zone this record belongs to (e.g., "example.com").
func toLibdnsRecord(r hostupRecord, zoneName string) libdns.Record {
	// For now, store priority in Value for MX records (libdns v0.2.0 limitation)
	value := r.Value
	if r.Type == "MX" && r.Priority != nil {
		value = fmt.Sprintf("%d %s", *r.Priority, r.Value)
	}

	return libdns.Record{
		ID:    r.ID,
		Type:  r.Type,
		Name:  libdns.RelativeName(r.Name, zoneName),
		Value: value,
		TTL:   time.Duration(r.TTL) * time.Second,
	}
}

// toHostupRecord converts a libdns Record to a HostUp record request body.
func toHostupRecord(r libdns.Record) hostupRecord {
	hrec := hostupRecord{
		ID:    r.ID,
		Type:  r.Type,
		Name:  r.Name,
		Value: r.Value,
	}

	// Parse TTL to seconds
	if r.TTL > 0 {
		ttl := int(r.TTL.Seconds())
		hrec.TTL = ttl
	}

	// Parse MX priority from Value if present (libdns v0.2.0 limitation)
	if r.Type == "MX" {
		if priority, target, ok := parseMXValue(r.Value); ok {
			hrec.Value = target
			p := priority
			hrec.Priority = &p
		}
	}

	return hrec
}

// parseMXValue tries to parse "priority target" from MX value.
func parseMXValue(value string) (int, string, bool) {
	for i, c := range value {
		if c == ' ' || c == '\t' {
			var priority int
			if _, err := fmt.Sscanf(value[:i], "%d", &priority); err == nil {
				return priority, value[i+1:], true
			}
		}
	}
	return 0, value, false
}
