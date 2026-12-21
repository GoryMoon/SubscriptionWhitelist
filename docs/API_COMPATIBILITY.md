# Public List API Compatibility Contract

This document defines the exact HTTP contract for Sublist's public list API, health endpoints, and dual-domain routing. All v1 `SubscriptionWhitelist` clients continue to work without configuration changes while new integrations use canonical slash-separated paths and Sqids.

---

## 1. Domains & Dual-Domain Routing

Sublist runs behind Traefik and serves both the canonical and legacy domains:

| Domain | Env var | Behavior |
| --- | --- | --- |
| `sublist.gorymoon.se` | `PRIMARY_DOMAIN` | Serves web UI, `/api/*`, `/list/*`, and `/health*` directly. |
| `whitelist.gorymoon.se` | `LEGACY_DOMAIN` | Serves `/api`, `/api/*`, `/list`, `/list/*`, `/health`, and `/health/*` directly with `200 OK` (never redirects API/health calls). All other `GET`/`HEAD` requests return `301 Moved Permanently` to `https://<PRIMARY_DOMAIN><path>[?<query>]` preserving path and query string. |

Trusted proxy handling is governed exclusively by `TRUSTED_PROXIES` (comma-separated CIDRs/IPs). `X-Forwarded-For` and `X-Forwarded-Proto` headers from untrusted peers are ignored when computing client IP (`r.IP()`), scheme (`r.IsSecure()`), and rate-limit buckets.

In `production`, `TrustHosts` allows only the `APP_URL` host, `PRIMARY_DOMAIN`, and `LEGACY_DOMAIN`; unrecognized `Host` headers receive `400 Bad Request`.

---

## 2. Prefixes, CORS & Channel ID Resolution

- **Prefixes:** Every list endpoint is mounted under **both** `/api/{id}/...` (canonical) and `/list/{id}/...` (legacy alias). Both prefixes run the same global middleware (`Trusted proxies`, `SecurityHeaders`, `TrustHosts` in production, `HandleCORS`, `LegacyDomainRedirect`) and route middleware (`middleware.ThrottlePerMinute(60).WithBucket("public-lists")`).
- **CORS:** Both `/api/*` and `/list/*` allow cross-origin requests from any origin (`Access-Control-Allow-Origin: *`), including `OPTIONS` preflights.
- **Public ID Lookup Order:**
  1. Decode `{id}` as a domain-separated channel **Sqid** (`channels` domain). If valid and found in `channels.id`, return that channel.
  2. Otherwise, fall back to exact match on `channels.legacy_hashid` (populated during `migrate-v1` from v1 Hashids).
  3. If neither resolves to an existing channel, return `404` with `{"message":"Id not found"}`.

---

## 3. Endpoints (17 Canonical + 17 Legacy Aliases)

Every endpoint below is served on both `/api/{id}/...` (canonical) and `/list/{id}/...` (legacy alias):

| Canonical Path | Legacy Alias | Content-Type | Cache TTL | Group | Format / Notes |
| --- | --- | --- | --- | --- | --- |
| `csv` | `csv` | `text/csv; charset=UTF-8` | `1800s` | `general` | Comma-separated `list_entries.username` |
| `nl` | `nl` | `text/plain; charset=UTF-8` | `1800s` | `general` | Newline-separated (`\n`) `list_entries.username` |
| `json` | `json_array` | `application/json; charset=UTF-8` | `1800s` | `general` | JSON array of strings (`[]` when empty) |
| `minecraft/csv` | `minecraft_csv` | `text/csv; charset=UTF-8` | `1800s` | `minecraft` | Comma-separated Minecraft usernames |
| `minecraft/nl` | `minecraft_nl` | `text/plain; charset=UTF-8` | `1800s` | `minecraft` | Newline-separated Minecraft usernames |
| `minecraft/twitch/nl` | `minecraft_twitch_nl` | `text/plain; charset=UTF-8` | `1800s` | `minecraft` | `mc.username` if no linked Twitch user or case-insensitive equal to `user.display_name`; else `mc.username:user.display_name` |
| `minecraft/json` | `minecraft_json_array` | `application/json; charset=UTF-8` | `1800s` | `minecraft` | JSON array of Minecraft usernames |
| `minecraft/uuid/csv` | `minecraft_uuid_csv` | `text/csv; charset=UTF-8` | `1800s` | `minecraft` | Comma-separated standard hyphenated 36-char UUIDs |
| `minecraft/uuid/nl` | `minecraft_uuid_nl` | `text/plain; charset=UTF-8` | `1800s` | `minecraft` | Newline-separated standard hyphenated 36-char UUIDs |
| `minecraft/uuid/json` | `minecraft_uuid_json_array` | `application/json; charset=UTF-8` | `1800s` | `minecraft` | JSON array of standard hyphenated 36-char UUIDs |
| `minecraft/allowlist` | `minecraft_whitelist` | `application/json; charset=UTF-8` | `1800s` | `minecraft` | Vanilla allowlist JSON array: `[{"uuid":"...","name":"..."}]` |
| `steam/csv` | `steam_csv` | `text/csv; charset=UTF-8` | `1800s` | `steam` | Comma-separated Steam64 IDs |
| `steam/nl` | `steam_nl` | `text/plain; charset=UTF-8` | `1800s` | `steam` | Newline-separated Steam64 IDs |
| `steam/json` | `steam_json_array` | `application/json; charset=UTF-8` | `1800s` | `steam` | JSON array of Steam64 IDs |
| `patreon/csv` | `patreon_csv` | `text/csv; charset=UTF-8` | `300s` | `patreon` | Comma-separated Patreon member full names |
| `patreon/nl` | `patreon_nl` | `text/plain; charset=UTF-8` | `300s` | `patreon` | Newline-separated Patreon member full names |
| `patreon/json` | `patreon_json_array` | `application/json; charset=UTF-8` | `300s` | `patreon` | JSON array of Patreon member full names |

