//go:build gpu_pixels

package gpudraw

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type italicMaskProof struct {
	gid      uint32
	position image.Rectangle
	source   fluidui.Rect
	pixels   []byte
}

func independentItalicMasks(t *testing.T, b *Backend, direction fluidui.Direction) []italicMaskProof {
	t.Helper()
	var result []italicMaskProof
	b.WithTextDirection(direction, func() {
		face := b.text.textFace(14*b.scale, 14, 500)
		metrics := face.Metrics()
		op := text.LayoutOptions{LineSpacing: metrics.HAscent + metrics.HDescent}
		if direction == fluidui.RightToLeft {
			op.PrimaryAlign = text.AlignEnd
		}
		glyphs := text.AppendLazyGlyphs(nil, "Office e\u0301 العربية", face, &op)
		width := trackingOffsets(glyphs, .15*b.scale, nil) / b.scale
		x, _ := textOrigin(fluidui.Rect{X: 12.35, Y: 40.35, W: 180, H: 24}, width, metrics.HAscent, metrics.HDescent, b.scale, false)
		if direction == fluidui.RightToLeft {
			x += 180 - width
		}
		trackingOffsets(glyphs, .15*b.scale, func(i int, offset float64) {
			g := glyphs[i]
			if g.ImageBounds.Empty() {
				return
			}
			img, position := b.text.glyphImage(g, x*b.scale+offset)
			if img == nil {
				t.Fatal("missing original glyph image")
			}
			cached := b.cacheGlyph(img)
			box := image.Rect(int(cached.source.X), int(cached.source.Y), int(cached.source.X+cached.source.W), int(cached.source.Y+cached.source.H))
			original := textImagePixels(img)
			copied := textImagePixels(cached.page.SubImage(box).(*gpu.Image))
			if !bytes.Equal(original, copied) {
				t.Fatalf("source atlas copy changed glyph%d", g.GID)
			}
			result = append(result, italicMaskProof{g.GID, position, cached.source, original})
		})
	})
	return result
}

func TestItalicAtlasIndependentSourceMasks(t *testing.T) {
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
			for _, direction := range []fluidui.Direction{fluidui.LeftToRight, fluidui.RightToLeft} {
				t.Run(fmt.Sprintf("%gx/dark=%t/%s", scale, theme.Dark, direction), func(t *testing.T) {
					a, b := inkBackend(t, scale), inkBackend(t, scale)
					a.Text(fluidui.Rect{W: 300, H: 30}, "zzz yyy", 14, 500, theme.Foreground, false, 0)
					b.Text(fluidui.Rect{W: 300, H: 30}, "WWW MMM", 14, 500, theme.Foreground, false, 0)
					b.text.hinted = &hintedFonts{faces: make(map[*text.GoTextFace]fontKey), glyphs: make(map[hintedKey]hintedGlyph)}
					drawOutlineClipFrame(a, theme, direction, "italic", 180, 80)
					drawOutlineClipFrame(b, theme, direction, "italic", 180, 80)
					left, right := independentItalicMasks(t, a, direction), independentItalicMasks(t, b, direction)
					if len(left) != len(right) {
						t.Fatal("glyph counts differ")
					}
					moved := 0
					for i, g := range left {
						r := right[i]
						if g.gid != r.gid || g.position != r.position || !bytes.Equal(g.pixels, r.pixels) {
							t.Fatalf("glyph%d shaping/position/source mask differs", i)
						}
						if g.source != r.source {
							moved++
						}
					}
					if moved == 0 {
						t.Fatal("control did not move any atlas source rectangles")
					}
					t.Logf("%d exact original/copied masks and positions; %d relocated sources", len(left), moved)
				})
			}
		}
	}
}

