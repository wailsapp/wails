package constructor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func choosePlatform(e *Editor, platform fluidui.FramePlatform) {
	e.chooseFrame(func(c *frameChoice) { c.Platform = string(platform) })
	e.Tick()
	_ = e.UI.Layout(e.bounds)
}

func TestTheFrameDefaultsToThisComputer(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
	if got := string(e.canvasFrame().Platform); got != hostFrame() {
		t.Fatalf("frame %q on %q", got, hostFrame())
	}
	if e.widgets[frameControl].Choice != hostFrame() {
		t.Fatalf("selector says %q", e.widgets[frameControl].Choice)
	}
}

func TestTheFrameIsNeverClippedWhenFitted(t *testing.T) {
	skipSlow(t)
	for _, platform := range []fluidui.FramePlatform{fluidui.FrameMacOS, fluidui.FrameWindows, fluidui.FrameLinux, fluidui.FrameIOS, fluidui.FrameAndroid} {
		e := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
		choosePlatform(e, platform)
		e.fitCanvas()
		_ = e.UI.Layout(e.bounds)
		view, _ := e.UI.Bounds(canvasScroll)
		page, ok := e.UI.Bounds(e.canvasRoot)
		if !ok {
			t.Fatal("no page")
		}
		outer := e.canvasFrame().Around(page, e.zoom)
		if outer.X < view.X || outer.Y < view.Y || outer.X+outer.W > view.X+view.W || outer.Y+outer.H > view.Y+view.H {
			t.Fatalf("%s: frame %+v clipped by canvas %+v", platform, outer, view)
		}
	}
}

func TestADeviceLaysThePageOutAtItsScreenAndSaysSo(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
	window := e.Document.CurrentWindow()
	before := window.Width
	choosePlatform(e, fluidui.FrameIOS)
	width, height := e.canvasPage()
	top, bottom := e.canvasFrame().ScreenInsets()
	if width != 390 || height != 844-int(top+bottom) {
		t.Fatalf("page %d × %d", width, height)
	}
	page, _ := e.UI.Bounds(e.canvasRoot)
	if got := page.W / e.zoom; got < 389 || got > 391 {
		t.Fatalf("page laid out %v wide", got)
	}
	if window.Width != before {
		t.Fatal("the design took the device's size")
	}
	if label := e.canvasLabel(); !strings.Contains(label, "shown at 390") {
		t.Fatalf("label %q", label)
	}
	e.Document.Select(window.Root.ID, false)
	if e.resizable() != "" {
		t.Fatal("the page has handles while the device sets its size")
	}
	e.chooseFrame(func(c *frameChoice) { c.Device = frameDesigned })
	e.Tick()
	_ = e.UI.Layout(e.bounds)
	if width, _ := e.canvasPage(); width != before {
		t.Fatalf("Design's size shows %d", width)
	}
	if e.resizable() == "" {
		t.Fatal("the page lost its handles at its own size")
	}
}

func TestPreviewKeepsTheFrameAndTheDevice(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
	choosePlatform(e, fluidui.FrameIOS)
	e.Preview = true
	if e.canvasFrame().Platform != fluidui.FrameIOS {
		t.Fatal("Preview dropped the phone the design is shown on")
	}
	if width, _ := e.canvasPage(); width != 390 {
		t.Fatalf("Preview is %v wide, not the phone's 390", width)
	}
	choosePlatform(e, fluidui.FrameMacOS)
	if e.canvasFrame().Platform != fluidui.FrameMacOS {
		t.Fatal("Preview dropped the window's chrome")
	}
	if strings.Contains(e.canvasLabel(), "shown at") {
		t.Fatalf("label %q", e.canvasLabel())
	}
}

func TestTheFrameFollowsTheDesign(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
	window := e.Document.CurrentWindow()
	window.Extra = map[string]json.RawMessage{"frameless": json.RawMessage("true"), "resizable": json.RawMessage("false"), "disableMinimise": json.RawMessage("true")}
	frame := e.canvasFrame()
	if !frame.Frameless || !frame.NoMaximise || !frame.NoMinimise || frame.Title != window.Title {
		t.Fatalf("frame %+v", frame)
	}
	if frame.Dark != e.designTheme().Dark {
		t.Fatal("the frame has the wrong appearance")
	}
}

func TestTheFrameIsKeptPerProjectAndOutOfTheViewFile(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "panels.json")
	first := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
	first.Path = filepath.Join(directory, "one", "views", "a.view.json")
	first.KeepPanelLayout(path)
	choosePlatform(first, fluidui.FrameAndroid)

	data, err := json.Marshal(first.Document.Project)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), string(fluidui.FrameAndroid)) {
		t.Fatal("the frame reached the view file")
	}

	reopened := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
	reopened.Path = first.Path
	reopened.KeepPanelLayout(path)
	if got := reopened.canvasFrame().Platform; got != fluidui.FrameAndroid {
		t.Fatalf("reopened with %q", got)
	}
	reopened.Path = filepath.Join(directory, "two", "views", "a.view.json")
	if got := string(reopened.canvasFrame().Platform); got != hostFrame() {
		t.Fatalf("another project has %q", got)
	}
}

func TestNoFrameIsAChoiceThatLasts(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
	e.chooseFrame(func(c *frameChoice) { c.Platform = frameNoneKey })
	if got := e.canvasFrame(); got.Platform != fluidui.FrameNone {
		t.Fatalf("frame %+v", got)
	}
	if e.frameChosen().Platform != frameNoneKey {
		t.Fatal("None fell back to the default")
	}
}

func TestChromeLeavesTheFileAlone(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
	choosePlatform(e, fluidui.FrameWindows)
	if e.Document.Dirty() {
		t.Fatal("choosing a frame changed the document")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(e.Path), "panels.json")); err == nil {
		t.Fatal("the choice was written beside the view")
	}
}
