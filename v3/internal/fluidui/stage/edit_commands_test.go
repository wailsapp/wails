package stage

import (
	"errors"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"sync"
	"testing"
)

type failingEditClipboard struct{}

func (failingEditClipboard) ReadText() (string, error) { return "", errors.New("paste denied") }
func (failingEditClipboard) WriteText(string) error    { return errors.New("copy denied") }

func TestNativeEditQueueRevalidatesBeforeConfirmingComposition(t *testing.T) {
	for _, scenario := range []string{"focus", "registration", "UI", "native focus", "capability"} {
		t.Run(scenario, func(t *testing.T) {
			g, w, n, c := imeGame(t)
			g.wasFocused = true
			n.begin()
			confirmed := 0
			c.confirm = func() { confirmed++ }
			g.publishEditCommands()
			if !g.QueueEditCommand(fluidui.EditSelectAll) {
				t.Fatal("not queued")
			}
			focused := true
			switch scenario {
			case "focus":
				g.UI.Blur()
			case "registration":
				g.UI.Remove(w.ID)
				g.UI.Add(w)
				g.UI.Focus(w.ID)
			case "UI":
				g.UI = fluidui.NewUI()
			case "native focus":
				focused = false
			case "capability":
				w.EditCommands = func() fluidui.EditCommand { return 0 }
			}
			if g.drainEditCommands(focused) || confirmed != 0 {
				t.Fatalf("stale request executed or composition confirmed: %d", confirmed)
			}
		})
	}
}

func TestNativeEditQueueSelectionClipboardFailureAndRace(t *testing.T) {
	g, w, _, c := imeGame(t)
	g.wasFocused = true
	g.UI.Clipboard = failingEditClipboard{}
	confirmed := 0
	c.confirm = func() { confirmed++ }
	g.publishEditCommands()
	if !g.QueueEditCommand(fluidui.EditSelectAll) || !g.drainEditCommands(true) {
		t.Fatal("selection not dispatched")
	}
	if g.UI.SelectedText(w.ID) != w.Text || confirmed != 1 {
		t.Fatal("selection/confirmation lost")
	}
	g.publishEditCommands()
	if !g.QueueEditCommand(fluidui.EditPaste) || !g.drainEditCommands(true) {
		t.Fatal("clipboard failure became fatal")
	}
	if w.Text != "hello world" {
		t.Fatal("failed paste changed text")
	}
	var workers sync.WaitGroup
	for range 4 {
		workers.Go(func() {
			for range 100 {
				g.EditCommandAvailable(fluidui.EditSelectAll)
				g.QueueEditCommand(fluidui.EditSelectAll)
			}
		})
	}
	for range 100 {
		g.publishEditCommands()
		g.drainEditCommands(true)
	}
	workers.Wait()
	g.drainEditCommands(true)
	g.wasFocused = false
	g.publishEditCommands()
	if g.QueueEditCommand(fluidui.EditSelectAll) {
		t.Fatal("unfocused native window advertised command")
	}
}
