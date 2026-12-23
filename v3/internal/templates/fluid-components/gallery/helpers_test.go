package gallery

import (
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func studyActivate(t *testing.T, d *Demo, id string) {
	t.Helper()
	if err := d.UI.Focus(id); err != nil {
		t.Fatal(err)
	}
	key := fluidui.KeyEnter
	if studyWidget(t, d, id).Kind == fluidui.RadioKind {
		key = fluidui.KeySpace
	}
	d.UI.KeyDown(key, false)
	d.UI.KeyUp(key, false)
}

func studyWidget(t *testing.T, d *Demo, id string) *fluidui.Widget {
	t.Helper()
	w, ok := d.UI.Lookup(id)
	if !ok {
		t.Fatalf("missing widget %s", id)
	}
	return w
}

type studyTextBackend struct {
	uihost.Backend[fluidui.Rect]
	opacity, textOpacity float64
}

func (*studyTextBackend) Close() {}

func (*studyTextBackend) Measure(text string, size float64, _ int) (float64, float64) {
	return float64(len(text)) * size / 2, size
}

func (b *studyTextBackend) Text(_ fluidui.Rect, _ string, _ float64, _ int, _ color.Color, _ bool, _ float64) {
	b.textOpacity = b.opacity
}

func (b *studyTextBackend) Opacity(value float64, draw func()) {
	previous := b.opacity
	b.opacity *= value
	draw()
	b.opacity = previous
}
