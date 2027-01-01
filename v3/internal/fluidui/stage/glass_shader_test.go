package stage

import (
	"image"
	"image/color"
	"math"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func glassTestBackend(t testing.TB, width, height int, scale float64) *gpudraw.Backend {
	t.Helper()
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for GPU glass pixel checks")
	}
	b, err := gpudraw.New(int(float64(width)*scale), int(float64(height)*scale), scale, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	return b
}

func glassPixels(t *testing.T, b *gpudraw.Backend) *image.RGBA {
	t.Helper()
	out := image.NewRGBA(b.Image().Bounds())
	b.Image().ReadPixels(out.Pix)
	if out.Pix[3] != 255 {
		t.Fatal("native GPU readback failed or returned a blank frame")
	}
	if b.Stats().TextureUploads != 0 {
		t.Fatal("glass uploaded CPU bitmap data")
	}
	return out
}

func glassChecker(b *gpudraw.Backend, width, height float64, offset image.Point) {
	b.Clear(color.NRGBA{R: 35, G: 65, B: 100, A: 255})
	for y := -8.; y < height; y += 8 {
		for x := -8.; x < width; x += 8 {
			if (int(x+y)/8)%2 == 0 {
				b.Fill(fluidui.Rect{X: x + float64(offset.X), Y: y + float64(offset.Y), W: 8, H: 8}, 0, color.NRGBA{R: 180, G: 140, B: 85, A: 255})
			}
		}
	}
}

func glassStyle() fluidui.GlassOptions {
	return fluidui.GlassOptions{Radius: 24, Tint: color.NRGBA{R: 255, G: 255, B: 255, A: 18}}
}

func TestGlassShaderBlurVariantsAndInteraction(t *testing.T) {
	b := glassTestBackend(t, 240, 180, 2)
	options := glassStyle()
	bounds := fluidui.Rect{X: 30, Y: 25, W: 180, H: 130}
	images := make([]*image.RGBA, 3)
	for i := range images {
		glassChecker(b, 240, 180, image.Point{})
		options.Variant = fluidui.GlassRegular
		if i == 1 {
			options.Variant = fluidui.GlassClear
		}
		if i == 2 {
			options.Interaction = fluidui.GlassInteraction{X: 1, Y: .8, Hovered: true, Pressed: true}
		}
		if !b.DrawLiquidGlass(bounds, options) {
			t.Fatal("glass backend declined supported options")
		}
		images[i] = glassPixels(t, b)
	}
	regular, clear := 0, 0
	for y := 120; y < 240; y++ {
		for x := 150; x < 330; x++ {
			regular += absByteDifference(images[0].RGBAAt(x, y).R, images[0].RGBAAt(x+1, y).R)
			clear += absByteDifference(images[1].RGBAAt(x, y).R, images[1].RGBAAt(x+1, y).R)
		}
	}
	if regular >= clear {
		t.Fatalf("regular glass did not suppress background contrast: regular=%d clear=%d", regular, clear)
	}
	if imageDifference(images[0], images[2], image.Rect(60, 50, 420, 310)) < .05 {
		t.Fatal("interaction did not alter edge lighting/refraction")
	}
}

func absByteDifference(a, b uint8) int { return int(math.Abs(float64(a) - float64(b))) }

func imageDifference(a, b *image.RGBA, area image.Rectangle) float64 {
	total := 0
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			ac, bc := a.RGBAAt(x, y), b.RGBAAt(x, y)
			total += absByteDifference(ac.R, bc.R) + absByteDifference(ac.G, bc.G) + absByteDifference(ac.B, bc.B)
		}
	}
	return float64(total) / float64(area.Dx()*area.Dy()*3)
}

