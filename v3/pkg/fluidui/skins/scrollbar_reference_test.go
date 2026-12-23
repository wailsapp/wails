//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package skins

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// thumbRun finds the thumb in a picture of the area: the pixels of the bar's middle
// column that differ from the background.
func thumbRun(t *testing.T, u *fluidui.UI, theme fluidui.Theme, x int) (first, last int) {
	t.Helper()
	r, err := fluidui.NewRenderer(300, 200, 1, theme)
	if err != nil {
		t.Skip(err)
	}
	defer r.Close()
	u.DrawPrepared(r)
	img := r.Image()
	background := img.RGBAAt(290, 190)
	first, last = -1, -1
	for y := range 200 {
		if img.RGBAAt(x, y) != background {
			if first < 0 {
				first = y
			}
			last = y
		}
	}
	if first < 0 {
		t.Fatal("no thumb was painted")
	}
	return first, last
}

// Both skins draw what the shared scrollbar works out: a stretched thumb is shorter
// and stays at the end it reached.
func TestBothSkinsPaintTheThumbShrunkWhileStretched(t *testing.T) {
	for _, name := range []string{Borealis, Australis} {
		t.Run(name, func(t *testing.T) {
			family, ok := Lookup(name)
			if !ok {
				t.Fatal("no such family")
			}
			u := fluidui.NewUI()
			u.SetSkin(family.Skin)
			area := &fluidui.Widget{ID: "area", Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{W: 200, H: 100}, ContentHeight: 300}
			if err := u.Add(area); err != nil {
				t.Fatal(err)
			}
			if err := u.Layout(fluidui.Rect{W: 300, H: 200}); err != nil {
				t.Fatal(err)
			}
			const column = 195 // the middle of the thumb, at the right of the area
			top, bottom := thumbRun(t, u, family.Light, column)
			u.HandleScroll(fluidui.ScrollInput{X: 50, Y: 50, Phase: fluidui.ScrollBegin, Precise: true})
			u.HandleScroll(fluidui.ScrollInput{X: 50, Y: 50, DeltaY: -80, Phase: fluidui.ScrollUpdate, Precise: true})
			stretchedTop, stretchedBottom := thumbRun(t, u, family.Light, column)
			if stretchedTop != top || stretchedBottom >= bottom {
				t.Fatalf("thumb at %d to %d, was %d to %d", stretchedTop, stretchedBottom, top, bottom)
			}
		})
	}
}
