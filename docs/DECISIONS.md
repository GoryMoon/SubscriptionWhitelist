# Architecture Decision Records (ADRs)

This file tracks key architectural and product decisions made for the **Sublist** v2 rewrite.

---

## ADR-001: Brand Rename to Sublist
- **Status:** Accepted
- **Decision:** Rebrand *SubscriptionWhitelist* / *TwitchWhitelist* to **Sublist** (*Subscriber List*). Use clean terminology internally (`list_entries`, `ListEntry`, UI copy), while keeping backwards-compatible external API aliases (e.g. `minecraft_whitelist`) and the legacy domain (`whitelist.gorymoon.se` for API traffic).
- **Rationale:** Moves away from outdated "whitelist" naming, is short and memorable, matches the existing `/list/` prefix, and generalizes naturally to multi-platform subscriptions (Twitch, Patreon, and future platforms).

---

## ADR-002: Git Strategy (`v1-laravel` Tag, Branch `v2`, `legacy/` Folder)
- **Status:** Accepted
- **Decision:** Tag `main` as `v1-laravel`, create branch `v2`, and move the existing Laravel 8 PHP codebase into `legacy/` (committed separately as `a80ea3f`). Remove `legacy/` only after Stage 9 production cutover is verified. `.idea/` is untracked and gitignored.
- **Rationale:** Keeps `main` untouched, provides side-by-side reference access for compatibility verification and golden PHP test vectors, and keeps git rename history clean.

---

## ADR-003: Backend & Frontend Stack (Laravel Go + Inertia Vue 3 + Built-in Reverb)
- **Status:** Accepted
- **Decision:** Build v2 using **Laravel Go** (`go.laravel.com v0.4.0`, Go `1.27`, native root package layout: `bootstrap/`, `routes/`, `handlers/`, `models/`, `services/`, `integrations/`, `commands/`, `jobs/`, `events/`, `listeners/`, `database/`, `resources/`, `tests/`), **Inertia v3 + Vue 3 + TypeScript + Tailwind CSS v4 + shadcn-vue / Reka UI** (`@tanstack/vue-table`, `Chart.js` v4 / `vue-chartjs`, dark/light mode), and built-in **Go Reverb** WebSockets.
- **Stage 0 Spike Findings:**
  1. `laravel new --go` (CLI `0.5.5`) currently scaffolds React 19 by default with no `--vue` flag, but `@inertiajs/vite` has first-class built-in Vue 3 support (`@inertiajs/vue3`, `@vitejs/plugin-vue`, `.vue` SFCs, SSR). We swapped the starter frontend directly to Vue 3.
  2. `go.laravel.com v0.4.0` includes a single-process Go Reverb server (`./sublist reverb:start`). For our single-VPS Docker Compose setup, running a dedicated `reverb` container from the same image gives us self-hosted WebSockets with zero third-party SaaS cost (`app` and `worker` publish signed events to `http://reverb:8080`).
  3. `go.laravel.com v0.4.0` ships `log`, `resend`, `ses`, and `failover` mailers plus a clean `mail.Transport` interface. We will write a compact custom SMTP `mail.Transport` in Stage 7 for Mailpit (dev) and production SMTP delivery of the broadcaster contact form.
- **Tradeoff:** Pre-1.0 beta APIs may change before 1.0; mitigated via bundled version-matched docs and `upgrading-laravel-go` skill.

---

## ADR-004: PostgreSQL + Clean v2 Schema + `migrate-v1` CLI Tool
- **Status:** Accepted
- **Decision:** Switch from MySQL to **PostgreSQL 17** with a clean Sublist schema (fixing v1 nullable-FK drift and adding proper unique constraints). Provide a tested Go `migrate-v1` CLI command that migrates v1 MySQL data into Postgres, preserves exact integer primary keys, resets Postgres sequences (`setval`), decrypts Laravel PHP `APP_KEY` encrypted tokens (AES-256-CBC + HMAC-SHA256 + PHP `serialize()` string decoding), re-encrypts them with the v2 key, cleans/reports orphans, and supports `--dry-run`.
- **Rationale:** Clean schema without legacy baggage, repeatable migration testing against production snapshots before cutover, and full PK preservation. During `migrate-v1`, duplicate `minecraft_users.uuid` rows (v1 stored 1 row per whitelist entry) are deduplicated to one canonical row per lowercase UUID while remapping `list_entries.minecraft_id`, and `steam_users` / `patreon_users` / `list_entries(channel_id, username)` collisions are resolved deterministically with warnings.

