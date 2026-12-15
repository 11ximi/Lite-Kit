// Command litekit-new scaffolds a complete, ready-to-build, ready-to-release
// pure-Go MyGo desktop application built on github.com/11ximi/lite-kit.
//
// Usage:
//
//	go run ./cmd/litekit-new -name "Lite-Notes" -module github.com/11ximi/Lite-Notes -out ../lite-notes
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"
)

type scaffoldData struct {
	AppName      string
	Slug         string
	Identifier   string
	Module       string
	GitHubRepo   string
	MyGoVersion  string
	LiteKitVer   string
	GoVersion    string
	BuildWindows bool
	BuildMacOS   bool
	BuildLinux   bool
	Today        string
}

func main() {
	name := flag.String("name", "", "Display name of the app (e.g. Lite-Notes)")
	slug := flag.String("slug", "", "Lowercase slug (defaults to kebab-case of -name)")
	identifier := flag.String("id", "", "Bundle identifier (defaults to app.lite.<slug>)")
	module := flag.String("module", "", "Go module path (e.g. github.com/11ximi/Lite-Notes)")
	ghRepo := flag.String("github", "", "GitHub owner/repo (defaults to owner/repo parsed from -module)")
	outDir := flag.String("out", "", "Output directory path (must not contain go.mod)")
	mygoVer := flag.String("mygo", "v1.0.0-beta.13", "Pinned github.com/egoist/mygo version")
	kitVer := flag.String("kit", "v0.2.0", "Pinned github.com/11ximi/lite-kit version")
	goVer := flag.String("go", "1.27.4", "Go version for go.mod")
	win := flag.Bool("windows", true, "Enable Windows release builds")
	mac := flag.Bool("macos", false, "Enable macOS release builds")
	lin := flag.Bool("linux", false, "Enable Linux release builds")
	flag.Parse()

	if strings.TrimSpace(*name) == "" || strings.TrimSpace(*module) == "" || strings.TrimSpace(*outDir) == "" {
		fmt.Fprintln(os.Stderr, "Usage: litekit-new -name \"Lite-Notes\" -module github.com/11ximi/Lite-Notes -out ./lite-notes")
		flag.PrintDefaults()
		os.Exit(2)
	}

	s := strings.TrimSpace(*slug)
	if s == "" {
		s = toSlug(*name)
	}
	id := strings.TrimSpace(*identifier)
	if id == "" {
		id = "app.lite." + strings.ReplaceAll(s, "-", "")
	}
	repo := strings.TrimSpace(*ghRepo)
	if repo == "" {
		repo = inferGitHubRepo(*module)
	}

	absOut, err := filepath.Abs(*outDir)
	if err != nil {
		die("resolve output path: %v", err)
	}
	if _, err := os.Stat(filepath.Join(absOut, "go.mod")); err == nil {
		die("refusing to overwrite existing Go module at %s", absOut)
	}

	data := scaffoldData{
		AppName:      strings.TrimSpace(*name),
		Slug:         s,
		Identifier:   id,
		Module:       strings.TrimSpace(*module),
		GitHubRepo:   repo,
		MyGoVersion:  *mygoVer,
		LiteKitVer:   *kitVer,
		GoVersion:    *goVer,
		BuildWindows: *win,
		BuildMacOS:   *mac,
		BuildLinux:   *lin,
		Today:        time.Now().Format("2006-01-02"),
	}

	for rel, rawTmpl := range fileTemplates {
		rendered, err := render(rel, rawTmpl, data)
		if err != nil {
			die("render %s: %v", rel, err)
		}
		dst := filepath.Join(absOut, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			die("mkdir %s: %v", filepath.Dir(dst), err)
		}
		if err := os.WriteFile(dst, rendered, 0o644); err != nil {
			die("write %s: %v", dst, err)
		}
	}

	fmt.Printf("Scaffolded %s at %s\n", data.AppName, absOut)
	fmt.Println("Next steps:")
	fmt.Printf("  cd %s\n", absOut)
	fmt.Println("  git init -b main")
	fmt.Println("  go mod tidy")
	fmt.Println("  CGO_ENABLED=0 go test ./...")
	fmt.Println("  go tool mygo keygen   # paste public key into mygo.config.ts and private key into GitHub Secrets")
}

