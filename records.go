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
	// For MX records, combine priority and value into Data
	data := r.Value
	if r.Type == "MX" && r.Priority != nil {
		data = fmt.Sprintf("%d %s", *r.Priority, r.Value)
	}

	return libdns.RR{
		Type: r.Type,
		Name: libdns.RelativeName(r.Name, zoneName),
		Data: data,
		TTL:  time.Duration(r.TTL) * time.Second,
	}
}

// toHostupRecord converts a libdns Record to a HostUp record request body.
// zoneName is the zone this record belongs to (e.g., "example.com").
func toHostupRecord(r libdns.Record, zoneName string) hostupRecord {
	rr := r.RR()
	hrec := hostupRecord{
		Type:  rr.Type,
		Name:  libdns.AbsoluteName(rr.Name, zoneName),
		Value: rr.Data,
	}

	// Parse TTL to seconds
	if rr.TTL > 0 {
		ttl := int(rr.TTL.Seconds())
		hrec.TTL = ttl
	}

	// Parse MX priority from Data if present
	if rr.Type == "MX" {
		if priority, target, ok := parseMXValue(rr.Data); ok {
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
