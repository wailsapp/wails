//go:build gpu_pixels

package gpudraw

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"runtime"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The tag deliberately separates framebuffer tests from ordinary unit tests.
// Verify the test device before readback: software on Linux/Windows, Metal on macOS.
func TestMain(m *testing.M) {
	policy, err := gpudevice.Configure(runtime.GOOS != "darwin")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	game := &textPixelLoop{tests: m, policy: policy}
	gpu.SetWindowSize(160, 96)
	gpu.SetWindowTitle("GPU text pixel tests")
	gpu.SetRunnableOnUnfocused(true)
	if err := gpu.RunGameWithOptions(game, &gpu.RunGameOptions{GraphicsLibrary: policy.GraphicsLibrary(), InitUnfocused: true}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(game.code)
}

type textPixelLoop struct {
	tests  *testing.M
	policy *gpudevice.Policy
	code   int
}

func (g *textPixelLoop) Update() error {
	device, err := g.policy.Verify()
	if err != nil {
		return err
	}
	fmt.Println(device.String())
	g.code = g.tests.Run()
	return gpu.Termination
}
func (*textPixelLoop) Draw(*gpu.Image)            {}
func (*textPixelLoop) Layout(int, int) (int, int) { return 160, 96 }

func TestGlyphFinalPositionUsesQuarterPixelCoverage(t *testing.T) {
	cache := testFontCache(t)
	for _, size := range []float64{10, 14, 32} {
		for _, scale := range []float64{1, 1.25, 1.5, 2} {
			face := cache.face(size*scale, size, 400)
			glyph := text.AppendLazyGlyphs(nil, "o", face, nil)[0]
			before := glyph
			original := glyph.Image()
			var phases [4]*gpu.Image
			for phase := range phases {
				x := float64(phase) / 4
				img, bounds := glyph.ImageAtX(x)
				if img == nil || bounds.Empty() {
					t.Fatal("drawable Inter glyph lost its image")
				}
				phases[phase] = img
				for _, offset := range []float64{-.125, 0, .124} {
					for _, translation := range []int{-3, 0, 5} {
						got, box := glyph.ImageAtX(x + offset + float64(translation))
						if got != img || box != bounds.Add(image.Pt(translation, 0)) {
							t.Fatalf("%gpx/%gx: phase %g at offset %g lost cached coverage or integer placement", size, scale, x, offset)
						}
					}
				}
			}
			for i := 1; i < len(phases); i++ {
				if bytes.Equal(textImagePixels(phases[0]), textImagePixels(phases[i])) {
					t.Fatalf("%gpx/%gx: fractional origin %g was rounded to whole pixels", size, scale, float64(i)/4)
				}
			}
			// Shaped advances are part of the final origin. Cancelling the
			// advance of the same glyph in a word must recover its original mask.
			word := text.AppendLazyGlyphs(nil, "wo", face, nil)[1]
			img, bounds := word.ImageAtX(.25 - word.OriginX - word.OriginOffsetX)
			_, want := glyph.ImageAtX(.25)
			if word.GID != glyph.GID || img != phases[1] || bounds != want || glyph != before || glyph.Image() != original {
				t.Fatal("final positioning changed shaping or quantised its terms separately")
			}
		}
	}
}

func TestPositionedTextMatchesUnfilteredGlyphCopies(t *testing.T) {
	cases := 0
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		b, err := New(int(300*scale), int(64*scale), scale, "../assets/Inter.ttf")
		if err != nil {
			t.Fatal(err)
		}
		for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
			for _, direction := range []fluidui.Direction{fluidui.LeftToRight, fluidui.RightToLeft} {
				for _, sample := range []struct {
					label string
					size  float64
				}{{"Small label", 10}, {"First / Second", 14}, {"Find your flow.", 32}} {
					for _, center := range []bool{false, true} {
						for _, tracking := range []float64{0, .15} {
							for _, alpha := range []float64{1, .57, .3334, .0029} {
								name := fmt.Sprintf("%gx/dark=%t/%s/%s/center=%t/tracking=%g/alpha=%g", scale, theme.Dark, direction, sample.label, center, tracking, alpha)
								t.Run(name, func(t *testing.T) {
									box := fluidui.Rect{X: 11.35, Y: 7.35, W: 269.2, H: 44}
									b.Clear(theme.Background)
									b.WithTextDirection(direction, func() {
										b.Opacity(alpha, func() { b.Text(box, sample.label, sample.size, 500, theme.Foreground, center, tracking) })
									})
									want := directTextPixels(b, box, sample.label, sample.size, theme, direction, center, tracking, textPixelOpacity{paint: 1, group: alpha})
									assertTextPixels(t, textImagePixels(b.Image()), want, b.width)
								})
								cases++
							}
						}
					}
				}
			}
		}
		// Warm this exact draw even when the test runner selected a subset.
		draw := func() {
			b.Text(fluidui.Rect{X: 11.35, Y: 7.35, W: 269.2, H: 44}, "Small label", 10, 500, fluidui.NeutralDark().Foreground, false, 0)
			b.Flush()
		}
		draw()
		b.ResetStats()
		draw()
		if b.Stats().TextureUploads != 0 {
			t.Fatal("repainting unchanged text uploaded glyphs again")
		}
		b.Close()
	}
	t.Logf("verified %d light/dark, scale, alignment, tracking and opacity cases", cases)
}

