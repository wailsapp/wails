package fluidui

import (
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
)

// Resolve the recorded source-over paints independently of the painter's ink
// selection. All sample points are in ring interiors, away from their borders.
func boxModelPaintBacking(fills []actionContentCall, surface color.NRGBA, x, y float64) color.NRGBA {
	pixel := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	draw.Draw(pixel, pixel.Bounds(), image.NewUniform(surface), image.Point{}, draw.Src)
	for _, fill := range fills {
		if fill.bounds.Contains(x, y) {
			draw.Draw(pixel, pixel.Bounds(), image.NewUniform(fill.ink), image.Point{}, draw.Over)
		}
	}
	return pixel.NRGBAAt(0, 0)
}

func TestBoxModelLabelsContrastAgainstCompositedRings(t *testing.T) {
	blue := NeutralDark()
	blue.Card = RGB(0x0a3048)
	middle := NeutralLight()
	middle.Card = RGB(0x808080)
	original := [4]color.NRGBA{boxMarginTint, boxBorderTint, boxPaddingTint, boxContentTint}
	t.Cleanup(func() {
		boxMarginTint, boxBorderTint, boxPaddingTint, boxContentTint = original[0], original[1], original[2], original[3]
	})
	for _, tc := range []struct {
		name  string
		theme Theme
		tints [4]color.NRGBA
	}{
		{"light", NeutralLight(), original},
		{"dark", NeutralDark(), original},
		{"custom-card", blue, original},
		{"custom-midtones", middle, [4]color.NRGBA{RGB(0x808080), RGB(0x808080), RGB(0x808080), RGB(0x808080)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			boxMarginTint, boxBorderTint, boxPaddingTint, boxContentTint = tc.tints[0], tc.tints[1], tc.tints[2], tc.tints[3]
			backend := &actionContentGPU{opacity: 1}
			r, err := NewGPURenderer(uihost.Key{}, 320, 220, 1, tc.theme, backend)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			paintBoxModel(r, Rect{X: 8, Y: 12, W: 300, H: 190}, &BoxModelValues{
				Present: true, Width: 880, Height: 680, Position: "absolute",
				Margin: [4]float64{1, 2, 3, 4}, Border: [4]float64{1, 1, 1, 1}, Padding: [4]float64{16, 16, 16, 16},
			})
			if len(backend.labels) != 17 {
				t.Fatalf("missing ring names, edge values, content dimensions or position: %d labels", len(backend.labels))
			}
			for _, surface := range []color.NRGBA{tc.theme.Background, tc.theme.Card, RGB(0x000000), RGB(0xffffff)} {
				for _, label := range backend.labels {
					backing := boxModelPaintBacking(backend.fills, surface, label.bounds.X+label.bounds.W/2, label.bounds.Y+label.bounds.H/2)
					if got := contrastRatio(label.ink, backing); got < 4.5 {
						t.Errorf("%q: contrast %.3f < 4.5; ink=%v composited=%v host=%v", label.text, got, label.ink, backing, surface)
					}
					if surface == tc.theme.Card {
						t.Logf("%q: ink=%v backing=%v contrast=%.3f", label.text, label.ink, backing, contrastRatio(label.ink, backing))
					}
				}
			}
			if backend.labels[0].ink != backend.labels[len(backend.labels)-1].ink {
				t.Error("position caption does not use the margin ring's ink")
			}
			if len(backend.fills) != 5 || backend.fills[0].ink != tc.theme.Card {
				t.Fatalf("diagram must own its Card backing: %+v", backend.fills)
			}
			for i, tint := range tc.tints {
				tint.A = 150
				if tc.theme.Dark {
					tint.A = 120
				}
				if backend.fills[i+1].ink != tint {
					t.Errorf("semantic tint %d changed: %v, want %v", i, backend.fills[i+1].ink, tint)
				}
			}
		})
	}
}

func TestBoxModelKeepsTranslucentCardAndAbsentBox(t *testing.T) {
	theme := NeutralDark()
	theme.Card.A = 128
	backend := &actionContentGPU{opacity: 1}
	r, err := NewGPURenderer(uihost.Key{}, 300, 200, 1, theme, backend)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	paintBoxModel(r, Rect{W: 300, H: 190}, &BoxModelValues{Present: true, Width: 100, Height: 80})
	if backend.fills[0].ink != theme.Card {
		t.Fatal("custom Card alpha was forced opaque")
	}
	// A translucent custom Card is deliberately not a contrast guarantee against
	// an arbitrary parent. An absent box must retain the original empty state.
	backend.fills, backend.labels = nil, nil
	paintBoxModel(r, Rect{W: 300, H: 190}, &BoxModelValues{})
	if len(backend.fills) != 0 || len(backend.labels) != 1 || backend.labels[0].text != "No box" {
		t.Fatalf("absent box changed: fills=%v labels=%v", backend.fills, backend.labels)
	}
}
