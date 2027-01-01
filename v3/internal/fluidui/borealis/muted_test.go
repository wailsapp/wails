package borealis

import (
	"image/color"
	"testing"
)

// A skeleton, an avatar's circle and a code block are filled with Muted, so it has
// to stand off the page and off a card, in both modes.
func TestMutedShowsOnThePageAndOnACard(t *testing.T) {
	apart := func(a, b color.NRGBA) int {
		d := func(x, y uint8) int { return max(int(x), int(y)) - min(int(x), int(y)) }
		return max(d(a.R, b.R), d(a.G, b.G), d(a.B, b.B))
	}
	dark, light := Dark(), Light()
	for name, tc := range map[string]struct {
		muted, page, card color.NRGBA
		least             int
	}{"dark": {dark.Muted, dark.Background, dark.Card, 8}, "light": {light.Muted, light.Background, light.Card, 4}} {
		if apart(tc.muted, tc.page) < tc.least || apart(tc.muted, tc.card) < tc.least {
			t.Errorf("%s: muted %v is lost on the page %v or a card %v", name, tc.muted, tc.page, tc.card)
		}
	}
}
