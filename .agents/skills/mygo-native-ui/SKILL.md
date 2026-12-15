---
name: mygo-native-ui
description: >-
  Guides pure-Go Native UI development with github.com/egoist/mygo and
  github.com/11ximi/lite-kit. Use whenever building, designing, or refactoring
  MyGo desktop UI, choosing widgets, styling, or evaluating MyGo component
  libraries so the agent reuses official built-in components, lite-kit adapters,
  and version-verified libraries instead of hand-rolling controls or guessing APIs.
---

# MyGo Native UI & Lite-Kit Guide

This skill is maintained and auto-synced inside `github.com/11ximi/lite-kit`.
Run `go run ./cmd/litekit-sync` inside `lite-kit` anytime MyGo or community
libraries release updates to refresh the reference tables below automatically.

## Hard Rules

1. **Check the project's pinned MyGo version first.**
   Run `go list -m -f '{{.Version}} {{.Dir}}' github.com/egoist/mygo`.
   - **`v1.0.0-beta+` (run-once reactive UI)**: Views run once; state uses `ui.NewSignal`, `ui.NewMemo`, `ui.Show`, `ui.For`, `ui.Dynamic`; styling uses `s "github.com/egoist/mygo/style"` with `.Style(...)`; context comes from `ui.Current()`.
   - **`v0.9.x` (pre-1.0 immediate mode)**: Views re-run per frame with `*ui.Context`. Never mix 0.9 and 1.0 APIs; read `<mygo-dir>/docs/ui/migration.md` before upgrading.
2. **Official MyGo first + `lite-kit` adapters; zero unverified third-party UI kits.**
   - Before writing any custom widget, check [builtin-catalog.md](./references/builtin-catalog.md) (auto-generated from the pinned MyGo source).
   - Reuse `github.com/11ximi/lite-kit/appkit` (`Bootstrap`, `Paths`, `ConfigStore`, `Logger`, `SingleInstance`, `UpdateManager`) and `github.com/11ximi/lite-kit/uikit` (design tokens, icons adapter, `Shell`, `SettingsSection`, `UpdateCard`, `AboutSection`).
   - Follow `github.com/11ximi/lite-kit/docs/WORKFLOW.md` for Git branching (1 task = 1 branch, never stack patches on dirty `main`), three-way release versioning, and signed auto-update packaging.
   - When custom styling is needed, prefer MyGo's `*Base` widgets (`ButtonBase`, `DialogBase`, `SliderBase`, `PopoverBase`, `ComboboxBase`, `ContextMenuBase`, `MenuBase`, `ToastViewportBase`, `SwitchBase`, `CheckboxBase`) to preserve keyboard, focus, and accessibility behavior.
   - Before adding any third-party library, check [ecosystem-matrix.md](./references/ecosystem-matrix.md) (auto-synced from `awesome-mygo`). Prefer low-breakage libraries (icon/asset packages like `mygoicons` isolated behind an adapter) and reject any library lagging on an incompatible MyGo major era.
3. **Verify exact signatures against local source — zero guessing.**
   ```bash
   go doc github.com/egoist/mygo/ui.<Symbol>
   go doc github.com/egoist/mygo/style.<Attr>
   MYGO_DIR=$(go list -m -f '{{.Dir}}' github.com/egoist/mygo)
   ls "$MYGO_DIR/docs/ui/" "$MYGO_DIR/examples/"
   ```
4. **Keep the catalog alive.**
   After bumping `github.com/egoist/mygo` in `lite-kit`, run `go run ./cmd/litekit-sync` so both `docs/` and this skill's `references/` stay 100% synchronized with the pinned version.

## Verification

```bash
CGO_ENABLED=0 go build ./...
CGO_ENABLED=0 go test ./...
go tool mygo vet .
```