---

## ADR-005: Sqids for v2 IDs + `channels.legacy_hashid` Fallback
- **Status:** Accepted
- **Decision:** Adopt **Sqids** (custom shuffled alphabet, min length `10`) for all canonical v2 public IDs (`channels`, `users`, `entries`). Because Sqids is not wire-compatible with Hashids, `migrate-v1` precomputes each migrated channel's v1 Hashid (using `--hashids-salt` and `--hashids-length`) into a unique nullable `channels.legacy_hashid` column. Public list routes decode `{id}` via Sqids first and fall back to `legacy_hashid`.
- **Rationale:** Short, clean, profanity-free v2 IDs with zero risk of breaking existing v1 broadcaster links and zero Sqid/Hashid decoding collisions.

---

## ADR-006: Slash-Separated Public List API + Full Legacy Compatibility
- **Status:** Accepted
- **Decision:**
  - Introduce canonical slash-separated endpoints under `/list/{sqid}/...` (and `/api/{sqid}/...`): `/csv`, `/nl`, `/json`, `/minecraft/csv`, `/minecraft/nl`, `/minecraft/json`, `/minecraft/twitch/nl`, `/minecraft/uuid/csv`, `/minecraft/uuid/nl`, `/minecraft/uuid/json`, `/minecraft/allowlist`, `/steam/csv`, `/steam/nl`, `/steam/json`, `/patreon/csv`, `/patreon/nl`, `/patreon/json`.
  - Preserve all 17 legacy underscore paths (`minecraft_whitelist`, `json_array`, etc.) routed to the exact same Go handlers on both `/api` and `/list`.
  - Enforce deterministic **`ORDER BY list_entries.id ASC`** (PostgreSQL MVCC moves updated rows).
  - Always return **`200 OK` with full payload** (no `ETag` / `304 Not Modified`) because game-server HTTP clients vary in `304` handling.
  - Emit **standard hyphenated 36-char UUIDs** (normalizing Mojang's raw undashed 32-char IDs on lookup and during `migrate-v1`).
  - Always serialize valid JSON arrays (`[]` when empty), fixing v1's PHP associative-array bug.
  - Wrap cache misses in `golang.org/x/sync/singleflight` to prevent cache stampedes (especially on Patreon endpoints).

---

## ADR-007: Traefik Dual-Domain Routing & Trusted Proxies
- **Status:** Accepted
- **Decision:** Route both `sublist.gorymoon.se` (primary) and `whitelist.gorymoon.se` (legacy) through Traefik to `sublist-app`.
  - Requests to `whitelist.gorymoon.se` matching `/api/*`, `/list/*`, or `/health*` are served **directly (`200 OK`, never redirected)**.
  - All other `GET`/`HEAD` web UI requests to `whitelist.gorymoon.se` receive a **`301` redirect** preserving path and query string to `https://sublist.gorymoon.se/...`.
  - Respect `X-Forwarded-For`, `X-Forwarded-Host`, and `X-Forwarded-Proto` **only** from CIDRs listed in `TRUSTED_PROXIES` so clients cannot spoof IPs to bypass rate limiting (`60 req/min/IP`).

---

## ADR-008: Database RBAC & Twitch Moderator Verification Preparation
- **Status:** Accepted
- **Decision:**
  - Store global admin status in `twitch_users.role` (`'user' | 'admin'`, default `'user'`), managed via the `admin:grant` / `admin:revoke` CLI commands (and optional `--admin-uid` during `migrate-v1`), with no runtime `ADMIN_UID` env var.
  - Model channel ownership & future delegation via `channels.owner_user_id` and `channel_members` (`channel_id`, `user_id`, `role: 'owner' | 'manager' | 'moderator'`, `invited_by`, `created_at`), auto-seeding `owner`.
  - Authorize every channel action through a unified `ChannelPolicy` (`entries.manage`, `links.view`, `sync.trigger`, `settings.edit`, `members.manage`, `integrations.manage`) with global admin override.
  - Store granted OAuth scopes on `twitch_users.scopes`. Normal Twitch login requests only `channel:read:subscriptions` and `user:read:subscriptions` (matching v1). When moderator support is added post-v2, request `moderation:read` incrementally via re-auth only when a broadcaster enables moderator support on their channel (to query `GET /helix/moderation/moderators`), and `user:read:moderated_channels` only when a moderator uses the moderator flow (to query `GET /helix/moderation/channels`). Migrated v1 tokens keep working seamlessly.

---

## ADR-009: Shared `/manage/{sqid}/...` Workspace & Admin Overview Drawer
- **Status:** Accepted
- **Decision:**
  - Keep `/channel/{name}` 100% compatible for subscriber invites; drop `/channel/?channel={name}` (legacy HTML GET form workaround that leaked CSRF tokens).
  - Use **`/manage/{sqid}/...`** as the canonical channel management workspace (Settings, Links, Userlist, Stats, Audit Log) shared by owners, future moderators, and admins.
  - Redirect legacy `/broadcaster` and `/broadcaster/{links|list|stats}` to the matching `/manage/{sqid}/*` route.
  - In `/admin/channels`, clicking a channel opens an **overview slide-over drawer (`Sheet`)** first (summary metrics, 24h mini chart, members, sync status) with an **"Open in Manage →"** button to jump into `/manage/{sqid}/...` with an admin banner.

---

## ADR-010: Real-Time Reverb Architecture
- **Status:** Accepted
- **Decision:** Use built-in Go Reverb across four real-time experiences:
  1. **Admin Live Operations Dashboard** (throttled 2–5s traffic ticks, cache hit ratio, pauseable live request feed, job/sync status updates).
  2. **Broadcaster Live Stats (`/manage/{sqid}/stats`)** (throttled traffic ticks over `private-channel.{id}`, replacing v1's 60s polling bar).
  3. **Broadcaster Userlist Sync Updates** (`SubSyncDone`, `MCSyncDone` on `private-channel.{id}`).
  4. **Subscriber Live Minecraft Verification** (`MCUserSyncDone` on `private-users.{user_sqid}`).

---

## ADR-011: Bounded Disk-Safe Request Stats & Hourly Rollups
- **Status:** Accepted
- **Decision:** Keep raw `request_stats` rows on a short configurable retention window (`REQUEST_STATS_RAW_RETENTION_HOURS=72`) and aggregate compact `request_stats_hourly` rollups (`channel_id`, `hour`, `endpoint_group`, `hits`, `cache_hits`, `rate_limited`), pruned on a longer bounded window (`REQUEST_STATS_HOURLY_RETENTION_DAYS=90`).
- **Rationale:** Enables 1h / 24h / 48h / 7d / 30d analytics and cache hit ratios while guaranteeing tiny, predictable disk usage.

---

## ADR-012: Broadcaster Sync-Health Banner & Optional Prime-Sub Grace Period
- **Status:** Accepted
- **Decision:**
  - Track `channels.last_synced_at`, `channels.last_sync_error`, and `channels.token_valid` so revoked Twitch/Patreon tokens surface a prominent reconnect banner in `/manage/{sqid}` and `/admin`.
  - Add `list_entries.invalidated_at` and optional `channels.grace_period_hours` (`0` default = immediate, or `24` / `48` / `72`) so Prime subscribers (who cannot auto-renew) aren't immediately removed during brief renewal gaps.

---

## ADR-013: Catalog of Audited v1 Bugs to Fix (With Regression Tests)
1. PHP associative-array JSON bug (`WhitelistRepository::process`, `PatreonHelper::getPatreons`) → always output JSON arrays (`[]`).
2. Retired Mojang `/user/profiles/{uuid}/names` endpoint → migrate to `https://sessionserver.mojang.com/session/minecraft/profile/{uuid}`.
3. Mojang `POST /profiles/minecraft` missing 10-name batch chunking → chunk to 10 names/request.
4. `TwitchUtils::checkIfSubbed` refreshed broadcaster token instead of subscriber token on `401` → refresh matching token owner.
5. `PatreonAPI::getEndpoint` aborted on `-1` instead of retrying after token refresh → retry once after refresh.
6. `SyncMinecraftUuids` only marked 1 channel dirty globally → track all affected channel IDs and notify each.
7. Broadcaster `removeAll` / `removeInvalid` skipped dirty flag & orphaned `minecraft_users` cleanup → run transactionally and invalidate cache.
8. `MainController@profileDelete` read `access_token` after deleting user → capture token before deletion and revoke cleanly.
9. Laravel 8 migration nullable-FK drift (4 FK columns) → clean PostgreSQL schema with explicit nullability & `UNIQUE(channel_id, username)`.

---

## ADR-014: Post-v2 Backlog
- **Delegated Moderator Setup Flow:** Verified Twitch moderators (`user:read:moderated_channels` / `moderation:read`) pre-configure draft channel settings and share a single approval link with the streamer for minimal-friction setup and role assignment.
- **Twitch EventSub Webhooks:** Real-time `channel.subscribe` / `channel.subscription.end` updates alongside scheduled Helix reconciliation.
- **Additional Platforms:** Extensible architecture for future subscription providers (Discord roles, YouTube memberships, Ko-fi, etc.).

---

## ADR-015: Integration Libraries & `/auth/*` Route Layout
- **Status:** Accepted
- **Decision:**
  - Group authentication actions and external callbacks under `/auth/*` (`/auth/twitch/{redirect,callback}`, `/auth/logout`, `/auth/steam/{link,callback,unlink}`, `/auth/patreon/{link,callback,unlink}`), while keeping `/login` at root and `/profile/patreon/campaigns` under `/profile`. Legacy v1 paths (`/login/authorize`, `/token`, `/profile/{steam,patreon}/*`) are dropped cleanly.
  - Wrap established Go libraries behind thin, goroutine-safe `integrations/` adapters:
    - **Twitch:** `github.com/nicklaw5/helix/v2` for OAuth2 and Helix API (fresh per-operation client sharing a pooled `*http.Client` so concurrent calls with different user tokens stay race-free).
    - **Steam:** `github.com/yohcop/openid-go` for OpenID 2.0 (with a Laravel `cache.Add`-backed `NonceStore` for cross-replica replay protection) + `httpclient` for `GetPlayerSummaries`. `coreos/go-oidc` is incompatible because Steam uses OpenID 2.0 rather than OIDC.
    - **Patreon:** `golang.org/x/oauth2` for OAuth2 + direct typed JSON:API v2 decoding via `httpclient` for the 4 read-only endpoints (`identity`, `campaigns`, `tiers`, `members`). JSON:API libraries like `hashicorp/jsonapi` omit top-level `meta` pagination cursors and add friction on nullable fields.
    - **Mojang:** Direct `httpclient` calls (3 unauthenticated JSON endpoints).
  - **Why not `go.laravel.com/auth/social`:** In `v0.4.0`, `social` unmarshals `"scope"` into `string` (fails on Twitch's JSON array `"scope": [...]`), enforces PKCE unconditionally, and only covers initial login rather than ongoing API/refresh/revoke flows.
  - **Dynamic callback URLs:** OAuth/OpenID callback URLs for Twitch, Patreon, and Steam are derived dynamically via `urls.Route(r, ...)` from the current request (matching `go.laravel.com/auth/social` and avoiding session/host mismatch), rather than configured via `*_REDIRECT_URI` env vars.

---

## ADR-016: Stage 4 Background Sync, Priority Queues, Coalesced Traffic Ticks & Reverb Channel Contract
- **Status:** Accepted
- **Decision:**
  - **Reverb private channels:** Standardize on Sqids and unified policy checks across all three private channels: `private-channel.{channel_sqid}` (`policies.ViewChannel`), `private-users.{user_sqid}` (matching authenticated user Sqid), and `private-admin.ops` (`policies.ViewAdminDashboard`).
  - **Priority queue topology:** Route jobs across three Redis queues (`broadcasts`, `default`, `sync`) polled as `--queue=broadcasts,default,sync` with `BlockFor: 5s` on the `redis` connection so scheduled batch sync bursts never block interactive lookups or live Reverb broadcasts.
  - **Coalesced traffic ticks:** Buffer public list hits (`200` and `429`) in a cache-locked 3-second window and schedule one delayed `jobs.FlushTrafficTicks` job on `broadcasts`. `ChannelTrafficTick` and `AdminTrafficTick` (with a capped 25-item recent sample) use `BroadcastNow()` inside the flush job to avoid a double queue hop and emit zero traffic when idle.
  - **`SyncChannel` batching & continuation:** Use **100-ID Helix batches** (`twitch.MaxSubscriptionUserIDs`, ~25% fewer API calls than v1's 80-ID batches) with up to 550 batches per chunk and 5-minute delayed continuation sharing a single `sync_runs` row. Twitch auth errors fail permanently and mark `channels.token_valid = false`; transient errors retry with backoff.
  - **Shared `minecraft_users` & Mojang rate limits:** Unlinking a missing profile only deletes `minecraft_users` rows with zero remaining references. `SyncMinecraftUuids` requeues remaining unprocessed IDs after 11 minutes on both the 550-request cap and Mojang `429` (including the 429'd ID), and marks **all** affected channels dirty + broadcasts `MCSyncDone` to each (fixing v1 bug #6). `sync_runs` tracks bulk/scheduled jobs (`sync_channel`, `sync_all_mc_names`, `sync_mc_uuids`, `clean_request_stats`).
  - **CLI sync commands:** Use colon-namespaced `sync:channel`, `sync:mc-names`, and `sync:mc-uuids` (matching `admin:grant`/`admin:revoke`), resolving channels by Sqid, legacy Hashid, numeric ID, or owner Twitch login/UID, with an optional `--sync` flag for inline execution.

---

## ADR-017: Stage 5 Frontend Foundation (`shadcn-vue`, CSR, Server Head & Persistent Shell)
- **Status:** Accepted
- **Decision:**
  - **UI system & theme tokens:** Initialize `shadcn-vue` (`reka-nova` style, `reka` base, `zinc` neutral surfaces, `inter` font, `@lucide/vue` icons). Reserve Twitch purple strictly for `--primary` and `--ring` (`oklch(0.541 0.245 293)` light / `oklch(0.627 0.235 293)` dark), add semantic `--warning` and `--success` token pairs, and set `color-scheme` + global pointer cursors on enabled buttons.
  - **Branding & icons:** Adopt the V2 staggered "S" rounded-tile mark (`SublistMark.vue` driven by `text-primary` / `currentColor`) paired with an adaptive `public/favicon.svg` (`#7c3aed` light / `#9146ff` dark), multi-size `favicon.ico`, PNG favicons, iOS/Android touch/maskable icons, and `public/site.webmanifest` (no service worker).
  - **Client-side rendering (no Node SSR):** Keep `INERTIA_SSR=false` so production stays a lean Go binary without a Node.js runtime process. Pair server-side `go.laravel.com/head` metadata (`TitleTemplate: "%s - Sublist"`, canonical URLs, `noindex, follow` on errors) with Inertia's `serverHead: true` option for dynamic SPA title updates.
  - **Persistent shell & global banners:** Wrap pages in `AppLayout.vue` with a sticky top navbar, mobile `Sheet` drawer, `ThemeToggle` (`localStorage` key `sublist-theme` with an inline anti-FOUC script in `app.html`), `vue-sonner` toast bridge on `router.on('success', ...)`, and `GlobalBanners.vue` powered by a lazy `sharedUser` DTO (`auth.user`: `patreon_needs_campaign`, `channel_token_invalid`, `owned_channel_sqid`).
  - **Public home stats & Echo client:** Cache aggregate public stats (`home:public_stats`, 5 min TTL) on `GET /` with DB fallback only on cache-layer errors. Guard `@laravel/echo-vue` initialization (`broadcaster: 'reverb'`, `namespace: false`) in `resources/js/lib/echo.ts` behind `VITE_REVERB_APP_KEY`.
  - **Obfuscated contact email & safe external links:** Base64-encode `CONTACT_EMAIL` on the server for `/privacy-tos` and decode on demand in the browser; render OAuth redirect links (`/auth/twitch/redirect`, `/auth/steam/link`, `/auth/patreon/link`) as plain `<a>` elements rather than Inertia `<Link>`. Guard third-party URLs with `safeExternalUrl` and strip HTML tags from Patreon campaign summaries before rendering as plain text (never `v-html`).
