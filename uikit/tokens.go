// Package uikit provides optional shared UI primitives built on official
// github.com/egoist/mygo/ui and github.com/egoist/mygo/style, plus a
// single-file icon adapter.
//
// Lite-Kit is a foundation library, not an app template or design standard.
// Downstream apps may adopt any subset of these helpers and should keep their
// own product shell and visual design; replacing an existing app's design with
// Shell/tokens is a product decision, not a migration requirement.
package uikit

import (
	s "github.com/egoist/mygo/style"
)

// Spacing tokens (in DIPs) shared across Lite-* desktop apps.
const (
	SpaceXS float32 = 4
	SpaceSM float32 = 8
	SpaceMD float32 = 12
	SpaceLG float32 = 16
	SpaceXL float32 = 24
)

// Radius tokens (in DIPs) shared across Lite-* desktop apps.
const (
	RadiusSM float32 = 6
	RadiusMD float32 = 8
	RadiusLG float32 = 12
)

// Reusable style presets built strictly on style.Palette so they automatically
// follow light/dark system themes.
var (
	// StylePage fills its container with the theme background.
	StylePage = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(s.Palette.Background),
	)

	// StyleContentColumn is the standard padded vertical content container.
	StyleContentColumn = s.Of(
		s.Width(s.Fill),
		s.Padding(SpaceLG),
		s.Gap(SpaceMD),
	)

	// StyleCard frames a grouped settings or status block.
	StyleCard = s.Of(
		s.Width(s.Fill),
		s.Padding(SpaceLG),
		s.Gap(SpaceMD),
		s.Radius(RadiusMD),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	)

	// StylePageTitle styles a top-level view heading.
	StylePageTitle = s.Of(
		s.FontSize(20),
		s.FontWeight(s.Semibold),
		s.TextColor(s.Palette.Text),
	)

	// StyleSectionTitle styles a card or settings group heading.
	StyleSectionTitle = s.Of(
		s.FontSize(14),
		s.FontWeight(s.Semibold),
		s.TextColor(s.Palette.Text),
	)

	// StyleMuted styles secondary helper text and captions.
	StyleMuted = s.Of(
		s.FontSize(12),
		s.TextColor(s.Palette.TextMuted),
	)

	// StyleStatusBar styles a compact bottom bar across the window.
	StyleStatusBar = s.Of(
		s.Width(s.Fill),
		s.PaddingX(SpaceMD),
		s.PaddingY(SpaceXS+2),
		s.Gap(SpaceMD),
		s.Align(s.Center),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(s.Palette.Border),
	)
)
