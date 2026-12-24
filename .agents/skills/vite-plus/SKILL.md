---
name: vite-plus
description: Vite+ setup, migration, Oxlint, Oxfmt, Vitest, builds, and CI for JavaScript and TypeScript projects that use the vp CLI or want to adopt it. Use when a project has a `vite-plus` dependency, `vp` scripts, or `lint`/`fmt` in `vite.config.ts`, or when asked to set up or migrate to Vite+, `vp check`, Oxlint, or Oxfmt.
---

# Vite+

Vite+ (`1.11.0` as of December 2026; bundling Vite 8.4, Vitest 5.1, Oxlint 1.98, Oxfmt 0.83, Rolldown 1.5, tsdown, and Vite Task) brings the toolchain into the `vp` CLI. Check the installed `vite-plus` version and its command help before applying guidance from newer docs.

## How It Works

1. Inspect the workspace root, `package.json`, lockfile, CI scripts, and `vite.config.*`. Look for a `vite-plus` dependency, `vp` in project scripts, and `defineConfig` imported from `vite-plus`. A plain Vite config or a globally installed `vp` alone does not establish project adoption.
2. For an existing Vite+ project, use the pinned toolchain and keep the package manager and project scripts. With the project-local CLI, run commands through the package manager, for example `pnpm exec vp check`. The global CLI is optional.
3. For a new project, check the chosen release's Node.js support (`^22.18.0 || ^24.11.0 || >=26.0.0` in 1.11.0), then scaffold non-interactively into a new directory: `pnpm dlx --package=vite-plus@<version> vp create vite:application --directory <dir> --package-manager pnpm --no-interactive` (templates: `vite:application`, `vite:library`, `vite:monorepo`; pass `--keep-existing` when adding to a directory that already has files, or `--transition` to re-apply a generator). It installs dependencies. When no built-in template fits, use the framework's own initializer, then `vp migrate`.
4. For an existing project that is adopting Vite+, follow the migration workflow below. For routine edits, use its current toolchain.

## Commands

| Task | Command |
|---|---|
| Check formatting and lint without edits | `vp check` |
| Apply formatting and safe lint fixes | `vp check --fix` |
| Run lint or formatting separately | `vp lint` or `vp fmt --check` |
| Run tests once or watch | `vp test` or `vp test watch` |
| Run a project script or Vite Task | `vp run <task>` |
| Serve or build a Vite application | `vp dev` or `vp build` |
| Build a library with tsdown | `vp pack` |

Use a project script when it wraps required setup or additional checks. For example, `vp test` invokes Vitest directly and `vp run test` invokes the project's task (`vp run` supports `--no-bail` and `--if-present` in 1.11+). Use `vite-plus/test` for test API imports, and check the migration rules before changing browser-mode subpaths or module augmentations. Put test config in the `test` block of `vite.config.ts`; do not add a `vitest.config.ts`. Use the `vitest-js` skill for Vitest 5 test patterns, and verify bundled versions with `vp toolchain vitest`. Since 1.10.0, `vp check`, `vp pack`, `vp run`, and `vp staged` read plain config settings without invoking Vite plugin hooks.

## Oxlint and Oxfmt

Configure `lint` and `fmt` in the workspace-root `vite.config.ts`. Merge changes into the project's existing config. Use `lint.overrides` or `fmt.overrides` for package-specific settings so editors and `vp check` share the same rules. When the project keeps another formatter or linter (Biome, Prettier, ESLint) for its files, set `check: { fmt: false }` or `check: { lint: false }` so `vp check` never runs a second tool over them.

```ts
import { defineConfig } from 'vite-plus';

export default defineConfig({
  lint: {
    options: {
      typeAware: true,
      typeCheck: true,
    },
  },
  fmt: {
    singleQuote: true,
  },
});
```

`typeAware` enables rules that need TypeScript type information. Enable both options to include TypeScript diagnostics in `vp check`, and confirm that lint runs and sees the intended tsconfig files. The type check uses the TypeScript 7 checker and reports only on linted files; in a TypeScript 6 project keep `tsc --noEmit` as the authoritative check (see `typescript-6`). Keep separate checks for framework files, declaration output, or project references until you verify those checks are covered. Use the `js-conventions` skill for code style.

## VS Code

