package nanoui

import "github.com/wailsapp/wails/v3/pkg/fluidui"

const (
	// LabelSize is NanoUI's small label size in logical pixels. The reference
	// ui.label helper uses the same 13-point step and regular weight.
	LabelSize float64 = 13
	// LabelWeight keeps secondary labels quiet rather than emphasizing them
	// like a heading or a field value.
	LabelWeight = 400
)

// NewLabel creates NanoUI's muted small-label treatment for secondary
// descriptions. It reuses NewText, so the label follows the active light or
// dark theme, keeps the system sans face, and is exposed to accessibility as
// static text named by its contents. Labels are presentation-only; layout and
// any associated control remain owned by the hosting container.
func NewLabel(id, value string) fluidui.Element {
	return NewText(id, value, TextProps{
		Size:   LabelSize,
		Weight: LabelWeight,
		Tone:   TextToneMuted,
	})
}
