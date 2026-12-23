//go:build gpu_pixels

package gpudraw

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gputarget"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type mixedShaderCommand struct {
	vertices [4]gpu.Vertex
	texture  bool
}
type mixedShaderFixture struct {
	name                    string
	imageOrigin, cropOffset image.Point
	size                    int
	unmanaged, shapes       bool
}
type mixedShaderPrograms struct{ shape, texture, mixed *gpu.Shader }
type mixedShaderScene struct {
	width, height       int
	targetMin, capacity image.Point
	scale               float64
	origin              image.Point
	clips               []clip
	background          color.Color
	texture             *gpu.Image
	commands            []mixedShaderCommand
}

// Keep the old shader programs as the reference. The candidate submits the same
// overlapping primitives in one batch; no pixel tolerance or readback oracle
// depends on the candidate's shape/texture dispatch.
func TestMixedShaderMatchesLegacyPixels(t *testing.T) {
	programs := mixedShaderTestPrograms(t)
	fixtures := []mixedShaderFixture{
		{name: "glyph-page", cropOffset: image.Pt(944, 912), size: 1024, unmanaged: true, shapes: true},
		{name: "managed-zero", size: 64},
		{name: "managed-offset", imageOrigin: image.Pt(70, 80), size: 64},
		{name: "managed-negative", imageOrigin: image.Pt(-35, -15), size: 64},
	}
	for _, scale := range []float64{1, 2} {
		for _, fixture := range fixtures {
			texture := mixedShaderTestTexture(fixture)
			for _, dark := range []bool{false, true} {
				for _, clipping := range []string{"none", "rounded", "outside", "projected"} {
					t.Run(fmt.Sprintf("%gx/%s/dark=%t/%s", scale, fixture.name, dark, clipping), func(t *testing.T) {
						scene := newMixedShaderScene(scale, dark, clipping, fixture, texture)
						want, got := scene.pixels(programs, false), scene.pixels(programs, true)
						assertMixedShaderPixels(t, got, want, scene.width)
					})
				}
			}
			texture.Dispose()
		}
	}
}

func mixedShaderTestPrograms(t *testing.T) mixedShaderPrograms {
	t.Helper()
	compile := func(source string) *gpu.Shader {
		t.Helper()
		shader, err := gpu.NewShader([]byte(source))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(shader.Dispose)
		return shader
	}
	return mixedShaderPrograms{compile(shapeShader), compile(textureShader), compile(mixedTextureShader)}
}

func mixedShaderTestTexture(fixture mixedShaderFixture) *gpu.Image {
	crop := fixture.imageOrigin.Add(fixture.cropOffset)
	bitmap := image.NewRGBA(image.Rectangle{Min: fixture.imageOrigin, Max: fixture.imageOrigin.Add(image.Pt(fixture.size, fixture.size))})
	for y := range 64 {
		for x := range 64 {
			a := uint8((x*31 + y*53) % 256)
			bitmap.SetRGBA(crop.X+x, crop.Y+y, color.RGBA{a, a / 3, a / 2, a})
		}
	}
	return gpu.NewImageFromImageWithOptions(bitmap, &gpu.NewImageFromImageOptions{PreserveBounds: true, Unmanaged: fixture.unmanaged})
}

func newMixedShaderScene(scale float64, dark bool, clipping string, fixture mixedShaderFixture, texture *gpu.Image) mixedShaderScene {
	scene := mixedShaderScene{width: int(128 * scale), height: int(96 * scale), targetMin: image.Pt(8, 8), scale: scale, background: fluidui.NeutralLight().Background, texture: texture}
	if dark {
		scene.background = fluidui.NeutralDark().Background
	}
	scene.origin, scene.clips = mixedShaderTestClips(clipping, scale)
	commands := mixedShaderCommands(scale, fixture.imageOrigin.Add(fixture.cropOffset))
	for _, command := range commands {
		if fixture.shapes || command.texture {
			scene.commands = append(scene.commands, command)
		}
	}
	return scene
}

func mixedShaderTestClips(clipping string, scale float64) (image.Point, []clip) {
	inside := clip{box: fluidui.Rect{X: 13 * scale, Y: 10 * scale, W: 95 * scale, H: 69 * scale}, radius: 7 * scale}
	switch clipping {
	case "rounded":
		return image.Point{}, []clip{inside}
	case "outside":
		return image.Point{}, []clip{inside, {box: fluidui.Rect{X: 47 * scale, Y: 31 * scale, W: 19 * scale, H: 23 * scale}, radius: 3 * scale, outside: true}}
	case "projected":
		inside.projectiveInverse = fluidui.ProjectiveMatrix{1, .08, -2, -.05, 1, 3, .0005, .0002, 1}
		return image.Pt(3, 5), []clip{inside}
	default:
		return image.Point{}, nil
	}
}