Install the official [Oxc extension](https://marketplace.visualstudio.com/items?itemName=oxc.oxc-vscode) for Oxlint diagnostics and Oxfmt formatting. Run `code --install-extension oxc.oxc-vscode` or install it from Extensions. Recommend `oxc.oxc-vscode` in `.vscode/extensions.json` when configuring a shared workspace.

Open the workspace root after installing dependencies. The extension uses the local `vite-plus` package and reads its `lint` and `fmt` config. For format on save, select Oxc as the default formatter for the relevant languages. Follow the [Vite+ IDE guide](https://viteplus.dev/guide/ide-integration) for shared settings and save actions.

## Migrate or Upgrade

1. Record the existing lint, type-check, test, and build commands and establish a baseline. Check prerequisites for the target release. Current migration requires Vite 7+ and Vitest 4+ if those tools are already present.
2. Run the target CLI from the workspace root. Inspect `vp help migrate` first, then use `vp migrate` interactively or `vp migrate --no-interactive` for automation. Without a global CLI, use the pinned `pnpm dlx --package=vite-plus@<version> vp` invocation. Keep the original dependency metadata available until migration so the tool can detect the starting versions.
3. Review the migration report, including manual follow-up. Compare lint rules, formatting, ignores, test settings, dependency aliases and overrides, and library outputs with the original project. `vp migrate` converts ESLint and Prettier but not Biome or XO: port those rules by hand, then remove the old config and dependency. Check custom ESLint rules individually. Keep generated compatibility settings for the first verification run.
4. Reinstall from the resulting lockfile and repeat the baseline checks. Verify any configured coverage or browser suites and both app and library build paths where applicable. Preserve the package manager's Vite alias and Vitest pin where the migrator manages them.
5. For an existing Vite+ project, follow the upgrade guide so the `vite-plus` dependency, Vite alias, and Vitest pin advance together.

## CI

Use the existing package-manager setup with the project-local CLI or the official `voidzero-dev/setup-vp` action. Use the committed lockfile and run the project's non-writing checks, tests, and relevant builds. The action installs dependencies by default, so check its install options before adding a separate install step. Pin the action by commit SHA: its floating `v1` tag lags the latest release. See `github-actions-ci` for workflow conventions and action pinning.

## Usage

Run the helper in an installed Vite+ project. It uses the local binary in the current directory when available and otherwise uses `vp` from `PATH`. Use project scripts directly when validation requires custom setup, or run checks per package for a mixed workspace.

```bash
bash /mnt/skills/user/vite-plus/scripts/vite-plus-verify.sh
bash /mnt/skills/user/vite-plus/scripts/vite-plus-verify.sh app
bash /mnt/skills/user/vite-plus/scripts/vite-plus-verify.sh library
```

The default `check` profile runs `vp check`. The `app` and `library` profiles also run tests and invoke the corresponding build. Command output goes to stderr. On success, stdout contains one JSON object, such as `{"profile":"app","status":"passed"}`. On failure, the helper exits with the failing command's status. Report the commands run, their outcomes, and any migration differences that still affect behavior.

## Troubleshooting

- **Missing `vp`** — Install project dependencies and invoke the local CLI through the project's package manager.
- **Type checks are missing** — Check `lint.options.typeAware`, `lint.options.typeCheck`, whether lint is enabled for `vp check`, and the tsconfig coverage for the affected files.
- **IDE and CLI disagree** — Open the same workspace root, check which binary the Oxc output panel reports, and align VS Code formatters and nested-config settings with the IDE guide.
- **Test APIs or providers mismatch** — Inspect the Vitest version reported by `vp toolchain vitest` and check the overrides and provider versions.

## Skill Installation

- Claude Code — run `cp -r skills/vite-plus ~/.claude/skills/` from this repository and use the helper under `~/.claude/skills/vite-plus/scripts/`.
- claude.ai — add `SKILL.md` to project knowledge or paste its contents into the conversation. For online docs and package downloads, allow `viteplus.dev` and the project's package registry in [Capabilities settings](https://claude.ai/settings/capabilities).

## References

- [Getting started](https://viteplus.dev/guide) and [project-local CLI](https://viteplus.dev/guide/local-cli)
- [Check](https://viteplus.dev/guide/check), [lint](https://viteplus.dev/guide/lint), and [format](https://viteplus.dev/guide/fmt)
- [Migration guide](https://viteplus.dev/guide/migrate), [migration rules](https://viteplus.dev/guide/migrate-rules), and [upgrading Vite+](https://viteplus.dev/guide/upgrade-project)
- [Vitest integration](https://viteplus.dev/guide/test) and [CI guide](https://viteplus.dev/guide/ci)
