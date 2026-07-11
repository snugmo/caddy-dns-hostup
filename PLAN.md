# HostUp DNS Plugin Implementation Plan

## Overview

Implement a Caddy DNS provider plugin for HostUp (hostup.se) by replacing the libdns template stub with real API calls. The plugin wraps `libdns/template.Provider` and registers as `dns.providers.hostup` in Caddy.

## API Summary (from developer.hostup.se)

| Operation | Method | Endpoint | Auth |
|---|---|---|---|
| List zones | GET | `/api/v2/dns-zones` | Bearer token |
| Get records | GET | `/api/v2/dns-zones/{id}/records` | Bearer token |
| Create record | POST | `/api/v2/dns-zones/{id}/records` | Bearer token |
| Update record | PUT | `/api/v2/dns-zones/{id}/records/{recordId}` | Bearer token |
| Delete record | DELETE | `/api/v2/dns-zones/{id}/records/{recordId}` | Bearer token |

Rate limit: 250 req/min. Zones use cursor pagination. Records are identified by zone ID + record ID.

## libdns Interfaces to Implement

The template `Provider` stub currently returns errors. We must implement 4 methods:

| Interface | Method | Purpose |
|---|---|---|
| `RecordGetter` | `GetRecords(ctx, zone) ([]Record, error)` | List all records in a zone |
| `RecordAppender` | `AppendRecords(ctx, zone, recs) ([]Record, error)` | Create new records |
| `RecordSetter` | `SetRecords(ctx, zone, recs) ([]Record, error)` | Upsert records (create or update) |
| `RecordDeleter` | `DeleteRecords(ctx, zone, recs) ([]Record, error)` | Delete records by name/type/value |

### libdns v0.2.0 Record struct

```go
type Record struct {
    ID    string       // provider-specific record ID (e.g. "drr_01hxa...")
    Type  string       // "A", "AAAA", "CNAME", "MX", "TXT", "NS", "SRV", "CAA"
    Name  string       // partially-qualified (relative to zone, e.g. "www")
    Value string       // opaque record data (IP, target, TXT content)
    TTL   time.Duration
}
```

No type-specific structs — `Type` + `Value` strings handle all record types.

## Task List

### Phase 1: Module Setup
- [ ] 1. Rename module in `go.mod` from `github.com/caddy-dns/template` to `github.com/caddy-dns/hostup`
- [ ] 2. Rename package from `template` to `hostup`
- [ ] 3. Update `CaddyModule().ID` from `dns.providers.template` to `dns.providers.hostup`
- [ ] 4. Update `LICENSE` placeholder `<YEAR AND NAME>`
- [ ] 5. Update `README.md` — remove developer instructions, fill in HostUp-specific docs

### Phase 2: Provider Struct & Configuration
- [ ] 6. Extend `Provider` struct with fields needed for HostUp API:
  - `APIToken` (already exists from libdns template)
  - Consider adding `ServerIP` field if HostUp API supports custom endpoints (check docs)
- [ ] 7. Implement `Provision()` to:
  - Remove the `TODO: not implemented` error
  - Apply Caddy replacer to `APIToken` for env variable support
  - Validate token is not empty
- [ ] 7a. **Unit test**: `Provision()` with valid token, empty token, env variable replacement
- [ ] 8. Update `UnmarshalCaddyfile()` to document HostUp-specific syntax and options
- [ ] 8a. **Unit test**: Caddyfile parsing — valid configs, missing token, duplicate token, extra args

### Phase 3: API Client & Error Handling
- [ ] 9. Create HTTP client with:
  - Base URL: `https://cloud.hostup.se`
  - Bearer token auth header
  - JSON content-type/accept headers
  - Context-aware timeouts
- [ ] 9a. **Unit test**: HTTP client construction, auth headers, timeout config (mock HTTP transport)
- [ ] 10. Implement rate limit handling (respect `Retry-After` on 429)
- [ ] 10a. **Unit test**: Rate limit retry logic with mocked 429 responses
- [ ] 11. Parse RFC 7807 Problem Details error responses
- [ ] 11a. **Unit test**: Error parsing — validation errors, unauthorized, not found, rate limited
- [ ] 12. Add retry logic for transient errors (5xx, 429)
- [ ] 12a. **Unit test**: Retry behavior with mocked transient failures

### Phase 4: Record Type Mapping
- [ ] 13. Implement HostUp API record → `libdns.Record` conversion
- [ ] 13a. **Unit test**: Map all supported types (A, AAAA, CNAME, MX, TXT, NS, SRV, CAA)
- [ ] 14. Implement `libdns.Record` → HostUp API request body conversion
- [ ] 14a. **Unit test**: Map all supported types back to HostUp format

