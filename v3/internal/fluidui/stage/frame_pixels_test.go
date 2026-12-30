package stage

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"os"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
)

// Opt-in pixel validation is restricted to Mesa software. Ordinary tests never
// initialize graphics or read hardware pixels. Run this test alone in its process.
func TestRetainedFramePixels(t *testing.T) {
	if os.Getenv("FLUIDUI_TEST_RETAINED_PIXELS") != "1" {
		t.Skip("explicit Mesa pixel validation only")
	}
	for key, want := range map[string]string{
		"LIBGL_ALWAYS_SOFTWARE": "1", "GALLIUM_DRIVER": "llvmpipe", "__GLX_VENDOR_LIBRARY_NAME": "mesa",
		"__EGL_VENDOR_LIBRARY_FILENAMES": "/usr/share/glvnd/egl_vendor.d/50_mesa.json", "EBITENGINE_GRAPHICS_LIBRARY": "opengl",
	} {
		if os.Getenv(key) != want {
			t.Fatalf("software environment required: %s", key)
		}
	}
	gpu.SetWindowSize(200, 150)
	gpu.SetWindowTitle("Bounded retained-frame pixel test (software)")
	gpu.SetRunnableOnUnfocused(true)
	g := &retainedPixelGame{}
	defer g.adapter.Close()
	if err := gpu.RunGameWithOptions(g, &gpu.RunGameOptions{InitUnfocused: true}); err != nil {
		t.Fatal(err)
	}
	if g.frame != 5 {
		t.Fatalf("only %d frames verified", g.frame)
	}
}

type retainedPixelGame struct {
	adapter Stage
	frame   int
	err     error
}

func (g *retainedPixelGame) Layout(int, int) (int, int) { return 200, 150 }
func (g *retainedPixelGame) Update() error {
	if g.err != nil {
		return g.err
	}
	if g.frame == 5 {
		return gpu.Termination
	}
	return nil
}
func (g *retainedPixelGame) Draw(screen *gpu.Image) {
	if g.frame == 5 || g.err != nil {
		return
	}
	var info gpu.DebugInfo
	gpu.ReadDebugInfo(&info)
	if !info.GraphicsDevice.Software || !strings.Contains(strings.ToLower(info.GraphicsDevice.Description), "llvmpipe") {
		g.err = fmt.Errorf("pixel test requires verified llvmpipe, got %+v", info.GraphicsDevice)
		return
	}
	g.err = g.checkFrame()
	g.frame++
	screen.Fill(color.Black)
}

func (g *retainedPixelGame) checkFrame() error {
	sizes := []image.Point{{33, 27}, {50, 40}, {260, 150}, {40, 30}, {40, 30}}
	size := sizes[g.frame]
	backing := gpu.NewImage(size.X+7, size.Y+9)
	source := backing.SubImage(image.Rect(7, 9, size.X+7, size.Y+9)).(*gpu.Image)
	source.Fill(color.NRGBA{R: 70, G: 100, B: 220, A: 180})
	source.SubImage(image.Rect(7, 9, 15, 17)).(*gpu.Image).Fill(color.NRGBA{R: 230, A: 255})
	source.SubImage(image.Rect(18, 20, 25, 28)).(*gpu.Image).Clear()
	if g.frame == 4 {
		source.Clear()
	} // Replacement must erase old opaque pixels.
	expected := make([]byte, size.X*size.Y*4)
	source.ReadPixels(expected)
	g.adapter.Width, g.adapter.Height = size.X, size.Y
	g.adapter.GPUFrame = func() *gpu.Image { return source }
	if err := g.adapter.submitFrame(); err != nil {
		return err
	}
	// Mutate and release the rendering target before executing the retained copy.
	source.Clear()
	backing.Dispose()
	source = nil
	g.adapter.Width, g.adapter.Height = 900, 700
	if err := g.adapter.submitFrame(); err == nil {
		return fmt.Errorf("missing replacement was accepted")
	}
	got := make([]byte, len(expected))
	g.adapter.texture.ReadPixels(got)
	if !bytes.Equal(got, expected) {
		return fmt.Errorf("retained pixels changed on frame %d", g.frame)
	}
	// Present the fallback into a larger viewport: original size and top-left
	// position must survive while the newly exposed area remains background.
	output := gpu.NewImage(size.X+13, size.Y+11)
	defer output.Dispose()
	options := g.adapter.presentationOptions(size.X, size.Y, gpu.GeoM{})
	output.DrawImage(g.adapter.texture, &options)
	pixels := make([]byte, (size.X+13)*(size.Y+11)*4)
	output.ReadPixels(pixels)
	for y := 0; y < size.Y+11; y++ {
		for x := 0; x < size.X+13; x++ {
			var want [4]byte
			if x < size.X && y < size.Y {
				copy(want[:], expected[(y*size.X+x)*4:][:4])
			}
			if !bytes.Equal(pixels[(y*(size.X+13)+x)*4:][:4], want[:]) {
				return fmt.Errorf("fallback moved or stretched at %d,%d", x, y)
			}
		}
	}
	return nil
}
