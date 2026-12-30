//go:build gpu_pixels

package gpudraw

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestTextureAtlasNonzeroOriginalBounds(t *testing.T) {
	for _, origin := range []image.Point{{70, 80}, {-35, -15}} {
		bitmap := image.NewRGBA(image.Rectangle{Min: origin, Max: origin.Add(image.Pt(256, 128))})
		regions := []fluidui.Rect{{X: float64(origin.X + 4), Y: float64(origin.Y + 3), W: 16, H: 20}, {X: float64(origin.X + 173), Y: float64(origin.Y + 63), W: 16, H: 20}}
		for _, r := range regions {
			for y := range 20 {
				for x := range 16 {
					a := uint8((x*31 + y*53) % 256)
					bitmap.SetRGBA(int(r.X)+x, int(r.Y)+y, color.RGBA{a, a, a, a})
				}
			}
		}
		texture := gpu.NewImageFromImageWithOptions(bitmap, &gpu.NewImageFromImageOptions{PreserveBounds: true})
		t.Cleanup(texture.Dispose)
		if texture.Bounds() != bitmap.Bounds() {
			t.Fatal("original bounds were not preserved")
		}
		for _, crop := range []bool{false, true} {
			for _, italic := range []bool{false, true} {
				t.Run(fmt.Sprintf("origin=%v/crop=%t/italic=%t", origin, crop, italic), func(t *testing.T) {
					b := inkBackend(t, 1)
					var results [][]byte
					for _, source := range regions {
						if crop {
							source.X += .375
							source.Y += .25
							source.W = 15.125
							source.H = 19.125
						}
						b.Clear(fluidui.NeutralDark().Background)
						box := fluidui.Rect{X: 16.35, Y: 48.125, W: 33.3, H: 24.5}
						if italic {
							b.drawItalicTexture(texture, source, box, fluidui.NeutralDark().Foreground)
						} else {
							b.drawTexture(texture, source, box, fluidui.NeutralDark().Foreground)
						}
						results = append(results, textImagePixels(b.Image()))
					}
					assertTextPixels(t, results[0], results[1], b.width)
				})
			}
		}
	}
}

func TestTextureMixedNearestAndFilteredBatch(t *testing.T) {
	bitmap := image.NewRGBA(image.Rect(0, 0, 16, 20))
	for y := range 20 {
		for x := range 16 {
			a := uint8((x*31 + y*53) % 256)
			bitmap.SetRGBA(x, y, color.RGBA{a, 0, 0, a})
		}
	}
	texture := gpu.NewImageFromImage(bitmap)
	defer texture.Dispose()
	b := inkBackend(t, 1)
	white := color.NRGBA{255, 255, 255, 255}
	draw := func(flush bool) []byte {
		b.Clear(color.NRGBA{})
		b.drawTexture(texture, fluidui.Rect{W: 16, H: 20}, fluidui.Rect{X: 8, Y: 8, W: 16, H: 20}, white)
		if flush {
			b.Flush()
		}
		b.drawItalicTexture(texture, fluidui.Rect{W: 16, H: 20}, fluidui.Rect{X: 40, Y: 8, W: 16, H: 20}, white)
		if flush {
			b.Flush()
		}
		b.drawTexture(texture, fluidui.Rect{W: 16, H: 20}, fluidui.Rect{X: 72, Y: 8, W: 16, H: 20}, white)
		return textImagePixels(b.Image())
	}
	batched := draw(false)
	assertTextPixels(t, batched, draw(true), b.width)
	// The first and last quads remain exact copies, independently of the
	// filtered quad's local varyings between them in the same texture batch.
	for _, x0 := range []int{8, 72} {
		for y := range 20 {
			for x := range 16 {
				i := ((y+8)*b.width + x + x0) * 4
				want := bitmap.RGBAAt(x, y)
				if got := (color.RGBA{batched[i], batched[i+1], batched[i+2], batched[i+3]}); got != want {
					t.Fatalf("nearest copy changed at%d,%d: got%v want%v", x, y, got, want)
				}
			}
		}
	}
}
