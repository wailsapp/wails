//go:build gpu_pixels

package gpudraw

import (
	"fmt"
	"image/color"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type groupOpacityFixture struct {
	Background [3]uint8
	Colors     [2][3]uint8
	Alphas     []float64
	ChildAlpha float64
	Siblings   string
}

func drawGroupOpacityFixture(b *Backend, c groupOpacityFixture, depth int) {
	if depth == len(c.Alphas) {
		for i, rgb := range c.Colors {
			b.Fill(fluidui.Rect{X: float64(2 + i*6), Y: 2, W: 12, H: 16}, 0, paintcolor.WithOpacity(color.NRGBA{rgb[0], rgb[1], rgb[2], 255}, c.ChildAlpha))
		}
		return
	}
	b.Opacity(c.Alphas[depth], func() {
		if c.Siblings == "before" || c.Siblings == "both" {
			b.Fill(fluidui.Rect{X: 4, Y: 4, W: 12, H: 12}, 0, paintcolor.WithOpacity(color.NRGBA{G: 255, A: 255}, .6))
		}
		drawGroupOpacityFixture(b, c, depth+1)
		if c.Siblings == "after" || c.Siblings == "both" {
			b.Fill(fluidui.Rect{X: 10, Y: 6, W: 12, H: 10}, 0, paintcolor.WithOpacity(color.NRGBA{R: 255, G: 255, A: 255}, .4))
		}
	})
}

func TestGroupOpacityMatchesBrowserSamples(t *testing.T) {
	var fixtures []groupOpacityFixture
	readBrowserFixture(t, "group-opacity.json", &fixtures)
	references := []struct {
		name    string
		samples [][][4]uint8
	}{{name: "cpu"}, {name: "swiftshader"}}
	for i := range references {
		readBrowserFixture(t, "group-opacity-"+references[i].name+"-browser.json", &references[i].samples)
		if len(references[i].samples) != len(fixtures) {
			t.Fatal("missing browser group samples")
		}
	}
	b, err := New(24, 24, 1, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	for i, fixture := range fixtures {
		t.Run(fmt.Sprintf("%03d/%s/child=%g", i, fixture.Siblings, fixture.ChildAlpha), func(t *testing.T) {
			b.Clear(color.NRGBA{fixture.Background[0], fixture.Background[1], fixture.Background[2], 255})
			drawGroupOpacityFixture(b, fixture, 0)
			pixels := textImagePixels(b.Image())
			var actual [6][4]uint8
			for j, x := range []int{3, 6, 12, 18, 21, 23} {
				copy(actual[j][:], pixels[(8*24+x)*4:(8*24+x)*4+4])
			}
			for _, reference := range references {
				t.Run(reference.name, func(t *testing.T) {
					checkBrowserColorSamples(t, actual[:], reference.samples[i])
				})
			}
		})
	}
}

func TestGroupOpacityKeepsClipCoverage(t *testing.T) {
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		b, err := New(int(64*scale), int(48*scale), scale, "../assets/Inter.ttf")
		if err != nil {
			t.Fatal(err)
		}
		for _, outside := range []bool{false, true} {
			t.Run(fmt.Sprintf("%gx/outside=%t", scale, outside), func(t *testing.T) {
				clip := func(draw func()) {
					b.withClip(clip{box: fluidui.Rect{X: 8.25, Y: 6.5, W: 32, H: 32}, radius: 8, outside: outside}, draw)
				}
				draw := func() {
					b.Fill(fluidui.Rect{W: 64, H: 48}, 0, color.NRGBA{R: 255, A: 255})
					b.Fill(fluidui.Rect{X: 24, W: 40, H: 48}, 0, color.NRGBA{B: 255, A: 255})
				}
				b.Clear(color.NRGBA{255, 255, 255, 255})
				clip(func() { b.Opacity(.57, draw) })
				got := textImagePixels(b.Image())
				checkGroupClipScope(t, got, b.width, scale, outside, true)
				b.Clear(color.NRGBA{255, 255, 255, 255})
				b.Opacity(.57, func() { clip(draw) })
				inner := textImagePixels(b.Image())
				checkGroupClipScope(t, inner, b.width, scale, outside, false)
				checkGroupClipAgreement(t, got, inner, b.width, scale)
				if b.destination != b.target || b.groupDepth != 0 || len(b.clips) != 0 {
					t.Fatal("group did not restore its destination or clip scope")
				}
			})
		}
		b.Close()
	}
}

func TestGroupOpacityRetainsBatchingAndTargets(t *testing.T) {
	b, err := New(24, 24, 1, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	c := groupOpacityFixture{Alphas: []float64{.9, .9, .9, .9}, Colors: [2][3]uint8{{255, 0, 0}, {0, 0, 255}}, ChildAlpha: 1}
	frame := func() {
		b.Clear(color.NRGBA{A: 255})
		drawGroupOpacityFixture(b, c, 0)
		b.Flush()
	}
	frame()
	targets := slices.Clone(b.groups)
	b.ResetStats()
	frame()
	// One frame clear, four group clears, one batched pair of children, and
	// four group restores. Quantization adds no passes, uploads or targets.
	if got := b.Stats(); got.DrawCalls != 10 || got.Primitives != 6 || got.TextureUploads != 0 || len(b.groups) != 4 || !slices.Equal(targets, b.groups) {
		t.Fatalf("group batching/target reuse changed: %+v", got)
	}
}

func TestLargeOpacityTargetReappearsAtViewportEdge(t *testing.T) {
	// A non-power-of-two viewport and nested groups exercise both texture
	// coordinates and the last visible pixels after scratch storage is freed.
	const w, h = 1301, 853
	b, err := New(w, h, 1, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	for _, visible := range []bool{true, false, true} {
		b.BeginFrame()
		b.Clear(color.Black)
		if visible {
			b.Opacity(.5, func() {
				b.Opacity(.5, func() {
					b.Fill(fluidui.Rect{X: w - 9, Y: h - 9, W: 9, H: 9}, 0, color.NRGBA{R: 255, A: 255})
				})
			})
		}
		b.EndFrame()
		pixels := textImagePixels(b.Image())
		last := pixels[len(pixels)-4:]
		if (!visible && last[0] != 0) || (visible && (last[0] < 63 || last[0] > 65)) || last[3] != 255 {
			t.Fatalf("visible=%v, bottom right pixel %v", visible, last)
		}
		if x, y, n, _ := b.VerifyFrame(); n != 0 {
			t.Fatalf("%d channel differences from full replay starting at (%d, %d)", n, x, y)
		}
	}
}

func TestOpacityCopyMatchesComposition(t *testing.T) {
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		b, err := New(int(80*scale), int(60*scale), scale, "../assets/Inter.ttf")
		if err != nil {
			t.Fatal(err)
		}
		draw := func(matrix [6]float64) []byte {
			b.Clear(color.NRGBA{R: 49, G: 44, B: 53, A: 190})
			box := fluidui.Rect{X: 9.25, Y: 4.5, W: 55.5, H: 47.75}
			b.Clip(box, 6, func() {
				b.Compose(box, fluidui.Composition{Opacity: .451, Matrix: matrix}, func() {
					b.Fill(box, 0, color.NRGBA{R: 138, B: 210, A: 229})
					b.Opacity(.617, func() {
						b.Fill(fluidui.Rect{X: 19.5, Y: 8.25, W: 38, H: 23}, 3, color.NRGBA{R: 8, G: 160, A: 122})
					})
				})
			})
			return textImagePixels(b.Image())
		}
		got := draw([6]float64{})
		if b.shared.composition != nil {
			t.Fatal("opacity compiled the transition shader")
		}
		want := draw([6]float64{1, 0, 0, 1, 0, 0})
		if b.shared.composition == nil {
			t.Fatal("reference did not exercise the full shader")
		}
		for i, x := range got {
			if d := int(x) - int(want[i]); d > 1 || d < -1 {
				t.Fatalf("scale %g, byte %d: got %d, want %d", scale, i, x, want[i])
			}
		}
		b.Close()
	}
}
