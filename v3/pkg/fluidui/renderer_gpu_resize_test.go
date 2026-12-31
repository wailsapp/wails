package fluidui

import (
	"errors"
	"image"
	"testing"
)

type resizingGPU struct {
	*recordingGPU
	resizes  []image.Point
	failure  error
	children []*resizingGPU
}

func (g *resizingGPU) Resize(width, height int) error {
	g.resizes = append(g.resizes, image.Pt(width, height))
	if g.failure != nil {
		return g.failure
	}
	g.width, g.height = width, height
	return nil
}

func (g *resizingGPU) NewLayer(width, height int) (gpuBackend, error) {
	child := &resizingGPU{recordingGPU: &recordingGPU{width: width, height: height, scale: g.scale}}
	g.children = append(g.children, child)
	return child, nil
}

func TestGPURendererResizePreservesStateAndRetainedLayers(t *testing.T) {
	g := &resizingGPU{recordingGPU: &recordingGPU{width: 600, height: 400, scale: 2}}
	r, err := newGPURenderer(600, 400, 2, NeutralDark(), g)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	layer, err := r.layer("preview", 100, 80)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Resize(700, 500); err != nil {
		t.Fatal(err)
	}
	if r.gpu != g || r.width != 700 || r.height != 500 || r.scale != 2 || !r.Theme.Dark || r.layers["preview"] != layer || layer.width != 100 || g.closed != 0 {
		t.Fatal("resize replaced renderer state or changed an independently sized layer")
	}
	if err := r.Resize(700, 500); err != nil || len(g.resizes) != 1 {
		t.Fatal("unchanged dimensions triggered another backend resize")
	}
	same, err := r.layer("preview", 120, 90)
	if err != nil || same != layer || len(g.children) != 1 || layer.width != 120 || layer.height != 90 || g.children[0].closed != 0 {
		t.Fatal("resizing a retained layer replaced its renderer")
	}
	g.failure = errors.New("resize failed")
	if err := r.Resize(800, 600); !errors.Is(err, g.failure) || r.width != 700 || r.height != 500 {
		t.Fatal("backend failure changed the renderer viewport")
	}
	before := len(g.resizes)
	if err := r.Resize(8192, 8192); err == nil || len(g.resizes) != before {
		t.Fatal("invalid dimensions reached the backend")
	}
	r.Close()
	if g.closed != 1 || g.children[0].closed != 1 {
		t.Fatal("retained resources were not closed exactly once")
	}
	if err := r.Resize(100, 100); err == nil {
		t.Fatal("closed renderer accepted resize")
	}
}

func TestGPURendererResizeRequiresOptionalBackendSupport(t *testing.T) {
	r, _ := newGPURenderer(100, 100, 1, NeutralLight(), &recordingGPU{})
	defer r.Close()
	if err := r.Resize(200, 200); err == nil || r.width != 100 {
		t.Fatal("backend without resize support silently changed its viewport")
	}
	if err := (*Renderer)(nil).Resize(100, 100); err == nil {
		t.Fatal("nil renderer accepted resize")
	}
}
