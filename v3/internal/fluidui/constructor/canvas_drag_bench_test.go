package constructor

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// BenchmarkCanvasDragFrame is one frame of a drag on the canvas at 1440x900, with
// the real text measurer: the pointer moves, the editor ticks and the interface is
// laid out, as the window does each refresh while a control is dragged.
func BenchmarkCanvasDragFrame(b *testing.B) {
	d, err := NewDocument(viewdoc.NewProject())
	if err != nil {
		b.Fatal(err)
	}
	e, err := NewEditor(d, fluidui.NeutralLight())
	if err != nil {
		b.Fatal(err)
	}
	r, err := testrender.New(1440, 900, 1, fluidui.NeutralLight())
	if err != nil {
		b.Fatal(err)
	}
	e.UI.SetRendererMeasurer(r)
	bounds := fluidui.Rect{W: 1440, H: 900}
	if err := e.Layout(bounds); err != nil {
		b.Fatal(err)
	}
	e.Tick()
	if err := e.UI.Layout(e.bounds); err != nil {
		b.Fatal(err)
	}
	hit, ok := e.UI.Bounds("design-hit:heading")
	if !ok {
		b.Fatal("no heading on the canvas")
	}
	x, y := hit.X+hit.W/2, hit.Y+hit.H/2
	e.UI.PointerDown(x, y)
	e.UI.PointerMove(x+6, y)
	e.Tick()
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		step := float64(i%40) * 3
		if (i/40)%2 == 1 {
			step = 120 - step
		}
		e.UI.PointerMove(x+6+step, y+step/2)
		e.Tick()
		if err := e.UI.Layout(e.bounds); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	e.UI.PointerUp(x, y)
}
