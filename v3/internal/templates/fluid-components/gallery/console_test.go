package gallery

import (
	"io"
	"testing"
	"time"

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

func TestConsoleSleepsAndWakesForShellOutput(t *testing.T) {
	d := &Demo{UI: fluidui.NewUI()}
	if err := d.addConsole(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	c := d.console
	if d.NextUpdate() >= 0 {
		t.Fatal("closed console polls")
	}
	c.shell = &shellSession{pty: &consoleResizeTerminal{}}
	woke := false
	d.SetConsoleWake(func() { woke = d.NextUpdate() == 0 })
	writer := outputWriter{output: c.output, wake: c.wake, done: c.done}
	for _, target := range []float64{1, 0} {
		d.ToggleConsole()
		if d.NextUpdate() != 0 {
			t.Fatalf("slide toward %v did not request an update", target)
		}
		c.started = time.Now().Add(-consoleSlideDuration)
		if !d.Tick() || c.progress != target || d.NextUpdate() >= 0 {
			t.Fatalf("slide toward %v did not settle", target)
		}
		woke = false
		if _, err := writer.Write([]byte("ready\r\n")); err != nil {
			t.Fatal(err)
		}
		if !woke || !d.Tick() || d.NextUpdate() >= 0 {
			t.Fatalf("output must wake, drain and settle with console open=%v", c.open)
		}
	}
	for len(c.output) < cap(c.output) {
		c.output <- []byte("queued")
	}
	d.Close()
	if _, err := writer.Write([]byte("late")); err != io.ErrClosedPipe {
		t.Fatalf("closed writer: %v", err)
	}
	<-c.output
	if _, err := writer.Write([]byte("late")); err != io.ErrClosedPipe {
		t.Fatalf("closed writer with queue capacity: %v", err)
	}
}
