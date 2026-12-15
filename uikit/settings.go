package uikit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SettingsSection renders a titled card wrapping an official ui.Form so all
// Lite-* settings pages share consistent layout and alignment.
func SettingsSection(title, description string, fields func()) ui.Element {
	return ui.Column().Style(StyleCard).Children(func() {
		ui.Column().Style(s.Gap(SpaceXS)).Children(func() {
			ui.Text(title).Style(StyleSectionTitle)
			if description != "" {
				ui.Text(description).Style(StyleMuted)
			}
		})
		ui.Divider()
		if fields != nil {
			ui.Form(fields)
		}
	})
}

// AboutInfo describes metadata and common actions for an application's About
// section.
type AboutInfo struct {
	AppName        string
	Version        string
	Summary        string
	RepoURL        string
	OnCheckUpdates func()
	OnOpenLogs     func()
}

// AboutSection renders a reusable About & Diagnostics block using official
// MyGo controls.
func AboutSection(info AboutInfo) ui.Element {
	return ui.Column().Style(StyleCard).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(SpaceSM)).Children(func() {
			ui.Text(info.AppName).Style(StyleSectionTitle)
			if info.Version != "" {
				ui.Badge(info.Version)
			}
		})
		if info.Summary != "" {
			ui.Text(info.Summary).Style(StyleMuted)
		}
		ui.Row().Style(s.Gap(SpaceSM), s.Align(s.Center)).Children(func() {
			if info.OnCheckUpdates != nil {
				ui.PrimaryButton("Check for Updates").OnClick(info.OnCheckUpdates)
			}
			if info.OnOpenLogs != nil {
				ui.Button("Open Logs").OnClick(info.OnOpenLogs)
			}
			if info.RepoURL != "" {
				ui.Link("GitHub", info.RepoURL)
			}
		})
	})
}