func TestGlassBackdropResolvesOpacityAncestorsOnce(t *testing.T) {
	b := glassTestBackend(t, 180, 140, 1)
	background := color.NRGBA{R: 70, G: 110, B: 150, A: 255}
	bounds := fluidui.Rect{X: 20, Y: 20, W: 140, H: 100}
	paint := func() {
		b.Fill(fluidui.Rect{X: 45, Y: 40, W: 90, H: 60}, 0, color.NRGBA{R: 150, G: 55, B: 80, A: 255})
		if !b.DrawLiquidGlass(bounds, glassStyle()) {
			t.Fatal("glass declined an active opacity group")
		}
	}
	b.Clear(background)
	paint()
	flat := glassPixels(t, b)
	for _, levels := range []int{1, 2} {
		b.Clear(background)
		if levels == 1 {
			b.Opacity(.5, paint)
		} else {
			b.Opacity(.5, func() { b.Opacity(.5, paint) })
		}
		grouped := glassPixels(t, b)
		weight := math.Pow(128./255, float64(levels))
		for y := 30; y < 110; y++ {
			for x := 30; x < 150; x++ {
				f, actual := flat.RGBAAt(x, y), grouped.RGBAAt(x, y)
				want := color.RGBA{R: uint8(math.Round(float64(f.R)*weight + float64(background.R)*(1-weight))), G: uint8(math.Round(float64(f.G)*weight + float64(background.G)*(1-weight))), B: uint8(math.Round(float64(f.B)*weight + float64(background.B)*(1-weight))), A: 255}
				if absByteDifference(actual.R, want.R) > 2 || absByteDifference(actual.G, want.G) > 2 || absByteDifference(actual.B, want.B) > 2 || actual.A != 255 {
					t.Fatalf("opacity level %d lost backdrop or applied alpha twice at %d,%d: got %v want %v", levels, x, y, actual, want)
				}
			}
		}
	}
}

func TestGlassShaderClippingTranslationAndOverlap(t *testing.T) {
	b := glassTestBackend(t, 320, 220, 2)
	bounds := fluidui.Rect{X: 65, Y: 45, W: 145, H: 115}
	// Isolate capture geometry from saturation's floating-point channel
	// amplification. Saturation and alpha have their own native pixel test.
	neutral := 1.0
	options := glassStyle()
	options.Saturation = &neutral
	glassChecker(b, 320, 220, image.Point{})
	before := glassPixels(t, b)
	b.Clip(fluidui.Rect{X: 75, Y: 55, W: 120, H: 90}, 18, func() { b.DrawLiquidGlass(bounds, options) })
	clipped := glassPixels(t, b)
	if imageDifference(before, clipped, image.Rect(0, 0, 140, 440)) != 0 || imageDifference(before, clipped, image.Rect(395, 0, 640, 440)) != 0 {
		t.Fatal("glass escaped active clipping")
	}
	glassChecker(b, 320, 220, image.Point{})
	b.DrawLiquidGlass(bounds, options)
	original := glassPixels(t, b)
	offset := image.Pt(24, 16)
	glassChecker(b, 320, 220, offset)
	bounds.X, bounds.Y = bounds.X+float64(offset.X), bounds.Y+float64(offset.Y)
	b.DrawLiquidGlass(bounds, options)
	translated := glassPixels(t, b)
	maxDelta, changed := 0, 0
	for y := 100; y < 300; y++ {
		for x := 140; x < 410; x++ {
			a, z := original.RGBAAt(x, y), translated.RGBAAt(x+offset.X*2, y+offset.Y*2)
			delta := max(absByteDifference(a.R, z.R), absByteDifference(a.G, z.G), absByteDifference(a.B, z.B), absByteDifference(a.A, z.A))
			maxDelta = max(maxDelta, delta)
			if delta != 0 {
				changed++
			}
		}
	}
	t.Logf("translated glass: changed=%d/54000 max-channel=%d", changed, maxDelta)
	if maxDelta != 0 {
		t.Fatal("glass capture/sample coordinates changed after integer translation")
	}
	b.DrawLiquidGlass(fluidui.Rect{X: 120, Y: 90, W: 140, H: 100}, options)
	overlap := glassPixels(t, b)
	if imageDifference(translated, overlap, image.Rect(260, 200, 420, 300)) < 1 {
		t.Fatal("later glass did not resolve the already painted material")
	}
}

func TestGlassGroupMergesContinuously(t *testing.T) {
	b := glassTestBackend(t, 280, 180, 2)
	regions := []fluidui.GlassRegion{{Bounds: fluidui.Rect{X: 35, Y: 40, W: 100, H: 100}, Radius: 50}, {Bounds: fluidui.Rect{X: 145, Y: 40, W: 100, H: 100}, Radius: 50}}
	options := glassStyle()
	options.MergeDistance = 40
	var previous *image.RGBA
	for step := 0; step <= 6; step++ {
		b.Clear(color.NRGBA{R: 70, G: 100, B: 140, A: 255})
		regions[1].Bounds.X = 145 + float64(step)*.25
		if !b.DrawLiquidGlassGroup(regions, options) {
			t.Fatal("supported group rejected")
		}
		current := glassPixels(t, b)
		if step == 0 && current.RGBAAt(280, 180).R <= 70 {
			t.Fatal("smooth union did not fill the neck between lobes")
		}
		if previous != nil {
			mean := imageDifference(previous, current, image.Rect(240, 100, 340, 260))
			if mean > 2 {
				t.Fatalf("morph discontinuity for a quarter-pixel movement: mean delta %.3f", mean)
			}
		}
		previous = current
	}
}

