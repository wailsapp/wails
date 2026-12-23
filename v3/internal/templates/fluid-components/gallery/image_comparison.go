package gallery

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func (d *Demo) imageComparison() fluidui.Element {
	before, after := comparisonDemoImages()
	var comparison *fluidui.ImageComparison
	comparisonElement := fluidui.NewImageComparison(fluidui.ImageComparisonProps{
		Label:    "Landscape grade comparison",
		Before:   fluidui.ImageComparisonImage{Bitmap: before, Label: "Original"},
		After:    fluidui.ImageComparisonImage{Bitmap: after, Label: "Graded"},
		Position: 42, Step: 1, Height: 210,
		OnChange: func(position float64) {
			d.status(fmt.Sprintf("Image comparison: %.0f%% original", position))
		},
	}).ID("image-comparison-demo").Into(&comparison)
	return section("image-comparison", "Image Comparison", "Aligned images with a draggable, keyboard-operable divider", 500, 340,
		comparisonElement,
		fluidui.Text("Drag anywhere on the image, or focus the divider and use the arrow keys, Home or End.").ID("image-comparison-hint").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}))
}

func comparisonDemoImages() (*fluidui.Bitmap, *fluidui.Bitmap) {
	return comparisonDemoImage(false), comparisonDemoImage(true)
}

// comparisonDemoImage paints the same composition with two palettes so the
// aligned split is visible without adding application artwork to the repository.
func comparisonDemoImage(warm bool) *fluidui.Bitmap {
	palette := struct {
		skyTop, skyBottom, sun, ridge, foreground color.NRGBA
	}{
		skyTop: fluidui.RGB(0x233247), skyBottom: fluidui.RGB(0x7f9cb8), sun: fluidui.RGB(0xf6d8a8), ridge: fluidui.RGB(0x324b64), foreground: fluidui.RGB(0x101923),
	}
	if warm {
		palette = struct {
			skyTop, skyBottom, sun, ridge, foreground color.NRGBA
		}{
			skyTop: fluidui.RGB(0x4a2b32), skyBottom: fluidui.RGB(0xe19a68), sun: fluidui.RGB(0xffe4aa), ridge: fluidui.RGB(0x7c4540), foreground: fluidui.RGB(0x241516),
		}
	}
	const width, height = 320, 180
	pixels := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		blend := float64(y) / float64(height-1)
		sky := comparisonMix(palette.skyTop, palette.skyBottom, blend)
		for x := 0; x < width; x++ {
			ink := sky
			dx, dy := float64(x-238), float64(y-48)
			if dx*dx+dy*dy < 23*23 {
				ink = palette.sun
			}
			ridge := 92 + math.Abs(float64(x-96))*.33
			if y > int(ridge) {
				ink = comparisonMix(palette.ridge, palette.skyBottom, .18)
			}
			foreground := 142 + 11*math.Sin(float64(x)/27)
			if y > int(foreground) {
				ink = palette.foreground
			}
			pixels.SetNRGBA(x, y, ink)
		}
	}
	bitmap, err := fluidui.NewBitmap(pixels)
	if err != nil {
		panic(err)
	}
	return bitmap
}

func comparisonMix(a, b color.NRGBA, amount float64) color.NRGBA {
	channel := func(x, y uint8) uint8 { return uint8(float64(x)*(1-amount) + float64(y)*amount + .5) }
	return color.NRGBA{R: channel(a.R, b.R), G: channel(a.G, b.G), B: channel(a.B, b.B), A: channel(a.A, b.A)}
}
