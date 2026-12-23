//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package nanoui

import (
	"bytes"
	"image/color"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestScrollbarRenderingMatchesReferenceStates(t *testing.T) {
	for name, theme := range map[string]fluidui.Theme{"light": Light(), "dark": Dark()} {
		t.Run(name+"/normal", func(t *testing.T) {
			image, _ := drawScroll(t, theme, true, false)
			background := color.RGBA(theme.Background)
			if got := image.RGBAAt(202, 20); got == background {
				t.Fatal("skin did not paint the scrollbar thumb")
			}
			if got := image.RGBAAt(200, 20); got != background {
				t.Fatalf("thumb leaked into the native 7px edge: %v", got)
			}
			if got := image.RGBAAt(205, 20); got != background {
				t.Fatalf("thumb is wider than 4px: %v", got)
			}
			want := blend(theme.Background, theme.MutedForeground, .5)
			got := image.RGBAAt(202, 20)
			if distance(got, want) > 4 {
				t.Fatalf("thumb color = %v, want about %v", got, want)
			}
		})
		t.Run(name+"/unskinned", func(t *testing.T) {
			image, _ := drawScroll(t, theme, false, false)
			if got := image.RGBAAt(200, 20); got == color.RGBA(theme.Background) {
				t.Fatal("unskinned native thumb did not fill its 7px edge")
			}
		})
		t.Run(name+"/focused", func(t *testing.T) {
			plain, _ := drawScroll(t, theme, true, false)
			focused, _ := drawScroll(t, theme, true, true)
			if bytes.Equal(plain.Pix, focused.Pix) {
				t.Fatal("focus ring did not change the rendered view")
			}
			background := color.RGBA(theme.Background)
			if plain.RGBAAt(6, 84) != background {
				t.Fatal("unfocused view painted a ring")
			}
			if focused.RGBAAt(6, 84) == background {
				t.Fatal("focused view did not paint the system accent ring")
			}
		})
	}
}

func drawScroll(t *testing.T, theme fluidui.Theme, skinned, focused bool) (*imageRGBA, *fluidui.UI) {
	t.Helper()
	r, err := fluidui.NewRenderer(240, 220, 1, theme)
	if err != nil {
		t.Skip(err)
	}
	defer r.Close()
	content := fluidui.NewFlex("content", fluidui.FlexStyle{Width: fluidui.Px(200), Height: fluidui.Px(900)})
	element := NewScrollView("scroll", ScrollViewProps{ContentHeight: 900}, content).
		WithBounds(fluidui.Rect{X: 8, Y: 8, W: 200, H: 160})
	view := fluidui.NewUI()
	if skinned {
		view.SetSkin(Skin())
	}
	if err := view.AddTree(element); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 240, H: 220}); err != nil {
		t.Fatal(err)
	}
	if focused {
		if err := view.Focus("scroll"); err != nil {
			t.Fatal(err)
		}
	}
	r.Clear()
	view.Draw(r)
	Pix := append([]byte(nil), r.Image().Pix...)
	return &imageRGBA{Pix: Pix, width: 240, height: 220}, view
}

func blend(background, foreground color.NRGBA, alpha float64) color.RGBA {
	a := alpha * float64(foreground.A) / 255
	channel := func(back, front uint8) uint8 {
		return uint8(math.Round(float64(front)*a + float64(back)*(1-a)))
	}
	return color.RGBA{R: channel(background.R, foreground.R), G: channel(background.G, foreground.G), B: channel(background.B, foreground.B), A: 255}
}

func distance(a, b color.RGBA) int {
	diff := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return max(diff(a.R, b.R), max(diff(a.G, b.G), diff(a.B, b.B)))
}
