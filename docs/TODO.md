# Sublist Rewrite — Stage-by-Stage TODO

Legend: `[x]` Done · `[/]` In Progress · `[ ]` Pending

---

## Stage 0 — Workspace Setup, Laravel Go Spike & Living Docs
- [x] Verify local dev toolchain (`go 1.27.3`, `node v25.1.0`, `npm 11.6.2`, `docker 29.9.2`, `php 8.1.12`, `laravel 0.5.5`)
- [x] Tag `main` as `v1-laravel` and create branch `v2`
- [x] Move v1 Laravel PHP app into `legacy/` (committed in `a80ea3f`; `.idea/` untracked & gitignored)
- [x] Scaffold Laravel Go (`go.laravel.com v0.4.0`) and swap frontend from React 19 to Vue 3 (`@inertiajs/vue3`, `@vitejs/plugin-vue`, `vue-tsc`, Tailwind v4)
- [x] Update `.agents/skills/inertia-frontend/SKILL.md` for Vue 3
- [x] Create `docker/docker-compose.dev.yml` (`postgres:17`, `redis:7`, `mailpit`, optional `mysql-legacy` profile)
- [x] Configure `.env.example` and `.env` for Sublist
- [x] Add GitHub Actions CI workflow (`.github/workflows/ci.yml`)
- [x] Write `AGENTS.md`, `docs/DECISIONS.md`, and `docs/TODO.md`
- [x] Start dev containers, run initial migrations, verify `vue-tsc`, `vp check`, `vp build`, `go vet`, `go test`, HTTP `/` + `/up`, and `reverb:start`

---

## Stage 1 — PostgreSQL Schema, Sqids/Hashids, RBAC Foundation & `migrate-v1`
- [x] PostgreSQL migrations:
  - [x] `channels` (incl. `legacy_hashid`, `owner_user_id`, `valid_plans`, `auto_sync`, `sync_option`, `grace_period_hours`, `list_dirty`, `requests`, `last_synced_at`, `last_sync_error`, `token_valid`)
  - [x] `twitch_users` (incl. `role`, `scopes`, encrypted OAuth tokens)
  - [x] `channel_members` (`channel_id`, `user_id`, `role`, `invited_by`)
  - [x] `minecraft_users`, `steam_users`, `patreon_users`
  - [x] `list_entries` (incl. `invalidated_at`, `UNIQUE(channel_id, username)`, clean nullable FKs)
  - [x] `request_stats` + `request_stats_hourly` rollup table
  - [x] `audit_logs` + `sync_runs`
- [x] Implement Sqids service (`channels`, `users`, `entries`) + Hashids legacy fallback decoder
- [x] Implement PHP Laravel `Crypt::decrypt` compatibility helper (AES-256-CBC + HMAC-SHA256 + PHP string unserialize) + v2 encryption
- [x] Implement `ChannelPolicy` RBAC layer + `admin:grant` / `admin:revoke` CLI commands
- [x] Build `migrate-v1` CLI command (MySQL v1 → Postgres v2, preserve PKs, reset sequences, populate `legacy_hashid`, seed `channel_members` owner rows, optional `--admin-uid` bootstrap, re-encrypt tokens, `--dry-run`, `--truncate`)
- [x] Tests: golden PHP Hashids & `Crypt` vectors, Sqids round-trip, `ChannelPolicy` matrix, `admin:grant`/`admin:revoke`, `migrate-v1` snapshot + live MySQL 8 → Postgres 17 integration test

---

## Stage 2 — Public List API, Dual-Domain Middleware, Caching, Rate Limiting & Stats
- [x] Write `docs/API_COMPATIBILITY.md` documenting exact contract for all canonical & legacy endpoints
- [x] Implement all 17 legacy underscore endpoints + canonical slash-separated endpoints (`/minecraft/allowlist`, `/minecraft/nl`, etc.) on both `/api` and `/list`
- [x] Sqids decode with `channels.legacy_hashid` fallback; exact 404 JSON error payloads; CORS (`*`)
- [x] Deterministic `ORDER BY list_entries.id ASC`, always `200 OK` full payload (no `ETag`/`304`), standard hyphenated 36-char UUIDs, valid JSON arrays (`[]` when empty)
- [x] Traefik dual-domain middleware (`whitelist.gorymoon.se` serves `/api/*`, `/list/*`, `/health*` directly; `301` redirects web UI `GET`/`HEAD` to `sublist.gorymoon.se`) + `TRUSTED_PROXIES` IP extraction
- [x] Redis caching with dirty-flag invalidation (`1800s` Twitch/MC/Steam, `300s` Patreon) + `singleflight` cache-stampede protection
- [x] Redis rate limiting (`60 req/min/IP`, standard `429` response with `Retry-After`)
- [x] Record `request_stats`, `request_stats_hourly` upserts, and `channels.requests` increment
- [x] Health endpoints: `/health` and `/health/ready` (Postgres + Redis)
- [x] Tests: table-driven compatibility suite (all endpoints × `/api` & `/list`), empty/index-0-filtered JSON arrays, `minecraft_twitch_nl`, `singleflight`, cache hit/invalidation, rate limiting, dual-domain redirect vs direct `200`, trusted proxy spoofing prevention

