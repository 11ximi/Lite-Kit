package uikit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NavItem describes a single destination in the application sidebar.
type NavItem struct {
	ID    string
	Label string
	Icon  *ui.SVG
	Badge func() string // Optional dynamic badge text (hidden when empty).
}

// NavSection groups related sidebar items under an optional collapsible heading.
type NavSection struct {
	Title string
	Open  *ui.Signal[bool] // Optional; defaults to always-open when nil.
	Items []NavItem
}

// ShellOptions configures the standard Lite desktop application layout:
// sidebar navigation on the left, dynamic content viewport on the right,
// optional bottom status bar, and a top-center toast viewport.
type ShellOptions struct {
	Selected     *ui.Signal[string]
	Sections     []NavSection
	SidebarWidth float32 // Defaults to 210 DIPs when <= 0.
	Header       func()  // Optional top element inside the sidebar column.
	Footer       func()  // Optional bottom element inside the sidebar column.
	Content      func(routeID string)
	StatusBar    func() // Optional bottom status bar spanning the window.
}

// Shell renders a cohesive desktop application skeleton built strictly on
// official MyGo widgets (ui.Sidebar, ui.DynamicOn, ui.ToastViewport).
func Shell(opts ShellOptions) ui.Element {
	sidebarWidth := opts.SidebarWidth
	if sidebarWidth <= 0 {
		sidebarWidth = 210
	}

	ui.ToastViewport(func(v ui.Element) {
		v.Style(s.AlignSelf(s.Center), s.Margin(SpaceLG, 0, 0, 0))
	})

	return ui.Column().Style(StylePage).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
			// Left navigation rail.
			ui.Column().Style(
				s.Width(sidebarWidth),
				s.Height(s.Fill),
				s.Background(s.Palette.Surface),
				s.BorderWidth(0, 1, 0, 0),
				s.BorderColor(s.Palette.Border),
			).Children(func() {
				if opts.Header != nil {
					opts.Header()
				}
				ui.Sidebar(opts.Selected, func() {
					for _, sec := range opts.Sections {
						if sec.Title == "" {
							renderNavItems(sec.Items)
							continue
						}
						openSig := sec.Open
						if openSig == nil {
							openSig = ui.NewSignal(true)
						}
						items := sec.Items
						ui.SidebarSection(sec.Title, openSig, func() {
							renderNavItems(items)
						})
					}
				}).Style(s.Width(s.Fill), s.Grow(1))
				if opts.Footer != nil {
					opts.Footer()
				}
			})

			// Right main content viewport.
			ui.Column().Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
				if opts.Content != nil {
					ui.DynamicOn(opts.Selected.Get, opts.Content)
				}
			})
		})

		if opts.StatusBar != nil {
			ui.Row().Style(StyleStatusBar).Children(opts.StatusBar)
		}
	})
}

func renderNavItems(items []NavItem) {
	for _, item := range items {
		it := item
		el := ui.SidebarItem(it.ID, it.Icon, it.Label)
		if it.Badge != nil {
			el.Children(func() {
				ui.Show(func() bool { return it.Badge() != "" }, func() {
					ui.Badge(it.Badge)
				})
			})
		}
	}
}
