# lite-kit

Shared pure-Go foundation, upgrade-resilient UI adapter, live MyGo ecosystem
sync engine, and reusable GitHub Actions release pipeline for `Lite-*` desktop
applications (such as `Lite-wsl` and `Lite-Music`).

## Design Principles

1. **Official MyGo First**: built on `github.com/egoist/mygo` (`ui`, `style`,
   and official `plugins/*`) to avoid breakage from lagging third-party UI kits.
2. **Low-Breakage Third-Party Isolation**: third-party packages are limited to
   low-surface assets (currently `github.com/Cyenoch/mygoicons/lucide` behind
   `uikit/icons.go`) so replacing a dependency is a one-file change.
3. **Self-Updating Infrastructure (Zero Stale Docs)**: `cmd/litekit-sync`
   introspects the exact pinned MyGo version via `go doc` and scans the live
   `awesome-mygo` registry to regenerate `docs/` and AI skill references
   automatically every week via GitHub Actions.

## Packages

- **`appkit/`** (zero UI deps):
  - `Paths` (`ResolvePaths`, `PathsFromBase`, `EnsureAll`)
  - `ConfigStore[T]` (defaults + atomic JSON save/update)
  - `Logger` (structured `log/slog` with file rotation)
  - `AcquireSingleInstance` (cross-platform OS file lock using `Flock` / `LockFileEx`, zero CGO, no firewall prompts)
- **`uikit/`** (thin facade on official `mygo/ui` + `mygo/style`):
  - Shared design tokens & theme-aware styles (`tokens.go`)
  - Single-file Lucide icon adapter (`icons.go`)
  - Standard desktop `Shell` (`ui.Sidebar` + `ui.DynamicOn` + `ui.ToastViewport` + optional status bar)
  - Reusable `SettingsSection` (`ui.Form`/`ui.Field`) and `AboutSection`
- **`cmd/litekit-sync`**:
  - Regenerates [docs/BUILTIN_CATALOG.md](docs/BUILTIN_CATALOG.md),
    [docs/ECOSYSTEM.md](docs/ECOSYSTEM.md), and
    [.agents/skills/mygo-native-ui/references/](.agents/skills/mygo-native-ui/references/)

## Local Development with Downstream Apps (`go.work`)

To iterate on `lite-kit` and an app (e.g., `lite-music` or `lite-wsl`) together
without pushing intermediate tags:

```bash
# In your parent workspace directory (keep go.work out of git)
go work init ./lite-kit ./lite-music
```

## Updating MyGo & Syncing Everything

```bash
# Refresh catalogs from currently pinned MyGo + live awesome-mygo
make sync

# Upgrade MyGo, regenerate catalogs & AI skills, and run full verification
make upgrade-mygo VER=v1.0.0-beta.14
```

## Reusing the GitHub Release Workflow in Downstream Apps

In any `Lite-*` app's `.github/workflows/release.yml`:

```yaml
name: Release
on:
  push:
    tags: ["v*"]

permissions:
  contents: write

jobs:
  release:
    uses: 11ximi/lite-kit/.github/workflows/mygo-release.yml@main
    with:
      build_windows: true
      build_macos: false   # enable for cross-platform apps like Lite-Music
      build_linux: false
    secrets: inherit
```
