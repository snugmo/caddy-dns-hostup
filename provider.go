package hostup

import (
	"context"
	"fmt"

	"github.com/libdns/libdns"
)

// GetRecords lists all the records in the zone.
func (p *Provider) GetRecords(ctx context.Context, zone string) ([]libdns.Record, error) {
	zoneID, err := p.client.getZoneID(ctx, zone)
	if err != nil {
		return nil, fmt.Errorf("resolve zone: %w", err)
	}

	records, err := p.client.getRecords(ctx, zoneID)
	if err != nil {
		return nil, fmt.Errorf("get records: %w", err)
	}

	var result []libdns.Record
	for _, r := range records {
		result = append(result, toLibdnsRecord(r, zone))
	}

	return result, nil
}

// AppendRecords adds records to the zone. It returns the records that were added.
func (p *Provider) AppendRecords(ctx context.Context, zone string, records []libdns.Record) ([]libdns.Record, error) {
	zoneID, err := p.client.getZoneID(ctx, zone)
	if err != nil {
		return nil, fmt.Errorf("resolve zone: %w", err)
	}

	var created []libdns.Record
	for _, r := range records {
		hrec := toHostupRecord(r)
		result, err := p.client.createRecord(ctx, zoneID, hrec)
		if err != nil {
			return created, fmt.Errorf("create record %s %s: %w", r.Type, r.Name, err)
		}
		created = append(created, toLibdnsRecord(result, zone))
	}

	return created, nil
}

// SetRecords sets the records in the zone, either by updating existing records or creating new ones.
// It returns the updated records.
func (p *Provider) SetRecords(ctx context.Context, zone string, records []libdns.Record) ([]libdns.Record, error) {
	zoneID, err := p.client.getZoneID(ctx, zone)
	if err != nil {
		return nil, fmt.Errorf("resolve zone: %w", err)
	}

	// Fetch existing records to determine create vs update
	existing, err := p.client.getRecords(ctx, zoneID)
	if err != nil {
		return nil, fmt.Errorf("get existing records: %w", err)
	}

	var set []libdns.Record
	for _, r := range records {
		hrec := toHostupRecord(r)

		// Try to find existing record by ID first
		if r.ID != "" {
			result, err := p.client.updateRecord(ctx, zoneID, r.ID, hrec)
			if err != nil {
				// If update fails, try create
				result, err = p.client.createRecord(ctx, zoneID, hrec)
				if err != nil {
					return set, fmt.Errorf("set record %s %s: %w", r.Type, r.Name, err)
				}
			}
			set = append(set, toLibdnsRecord(result, zone))
			continue
		}

		// Find matching record by name+type+value
		match := findMatchingRecord(existing, r, zone)
		if match != nil {
			result, err := p.client.updateRecord(ctx, zoneID, match.ID, hrec)
			if err != nil {
				return set, fmt.Errorf("update record %s %s: %w", r.Type, r.Name, err)
			}
			set = append(set, toLibdnsRecord(result, zone))
		} else {
			result, err := p.client.createRecord(ctx, zoneID, hrec)
			if err != nil {
				return set, fmt.Errorf("create record %s %s: %w", r.Type, r.Name, err)
			}
			set = append(set, toLibdnsRecord(result, zone))
		}
	}

	return set, nil
}

// DeleteRecords deletes the records from the zone. It returns the records that were deleted.
func (p *Provider) DeleteRecords(ctx context.Context, zone string, records []libdns.Record) ([]libdns.Record, error) {
	zoneID, err := p.client.getZoneID(ctx, zone)
	if err != nil {
		return nil, fmt.Errorf("resolve zone: %w", err)
	}

	// Fetch existing records to find matches
	existing, err := p.client.getRecords(ctx, zoneID)
	if err != nil {
		return nil, fmt.Errorf("get existing records: %w", err)
	}

	var deleted []libdns.Record
	for _, r := range records {
		// If record has ID, delete directly
		if r.ID != "" {
			err := p.client.deleteRecord(ctx, zoneID, r.ID)
			if err != nil {
				return deleted, fmt.Errorf("delete record %s: %w", r.ID, err)
			}
			deleted = append(deleted, r)
			continue
		}

		// Find and delete matching records
		matches := findMatchingRecords(existing, r, zone)
		for _, match := range matches {
			err := p.client.deleteRecord(ctx, zoneID, match.ID)
			if err != nil {
				return deleted, fmt.Errorf("delete record %s %s: %w", r.Type, r.Name, err)
			}
			deleted = append(deleted, toLibdnsRecord(match, zone))
		}
	}

	return deleted, nil
}

// findMatchingRecord finds the first record matching name, type, and value.
func findMatchingRecord(existing []hostupRecord, target libdns.Record, zone string) *hostupRecord {
	for i := range existing {
		r := &existing[i]
		if r.Type == target.Type && libdns.RelativeName(r.Name, zone) == target.Name {
			// For MX records, compare value without priority
			if r.Type == "MX" {
				if _, val, ok := parseMXValue(target.Value); ok {
					if r.Value == val {
						return r
					}
				} else if r.Value == target.Value {
					return r
				}
			} else if r.Value == target.Value {
				return r
			}
		}
	}
	return nil
}

// findMatchingRecords finds all records matching name, type, and value.
func findMatchingRecords(existing []hostupRecord, target libdns.Record, zone string) []hostupRecord {
	var matches []hostupRecord
	for i := range existing {
		r := &existing[i]
		if r.Type == target.Type && libdns.RelativeName(r.Name, zone) == target.Name {
			if r.Value == target.Value {
				matches = append(matches, *r)
			}
		}
	}
	return matches
}