// This oracle bypasses gpudraw's atlas, textured geometry and shader. Its glyph
// positions are copied 1:1 so any accidental second filtering fails exactly.
// Paint and group opacity stay fractional, as the public rendering calls do.
// The independent DrawImage path must not quantise either to an 8-bit tint.
type textPixelOpacity struct {
	paint float64
	group float64
}

func directTextPixels(b *Backend, box fluidui.Rect, label string, size float64, theme fluidui.Theme, direction fluidui.Direction, center bool, tracking float64, opacity textPixelOpacity) []byte {
	ref := gpu.NewImage(b.width, b.height)
	defer ref.Dispose()
	ref.Fill(theme.Background)
	layer := ref
	if opacity.group != 1 {
		layer = gpu.NewImage(b.width, b.height)
		defer layer.Dispose()
	}
	b.WithTextDirection(direction, func() {
		face := b.text.textFace(size*b.scale, size, 500)
		metrics := face.Metrics()
		layout := text.LayoutOptions{LineSpacing: metrics.HAscent + metrics.HDescent}
		if direction == fluidui.RightToLeft {
			layout.PrimaryAlign = text.AlignEnd
		}
		glyphs := text.AppendLazyGlyphs(nil, label, face, &layout)
		width := trackingOffsets(glyphs, tracking*b.scale, nil) / b.scale
		x, y := textOrigin(box, width, metrics.HAscent, metrics.HDescent, b.scale, center)
		if !center && direction == fluidui.RightToLeft {
			x += box.W - width
		}
		trackingOffsets(glyphs, tracking*b.scale, func(i int, offset float64) {
			img, bounds := glyphs[i].ImageAtX(x*b.scale + offset)
			if img == nil {
				return
			}
			op := &gpu.DrawImageOptions{Filter: gpu.FilterNearest}
			op.GeoM.Translate(float64(bounds.Min.X), math.Round(y*b.scale)+float64(bounds.Min.Y))
			tint := theme.Foreground
			if glyphs[i].Colored() {
				tint.R, tint.G, tint.B = 255, 255, 255
			}
			op.ColorScale.ScaleWithColor(tint)
			op.ColorScale.ScaleAlpha(float32(opacity.paint))
			layer.DrawImage(img, op)
		})
	})
	if opacity.group != 1 {
		op := &gpu.DrawImageOptions{Filter: gpu.FilterNearest}
		op.ColorScale.ScaleAlpha(float32(opacity.group))
		ref.DrawImage(layer, op)
	}
	return textImagePixels(ref)
}

