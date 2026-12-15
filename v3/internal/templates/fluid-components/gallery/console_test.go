package gallery

import (
	"io"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type consoleResizeTerminal struct{ sizes [][2]int }

func (*consoleResizeTerminal) Read([]byte) (int, error)    { return 0, io.EOF }
func (*consoleResizeTerminal) Write(p []byte) (int, error) { return len(p), nil }
func (*consoleResizeTerminal) Close() error                { return nil }
func (t *consoleResizeTerminal) Resize(columns, rows int) error {
	t.sizes = append(t.sizes, [2]int{columns, rows})
	return nil
}

func TestConsoleResizeKeepsHiddenShellCurrentWithoutInvalidatingGallery(t *testing.T) {
	d := &Demo{UI: fluidui.NewUI()}
	if err := d.addConsole(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	terminal := &consoleResizeTerminal{}
	c := d.console
	c.shell = &shellSession{pty: terminal}
	for _, state := range []struct {
		name       string
		width      float64
		open       bool
		progress   float64
		invalidate bool
	}{
		{"hidden", 1000, false, 0, false},
		{"hidden-resized", 900, false, 0, false},
		{"open", 800, true, 1, true},
		{"closing", 700, false, .5, true},
		{"hidden-again", 1100, false, 0, false},
	} {
		t.Run(state.name, func(t *testing.T) {
			c.open, c.progress = state.open, state.progress
			if err := d.UI.Layout(fluidui.Rect{W: state.width, H: 800}); err != nil {
				t.Fatal(err)
			}
			before := len(terminal.sizes)
			if changed := d.Tick(); changed != state.invalidate {
				t.Fatalf("resize invalidates gallery=%v, want %v", changed, state.invalidate)
			}
			if len(terminal.sizes) != before+1 || terminal.sizes[before] != [2]int{c.columns, c.rows} {
				t.Fatalf("shell did not receive current terminal geometry: %v", terminal.sizes)
			}
			if width := c.terminal.Root().ContentWidth; width != float64(c.columns)*fluidui.TerminalCellWidth(14)+16 {
				t.Fatalf("terminal retained stale content width: %g", width)
			}
			if d.Tick() || len(terminal.sizes) != before+1 {
				t.Fatal("unchanged console geometry requested another update")
			}
		})
	}
}

// A renderer that does not apply the slide, as the CPU one wails3 shot uses does not,
// must still not show the closed console: its terminal's cursor once showed as a blue
// line at the top left of the gallery.
func TestClosedConsoleDrawsNothingWithoutItsSlide(t *testing.T) {
	d := &Demo{UI: fluidui.NewUI()}
	if err := d.addConsole(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	viewport := fluidui.Rect{W: 390, H: 800}
	d.UI.Viewport = viewport
	if err := d.UI.Layout(viewport); err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewRenderer(390, 800, 1, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	cursor := colorNRGBA(128, 174, 255, 255) // the console terminal's cursor
	count := func() (n int) {
		r.Clear()
		d.UI.DrawViewport(r, viewport)
		img := r.Image()
		for y := 0; y < 120; y++ {
			for x := 0; x < 120; x++ {
				if c := img.RGBAAt(x, y); c.R == cursor.R && c.G == cursor.G && c.B == cursor.B && c.A > 0 {
					n++
				}
			}
		}
		return n
	}
	if n := count(); n != 0 {
		t.Fatalf("closed console drew %d cursor pixels", n)
	}
	d.console.progress = 1
	d.console.applyTransform()
	if o := d.console.root.Opacity; o != nil && *o < 1 {
		t.Fatalf("open console is hidden: opacity %g", *o)
	}
}