---

## Stage 3 — External Integrations & Auth Flows (Twitch, Steam, Patreon, Mojang)
- [x] Twitch OAuth2 (`/login`, `/auth/twitch/redirect`, `/auth/twitch/callback`, `/auth/logout`), scopes (`channel:read:subscriptions`, `user:read:subscriptions`, persisted in `twitch_users.scopes` for future incremental scope upgrades), session/broadcaster/admin middleware, intended-redirect handling
- [x] Profile account deletion (`DELETE /profile`) capturing token before cascade delete & revoking at Twitch (fixes v1 bug)
- [x] Twitch Helix client (`integrations/twitch`, backed by `github.com/nicklaw5/helix/v2`, wired into `services.Services`): `CheckUserSubscription` (fixes user token refresh bug), batched `GetBroadcasterSubscriptions` (100 IDs/call + token refresh)
- [x] Steam OpenID 2.0 (`/auth/steam/link`, `/auth/steam/callback`, `/auth/steam/unlink`) via `github.com/yohcop/openid-go` with cache-backed `NonceStore` + `ISteamUser/GetPlayerSummaries` (`integrations/steam`, wired into `services.Services`)
- [x] Patreon OAuth2 (`/auth/patreon/link`, `/auth/patreon/callback`, `/auth/patreon/unlink`, `/profile/patreon/campaigns` verified server-side against `ListCampaigns`) via `golang.org/x/oauth2`, published tiers, paginated members with `py`/`f`/`t`/`min`/`max`/`to` filters (fixes retry-after-refresh bug), in `integrations/patreon` wired into Stage 2 `patreon_*` endpoints via `services.Services`
- [x] Mojang API client (`integrations/mojang`, wired into `services.Services`): single lookup, 10-name chunked batch lookup, `sessionserver` UUID → username lookup (replaces retired `/names` endpoint)
- [x] Tests: `httptest.Server` suites covering happy paths, 401 refresh & retry, Patreon filter combinations, Mojang chunking, Steam OpenID XRDS + nonce replay rejection, auth/deletion flows

---

## Stage 4 — Background Jobs, Scheduler, CLI Commands & Reverb Realtime
- [x] Redis queue jobs: `SyncDispatcher`, `SyncChannel` (100-ID batching, 550-batch 5-min requeue, Prime grace period, broken-token error recording, `sync_runs`), `SyncUser`, `SyncMinecraftName`, `SyncAllMinecraftNames` (10-name chunking), `SyncMinecraftUuids` (`sessionserver`, 550-req & Mojang 429 11-min chunking, multi-channel dirty invalidation fix), `CleanRequestStats` (configurable raw + hourly retention), `FlushTrafficTicks` (3s coalesced traffic buffer)
- [x] Scheduler (`daily` daily, `twice_weekly` Tue/Fri, `weekly` weekly, `SyncMinecraftUuids` weekly, `CleanRequestStats` daily)
- [x] Reverb private channel auth (`private-channel.{channel_sqid}`, `private-users.{user_sqid}`, `private-admin.ops`) + events (`SubSyncDone`, `MCSyncDone`, `MCUserSyncDone`, throttled traffic ticks, `AdminSyncRunUpdated`)
- [x] CLI commands: `sync:channel`, `sync:mc-names`, `sync:mc-uuids` (flexible Sqid/Hashid/ID/Twitch login lookup + `--sync` inline flag)
- [x] Tests: job integration tests (mocked HTTP + Postgres), rate-limit requeue, Prime grace period, multi-channel invalidation, `sync_runs`, retention cleanup, Reverb auth/broadcast & 429 traffic-tick tests

---

## Stage 5 — Frontend Shell, Public Pages, Dashboard & Profile
- [x] Install & configure shadcn-vue / Reka UI primitives + dark/light mode toggle + Lucide icons + Laravel Echo (`@laravel/echo-vue` / `pusher-js`)
- [x] Shared app layout (Sublist branding, Twitch purple accent, responsive nav, toasts, zero AI slop)
- [x] Public pages: Home (`/`), Login (`/login`), About (`/about` with Go `-ldflags` version/commit), Privacy Policy (`/privacy`), Terms of Service (`/terms`), legacy `/privacy-tos` `301` redirect to `/privacy` (with obfuscated contact email)
- [x] Core authenticated pages: Dashboard (`/dashboard`), Profile (`/profile`, Steam & Patreon link/unlink, campaign selector, persistent banner when Patreon is linked without a selected campaign with link to `/profile/patreon/campaigns`, GDPR Art. 20 data export at `/profile/export`, Danger Zone account deletion modal)
- [x] Tests: Inertia route & auth tests, `vue-tsc`, `vp check`, `vp build`

---

