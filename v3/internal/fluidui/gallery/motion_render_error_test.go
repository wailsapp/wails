package gallery

import (
	"errors"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"testing"

	. "github.com/wailsapp/wails/v3/pkg/fluidui"
)

type failingSceneGPU struct {
	*recordingGPU
	failure    error
	allocation bool
}

func (g *failingSceneGPU) NewLayer(w, h int) (uihost.Backend[Rect], error) {
	if g.allocation {
		return nil, g.failure
	}
	return g.recordingGPU.NewLayer(w, h)
}

func (g *failingSceneGPU) DrawLayer(uihost.Backend[Rect], Rect, Rect) error { return g.failure }

func TestGPURendererMotionSurfacesSceneFailure(t *testing.T) {
	for _, allocation := range []bool{true, false} {
		failure := errors.New("GPU scene target unavailable")
		backend := &failingSceneGPU{recordingGPU: &recordingGPU{width: 1360, height: 900, scale: 1, opacity: 1}, failure: failure, allocation: allocation}
		r, err := NewGPURenderer(uihost.Key{}, 1360, 900, 1, NeutralDark(), backend)
		if err != nil {
			t.Fatal(err)
		}
		d := motionDemoFixture(t, 1360, 900)
		d.paintScene(r, Rect{W: 600, H: 400}, "helix", false)
		if !errors.Is(d.RenderError(), failure) {
			t.Fatalf("scene failure was hidden: %v", d.RenderError())
		}
		assertOnlyGPUStorage(t, r)
		r.Close()
	}
}
