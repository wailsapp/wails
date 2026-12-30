package nanoui

import (
	"image/color"
	"testing"
)

// A focus ring has to stand out from whatever it is drawn on: WCAG asks for 3:1.
func TestLightFocusRingMeetsThreeToOne(t *testing.T) {
	theme := Light()
	for name, surface := range map[string]color.NRGBA{
		"background": theme.Background, "card": theme.Card, "popover": theme.Popover,
		"muted": theme.Muted, "sidebar": theme.Sidebar,
	} {
		if ratio := contrastRatio(theme.Ring, surface); ratio < 3 {
			t.Errorf("ring %v on %s %v is %.2f:1, want at least 3:1", theme.Ring, name, surface, ratio)
		}
	}
	if theme.SidebarRing != theme.Ring {
		t.Errorf("sidebar ring %v should follow the ring %v", theme.SidebarRing, theme.Ring)
	}
}
