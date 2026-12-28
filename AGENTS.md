# Sublist (Laravel for Go Application)

This is **Sublist** (formerly *SubscriptionWhitelist* / *TwitchWhitelist*), a full-stack Laravel for Go application with an **Inertia v3 + Vue 3 + TypeScript + Tailwind CSS v4** frontend, built-in **Go Reverb** WebSockets, **PostgreSQL**, and **Redis**, deployed via Docker Compose behind Traefik.

The legacy Laravel 8 / PHP v1 codebase lives read-only in `legacy/` until Stage 9 cutover.

## Project Layout

Follow the native Laravel for Go package layout:

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, database drivers, migrations, seeders, commands, schedule, listeners, jobs, and services.
- `routes/` — Route definitions (`web.go`, `api.go`, `channels.go`).
- `handlers/` — Request handler packages organized by resource.
- `models/` — Database models (and `CurrentUser`).
- `services/` — Application services built in `services.New` and accessed via `services.From(ctx)`.
- `integrations/` — Dedicated external API client packages (`twitch`, `steam`, `patreon`, `mojang`) wired into `services.Services`.
- `commands/` — Console commands (including `migrate-v1`, sync utilities) and scheduled tasks.
- `jobs/` — Queued jobs.
- `events/` & `listeners/` — Application events (including Reverb broadcasts) and listeners.
- `database/` — Forward-only PostgreSQL migrations, seeders, and factories.
- `resources/js/pages/` — Inertia Vue 3 SFC page components.
- `resources/js/components/`, `resources/js/layouts/`, `resources/js/types/` — Shared frontend UI, layouts, and TypeScript types.
- `tests/feature/` — Feature and integration tests using `tests.New(t)`.
- `docker/` — Local dev (`docker-compose.dev.yml`) and production (`Dockerfile`, `docker-compose.yml`) container definitions.
- `docs/` — Living project documentation (`TODO.md`, `DECISIONS.md`, and `API_COMPATIBILITY.md` in Stage 2).
- `legacy/` — Read-only v1 Laravel PHP app for reference & golden compatibility vectors (removed after Stage 9 cutover).

## Commands

- Run tests: `go test -race ./...` (filter by name, e.g. `go test ./tests/feature -run Lists`)
- Run app commands: `laravel <command>` or `go run . <command>` (e.g. `go run . route:list`, `go run . migrate`, `go run . reverb:start`)
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `pnpm run types:check` (`vue-tsc --noEmit`)
- Lint/format frontend: `pnpm run check` / `pnpm run check:fix` (`vp check`)
- Build frontend assets: `pnpm run build` (or `pnpm run build:ssr` for SSR)
- Local dev infra: `docker compose -f docker/docker-compose.dev.yml up -d`

## Multi-Stage Workflow Rules

- **Work one stage at a time** (Stages 0–9 tracked in `docs/TODO.md`). Do not jump ahead into later stages without user review.
- **User handles commits:** Do not run `git commit` yourself — leave changes ready for review and suggest clean commit message(s) at the end of each stage.
- Keep `docs/TODO.md` updated as tasks complete and record new architectural choices in `docs/DECISIONS.md`.
- **Testing Mandate:** Every new handler, service, RBAC policy, model query, job, formatter, and external API client MUST include unit and/or integration tests covering happy paths, validation errors, auth/RBAC denials, edge cases, AND v1 bug regressions — not just bugfixes.

## Framework & Code Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks — use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns.
- Keep handlers lean and resource-oriented (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`), creating focused sub-resource handler packages when an operation doesn't fit those verbs.
- Prefer models, `model.Load` (for relations on already-loaded models), and the `model.Query` / `db.Table` query builder over raw SQL (`db.Select`, `db.SelectOne`, `db.Exec`, `WhereRaw`). Reserve raw SQL strictly for database-specific operations the query builder cannot express (e.g. `SELECT 1` readiness checks, `UpsertSet` `EXCLUDED` arithmetic, or `migrate-v1` sequence resets/truncates).
- Write expressive, direct, idiomatic Go with explicit domain names, short cohesive functions, and shallow structure (no speculative repositories or abstract wrappers). Use comments sparingly — only for a non-obvious *why*.
- Keep tests focused on real app behavior using `laraveltest` HTTP tests and subsystem fakes (`queuetest.New`, `mailtest.New`, etc.). Do not test framework internals.

## UI Design Rules (Vue 3 + shadcn-vue / Reka UI)

- Follow strict **shadcn-vue / Reka UI** visual discipline: neutral zinc/slate surfaces, crisp 1px borders, clean typography and spacing, **Twitch purple reserved strictly as primary brand accent**, dark/light mode support.
- **No AI slop:** no neon gradients, glassmorphism, decorative glowing orbs, unnecessary animations, or emoji headings.
- Use `<script setup lang="ts">`, explicit `defineProps<{...}>()`, `@tanstack/vue-table` for data tables, and `Chart.js` v4 (`vue-chartjs`) for traffic charts.

## Backwards-Compatibility Invariants (Do Not Break)

- **Dual-Domain Traefik Routing:** `whitelist.gorymoon.se` serves `/api/*`, `/list/*`, and `/health*` directly with `200 OK` (**never redirect client API calls**). All other `GET`/`HEAD` web UI requests to `whitelist.gorymoon.se` `301` redirect to `sublist.gorymoon.se` preserving path & query string. Always honor only `TRUSTED_PROXIES` for `X-Forwarded-*` headers.
- **Public IDs:** Use **Sqids** for all canonical v2 public IDs (`channels`, `users`, `entries`). During `migrate-v1`, precompute each migrated channel's v1 Hashid into `channels.legacy_hashid` and fall back to it when Sqids decoding misses.
- **Public List API:** Serve canonical slash-separated paths (`/api/{sqid}/minecraft/allowlist`, `/api/{sqid}/minecraft/nl`, etc.) AND all 17 legacy underscore paths on both `/api` (canonical) and `/list` (legacy alias). Always enforce deterministic `ORDER BY list_entries.id ASC`, always return **`200 OK` with full body** (no `ETag` / `304 Not Modified`), keep **standard hyphenated 36-char UUIDs** (normalizing Mojang's raw 32-char IDs), always emit valid JSON arrays (`[]` when empty), and protect cache misses with `singleflight`.
- **Web URLs:** Keep `/channel/{name}` for subscriber invites (`/channel/?channel=...` is dropped). Canonical management workspace is `/manage/{sqid}/...` (shared by owners, future moderators, and admins). Legacy `/broadcaster*` routes redirect to the matching `/manage/{sqid}*` page.
- **RBAC:** Global admin lives in `twitch_users.role` (`'user' | 'admin'`), managed via the `admin:grant` / `admin:revoke` CLI commands (and optional `--admin-uid` on `migrate-v1`). Channel membership lives in `channel_members` (`'owner' | 'manager' | 'moderator'`). All channel actions authorize via one unified `ChannelPolicy`. Granted Twitch OAuth scopes are stored in `twitch_users.scopes` so future moderator support can request `moderation:read` (when a broadcaster enables moderator support) and `user:read:moderated_channels` (for moderators) incrementally via re-auth rather than upfront.
- **Bounded Stats Storage:** Keep raw `request_stats` on a short configurable retention window (default 72h) and maintain compact `request_stats_hourly` rollups (default 90 days) so disk usage remains small and bounded.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, two-factor authentication, personal access tokens, password confirmation, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `ai-sdk` — AI agents, tools, structured output, streaming chat, conversations, embeddings, media generation, classification, and AI fakes.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + Vue 3 + TypeScript pages, forms, shared props, and Vite Plus assets.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.
