package stage

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestFractionalPresentationClipsTransformedViewport(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for actual presentation pixels")
	}
	previous := gpu.IsScreenFilterEnabled()
	t.Cleanup(func() { gpu.SetScreenFilterEnabled(previous) })
	for _, density := range []float64{1.25, 1.5, 1.75} {
		for _, patterned := range []bool{false, true} {
			g, backing := fractionalPresentationFixture(density, patterned)
			for _, filtering := range []bool{false, true} {
				gpu.SetScreenFilterEnabled(filtering)
				for name, matrix := range fractionalPresentationTransforms(density, patterned) {
					t.Run(fmt.Sprintf("density%g/pattern%t/filter%t/%s", density, patterned, filtering, name), func(t *testing.T) {
						verifyFractionalPresentation(t, g, matrix, patterned, name == "magnify")
					})
				}
			}
			backing.Deallocate()
		}
	}
}

func fractionalPresentationFixture(density float64, patterned bool) (*Stage, *gpu.Image) {
	size := image.Pt(13, 9)
	pixels := image.Pt(int(math.Ceil(float64(size.X)*density)), int(math.Ceil(float64(size.Y)*density)))
	bounds := image.Rectangle{Min: image.Pt(4, 4), Max: pixels.Add(image.Pt(4, 4))}
	source := image.NewRGBA(image.Rectangle{Max: pixels.Add(image.Pt(8, 8))})
	// A constant padded source isolates arbitrary-affine coverage from
	// interpolation precision at texel boundaries. Also exercise subimage UVs.
	draw.Draw(source, source.Bounds(), image.NewUniform(color.RGBA{80, 144, 208, 255}), image.Point{}, draw.Src)
	if patterned {
		// Opaque edge padding avoids unrelated atlas-edge alpha rounding.
		// Sixteen-step channels keep these rational filter samples away from half-byte ties.
		for y := 0; y < source.Bounds().Dy(); y++ {
			for x := 0; x < source.Bounds().Dx(); x++ {
				sx, sy := max(0, min(x-4, pixels.X-1)), max(0, min(y-4, pixels.Y-1))
				source.SetRGBA(x, y, color.RGBA{R: uint8(48 + sx%8*16), G: uint8(72 + sy%8*16), B: 204, A: 255})
			}
		}
	}
	backing := gpu.NewImageFromImage(source)
	g := &Stage{Width: 3, Height: 2,

		Renderer: &fluidui.Renderer{Theme: fluidui.Theme{Background: color.NRGBA{17, 31, 53, 255}}}, frameState: frameState{frameSize: size, frameScale: density, texture: backing.SubImage(bounds).(*gpu.Image)}}
	return g, backing
}

func fractionalPresentationTransforms(density float64, patterned bool) map[string]gpu.GeoM {
	result := make(map[string]gpu.GeoM)
	if patterned {
		// Nearest/linear comparisons use rational affine ratios. Pixelated
		// filtering depends on triangle derivatives: its coverage is checked
		// above, while presentationOptions tests its unchanged selection policy.
		for _, scale := range []float64{.5, .75, 1, 2} {
			var matrix gpu.GeoM
			matrix.Scale(density*scale, density*scale)
			// A 1/32 offset avoids texel and viewport-edge pixel-center ties.
			matrix.Translate(24.03125, 24.03125)
			result[fmt.Sprintf("scale%g", scale)] = matrix
		}
		return result
	}
	for _, tc := range []struct {
		name               string
		x, y, angle, shear float64
	}{
		{"density", density, density, 0, 0},
		{"minify", .65, .8, 0, 0},
		{"magnify", 3.3, 2.7, 0, 0},
		{"rotate", 2.2, 1.7, .37, 0},
		{"shear", 1.9, 2.1, 0, .28},
		{"reflect", -2.4, 1.8, -.19, 0},
	} {
		var matrix gpu.GeoM
		matrix.Scale(tc.x, tc.y)
		matrix.Skew(tc.shear, 0)
		matrix.Rotate(tc.angle)
		// Keep transformed viewport edges away from exact pixel-center ties.
		matrix.Translate(55.123, 30.173)
		result[tc.name] = matrix
	}
	return result
}

func verifyFractionalPresentation(t *testing.T, g *Stage, matrix gpu.GeoM, patterned, requirePartial bool) {
	t.Helper()
	actual, reference := gpu.NewImage(112, 96), gpu.NewImage(112, 96)
	defer actual.Deallocate()
	defer reference.Deallocate()
	g.drawTexture(actual, matrix)
	op := g.presentationOptions(g.texture.Bounds().Dx(), g.texture.Bounds().Dy(), matrix)
	paintFractionalReference(reference, g, op, patterned)
	got, want := make([]byte, 112*96*4), make([]byte, 112*96*4)
	actual.ReadPixels(got)
	reference.ReadPixels(want)
	inverse := op.GeoM
	inverse.Invert()
	width, height := float64(g.frameSize.X)*g.frameScale, float64(g.frameSize.Y)*g.frameScale
	partialPixels := 0
	for y := 0; y < 96; y++ {
		for x := 0; x < 112; x++ {
			sx, sy := inverse.Apply(float64(x)+.5, float64(y)+.5)
			i := 4 * (y*112 + x)
			inside := sx >= 0 && sy >= 0 && sx < width && sy < height
			if !inside {
				copy(want[i:i+4], []byte{17, 31, 53, 255})
			} else if sx >= math.Floor(width) || sy >= math.Floor(height) {
				partialPixels++
			}
			if !bytes.Equal(got[i:i+4], want[i:i+4]) {
				t.Fatalf("pixel(%d,%d) source(%g,%g) inside=%t: got%v want%v", x, y, sx, sy, inside, got[i:i+4], want[i:i+4])
			}
		}
	}
	if requirePartial && partialPixels == 0 {
		t.Fatal("control did not sample the valid fractional source edge")
	}
}

func paintFractionalReference(reference *gpu.Image, g *Stage, op gpu.DrawImageOptions, patterned bool) {
	if patterned {
		// DrawImage snaps transformed corners to a coarse subpixel grid. An
		// unclipped triangle reference preserves the requested affine geometry.
		var full [4]gpu.Vertex
		bounds := g.texture.Bounds()
		for i, p := range [4]image.Point{bounds.Min, {X: bounds.Max.X, Y: bounds.Min.Y}, {X: bounds.Min.X, Y: bounds.Max.Y}, bounds.Max} {
			x, y := op.GeoM.Apply(float64(p.X-bounds.Min.X), float64(p.Y-bounds.Min.Y))
			full[i] = gpu.Vertex{DstX: float32(x), DstY: float32(y), SrcX: float32(p.X), SrcY: float32(p.Y), ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1}
		}
		reference.Fill(g.Renderer.Theme.Background)
		reference.DrawTriangles(full[:], []uint16{0, 1, 2, 1, 2, 3}, g.texture, &gpu.DrawTrianglesOptions{Filter: op.Filter})
	} else {
		reference.Fill(color.RGBA{80, 144, 208, 255})
	}
}
