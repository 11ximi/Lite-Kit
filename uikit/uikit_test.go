package uikit

import (
	"testing"
	"time"

	"github.com/11ximi/lite-kit/appkit"
	"github.com/egoist/mygo/ui"
)

// Shell switches active content when the user clicks a sidebar destination.
func TestShellNavigation(t *testing.T) {
	selected := ui.NewSignal("home")
	tester := ui.NewTester(func() {
		Shell(ShellOptions{
			Selected: selected,
			Sections: []NavSection{
				{
					Title: "Workspace",
					Items: []NavItem{
						{ID: "home", Label: "Home", Icon: Icons.Home()},
						{ID: "settings", Label: "Settings", Icon: Icons.Settings()},
					},
				},
			},
			Content: func(route string) {
				switch route {
				case "home":
					ui.Text("Home View Content")
				case "settings":
					ui.Text("Settings View Content")
				}
			},
			StatusBar: func() {
				ui.Text("Ready")
			},
		})
	}, 800, 600)

	if selected.Get() != "home" {
		t.Fatalf("initial route = %q, want home", selected.Get())
	}

	tester.Click("Settings")
	if selected.Get() != "settings" {
		t.Fatalf("after clicking Settings, route = %q, want settings", selected.Get())
	}
}

// SettingsSection and AboutSection render and wire action callbacks without panicking.
func TestSettingsAndAboutSections(t *testing.T) {
	checked := false
	openedLogs := false
	autoStart := ui.NewSignal(false)

	tester := ui.NewTester(func() {
		ui.Column().Children(func() {
			SettingsSection("General", "Core startup behavior", func() {
				ui.Field("Launch at login", func() {
					ui.Switch(autoStart, "Enable")
				})
			})
			AboutSection(AboutInfo{
				AppName:        "Lite-WSL",
				Version:        "v0.1.0",
				Summary:        "Lightweight WSL manager built with MyGo.",
				RepoURL:        "https://github.com/11ximi/Lite-wsl",
				OnCheckUpdates: func() { checked = true },
				OnOpenLogs:     func() { openedLogs = true },
			})
		})
	}, 720, 560)

	tester.Click("Check for Updates")
	tester.Click("Open Logs")
	if !checked {
		t.Fatalf("expected OnCheckUpdates to be invoked")
	}
	if !openedLogs {
		t.Fatalf("expected OnOpenLogs to be invoked")
	}
}

// UpdateCard wires Check for Updates and switches to Restart to Update when ready.
func TestUpdateCardStates(t *testing.T) {
	st := ui.NewSignal(appkit.UpdateState{
		Phase:          appkit.PhaseIdle,
		Supported:      true,
		CurrentVersion: "0.1.0",
	})
	autoUpd := ui.NewSignal(true)
	checked := false
	relaunched := false

	tester := ui.NewTester(func() {
		ui.Column().Children(func() {
			UpdateCard(st, UpdateCardOptions{
				AppName:    "Lite-Demo",
				AutoUpdate: autoUpd,
				OnCheckNow: func() { checked = true },
				OnRelaunch: func() { relaunched = true },
			})
		})
	}, 720, 480)

	if err := tester.Click("Check for Updates"); err != nil {
		t.Fatalf("Click Check for Updates: %v", err)
	}
	if !checked {
		t.Fatalf("expected OnCheckNow callback to fire")
	}

	st.Set(appkit.UpdateState{
		Phase:          appkit.PhaseReady,
		Supported:      true,
		CurrentVersion: "0.1.0",
		NextVersion:    "0.2.0",
		Progress:       1,
	})
	tester.Advance(16 * time.Millisecond)
	if err := tester.Click("Restart to Update"); err != nil {
		t.Fatalf("Click Restart to Update: %v", err)
	}
	if !relaunched {
		t.Fatalf("expected OnRelaunch callback to fire")
	}
}
