package uikit

import (
	"github.com/11ximi/Lite-Kit/appkit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UpdateCardOptions configures the reusable Settings auto-update card.
type UpdateCardOptions struct {
	AppName             string
	AutoUpdate          *ui.Signal[bool] // Optional; shows the "Automatically check for updates" toggle when non-nil.
	ShowWhenUnsupported bool             // Defaults to false: dev and package-manager builds hide the card cleanly.
	OnCheckNow          func()
	OnRelaunch          func()
}

// UpdateCard renders a stable, non-jumping Settings card bound to an
// appkit.UpdateState signal. Progress and action slots keep predictable height
// across idle/checking/downloading/ready/error states.
func UpdateCard(state *ui.Signal[appkit.UpdateState], opts UpdateCardOptions) {
	ui.Show(func() bool {
		return opts.ShowWhenUnsupported || state.Get().Supported
	}, func() {
		SettingsSection("Updates", "Signed background updates install for the next launch without interrupting work.", func() {
			if opts.AutoUpdate != nil {
				ui.Field("Automatic updates", func() {
					ui.Switch(opts.AutoUpdate, "Check and download updates in the background")
				})
			}

			ui.Field("Status", func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(SpaceSM)).Children(func() {
					// Status text line (accent/danger when error, muted when healthy).
					ui.Text(func() string {
						text, _, _ := state.Get().StatusLine(opts.AppName)
						return text
					}).Style(
						s.FontSize(12),
						s.TextColor(func() s.Color {
							_, isErr, _ := state.Get().StatusLine(opts.AppName)
							if isErr {
								return s.Palette.Danger
							}
							return s.Palette.TextMuted
						}),
					)

					// Fixed-height progress slot so card height stays stable.
					ui.Box().Style(s.Width(s.Fill), s.Height(6)).Children(func() {
						ui.Show(func() bool {
							p := state.Get().Phase
							return p == appkit.PhaseDownloading || p == appkit.PhaseReady
						}, func() {
							ui.ProgressBar(func() float64 {
								return state.Get().Progress
							}).Style(s.Width(s.Fill))
						})
					})

					// Action button row.
					ui.Row().Style(s.Gap(SpaceSM), s.Align(s.Center)).Children(func() {
						ui.Show(func() bool {
							return state.Get().Phase == appkit.PhaseReady
						}, func() {
							btn := ui.PrimaryButton("Restart to Update")
							if opts.OnRelaunch != nil {
								btn.OnClick(opts.OnRelaunch)
							}
						}, func() {
							btn := ui.Button(func() string {
								st := state.Get()
								switch st.Phase {
								case appkit.PhaseChecking:
									return "Checking…"
								case appkit.PhaseDownloading:
									return "Downloading…"
								case appkit.PhaseError:
									return "Retry Check"
								default:
									return "Check for Updates"
								}
							}).Disabled(func() bool {
								st := state.Get()
								return !st.Supported || st.Phase == appkit.PhaseChecking || st.Phase == appkit.PhaseDownloading
							})
							if opts.OnCheckNow != nil {
								btn.OnClick(opts.OnCheckNow)
							}
						})
					})
				})
			})
		})
	})
}
