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
- [x] 1. Rename module in `go.mod` from `github.com/caddy-dns/template` to `github.com/caddy-dns/hostup`
- [x] 2. Rename package from `template` to `hostup`
- [x] 3. Update `CaddyModule().ID` from `dns.providers.template` to `dns.providers.hostup`
- [x] 4. Update `LICENSE` placeholder `<YEAR AND NAME>`
- [x] 5. Update `README.md` — remove developer instructions, fill in HostUp-specific docs

### Phase 2: Provider Struct & Configuration
- [x] 6. Extend `Provider` struct with fields needed for HostUp API:
  - `APIToken` (already exists from libdns template)
  - `client *APIClient` (added for testability and reuse)
- [x] 7. Implement `Provision()` to:
  - Remove the `TODO: not implemented` error
  - Apply Caddy replacer to `APIToken` for env variable support
  - Validate token is not empty
  - Create `APIClient` instance
- [x] 7a. **Unit test**: `Provision()` with valid token, empty token, env variable replacement
- [x] 8. Update `UnmarshalCaddyfile()` to document HostUp-specific syntax and options
- [x] 8a. **Unit test**: Caddyfile parsing — valid configs, missing token, duplicate token, extra args

### Phase 3: API Client & Error Handling
- [x] 9. Create HTTP client with:
  - Base URL: `https://cloud.hostup.se/api/v2`
  - Bearer token auth header
  - JSON content-type/accept headers
  - Context-aware timeouts
- [x] 9a. **Unit test**: HTTP client construction, auth headers, timeout config (mock HTTP transport)
- [x] 10. Implement rate limit handling (respect `Retry-After` on 429)
- [x] 10a. **Unit test**: Rate limit retry logic with mocked 429 responses
- [x] 11. Parse RFC 7807 Problem Details error responses
- [x] 11a. **Unit test**: Error parsing — validation errors, unauthorized, not found, rate limited
- [x] 12. Add retry logic for transient errors (5xx, 429)
- [x] 12a. **Unit test**: Retry behavior with mocked transient failures

### Phase 4: Record Type Mapping
- [x] 13. Implement HostUp API record → `libdns.Record` conversion
- [x] 13a. **Unit test**: Map all supported types (A, AAAA, CNAME, MX, TXT, NS, SRV, CAA)
- [x] 14. Implement `libdns.Record` → HostUp API request body conversion
- [x] 14a. **Unit test**: Map all supported types back to HostUp format

### Phase 5: Zone Resolution
- [x] 15. Implement zone name → zone ID lookup via `GET /api/v2/dns-zones?name={zone}`
- [x] 15a. **Unit test**: Zone resolution — valid zone, not found, cache behavior

### Phase 6: DNS Record Management (libdns methods)

#### GetRecords — List zone records
- [x] 16. Fetch records via `GET /api/v2/dns-zones/{id}/records`
- [x] 17. Handle cursor pagination (`hasMore` / `nextCursor`) — not needed; HostUp records API returns all records in a single response with no pagination fields
- [x] 18. Map HostUp record objects to `libdns.Record` types
- [x] 16a. **Unit test**: `GetRecords` — basic zone listing, zone not found

#### AppendRecords — Create records
- [x] 19. For each record, call `POST /api/v2/dns-zones/{id}/records` with mapped fields
- [x] 20. Map `libdns.Record` types to HostUp request body format
- [x] 21. Return created records as `[]libdns.Record`
- [x] 19a. **Unit test**: `AppendRecords` — single record creation

#### SetRecords — Upsert records
- [x] 22. For each record: find existing record (by name+type+value), then:
  - If exists → `PUT /api/v2/dns-zones/{id}/records/{recordId}`
  - If not exists → `POST /api/v2/dns-zones/{id}/records`
- [x] 23. Return upserted records as `[]libdns.Record`
- [x] 22a. **Unit test**: `SetRecords` — create new, update existing

#### DeleteRecords — Remove records
- [x] 24. For each record to delete: find matching record(s) by name+type+value
- [x] 25. Call `DELETE /api/v2/dns-zones/{id}/records/{recordId}` for matches
- [x] 26. Return deleted records as `[]libdns.Record`
- [x] 24a. **Unit test**: `DeleteRecords` — existing record deletion

### Phase 7: Build Verification
- [x] 27. Verify `go build ./...` succeeds
- [x] 28. Run `go vet ./...` — no issues
- [x] 29. Run `gofmt -w .` — formatting applied
- [x] 30. Run `go mod tidy` — dependencies clean
- [x] 31. Verify all interface guards compile

### Phase 8: Integration Tests (requires real API)

> Run with: `HOSTUP_API_TOKEN=xxx HOSTUP_TEST_ZONE=example.com go test -tags=integration ./...`

- [x] 32. **Integration**: `GetRecords` — list records in real test zone
- [x] 33. **Integration**: `AppendRecords` — create A, CNAME, TXT, MX records
- [x] 34. **Integration**: `SetRecords` — update existing record, create new record
- [x] 35. **Integration**: `DeleteRecords` — delete test records, verify cleanup
- [x] 36. **Integration**: Zone resolution — resolve test zone name to ID
- [x] 37. **Integration**: Error handling — test with invalid token, non-existent zone
- [ ] 38. **Integration**: Rate limiting — verify retry behavior under load (skipped: hard to test deterministically)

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
- `SetRecords` requires finding existing records to update — fetches zone records first
- TTL minimum is 60 seconds on HostUp side
- `proxied` field is CDN-specific — ignored for DNS-only use cases
- Delete is idempotent (204 No Content) — safe to retry
- Unit tests use `httptest.Server` with mocked JSON responses — no real API access needed
- MX records encode priority in Value field as `"priority target"` (e.g., `"10 mail.example.com"`)