func (command mixedShaderCommand) placed(origin image.Point, combined bool) [4]gpu.Vertex {
	quad := command.vertices
	for i := range quad {
		quad[i].DstX -= float32(origin.X)
		quad[i].DstY -= float32(origin.Y)
		if combined && command.texture {
			quad[i].Custom0 = -1 - quad[i].Custom0
		}
	}
	return quad
}

func (scene mixedShaderScene) pixels(programs mixedShaderPrograms, combined bool) []byte {
	size := scene.capacity
	if size == (image.Point{}) {
		size = image.Pt(scene.width+scene.targetMin.X, scene.height+scene.targetMin.Y)
	}
	backing := gpu.NewImageWithOptions(image.Rectangle{Max: size}, &gpu.NewImageOptions{Unmanaged: true})
	defer backing.Dispose()
	// Exercise imageDstOrigin as well as a composition's local origin.
	target := backing.SubImage(image.Rectangle{Min: scene.targetMin, Max: scene.targetMin.Add(image.Pt(scene.width, scene.height))}).(*gpu.Image)
	target.Fill(scene.background)
	backend := &Backend{destination: target, scale: scene.scale, clips: scene.clips, origin: scene.origin}
	uniforms := backend.clipUniforms()
	var vertices []gpu.Vertex
	var indices []uint32
	for _, command := range scene.commands {
		quad := command.placed(scene.origin, combined)
		base := uint32(len(vertices))
		vertices = append(vertices, quad[:]...)
		indices = append(indices, base, base+1, base+2, base+1, base+3, base+2)
		if !combined {
			scene.drawLegacy(target, programs, uniforms, quad, command.texture)
			vertices, indices = vertices[:0], indices[:0]
		}
	}
	if combined {
		op := &gpu.DrawTrianglesShaderOptions{Uniforms: uniforms}
		op.Images[0] = scene.texture
		target.DrawTrianglesShader32(vertices, indices, programs.mixed, op)
	}
	return textImagePixels(target)
}

func (scene mixedShaderScene) drawLegacy(target *gpu.Image, programs mixedShaderPrograms, uniforms map[string]any, quad [4]gpu.Vertex, textured bool) {
	program := programs.shape
	op := &gpu.DrawTrianglesShaderOptions{Uniforms: uniforms}
	if textured {
		program, op.Images[0] = programs.texture, scene.texture
	}
	target.DrawTrianglesShader32(quad[:], []uint32{0, 1, 2, 1, 3, 2}, program, op)
}

func assertMixedShaderPixels(t *testing.T, got, want []byte, width int) {
	t.Helper()
	if bytes.Equal(got, want) {
		return
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("legacy/mixed differ at (%d,%d), channel %d: %d != %d", i/4%width, i/4/width, i%4, got[i], want[i])
		}
	}
}

// These nonbinary radii and coordinates come from a full-gallery pixel
// discrepancy. Use its viewport and backing capacity rather than a tiny target.
func TestMixedShaderGalleryFractionalShapes(t *testing.T) {
	programs := mixedShaderTestPrograms(t)
	texture := gpu.NewImageWithOptions(image.Rect(0, 0, 1024, 1024), &gpu.NewImageOptions{Unmanaged: true})
	defer texture.Dispose()
	scene := mixedShaderScene{width: 960, height: 640, scale: 1, capacity: gputarget.Capacity(960, 640, image.Point{}), background: color.NRGBA{243, 244, 246, 255}, texture: texture, clips: []clip{{box: fluidui.Rect{X: 192, Y: 52, W: 768, H: 560}, radius: 6}}}
	for _, shape := range []struct {
		box    fluidui.Rect
		radius float64
		ink    color.NRGBA
	}{
		{fluidui.Rect{X: 582, Y: 196, W: 161, H: 172}, 12, color.NRGBA{255, 255, 255, 255}},
		{fluidui.Rect{X: 594, Y: 208, W: 32, H: 32}, 9.6, color.NRGBA{242, 216, 221, 255}},
		{fluidui.Rect{X: 601.5294117647059, Y: 215.52941176470588, W: 16.941176470588236, H: 16.941176470588236}, 8.470588235294118, color.NRGBA{184, 60, 82, 255}},
		{fluidui.Rect{X: 607.1764705882352, Y: 221.1764705882353, W: 11.294117647058822, H: 11.294117647058822}, 5.647058823529411, color.NRGBA{242, 216, 221, 255}},
		{fluidui.Rect{X: 538.3633333333333, Y: 343.6, W: 15.98333333333333, H: 12.4}, 2, color.NRGBA{40, 124, 105, 190}},
	} {
		b := &Backend{scale: 1, shared: &resources{}}
		b.Fill(shape.box, shape.radius, shape.ink)
		if len(b.vertices) != 4 {
			t.Fatal("shape did not produce one quad")
		}
		var vertices [4]gpu.Vertex
		copy(vertices[:], b.vertices)
		scene.commands = append(scene.commands, mixedShaderCommand{vertices: vertices})
	}
	want, got := scene.pixels(programs, false), scene.pixels(programs, true)
	assertMixedShaderPixels(t, got, want, scene.width)
}