## Stage 6 — Subscriber Experience
- [x] `/subscriber`: channel search with live autocomplete of enabled channels navigating directly to `/channel/{name}` (`/channel/?channel=...` dropped), entry cards with inline edit, status pills (`Subscribed`, `Grace Period`, `Expired`, `MC Verified`, `Steam Linked`), synchronous **"Re-check subscription"** (per-entry & Re-check all), Steam link/unlink, delete entry, Reverb live MC badge updates
- [x] `/channel/{channel}`: public guest invite preview card (returning to `/channel/{name}` after Twitch login), add self via username form or one-click Steam link
- [x] Tests: feature tests for all subscriber actions (incl. unsubbed auto-invalidation on edit, duplicate username, Steam link/unlink, orphan MC cleanup, autocomplete, safe return URLs) + manual browser verification

---

## Stage 7 — Manage Workspace (`/manage/{sqid}`), Links, Live Stats & UX Additions
- [ ] Legacy `/broadcaster` & `/broadcaster/{links|list|stats}` redirects to `/manage/{sqid}/*`
- [ ] Admin viewing banner (`Viewing @Streamer as Admin`) + broken-token / sync-health reconnect banner + Patreon linked without selected campaign banner (linking to `/profile/patreon/campaigns`)
- [ ] Settings (`/manage/{sqid}`): enable toggle, tier checkboxes, auto-sync cadence, Prime-sub grace period selector, copyable invite link
- [ ] Links (`/manage/{sqid}/links`): tabbed copyable URLs (canonical slash Sqid URLs + collapsible legacy note), interactive Patreon query builder, live response preview box, SMTP Contact form (custom `mail.Transport`, verified with Mailpit)
- [ ] Userlist (`/manage/{sqid}/list`): stat cards, `@tanstack/vue-table` (server-side pagination/sort/search), quick filter chips, bulk row selection, add custom usernames, **Bulk CSV Import (with preview modal) & Export**, manual Sync, Remove Invalid / Remove All modals (transactional + cache invalidation + MC cleanup), Reverb live refresh
- [ ] Stats (`/manage/{sqid}/stats`): totals, timeframe toggle (`1h`, `24h`, `48h`, `7d`, `30d`), `Chart.js` v4 chart with **live Reverb traffic ticks**, endpoint/User-Agent breakdown, cache hit ratio
- [ ] Audit Log (`/manage/{sqid}/audit`): filterable activity feed by action category & actor with expandable detail payload
- [ ] Update `About.vue` "v2 Technology Stack" list with newly installed libraries (e.g. `@tanstack/vue-table`, `Chart.js` / `vue-chartjs`)
- [ ] Update `Privacy.vue` and `Terms.vue` (and bump their "Last updated" dates) if data handling changes (e.g. SMTP contact form, custom CSV imports)
- [ ] Tests: comprehensive feature tests for all `/manage` routes, redirects, RBAC denials, CSV import/export, audit logging, SMTP Mailpit transport, stats rollups

---

## Stage 8 — Admin Live Operations Dashboard & Jobs Monitor
- [ ] `/admin`: real-time Reverb Operations Dashboard (KPI cards, live-updating traffic chart, cache hit ratio, pauseable live request feed, top channels & endpoint breakdowns)
- [ ] `/admin/channels`: filterable/sortable Channels Explorer with **slide-over overview drawer (`Sheet`)** + "Open in Manage →" link
- [ ] `/admin/jobs`: live `sync_runs` history, error details, Redis queue depths, retry/manual sync triggers, Postgres/Redis health indicators
- [ ] Tests: strict RBAC authorization tests + feature tests for all admin endpoints & aggregations

---

## Stage 9 — Production Dockerization, Parity Verification & Cutover
- [ ] Multi-stage `docker/Dockerfile` (Node builds Vite → Go compiles binary → minimal non-root runtime image)
- [ ] Production `docker/docker-compose.yml` (`app`, `worker`, `reverb`, `postgres`, `redis`, healthchecks, Traefik labels/notes) + `.env.production.example`
- [ ] End-to-end parity verification: seed v1 MySQL → run `migrate-v1` → diff all 17 API endpoints between v1 and v2 → full Docker Compose smoke test (login, CSV import, public list, rate limit, Reverb live updates, SMTP email, admin dashboard)
- [ ] Update Twitch & Patreon OAuth redirect URIs and app icon URLs for `sublist.gorymoon.se`
- [ ] Verify production readiness with user, remove `legacy/` on `v2`, merge `v2` → `main`
- [ ] Review `Privacy.vue` and `Terms.vue` before production cutover and bump their "Last updated" dates

---

## Post-v2 Backlog
- [ ] **Delegated Moderator Setup & Invites UI:** Incremental Twitch OAuth re-auth — request `moderation:read` only when a broadcaster enables moderator support (`GET /helix/moderation/moderators`) and `user:read:moderated_channels` only when a moderator uses the moderator flow (`GET /helix/moderation/channels`); mod-initiated pre-config + one-click streamer approval link, broadcaster "Invite from your Twitch Mods" picker, periodic auto-revoke on unmod
- [ ] **Twitch EventSub Webhooks:** Real-time `channel.subscribe` / `channel.subscription.end` updates supplementing scheduled Helix syncs
- [ ] **Additional Platforms:** Extensible architecture for Discord, YouTube memberships, Ko-fi, etc.
