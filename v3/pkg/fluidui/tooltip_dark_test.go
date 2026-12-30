package fluidui

import (
	"image/color"
	"testing"
)

func TestATooltipIsNotABrightFlashOnADarkTheme(t *testing.T) {
	r := &Renderer{}
	r.Theme.Dark, r.Theme.Popover, r.Theme.PopoverForeground = true, color.NRGBA{R: 30, A: 255}, color.NRGBA{R: 240, A: 255}
	r.Theme.Foreground, r.Theme.Background = color.NRGBA{R: 250, A: 255}, color.NRGBA{R: 10, A: 255}
	if r.tooltipFill() != r.Theme.Popover || r.tooltipInk() != r.Theme.PopoverForeground {
		t.Fatalf("dark: %v on %v", r.tooltipInk(), r.tooltipFill())
	}
	r.Theme.Dark = false
	if r.tooltipFill() != r.Theme.Foreground || r.tooltipInk() != r.Theme.Background {
		t.Fatalf("light: %v on %v", r.tooltipInk(), r.tooltipFill())
	}
}
