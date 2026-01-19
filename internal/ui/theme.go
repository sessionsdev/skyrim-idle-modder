package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// Theme colors - Vortex/MO2 inspired dark theme
var (
	// Background colors
	ColorBackground     = color.RGBA{30, 30, 35, 255}     // #1E1E23
	ColorPanel          = color.RGBA{40, 40, 48, 255}     // Slightly lighter
	ColorPanelHighlight = color.RGBA{50, 50, 60, 255}     // Hover state
	ColorPanelBorder    = color.RGBA{60, 60, 70, 255}     // Border

	// Accent colors
	ColorGold           = color.RGBA{218, 165, 32, 255}   // #DAA520 - Primary action
	ColorGoldDark       = color.RGBA{178, 135, 20, 255}   // Darker gold for hover
	ColorGoldLight      = color.RGBA{255, 200, 60, 255}   // Lighter gold for highlights

	// Status colors
	ColorGreen          = color.RGBA{76, 175, 80, 255}    // Success/positive
	ColorRed            = color.RGBA{244, 67, 54, 255}    // Error/negative/CTD
	ColorYellow         = color.RGBA{255, 193, 7, 255}    // Warning
	ColorBlue           = color.RGBA{33, 150, 243, 255}   // Info

	// Text colors
	ColorTextPrimary    = color.RGBA{240, 240, 240, 255}  // Main text
	ColorTextSecondary  = color.RGBA{180, 180, 180, 255}  // Secondary text
	ColorTextMuted      = color.RGBA{120, 120, 120, 255}  // Muted text
	ColorTextGold       = color.RGBA{218, 165, 32, 255}   // Gold text (same as accent)

	// Special colors
	ColorStability      = color.RGBA{100, 180, 100, 255}  // Stability bar
	ColorStabilityLow   = color.RGBA{180, 100, 100, 255}  // Low stability
	ColorProgress       = color.RGBA{60, 120, 200, 255}   // Progress bars
	ColorPrestige       = color.RGBA{156, 39, 176, 255}   // Purple for prestige
)

// GetStabilityColor returns a color based on stability percentage
func GetStabilityColor(stability float64) color.RGBA {
	if stability >= 75 {
		return ColorStability
	}
	if stability >= 50 {
		return ColorYellow
	}
	if stability >= 25 {
		return color.RGBA{255, 140, 0, 255} // Orange
	}
	return ColorStabilityLow
}

// Theme contains UI theme settings
type Theme struct {
	BackgroundColor color.RGBA
	PanelColor      color.RGBA
	AccentColor     color.RGBA
	TextColor       color.RGBA
	ButtonPadding   int
	PanelPadding    int
	BorderRadius    int
}

// DefaultTheme returns the default dark theme
func DefaultTheme() *Theme {
	return &Theme{
		BackgroundColor: ColorBackground,
		PanelColor:      ColorPanel,
		AccentColor:     ColorGold,
		TextColor:       ColorTextPrimary,
		ButtonPadding:   10,
		PanelPadding:    15,
		BorderRadius:    5,
	}
}

// DrawRect draws a filled rectangle
func DrawRect(screen *ebiten.Image, x, y, w, h int, c color.Color) {
	img := ebiten.NewImage(w, h)
	img.Fill(c)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(img, op)
}

// DrawRectBordered draws a rectangle with a border
func DrawRectBordered(screen *ebiten.Image, x, y, w, h int, fill, border color.Color, borderWidth int) {
	// Draw border
	DrawRect(screen, x, y, w, h, border)
	// Draw fill
	DrawRect(screen, x+borderWidth, y+borderWidth, w-borderWidth*2, h-borderWidth*2, fill)
}
