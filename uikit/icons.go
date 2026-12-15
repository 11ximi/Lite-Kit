package uikit

import (
	"github.com/Cyenoch/mygoicons/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Icons exposes curated, lazily parsed SVG icons for Lite-* apps.
// Keeping icon lookups behind this single adapter file makes switching icon
// providers a one-file change across all downstream apps.
var Icons = struct {
	Home          func() *ui.SVG
	Settings      func() *ui.SVG
	Search        func() *ui.SVG
	Refresh       func() *ui.SVG
	Play          func() *ui.SVG
	Pause         func() *ui.SVG
	Terminal      func() *ui.SVG
	Folder        func() *ui.SVG
	Download      func() *ui.SVG
	Info          func() *ui.SVG
	Check         func() *ui.SVG
	AlertTriangle func() *ui.SVG
	Close         func() *ui.SVG
	Plus          func() *ui.SVG
	Trash         func() *ui.SVG
	ExternalLink  func() *ui.SVG
	Moon          func() *ui.SVG
	Sun           func() *ui.SVG
	Music         func() *ui.SVG
	List          func() *ui.SVG
	Sliders       func() *ui.SVG
	Box           func() *ui.SVG
}{
	Home:          lucide.Home,
	Settings:      lucide.Settings,
	Search:        lucide.Search,
	Refresh:       lucide.RefreshCw,
	Play:          lucide.Play,
	Pause:         lucide.Pause,
	Terminal:      lucide.Terminal,
	Folder:        lucide.Folder,
	Download:      lucide.Download,
	Info:          lucide.Info,
	Check:         lucide.Check,
	AlertTriangle: lucide.AlertTriangle,
	Close:         lucide.X,
	Plus:          lucide.Plus,
	Trash:         lucide.Trash2,
	ExternalLink:  lucide.ExternalLink,
	Moon:          lucide.Moon,
	Sun:           lucide.Sun,
	Music:         lucide.Music,
	List:          lucide.List,
	Sliders:       lucide.Sliders,
	Box:           lucide.Box,
}

// Icon renders an SVG icon at the given square DIP size (defaults to 16 when
// size <= 0), inheriting the current text color.
func Icon(svg *ui.SVG, size float32) ui.Element {
	if size <= 0 {
		size = 16
	}
	return ui.Icon(svg).Style(s.Width(size), s.Height(size))
}