### Phase 5: Zone Resolution
- [ ] 15. Implement zone name → zone ID lookup via `GET /api/v2/dns-zones?name={zone}`
- [ ] 15a. **Unit test**: Zone resolution — valid zone, not found, multiple results, pagination

### Phase 6: DNS Record Management (libdns methods)

#### GetRecords — List zone records
- [ ] 16. Fetch records via `GET /api/v2/dns-zones/{id}/records`
- [ ] 17. Handle cursor pagination (`hasMore` / `nextCursor`)
- [ ] 18. Map HostUp record objects to `libdns.Record` types
- [ ] 16a. **Unit test**: `GetRecords` — empty zone, multiple record types, pagination, zone not found

#### AppendRecords — Create records
- [ ] 19. For each record, call `POST /api/v2/dns-zones/{id}/records` with mapped fields
- [ ] 20. Map `libdns.Record` types to HostUp request body format
- [ ] 21. Return created records as `[]libdns.Record`
- [ ] 19a. **Unit test**: `AppendRecords` — single record, batch create, invalid type, API errors

#### SetRecords — Upsert records
- [ ] 22. For each record: find existing record (by name+type+value), then:
  - If exists → `PUT /api/v2/dns-zones/{id}/records/{recordId}`
  - If not exists → `POST /api/v2/dns-zones/{id}/records`
- [ ] 23. Return upserted records as `[]libdns.Record`
- [ ] 22a. **Unit test**: `SetRecords` — create new, update existing, mixed batch, no-op

#### DeleteRecords — Remove records
- [ ] 24. For each record to delete: find matching record(s) by name+type+value
- [ ] 25. Call `DELETE /api/v2/dns-zones/{id}/records/{recordId}` for matches
- [ ] 26. Return deleted records as `[]libdns.Record`
- [ ] 24a. **Unit test**: `DeleteRecords` — existing record, non-existent record, multiple matches

### Phase 7: Build Verification
- [ ] 27. Verify `go build ./...` succeeds
- [ ] 28. Run `go vet ./...` and fix issues
- [ ] 29. Run `gofmt -w .` for formatting
- [ ] 30. Run `go mod tidy` to clean dependencies
- [ ] 31. Verify all interface guards compile

### Phase 8: Integration Tests (requires real API)

> Run with: `HOSTUP_API_TOKEN=xxx HOSTUP_TEST_ZONE=example.com go test -tags=integration ./...`

- [ ] 32. **Integration**: `GetRecords` — list records in real test zone
- [ ] 33. **Integration**: `AppendRecords` — create A, CNAME, TXT, MX records
- [ ] 34. **Integration**: `SetRecords` — update existing record, create new record
- [ ] 35. **Integration**: `DeleteRecords` — delete test records, verify cleanup
- [ ] 36. **Integration**: Zone resolution — resolve test zone name to ID
- [ ] 37. **Integration**: Error handling — test with invalid token, non-existent zone
- [ ] 38. **Integration**: Rate limiting — verify retry behavior under load

## Key Mapping Details

### libdns.Record → HostUp API
libdns `Record` struct maps directly to HostUp request body:
- `Type` → `type`
- `Name` → `name` (use `@` for zone root)
- `Value` → `value` (IP for A/AAAA, target for CNAME/MX/NS, content for TXT)
- `TTL` → `ttl` (convert `time.Duration` to seconds)
- `ID` → used for PUT/DELETE operations

### HostUp API → libdns.Record
- `type` → `Type`
- `name` → `Name` (convert FQDN to relative name using `libdns.RelativeName()`)
- `value` → `Value`
- `ttl` → `TTL` (convert seconds to `time.Duration`)
- `id` → `ID` (store for future updates/deletes)

## Gotchas & Notes
- HostUp uses **zone IDs** (e.g., `zone_01hxa...`) in API paths, not zone names — must resolve name→ID first
- Zone name lookup: `GET /api/v2/dns-zones?name={zone}` returns exact match
- Records API supports `type` and `name` query filters — use for efficient lookups
- `SetRecords` requires finding existing records to update — may need to fetch zone records first
- TTL minimum is 60 seconds on HostUp side
- `proxied` field is CDN-specific — ignore for DNS-only use cases
- Delete is idempotent (204 No Content) — safe to retry
- Unit tests use `httptest.Server` with mocked JSON responses — no real API access needed