Also mounted on `/api`: `GET /api/version` (reports Sublist build metadata: `name`, `version`, `commit`, and `build_time`).

---

## 4. Behavioral Invariants & v1 Bug Fixes

1. **Deterministic ordering:** All non-Patreon queries order rows by `list_entries.id ASC`.
2. **Always `200 OK` with full body:** Never emit `ETag` or `304 Not Modified` on public list responses; game servers and mod clients expect the full list body on every `200 OK`.
3. **Hyphenated 36-char UUIDs:** Minecraft UUID endpoints emit standard lowercase hyphenated 36-character UUIDs (`xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx`). Mojang's raw 32-char undashed IDs are normalized on lookup and during `migrate-v1`.
4. **Always valid JSON arrays (v1 bug fix):** In v1 PHP, calling `->toArray()` on a filtered Collection preserved sparse integer keys; if entry index `0` was invalid, `json_encode` emitted a JSON object (`{"1":"..."}`) instead of an array. v2 always serializes JSON lists as JSON arrays and empty lists as `[]` (never `null`).
5. **`channels.enabled` does not block reads:** Disabling a channel controls invite/management behavior, matching v1 where public list URLs continue returning `200 OK`.
6. **Grace period support:** When `channels.grace_period_hours > 0`, entries with `valid = false` remain included while `now < invalidated_at + grace_period_hours`. When `0`, only `valid = true` rows are queried.
7. **Query strings ignored for non-Patreon:** Non-Patreon cache keys do not vary by query string so arbitrary query params cannot bust the cache.

---

## 5. Patreon Query Parameters

Patreon endpoints accept these query parameters (matching v1 `PatreonHelper`):

| Param | Type | Default | Meaning |
| --- | --- | --- | --- |
| `py` | int (`!= 0` = true) | `0` | Paid only (`last_charge_status == "Paid"`) |
| `f` | int (`!= 0` = true) | `0` | Include `former_patron` alongside `active_patron` |
| `t` | string | `""` | Tier ID filter. When non-empty, **takes precedence over** `min`, `max`, and `to` (ignored fields are excluded from the cache key). |
| `min` | int (cents) | `-1` | Minimum pledge amount in cents (`-1` = unbounded) |
| `max` | int (cents) | `-1` | Maximum pledge amount in cents (`-1` = unbounded) |
| `to` | int (`!= 0` = true) | `0` | Compare `min`/`max` against lifetime total instead of current entitled amount |

The live Patreon API provider is wired in Stage 3; until then, the default provider returns `[]`.

---

## 6. Error Payloads

| Condition | Status | Content-Type | Body |
| --- | --- | --- | --- |
| Unknown channel Sqid / `legacy_hashid` | `404` | `application/json` | `{"message":"Id not found"}` |
| Unknown endpoint under `/{prefix}/{id}/...` (non-empty trailing path) | `404` | `application/json` | `{"message":"Invalid endpoint"}` |
| Root `/{prefix}`, `/{prefix}/`, or `/{prefix}/{id}/` | `404` | `application/json` | `{"message":"Not Found"}` |
| Rate limit exceeded | `429` | Standard Laravel `429` (`application/json` or `text/html` per `Accept`) | Standard framework `Too Many Attempts` error with `Retry-After` and `X-RateLimit-*` headers |

---

## 7. Caching, `singleflight` & Rate Limiting

- **Versioned cache invalidation:** Each channel has a version counter key `list:ver:{channelID}` (`7d` TTL). List cache entries live at `list:{channelID}:v{version}:{canonicalFormat}[:{patreonFilterKey}]`.
  - When `channels.list_dirty` is `true`, serving a request atomically clears `list_dirty = false` and bumps the version counter (invalidating all cached formats for that channel). Background jobs and management actions invalidate caches simply by setting `channels.list_dirty = true`.
- **Stampede protection:** Cache misses coalesce per cache key using `golang.org/x/sync/singleflight`, running with `context.WithoutCancel(ctx)` and a `15s` timeout so one cancelled client does not abort concurrent waiters. Note: coalesced waiters all record `cache_hit = false` (they missed the cache, even though only the singleflight leader queries Postgres/Patreon).
- **Rate limiting:** `60 req/min/IP` in shared bucket `public-lists` (backed by Redis in dev/prod, memory in tests). Responses include `X-RateLimit-Limit` and `X-RateLimit-Remaining`. Exceeded requests return a standard `429 Too Many Requests` response with `Retry-After`.

---

## 8. Stats Recording

Every `200 OK` public list response (cache hit or miss) records:
- `channels.requests = channels.requests + 1` (without modifying `channels.updated_at`).
- One row in `request_stats` (`channel_id`, `endpoint`, `cache_hit`, `agent`, `ip`, `created_at` — append-only, bounded retention).
- One atomic upsert into `request_stats_hourly` keyed by `(channel_id, bucket_hour, endpoint_group)`, incrementing `hits` and (on cache hit) `cache_hits`.

---

## 9. Health Endpoints

| Endpoint | Behavior |
| --- | --- |
| `GET /health` | Built-in framework liveness probe (`200 OK`, runs before any middleware). |
| `GET /health/ready` | Readiness probe checking PostgreSQL (`SELECT 1`) and Redis (when `CACHE_STORE=redis`, `QUEUE_CONNECTION=redis`, or `SESSION_DRIVER=redis`) with a `2s` timeout. Bypasses `TrustHosts` in production so Docker/Traefik can probe via loopback or container IP. Returns `200` when healthy or `503` JSON with per-check status on failure. |