func render(name, tmpl string, data scaffoldData) ([]byte, error) {
	t, err := template.New(name).Parse(tmpl)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func toSlug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			prevDash = false
		default:
			if !prevDash && b.Len() > 0 {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

func inferGitHubRepo(mod string) string {
	const prefix = "github.com/"
	if strings.HasPrefix(mod, prefix) {
		parts := strings.Split(strings.TrimPrefix(mod, prefix), "/")
		if len(parts) >= 2 {
			return parts[0] + "/" + parts[1]
		}
	}
	return "owner/repo"
}

func die(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "litekit-new: "+format+"\n", args...)
	os.Exit(1)
}

var fileTemplates = map[string]string{
	"go.mod": `module {{.Module}}

go {{.GoVersion}}

tool github.com/egoist/mygo/cmd/mygo

require (
	github.com/11ximi/lite-kit {{.LiteKitVer}}
	github.com/egoist/mygo {{.MyGoVersion}}
)
`,
	".gitignore": `*.exe
*.out
*.test
.DS_Store
build/
dist/
go.work
go.work.sum
mygo-update.key
`,
	"main.go": `package main

import (
	"log"

	"{{.Module}}/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
`,
	"internal/app/app.go": `package app

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/11ximi/lite-kit/appkit"
	"github.com/11ximi/lite-kit/uikit"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Settings holds persisted user preferences for {{.AppName}}.
type Settings struct {
	AutoUpdate bool ` + "`json:\"auto_update\"`" + `
}

func defaultSettings() Settings {
	return Settings{AutoUpdate: true}
}

// App owns runtime state, configuration, and reactive UI signals.
type App struct {
	rt      *appkit.Runtime[Settings]
	updater *appkit.UpdateManager
	win     *mygo.Window

	route       *ui.Signal[string]
	autoUpdate  *ui.Signal[bool]
	updateState *ui.Signal[appkit.UpdateState]
}

// New constructs App state backed by rt (suitable for both production and tests).
func New(rt *appkit.Runtime[Settings], backend appkit.UpdateBackend) *App {
	cfg := rt.Config.Get()
	a := &App{
		rt:          rt,
		route:       ui.NewSignal("home"),
		autoUpdate:  ui.NewSignal(cfg.AutoUpdate),
		updateState: ui.NewSignal(appkit.UpdateState{}),
	}

	a.updater = appkit.NewUpdateManager(appkit.UpdateOptions{
		AppName:     "{{.AppName}}",
		AutoEnabled: func() bool { return a.rt.Config.Get().AutoUpdate },
		Backend:     backend,
		Logger:      rt.Logger.Logger,
		OnChange: func(st appkit.UpdateState) {
			a.post(func() { a.updateState.Set(st) })
		},
		OnNotice: func(msg string, _ bool) {
			a.post(func() {
				if c := ui.Current(); c != nil {
					c.Toast(msg)
				}
			})
		},
		BeforeRelaunch: func() {
			_ = a.rt.Config.Save(Settings{AutoUpdate: a.autoUpdate.Get()})
		},
	})
	return a
}

// Run boots desktop subsystems, opens the main MyGo window, and blocks until quit.
func Run() error {
	rt, err := appkit.Bootstrap(appkit.BootstrapOptions[Settings]{
		AppID:          "{{.Slug}}",
		Defaults:       defaultSettings,
		LogLevel:       slog.LevelInfo,
		SingleInstance: true,
	})
	if errors.Is(err, appkit.ErrAlreadyRunning) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("bootstrap {{.Slug}}: %w", err)
	}
	defer func() { _ = rt.Close() }()

	a := New(rt, nil)
	mygo.App.WhenReady(func() {
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:     "{{.AppName}}",
			Width:     960,
			Height:    640,
			MinWidth:  640,
			MinHeight: 420,
			Content:   ui.View(a.View),
		})
		a.updater.Start()
	})
	defer a.updater.Stop()
	return mygo.App.Run()
}

// View builds the root Native UI tree once.
func (a *App) View() {
	ui.Watch(a.autoUpdate.Get, func(on, _ bool) {
		_, _ = a.rt.Config.Update(func(c *Settings) { c.AutoUpdate = on })
	})

	uikit.Shell(uikit.ShellOptions{
		Selected: a.route,
		Sections: []uikit.NavSection{
			{
				Title: "{{.AppName}}",
				Items: []uikit.NavItem{
					{ID: "home", Label: "Home", Icon: uikit.Icons.Home()},
					{ID: "settings", Label: "Settings", Icon: uikit.Icons.Settings()},
				},
			},
		},
		Content: func(route string) {
			switch route {
			case "settings":
				a.settingsView()
			default:
				a.homeView()
			}
		},
		StatusBar: func() {
			ui.Text(func() string {
				st := a.updateState.Get()
				if st.Phase == appkit.PhaseReady {
					return fmt.Sprintf("Update %s ready — open Settings to restart", st.NextVersion)
				}
				return "{{.AppName}} · Ready"
			}).Style(uikit.StyleMuted)
		},
	})
}

func (a *App) homeView() {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(uikit.StyleContentColumn).Children(func() {
			ui.Text("{{.AppName}}").Style(uikit.StylePageTitle)
			ui.Text("Built with pure-Go MyGo Native UI and lite-kit.").Style(uikit.StyleMuted)
		})
	})
}

func (a *App) settingsView() {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(uikit.StyleContentColumn).Children(func() {
			ui.Text("Settings").Style(uikit.StylePageTitle)
			uikit.UpdateCard(a.updateState, uikit.UpdateCardOptions{
				AppName:    "{{.AppName}}",
				AutoUpdate: a.autoUpdate,
				OnCheckNow: func() { a.updater.CheckNow(true) },
				OnRelaunch: func() { a.updater.Relaunch() },
			})
			uikit.AboutSection(uikit.AboutInfo{
				AppName: "{{.AppName}}",
				Version: a.updateState.Peek().CurrentVersion,
				Summary: "Lightweight native desktop app powered by MyGo + lite-kit.",
				RepoURL: "https://github.com/{{.GitHubRepo}}",
			})
		})
	})
}

func (a *App) post(fn func()) {
	if a.win != nil {
		a.win.Update(fn)
		return
	}
	fn()
}
`,
	"internal/app/app_test.go": `package app

import (
	"context"
	"testing"

	"github.com/11ximi/lite-kit/appkit"
	"github.com/egoist/mygo/ui"
)

type testUpdaterBackend struct{}

func (testUpdaterBackend) Enabled() bool                                          { return true }
func (testUpdaterBackend) CurrentVersion() string                                 { return "0.1.0" }
func (testUpdaterBackend) RolledBack() string                                     { return "" }
func (testUpdaterBackend) SetPrereleases(bool)                                    {}
func (testUpdaterBackend) Check(context.Context) (appkit.PendingUpdate, error)    { return nil, nil }
func (testUpdaterBackend) Relaunch()                                              {}

// Navigating via the sidebar switches from Home to Settings cleanly.
func TestAppNavigationAndSettings(t *testing.T) {
	rt, err := appkit.Bootstrap(appkit.BootstrapOptions[Settings]{
		AppID:    "{{.Slug}}-test",
		BaseDir:  t.TempDir(),
		Defaults: defaultSettings,
	})
	if err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}
	defer func() { _ = rt.Close() }()

	a := New(rt, testUpdaterBackend{})
	a.updater.Start()
	defer a.updater.Stop()

	tester := ui.NewTester(a.View, 840, 560)
	if a.route.Get() != "home" {
		t.Fatalf("initial route = %q, want home", a.route.Get())
	}
	if err := tester.Click("Settings"); err != nil {
		t.Fatalf("Click Settings: %v", err)
	}
	if a.route.Get() != "settings" {
		t.Fatalf("route after click = %q, want settings", a.route.Get())
	}
}
`,
	"mygo.config.ts": `export default () => ({
  name: "{{.AppName}}",
  identifier: "{{.Identifier}}",
  slug: "{{.Slug}}",
  version: "0.1.0",
  out: "build",
  // Generate keys via ` + "`go tool mygo keygen`" + `:
  // put mygo-update.pub below and mygo-update.key in GitHub Secrets as MYGO_UPDATER_PRIVATE_KEY.
  updates: {
    publicKey: "",
    github: "{{.GitHubRepo}}",
  },
  windows: {
    displayName: "{{.AppName}}",
    installDirName: "{{.AppName}}",
  },
  macos: {
    minimumSystemVersion: "13.0",
    signingIdentity: "-",
  },
  linux: {
    comment: "{{.AppName}} desktop app",
    webview: false,
  },
});
`,
	".github/workflows/ci.yml": `name: CI

on:
  push:
    branches: [main]
  pull_request:

permissions:
  contents: read

concurrency:
  group: ci-${{ "{{" }} github.event.pull_request.number || github.ref {{ "}}" }}
  cancel-in-progress: ${{ "{{" }} github.event_name == 'pull_request' {{ "}}" }}

jobs:
  ci:
    uses: 11ximi/lite-kit/.github/workflows/mygo-ci.yml@main
    with:
      run_macos: {{.BuildMacOS}}
      check_windows_cross: {{.BuildWindows}}
`,
	".github/workflows/release.yml": `name: Release

on:
  push:
    tags: ["v*"]
  workflow_dispatch:

permissions:
  contents: write

jobs:
  release:
    uses: 11ximi/lite-kit/.github/workflows/mygo-release.yml@main
    with:
      build_windows: {{.BuildWindows}}
      build_macos: {{.BuildMacOS}}
      build_linux: {{.BuildLinux}}
    secrets: inherit
`,
	"CHANGELOG.md": `# Changelog

All notable changes to **{{.AppName}}** will be documented in this file.

## [0.1.0] - {{.Today}}

### Added
- Initial pure-Go MyGo desktop application scaffold powered by ` + "`lite-kit`" + `.
- Sidebar navigation shell, persistent settings, rotating logs, single-instance lock, and signed auto-update support.

### Notes
- Tier 1 (verified): pending first real-device smoke test.
- Tier 2 (CI experimental): enabled platforms built via GitHub Actions.
`,
	"RELEASING.md": `# Releasing {{.AppName}}

This project follows the shared Lite Desktop Release SOP defined in
` + "`github.com/11ximi/lite-kit/docs/WORKFLOW.md`" + `.

## Checklist
1. Keep three versions identical: ` + "`mygo.config.ts`" + ` (` + "`version`" + `), ` + "`CHANGELOG.md`" + ` (` + "`## [X.Y.Z]`" + `), and Git tag ` + "`vX.Y.Z`" + `.
2. Merge a Release Prep PR to ` + "`main`" + ` and verify CI is green.
3. Run locally:
   ` + "```bash" + `
   CGO_ENABLED=0 go test -count=1 ./...
   go tool mygo vet .
   ` + "```" + `
4. Tag and watch draft build:
   ` + "```bash" + `
   git checkout main && git pull --ff-only origin main
   git tag v0.1.0 && git push origin v0.1.0
   gh run watch
   ` + "```" + `
5. Smoke-test the Draft Release installer on Tier 1 hardware, then publish:
   ` + "```bash" + `
   gh release edit v0.1.0 --draft=false --latest
   ` + "```" + `
`,
	"AGENTS.md": `# AGENTS.md

## Project Overview

` + "`{{.AppName}}`" + ` is a pure-Go desktop application built on
` + "`github.com/egoist/mygo`" + ` (Native UI, ` + "`CGO_ENABLED=0`" + `) and
` + "`github.com/11ximi/lite-kit`" + `.

## Workflow & Engineering Rules

- **Git discipline**: work on a focused ` + "`feat/*`" + ` or ` + "`fix/*`" + ` branch (never commit directly to ` + "`main`" + `). Keep changes small and verified; if a UI tweak loops twice, reset to the last clean commit instead of stacking patches.
- **Official MyGo + lite-kit first**: follow the global ` + "`mygo-native-ui`" + ` skill and verify exact signatures with ` + "`go doc`" + ` before editing UI code.
- **Reuse ` + "`lite-kit`" + `**: use ` + "`appkit`" + ` (Bootstrap, ConfigStore, Logger, SingleInstance, UpdateManager) and ` + "`uikit`" + ` (Shell, Tokens, Icons, SettingsSection, UpdateCard, AboutSection) instead of duplicating desktop plumbing.
- **Releases**: follow ` + "`RELEASING.md`" + ` (three-way version match across ` + "`mygo.config.ts`" + `, ` + "`CHANGELOG.md`" + `, and Git tag).

## Verification

` + "```bash" + `
CGO_ENABLED=0 go test -count=1 ./...
go tool mygo vet .
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...
` + "```" + `
`,
	"CLAUDE.md": `@AGENTS.md
`,
	"README.md": `# {{.AppName}}

Lightweight pure-Go desktop application built with [MyGo](https://github.com/egoist/mygo)
and [lite-kit](https://github.com/11ximi/lite-kit).

## Development

` + "```bash" + `
CGO_ENABLED=0 go test ./...
go tool mygo dev
` + "```" + `

## Release & Auto-Updates

See [RELEASING.md](RELEASING.md).
`,
}
