package uikit

import (
	"testing"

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
