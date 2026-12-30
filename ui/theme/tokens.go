package theme

import "github.com/egoist/mygo/ui"

// Semantic text roles. Views should use these instead of raw pixel sizes so
// that typography stays consistent across panels and follows interface scale.
func TextCaption() float32   { return FontSize(10) }
func TextSmall() float32     { return FontSize(11) }
func TextBodySmall() float32 { return FontSize(12) }
func TextBody() float32      { return FontSize(13) }
func TextLabel() float32     { return FontSize(14) }
func TextSubtitle() float32  { return FontSize(15) }
func TextTitle() float32     { return FontSize(16) }
func TextHeading() float32   { return FontSize(17) }
func TextLarge() float32     { return FontSize(18) }
func TextDisplay() float32   { return FontSize(22) }

// Scaled applies the user's interface scale to a raw DIP value. Prefer the
// named helpers below for shared control metrics.
func Scaled(v float32) float32 { return v * uiScale }

// Shared control metrics, in unscaled DIPs before interface scaling.
const (
	ControlHeight      float32 = 30
	SmallControlHeight float32 = 26
	CompactControlSize float32 = 22
	IconControlSize    float32 = 26
	SmallIconSize      float32 = 18
	CompactIconSize    float32 = 14
	TinyIconSize       float32 = 12
)

func ControlHeightValue() float32      { return Scaled(ControlHeight) }
func SmallControlHeightValue() float32 { return Scaled(SmallControlHeight) }
func CompactControlSizeValue() float32 { return Scaled(CompactControlSize) }
func IconControlSizeValue() float32    { return Scaled(IconControlSize) }
func SmallIconSizeValue() float32      { return Scaled(SmallIconSize) }
func CompactIconSizeValue() float32    { return Scaled(CompactIconSize) }
func TinyIconSizeValue() float32       { return Scaled(TinyIconSize) }

// Shared corner radii.
func RadiusSmall() float32  { return Scaled(4) }
func RadiusMedium() float32 { return Scaled(6) }
func RadiusLarge() float32  { return Scaled(8) }
func RadiusDialog() float32 { return Scaled(12) }

// Shared surfaces and overlays that are not part of ui.Theme.
var (
	// Overlay dims the window behind a modal sheet.
	Overlay = ui.RGBA(0, 0, 0, 0.45)
	// Shadow is the resting elevation of drawers and panels.
	Shadow = ui.RGBA(0, 0, 0, 0.28)
	// ShadowStrong is the elevation of floating popovers.
	ShadowStrong = ui.RGBA(0, 0, 0, 0.35)
)
