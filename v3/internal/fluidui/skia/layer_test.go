//go:build linux || darwin || windows

package skia

import (
	"image/color"
	"testing"
)

func TestSiblingRGBAChannelsAlphaAndDrawSurface(t *testing.T) {
	parent := imageTestSurface(t, 4, 2)
	parent.Clear(0xffffffff)
	sibling, err := parent.NewSibling(3, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer sibling.Close()
	sibling.Clear(0)
	sibling.RoundedRect(0, 0, 1, 1, 0, 0xffff0000)
	sibling.RoundedRect(1, 0, 1, 1, 0, 0xff0000ff)
	sibling.RoundedRect(2, 0, 1, 1, 0, 0x80ff0000)
	want := []color.RGBA{{255, 0, 0, 255}, {0, 0, 255, 255}, {128, 0, 0, 128}}
	snapshot := sibling.Image()
	for x, expected := range want {
		if got := snapshot.RGBAAt(x, 0); got != expected {
			t.Fatalf("sibling Image pixel %d = %v, want %v", x, got, expected)
		}
	}
	if err := parent.DrawSurface(sibling, Box{0, 0, 3, 1}, Box{0, 0, 3, 1}); err != nil {
		t.Fatal(err)
	}
	want[2] = color.RGBA{255, 127, 127, 255}
	for x, expected := range want {
		if got := parent.Image().RGBAAt(x, 0); got != expected {
			t.Fatalf("layer blit pixel %d = %v, want %v", x, got, expected)
		}
	}
	// Drawing takes no ownership and stores no snapshot; later source edits are
	// observed, and the ordinary snapshot stays independent.
	sibling.Clear(0xff00ff00)
	if err := parent.DrawSurface(sibling, Box{0, 0, 3, 1}, Box{0, 1, 3, 1}); err != nil {
		t.Fatal(err)
	}
	if got := parent.Image().RGBAAt(1, 1); got != (color.RGBA{0, 255, 0, 255}) {
		t.Fatalf("blit reused stale pixels: %v", got)
	}
	if got := snapshot.RGBAAt(0, 0); got != (color.RGBA{255, 0, 0, 255}) {
		t.Fatalf("Image aliased the sibling pixels: %v", got)
	}
	parent.Close()
	nested, err := sibling.NewSibling(1, 1)
	if err != nil {
		t.Fatalf("closing origin invalidated independent sibling: %v", err)
	}
	nested.Close()
}

func TestSiblingRejectsClosedInvalidAndSelfSources(t *testing.T) {
	parent := imageTestSurface(t, 2, 2)
	sibling, err := parent.NewSibling(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer sibling.Close()
	unit := Box{0, 0, 1, 1}
	for _, source := range []*Surface{nil, parent, sibling} {
		if err := sibling.DrawSurface(source, unit, unit); err == nil {
			t.Fatal("accepted nil, BGRA, or self source")
		}
	}
	for _, size := range [][2]int{{0, 1}, {1, -1}, {16385, 1}} {
		if _, err := parent.NewSibling(size[0], size[1]); err == nil {
			t.Fatalf("accepted invalid size %v", size)
		}
	}
	parent.Close()
	if _, err := parent.NewSibling(1, 1); err == nil {
		t.Fatal("created sibling from closed surface")
	}
	if err := parent.DrawSurface(sibling, unit, unit); err == nil {
		t.Fatal("accepted closed destination")
	}
	sibling.Close()
	if err := parent.DrawSurface(sibling, unit, unit); err == nil {
		t.Fatal("accepted closed source")
	}
}
