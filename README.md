# Lite-Kit

Complete pure-Go MyGo desktop application framework for `Lite-*` apps
(`Lite-Music`, `Lite-wsl`, and future tools): **shared runtime & auto-updater**,
**official-first UI facade**, **Git & release workflow SOP**, **reusable CI &
packaging pipelines**, **one-command app scaffolder**, and **self-updating MyGo
ecosystem catalogs & AI skills**.

## What's Included

| Pillar | Location | What It Solves |
| :--- | :--- | :--- |
| **Desktop Runtime & Auto-Updater** | `appkit/` | `Bootstrap[T]` (OS paths, atomic `ConfigStore[T]`, rotating `slog` `Logger`, cross-platform `SingleInstance` lock) + battle-tested `UpdateManager` (15s/6h silent background check, signed in-place install, non-intrusive restart, rollback detection, injectable `UpdateBackend` for tests). |
| **Official-First UI Facade** | `uikit/` | Theme-aware design tokens (`style.Palette`), single-file Lucide icon adapter (`mygoicons`), `Shell` (`ui.Sidebar` + `ui.DynamicOn` + `ui.ToastViewport`), `SettingsSection`, non-jumping `UpdateCard`, and `AboutSection`. |
| **One-Command App Scaffolder** | `cmd/litekit-new` | Scaffolds a runnable, tested, release-ready MyGo v1.0 desktop app in seconds (`main.go`, `internal/app`, `mygo.config.ts`, `CHANGELOG.md`, `RELEASING.md`, `AGENTS.md`/`CLAUDE.md`, CI & Release workflows). |
| **Git & Release SOP** | [docs/WORKFLOW.md](docs/WORKFLOW.md) | Protected `main`, 1-task-1-branch anti-AI-sprawl rules, three-way version consistency (`mygo.config.ts` == `CHANGELOG.md` == tag), and two-stage Go/No-Go release gates. |
| **Reusable CI & Packaging Pipelines** | `.github/workflows/mygo-ci.yml`, `mygo-release.yml` | 10-line reusable CI (Linux/macOS + Windows cross-check + `mygo vet`) and full Release pipeline (tag vs `mygo.config.ts` validation, `CHANGELOG.md` extraction, Draft Release, per-OS Go cache, optional Apple Developer ID signing/notarization, signed `-upload` update manifests + installers). |
| **Living Catalog & AI Skills** | `cmd/litekit-sync`, `.agents/skills/` | Auto-regenerates [docs/BUILTIN_CATALOG.md](docs/BUILTIN_CATALOG.md), [docs/ECOSYSTEM.md](docs/ECOSYSTEM.md), and `mygo-native-ui` AI skill references from pinned MyGo `go doc` + live `awesome-mygo`. |

## Quickstart: Scaffold a New Desktop App

```bash
go run github.com/11ximi/Lite-Kit/cmd/litekit-new@v0.3.0 \
  -name "Lite-Notes" \
  -module "github.com/11ximi/Lite-Notes" \
  -out ./lite-notes

cd ./lite-notes
go mod tidy
CGO_ENABLED=0 go test ./...
go tool mygo dev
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
