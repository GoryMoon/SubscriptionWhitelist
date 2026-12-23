---
name: inertia-frontend
description: Builds Inertia v3, Vue 3, TypeScript, and Tailwind frontend pages and forms in a Laravel for Go application. Use when creating or editing files under resources/js/, resources/css/, resources/views/, or wiring Inertia responses and shared props.
---

# Inertia Frontend (Vue 3 + TypeScript + Vite Plus)

Consult `<docs>/inertia.md` (via `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`) for Laravel for Go's server-side Inertia integration (rendering, deferred/live props, flash data, error pages, SSR, and testing). For client-side Inertia v3 APIs (`@inertiajs/vue3`, `<Form>`, `useForm`, persistent layouts, manual visits, scroll management), consult https://inertiajs.com/docs/v3—just note that server-side examples there are written in Laravel PHP, so always check the installed `<docs>/inertia.md` for the Go API.

## Layout

- `resources/js/app.ts` — Inertia client entry point.
- `resources/js/pages/` — Vue 3 SFC page components matching `inertia.Render("Posts/Index", ...)` -> `resources/js/pages/Posts/Index.vue`.
- `resources/js/pages/Error.vue` — Custom Inertia error page.
- `resources/views/app.html` — Root HTML template (no `{{viteReactRefresh}}`).
- `resources/css/app.css` — Tailwind CSS v4 entry point.
- `bootstrap/app.go` — `inertia.Middleware` configuration, shared props (`share`), and error page.

Put reusable components in `resources/js/components/`, layouts in `resources/js/layouts/`, and shared types in `resources/js/types/`. Keep types used by only one page in the page file.

## Backend-to-Frontend Conventions

- Render pages from `web` routes using `inertia.Render("Resource/Page", inertia.Props{...})`. Inertia routes must run `inertia.Middleware` (registered on the `web` middleware group in `bootstrap/app.go`).
- Pass only the props the page needs—avoid exposing sensitive fields (mark secret model fields with `json:"-"`).
- Use the `Share` function on `inertia.Middleware` in `bootstrap/app.go` for shared props, such as an authenticated user summary or the app name.
- For a one-time message after a form submission, call `inertia.Flash` before returning the redirect. Read the message from `usePage().flash` and check its type before rendering it.
- Return `web.Redirect(...)` or `web.RedirectRoute(...)` after `POST`/`PUT`/`PATCH`/`DELETE` handlers so Inertia follows the redirect cleanly. When validation fails, return `web.Fail(err)` with the error from `r.Validate`, or `web.Invalid(field, message)` for a problem found after validation.

## Vue 3, Inertia v3 & Tailwind v4 Conventions

- Use `<script setup lang="ts">` and explicitly type props with `defineProps<{ ... }>()` to match the Go `inertia.Props{...}` payload.
- With `model.Model` and `json:"editor,omitzero"`, type a nullable relationship as `editor?: User | null`.
- Always use Inertia's `<Link>` component (not `<a>` tags) for internal links so navigation stays client-side.
- Prefer Inertia's `<Form>` component from `@inertiajs/vue3` for form submissions (CSRF, validation errors, `processing`, resets). Use `useForm` only when programmatic control is needed.
- Always handle initial `undefined` state with a loading or skeleton state when rendering deferred props.
- Configure Tailwind CSS v4 theme tokens in `resources/css/app.css` with `@import 'tailwindcss';` and `@theme` (do not create a `tailwind.config.js`). Avoid deprecated v3 utilities and prefer `gap-*` over sibling margins.
- Follow Sublist UI discipline: strict shadcn-vue / Reka UI design language, neutral zinc/slate surfaces, crisp 1px borders, Twitch purple accent, dark/light mode, zero AI slop.

## Verification Commands

```sh
pnpm run types:check   # vue-tsc --noEmit
pnpm run check         # Vite Plus lint/format check
pnpm run build         # Production frontend build
pnpm run build:ssr     # Production client + SSR build
```