func TestTextureAtlasTranslationInvariant(t *testing.T) {
	mask := image.NewRGBA(image.Rect(0, 0, 16, 20))
	for y := range 20 {
		for x := range 16 {
			a := 90 + (x*31+y*53)%166
			mask.SetRGBA(x, y, color.RGBA{uint8((x*17 + y*7) % (a + 1)), uint8((x*5 + y*19) % (a + 1)), uint8((x*23 + y*11) % (a + 1)), uint8(a)})
		}
	}
	texture := gpu.NewImage(1024, 1024)
	defer texture.Dispose()
	glyph := gpu.NewImageFromImage(mask)
	defer glyph.Dispose()
	regions := []fluidui.Rect{{X: 4, Y: 3, W: 16, H: 20}, {X: 173, Y: 63, W: 16, H: 20}}
	for _, r := range regions {
		op := &gpu.DrawImageOptions{}
		op.GeoM.Translate(r.X, r.Y)
		texture.DrawImage(glyph, op)
	}
	for _, scale := range []float64{1, 2} {
		for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
			for _, subimage := range []bool{false, true} {
				for _, crop := range []bool{false, true} {
					for _, mode := range []string{"copy", "scale", "italic", "rotated", "flipped", "source-flipped"} {
						t.Run(fmt.Sprintf("%gx/dark=%t/subimage=%t/crop=%t/%s", scale, theme.Dark, subimage, crop, mode), func(t *testing.T) {
							b := inkBackend(t, scale)
							tex := texture
							if subimage {
								tex = texture.SubImage(image.Rect(2, 2, 700, 700)).(*gpu.Image)
							}
							var results [][]byte
							for _, source := range regions {
								if crop {
									source.X += .375
									source.Y += .25
									source.W = 15.125
									source.H = 19.125
								}
								box := fluidui.Rect{X: 16 / scale, Y: 48 / scale, W: 16 / scale, H: 20 / scale}
								b.Clear(theme.Background)
								switch mode {
								case "copy":
									b.drawTexture(tex, source, box, theme.Foreground)
								case "scale":
									box.X += .35 / scale
									box.Y += .125 / scale
									box.W = 33.3 / scale
									box.H = 24.5 / scale
									b.drawTexture(tex, source, box, theme.Foreground)
								case "italic":
									b.drawItalicTexture(tex, source, box, theme.Foreground)
								case "rotated", "flipped":
									transform := fluidui.Transform{X: .375 / scale, Y: .125 / scale, Rotation: .23, ScaleX: 1.13, ScaleY: .91, OriginX: .5, OriginY: .5}
									if mode == "flipped" {
										transform.ScaleX = -1.13
									}
									b.drawTextureTransformed(tex, source, box, theme.Foreground, transform, false)
								case "source-flipped":
									points := rectCorners(source)
									for i := range points {
										points[i][0] = 2*source.X + source.W - points[i][0]
									}
									b.prepare(true, tex)
									b.textureQuad(rectCorners(b.physical(box)), points, [4]float64{}, theme.Foreground)
								}
								results = append(results, textImagePixels(b.Image()))
							}
							assertTextPixels(t, results[0], results[1], b.width)
						})
					}
				}
			}
		}
	}
}

func TestItalicAtlasSameTextureRelocation(t *testing.T) {
	mask := image.NewRGBA(image.Rect(0, 0, 16, 20))
	for y := range 20 {
		for x := range 16 {
			a := uint8((x*31 + y*53) % 256)
			mask.SetRGBA(x, y, color.RGBA{a, a, a, a})
		}
	}
	texture := gpu.NewImage(1024, 1024)
	defer texture.Dispose()
	glyph := gpu.NewImageFromImage(mask)
	defer glyph.Dispose()
	regions := []fluidui.Rect{{X: 4, Y: 3, W: 16, H: 20}, {X: 173, Y: 63, W: 16, H: 20}}
	for _, r := range regions {
		op := &gpu.DrawImageOptions{}
		op.GeoM.Translate(r.X, r.Y)
		texture.DrawImage(glyph, op)
	}
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		t.Run(fmt.Sprintf("dark=%t", theme.Dark), func(t *testing.T) {
			b := inkBackend(t, 1)
			var results [][]byte
			for _, source := range regions {
				b.Clear(theme.Background)
				b.drawItalicTexture(texture, source, fluidui.Rect{X: 16, Y: 48, W: 16, H: 20}, theme.Foreground)
				results = append(results, textImagePixels(b.Image()))
			}
			assertTextPixels(t, results[0], results[1], b.width)
		})
	}
}