func mixedShaderCommands(scale float64, sourceOrigin image.Point) []mixedShaderCommand {
	var commands []mixedShaderCommand
	quad := func(destination, source [4][2]float64, custom [4]float64, rgba [4]float32, texture, filtered bool) {
		var vertices [4]gpu.Vertex
		if filtered {
			origin := [2]float64{float64(sourceOrigin.X + 3), float64(sourceOrigin.Y + 2)}
			writeFilteredQuadVerticesGo(&vertices, &destination, &source, &rgba, &origin)
		} else {
			writeQuadVerticesGo(&vertices, &destination, &source, &rgba, &custom)
		}
		commands = append(commands, mixedShaderCommand{vertices: vertices, texture: texture})
	}
	shape := func(box fluidui.Rect, radius, stroke, pad float64, rgba [4]float32) {
		box.X, box.Y, box.W, box.H = box.X*scale, box.Y*scale, box.W*scale, box.H*scale
		halfW, halfH := box.W/2, box.H/2
		quad(rectCorners(box.Inset(-pad*scale)), rectCorners(fluidui.Rect{X: -halfW - pad*scale, Y: -halfH - pad*scale, W: box.W + 2*pad*scale, H: box.H + 2*pad*scale}),
			[4]float64{halfW, halfH, radius * scale, stroke * scale}, rgba, false, false)
	}
	shape(fluidui.Rect{X: 18.25, Y: 16.5, W: 48, H: 35}, 8, 0, 1, [4]float32{.32, .08, .15, .5})
	quad(rectCorners(fluidui.Rect{X: 29 * scale, Y: 22 * scale, W: 20 * scale, H: 18 * scale}), rectCorners(fluidui.Rect{X: float64(sourceOrigin.X + 31), Y: float64(sourceOrigin.Y + 28), W: 20, H: 18}),
		[4]float64{1}, [4]float32{.4, .3, .5, .65}, true, false)
	shape(fluidui.Rect{X: 26.75, Y: 25.125, W: 51, H: 34}, 11, 2.25, 1, [4]float32{.1, .4, .25, .6})
	quad(rectCorners(fluidui.Rect{X: 43.35 * scale, Y: 35.125 * scale, W: 36.3 * scale, H: 28.5 * scale}), rectCorners(fluidui.Rect{X: float64(sourceOrigin.X) + 3.375, Y: float64(sourceOrigin.Y) + 2.25, W: 20.125, H: 18.5}),
		[4]float64{}, [4]float32{.6, .2, .3, .7}, true, true)
	shape(fluidui.Rect{X: 57.5, Y: 42.25, W: 38, H: 22}, 6, -2.75, 15, [4]float32{.16, .1, .25, .35})
	// Polygon coverage and the signed-alpha two-segment union retain their modes.
	quad(rectCorners(fluidui.Rect{X: 70 * scale, Y: 17 * scale, W: 17 * scale, H: 12 * scale}), [4][2]float64{},
		[4]float64{0, 0, -1, 0}, [4]float32{.35, .1, .2, .45}, false, false)
	local := fluidui.Rect{X: -4 * scale, Y: -4 * scale, W: 34 * scale, H: 18 * scale}
	destination := local
	destination.X, destination.Y = destination.X+43*scale, destination.Y+63*scale
	quad(rectCorners(destination), rectCorners(local), [4]float64{18 * scale, 25 * scale, 8 * scale, 2 * scale}, [4]float32{.2, .12, .3, -.45}, false, false)
	return commands
}
