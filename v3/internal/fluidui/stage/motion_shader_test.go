package stage

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"math"
	"os"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Embedding only GPUBackend deliberately hides the optional procedural method.
// The reference still rasterizes on the same GPU; only geometry comes from Go.
type cpuMotionGeometry struct{ uihost.Backend[fluidui.Rect] }

type observedMotionBackend struct {
	*gpudraw.Backend
	calls int
}

func (b *observedMotionBackend) DrawMotionParticles(bounds fluidui.Rect, field fluidui.MotionField, samples []fluidui.MotionSample, order []uint32) bool {
	b.calls++
	return b.Backend.DrawMotionParticles(bounds, field, samples, order)
}

func TestMotionVertexShaderMatchesCPUPrimitiveRendering(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for native shader comparison")
	}
	cases := []struct {
		name          string
		width, height int
		scale         float64
		field         fluidui.MotionField
	}{
		{"start", 384, 256, 1, fluidui.MotionField{Count: 12000, Trails: true}},
		{"loop-end", 384, 256, 2, fluidui.MotionField{Time: 19.999, Count: 12000, Trails: true}},
		{"loop-start", 384, 256, 2, fluidui.MotionField{Time: 20, Count: 12000, Trails: true}},
		{"reverse-time", 320, 200, 1, fluidui.MotionField{Time: -.1, Count: 1800, Trails: true}},
		{"dense-extreme", 512, 288, 2, fluidui.MotionField{Time: 7.75, Count: 16384, Spread: 1.8, Twist: 3, Rotation: 2.8, Tilt: 1.1, Trails: true}},
		{"sparse-extreme", 220, 340, 2, fluidui.MotionField{Time: 14, Count: 64, Spread: .3, Twist: .2, Rotation: -2.2, Tilt: -math.Pi / 2, Trails: true}},
		{"no-trails", 440, 280, 1, fluidui.MotionField{Time: 3.1, Count: 12000, Rotation: .8, Tilt: -.4}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			field := tc.field
			field.Shape, field.Grid = "wails", true
			var images [2][]byte
			for mode := range images {
				width, height := int(float64(tc.width)*tc.scale), int(float64(tc.height)*tc.scale)
				backend, err := gpudraw.New(width, height, tc.scale, "../assets/Inter.ttf")
				if err != nil {
					t.Fatal(err)
				}
				probe := &observedMotionBackend{Backend: backend}
				var gpu uihost.Backend[fluidui.Rect] = probe
				if mode == 0 {
					gpu = cpuMotionGeometry{gpu}
				}
				r, err := fluidui.NewGPURenderer(uihost.Key{}, width, height, tc.scale, fluidui.NeutralDark(), gpu)
				if err != nil {
					backend.Close()
					t.Fatal(err)
				}
				r.Clear()
				bounds := fluidui.Rect{X: 9, Y: 7, W: float64(tc.width) - 23, H: float64(tc.height) - 19}
				backend.Clip(bounds.Inset(3), 13, func() { r.MotionField(bounds, field) })
				if mode == 1 && probe.calls == 0 {
					t.Fatal("comparison did not exercise the procedural vertex shader")
				}
				images[mode] = make([]byte, width*height*4)
				backend.Image().ReadPixels(images[mode])
				if images[mode][3] != 255 {
					t.Fatal("GPU readback failed to return the opaque reference background")
				}
				r.Close()
			}
			different, maximum, total := 0, 0, 0
			for i := 0; i < len(images[0]); i += 4 {
				changed := false
				for channel := 0; channel < 4; channel++ {
					delta := int(images[0][i+channel]) - int(images[1][i+channel])
					if delta < 0 {
						delta = -delta
					}
					changed = changed || delta != 0
					maximum, total = max(maximum, delta), total+delta
				}
				if changed {
					different++
				}
			}
			fraction, mean := float64(different)/float64(len(images[0])/4), float64(total)/float64(len(images[0]))
			t.Logf("changed=%.6f%% max-channel=%d mean-channel=%.8f", fraction*100, maximum, mean)
			// Float32 shader math may round antialias coverage one byte differently: about
			// 0.1% of the pixels at most elsewhere, up to 0.11% on Mesa llvmpipe. A displaced or
			// missing primitive changes whole percents, and a channel by far more than 2.
			if fraction > .002 || maximum > 2 {
				t.Fatalf("procedural rendering differs from CPU geometry: %.3f%%, mean %.5f", fraction*100, mean)
			}
		})
	}
}
