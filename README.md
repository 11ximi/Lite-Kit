# Lite-Kit

Shared pure-Go **foundation library** for `Lite-*` MyGo desktop apps
(`Lite-Music`, `Lite-wsl`, and future tools): reusable runtime/updater,
optional UI primitives, reusable CI/release pipelines, and MyGo ecosystem
catalog syncing.

## Scope Boundary

- **Lite-Kit is a base layer, not a universal spec or project template.**
  Apps may adopt any subset of its packages and workflows.
- **Project conventions, scaffolding, Git/release SOP, and the starter
  template live in
  [`11ximi/Lite-App-Template`](https://github.com/11ximi/Lite-App-Template).**
  That template is still under active design/refinement; Lite-Kit does not
  dictate downstream app structure, workflow, or visual design.
- `uikit/` contains optional shared primitives. It is **not** a mandated design
  system: existing apps should keep their own shell/design unless the product
  explicitly chooses a redesign.

## What's Included

| Pillar | Location | What It Solves |
| :--- | :--- | :--- |
| **Desktop Runtime & Auto-Updater** | `appkit/` | `Bootstrap[T]` (OS paths, atomic `ConfigStore[T]`, rotating `slog` `Logger`, cross-platform `SingleInstance` lock) + `UpdateManager` (15s/6h silent background check, signed in-place install, non-intrusive restart, rollback detection, injectable `UpdateBackend` for tests). UI-free. |
| **Optional UI Primitives** | `uikit/` | Theme-aware tokens (`style.Palette`), single-file Lucide icon adapter (`mygoicons`), optional `Shell` (`ui.Sidebar` + `ui.DynamicOn` + `ui.ToastViewport`), `SettingsSection`, non-jumping `UpdateCard`, and `AboutSection`. Adopt only what fits your app. |
| **Reusable CI & Packaging Pipelines** | `.github/workflows/mygo-ci.yml`, `mygo-release.yml` | Reusable CI (Linux/macOS + Windows cross-check + `mygo vet`) and Release pipeline (tag vs `mygo.config.ts` validation, `CHANGELOG.md` extraction, Draft Release, per-OS Go cache, optional Apple Developer ID signing/notarization, signed update manifests + installers). |
| **Living Catalog & AI Skill** | `cmd/litekit-sync`, `.agents/skills/` | Auto-regenerates [docs/BUILTIN_CATALOG.md](docs/BUILTIN_CATALOG.md), [docs/ECOSYSTEM.md](docs/ECOSYSTEM.md), and `mygo-native-ui` skill references from the pinned MyGo `go doc` + live `awesome-mygo`. |

## Starting a New App

Use [`11ximi/Lite-App-Template`](https://github.com/11ximi/Lite-App-Template):

```bash
gh repo create 11ximi/Lite-Notes --template 11ximi/Lite-App-Template --public --clone
cd Lite-Notes
make init NAME="Lite Notes" MODULE="github.com/11ximi/Lite-Notes"
```

## Multi-Agent Skill Sync (Antigravity + Claude Code + Pi)

```bash
make link-skills   # symlinks .agents/skills/mygo-native-ui into Claude Code & Pi
```
*(Antigravity loads `/home/suyu/lite-kit/.agents/skills` via `~/.gemini/config/skills.json`.)*

## Upgrading MyGo & Keeping Everything Fresh

```bash
make sync                              # refresh built-in catalog + awesome-mygo matrix
make upgrade-mygo VER=v1.0.0-beta.14   # bump MyGo, re-sync docs/skills, run full checks
```

## Reusable GitHub Actions in Downstream Apps

**`.github/workflows/ci.yml`**
```yaml
name: CI
on:
  push: { branches: [main] }
  pull_request:
permissions: { contents: read }
jobs:
  ci:
    uses: 11ximi/Lite-Kit/.github/workflows/mygo-ci.yml@main
    with:
      run_macos: false
      check_windows_cross: true
```

**`.github/workflows/release.yml`**
```yaml
name: Release
on:
  push: { tags: ["v*"] }
  workflow_dispatch:
permissions: { contents: write }
jobs:
  release:
    uses: 11ximi/Lite-Kit/.github/workflows/mygo-release.yml@main
    with:
      build_windows: true
      build_macos: false
      build_linux: false
    secrets: inherit
```