func textImagePixels(img *gpu.Image) []byte {
	pixels := make([]byte, img.Bounds().Dx()*img.Bounds().Dy()*4)
	img.ReadPixels(pixels)
	return pixels
}

func TestGlyphPageGrowthPreservesPixels(t *testing.T) {
	b := resizeTestBackend(t)
	glyph := gpu.NewImage(12, 16)
	defer glyph.Dispose()
	glyph.Fill(color.RGBA{R: 71, G: 35, B: 22, A: 123})
	first := b.cacheGlyph(glyph)
	x, y := int(first.source.X), int(first.source.Y)
	box := image.Rect(x, y, x+12, y+16)
	for _, height := range []int{80, 250, 480, 850} {
		tall := gpu.NewImage(8, height)
		b.cacheGlyph(tall)
		tall.Dispose()
		page := b.cacheGlyph(glyph).page
		if page.Bounds().Dy() < height+2 || !bytes.Equal(textImagePixels(page.SubImage(box).(*gpu.Image)), textImagePixels(glyph)) {
			t.Fatalf("growing the page for a %dpx glyph changed the first glyph", height)
		}
	}
}

func TestScaledTexturesRetainBilinearFiltering(t *testing.T) {
	b, err := New(32, 32, 1, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	pixels := image.NewRGBA(image.Rect(0, 0, 2, 2))
	pixels.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	pixels.SetRGBA(1, 0, color.RGBA{B: 255, A: 255})
	pixels.SetRGBA(0, 1, color.RGBA{G: 255, A: 255})
	pixels.SetRGBA(1, 1, color.RGBA{R: 255, G: 255, A: 255})
	texture := gpu.NewImageFromImage(pixels)
	defer texture.Dispose()
	for _, box := range []fluidui.Rect{{X: 4, Y: 4, W: 8, H: 8}, {X: 4.25, Y: 4.5, W: 8, H: 8}, {X: 4.5, Y: 4.25, W: 2, H: 2}} {
		b.Clear(color.NRGBA{})
		b.drawTexture(texture, fluidui.Rect{W: 2, H: 2}, box, color.NRGBA{255, 255, 255, 255})
		ref := gpu.NewImage(32, 32)
		// DrawImage quantises fractional destination vertices to thirds of a
		// pixel. DrawTriangles preserves this test's exact preview geometry.
		vertices := []gpu.Vertex{
			{DstX: float32(box.X), DstY: float32(box.Y), SrcX: 0, SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
			{DstX: float32(box.X + box.W), DstY: float32(box.Y), SrcX: 2, SrcY: 0, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
			{DstX: float32(box.X), DstY: float32(box.Y + box.H), SrcX: 0, SrcY: 2, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
			{DstX: float32(box.X + box.W), DstY: float32(box.Y + box.H), SrcX: 2, SrcY: 2, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1},
		}
		ref.DrawTriangles(vertices, []uint16{0, 1, 2, 1, 3, 2}, texture, &gpu.DrawTrianglesOptions{Filter: gpu.FilterLinear})
		assertTextPixels(t, textImagePixels(b.Image()), textImagePixels(ref), 32)
		ref.Dispose()
	}
}

func assertTextPixels(t *testing.T, got, want []byte, width int) {
	t.Helper()
	if bytes.Equal(got, want) {
		return
	}
	count, largest, first := 0, 0, -1
	for i := range got {
		if got[i] == want[i] {
			continue
		}
		if first < 0 {
			first = i
		}
		count++
		largest = max(largest, int(math.Abs(float64(got[i])-float64(want[i]))))
	}
	t.Fatalf("unfiltered glyph comparison: %d channels differ, max=%d; first pixel=(%d,%d) channel=%d got=%d want=%d", count, largest, first/4%width, first/4/width, first%4, got[first], want[first])
}
