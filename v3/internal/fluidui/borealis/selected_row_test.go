package borealis

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestAChosenListRowIsNotAHoverWash(t *testing.T) {
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		bg, fg, _ := ActionColors(theme, &fluidui.Widget{Kind: fluidui.ButtonKind, Variant: fluidui.Ghost}, true)
		if bg != theme.Selected() || fg != theme.Foreground {
			t.Fatalf("dark=%v: %v on %v", theme.Dark, fg, bg)
		}
	}
}