func TestGlassSaturationPreservesNeutralColorsAndAlpha(t *testing.T) {
	b := glassTestBackend(t, 180, 140, 2)
	for _, background := range []color.NRGBA{{R: 150, G: 75, B: 40, A: 255}, {R: 150, G: 75, B: 40, A: 128}, {R: 100, G: 100, B: 100, A: 128}} {
		var pixels [3]color.RGBA
		for i, saturation := range []float64{0, 1, 2} {
			b.Clear(background)
			options := glassStyle()
			options.Saturation = &saturation
			if !b.DrawLiquidGlass(fluidui.Rect{X: 15, Y: 15, W: 150, H: 110}, options) {
				t.Fatal("glass declined saturation option")
			}
			img := image.NewRGBA(b.Image().Bounds())
			b.Image().ReadPixels(img.Pix)
			pixels[i] = img.RGBAAt(180, 140)
		}
		if pixels[0].A == 0 || pixels[0].A != pixels[1].A || pixels[1].A != pixels[2].A {
			t.Fatalf("saturation changed material alpha: %v", pixels)
		}
		if background.R == background.G && background.G == background.B {
			for _, pixel := range pixels {
				if absByteDifference(pixel.R, pixels[0].R) > 1 || absByteDifference(pixel.G, pixels[0].G) > 1 || absByteDifference(pixel.B, pixels[0].B) > 1 {
					t.Fatalf("saturation changed gray backdrop: %v", pixels)
				}
			}
			continue
		}
		// Grayscale applies to the material's backdrop. Use the opaque case to
		// exclude the unsaturated original underneath a translucent destination.
		if background.A == 255 && (absByteDifference(pixels[0].R, pixels[0].G) > 1 || absByteDifference(pixels[0].G, pixels[0].B) > 1) {
			t.Fatalf("zero saturation retained backdrop chroma: %v", pixels[0])
		}
		if absByteDifference(pixels[2].R, pixels[2].B) <= absByteDifference(pixels[1].R, pixels[1].B)+5 {
			t.Fatalf("increased saturation did not increase chroma: %v", pixels)
		}
	}
}

// This remains opt-in: changing effect controls must not open a native window
// during ordinary tests or while a user is reviewing the interactive demo.
func TestGlassOpticalThicknessAndBevelChangeIndependently(t *testing.T) {
	b := glassTestBackend(t, 280, 220, 2)
	base := glassStyle()
	styles := []fluidui.GlassOptions{base, base, base, base, base}
	styles[1].Thickness, styles[1].BevelRadius = 11, 9
	styles[2].Thickness = 32
	styles[3].BevelRadius = 28
	styles[4].Thickness, styles[4].BevelRadius = 64, 64
	images := make([]*image.RGBA, len(styles))
	for i, options := range styles {
		glassChecker(b, 280, 220, image.Point{})
		if !b.DrawLiquidGlass(fluidui.Rect{X: 45, Y: 35, W: 190, H: 150}, options) {
			t.Fatal("supported optical profile rejected")
		}
		images[i] = glassPixels(t, b)
		for offset := 3; offset < len(images[i].Pix); offset += 4 {
			if images[i].Pix[offset] != 255 {
				t.Fatal("optical profile corrupted opaque backdrop alpha")
			}
		}
	}
	if imageDifference(images[0], images[1], images[0].Bounds()) != 0 {
		t.Fatal("explicit 11/9 optical defaults changed existing pixels")
	}
	area := image.Rect(100, 80, 460, 360)
	for _, index := range []int{2, 3, 4} {
		if imageDifference(images[0], images[index], area) < .5 {
			t.Fatalf("optical parameter case %d did not change refraction/highlights", index)
		}
	}
	if imageDifference(images[2], images[3], area) < .5 {
		t.Fatal("thickness and bevel collapsed into the same effect")
	}
}
