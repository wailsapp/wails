package main

import (
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// savedNode reads a node as the file has it, which is what the application will run.
func savedNode(t *testing.T, path, id string) *viewdoc.Node {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Windows []struct{ Root *viewdoc.Node } `json:"windows"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	var find func(*viewdoc.Node) *viewdoc.Node
	find = func(n *viewdoc.Node) *viewdoc.Node {
		if n.ID == id {
			return n
		}
		for _, child := range n.Children {
			if found := find(child); found != nil {
				return found
			}
		}
		return nil
	}
	return find(file.Windows[0].Root)
}

func (a *constructorLive) inspectorHas(id string) []fluidui.WidgetInfo {
	a.t.Helper()
	return a.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, id).ID != "" })
}

// settledWidget waits for a scroll to end, as a person sees a field stop before clicking it.
func (a *constructorLive) settledWidget(id string) fluidui.WidgetInfo {
	a.t.Helper()
	return a.widget(a.settled(), id)
}

// scrolledTo scrolls the Inspector until a widget is on screen, as a person would.
func (a *constructorLive) scrolledTo(id string) fluidui.WidgetInfo {
	a.t.Helper()
	for range 30 {
		state := a.inspect()
		w, panel := findConstructorWidget(state, id), findConstructorWidget(state, "inspector:title")
		inspector := findConstructorWidget(state, "workspace::content:inspector").Bounds
		if w.ID != "" && w.Bounds.Y+w.Bounds.H < inspector.Y+inspector.H-12 && w.Bounds.Y > 60 {
			return a.settledWidget(id)
		}
		a.input(automation.InputEvent{Type: "move", X: panel.Bounds.X + 40, Y: 500}, automation.InputEvent{Type: "scroll", X: panel.Bounds.X + 40, Y: 500, DeltaY: 200})
		time.Sleep(60 * time.Millisecond)
	}
	a.t.Fatalf("%s never came on screen", id)
	return fluidui.WidgetInfo{}
}

// TestLiveFillAndMotion uses the Inspector's sections as a person does, and reads what
// reached the file.
func TestLiveFillAndMotion(t *testing.T) {
	path := reorderProject(t)
	app := launchProject(t, path)
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design-hit:g").ID != "" })

	// A control has its colour and nothing else to choose.
	app.click(app.widget(state, "design-hit:small"))
	app.click(app.widget(app.inspectorHas("inspector:tab:Style"), "inspector:tab:Style"))
	state = app.inspectorHas("inspector:fill:label")
	if findConstructorWidget(state, "inspector:fill:tab:Gradient").ID != "" {
		t.Fatal("a button was offered a gradient")
	}

	// A container has all three.
	app.click(app.widget(state, "design-hit:g"))
	state = app.inspectorHas("inspector:fill:tab:Gradient")
	app.click(app.widget(state, "inspector:fill:tab:Gradient"))
	state = app.inspectorHas("inspector:fill:gradient:add")
	app.click(app.widget(state, "inspector:fill:gradient:add"))
	state = app.inspectorHas("inspector:fill:gradient:preview")
	app.screenshot("fill-gradient.png")
	app.typeInto(app.scrolledTo("inspector:fill:gradient:direction"), "135deg")
	app.key("enter")
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "inspector:fill:gradient:direction").Text == "135deg"
	})
	app.click(app.scrolledTo("inspector:fill:gradient:add-stop"))
	state = app.inspectorHas("inspector:fill:stop:2:remove")
	if findConstructorWidget(state, "inspector:fill:stop:2:remove").Disabled {
		t.Fatal("a third stop cannot be removed")
	}
	time.Sleep(200 * time.Millisecond)
	app.screenshot("fill-gradient-stops.png")
	// Each stop is a colour, how far along it is and a way to remove it, side by side.
	state = app.inspect()
	swatch := findConstructorWidget(state, "inspector:fill:stop:0:swatch").Bounds
	hex := findConstructorWidget(state, "inspector:fill:stop:0:hex").Bounds
	position := findConstructorWidget(state, "inspector:fill:stop:0:position").Bounds
	remove := findConstructorWidget(state, "inspector:fill:stop:0:remove").Bounds
	if swatch.X+swatch.W > hex.X || hex.X+hex.W > position.X || position.X+position.W > remove.X {
		t.Fatalf("a stop's controls overlap: %+v %+v %+v %+v", swatch, hex, position, remove)
	}

	// Motion, whose values reach the file, and Play only when there is something to play.
	app.click(app.widget(app.inspectorHas("inspector:tab:Motion"), "inspector:tab:Motion"))
	state = app.inspectorHas("inspector:motion:hover")
	if play := findConstructorWidget(state, "inspector:motion:replay"); play.ID == "" || !play.Disabled {
		t.Fatalf("Play with nothing to play: %+v", play)
	}
	app.typeInto(app.scrolledTo("inspector:motion:hover"), "1.1")
	app.key("enter")
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "inspector:motion:hover::input").Text == "1.1"
	})
	app.screenshot("motion.png")
	app.click(app.widget(app.inspect(), "editor:save"))
	var node *viewdoc.Node
	for range 50 {
		if node = savedNode(t, path, "g"); strings.Contains(node.Style["background"], "linear-gradient(135deg") {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !strings.Contains(node.Style["background"], "linear-gradient(135deg") {
		t.Fatalf("the file has %q", node.Style["background"])
	}
	motion, err := node.Motion()
	if err != nil || motion == nil || motion.Hover["scale"] != 1.1 {
		t.Fatalf("the file has %+v, %v", motion, err)
	}
}

func writeLeaf(t *testing.T, path string) {
	t.Helper()
	leaf := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for y := range 32 {
		for x := range 32 {
			leaf.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 8), G: 200, B: uint8(y * 8), A: 255})
		}
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, leaf); err != nil {
		t.Fatal(err)
	}
}

// differs says how many sampled pixels of a rectangle differ between two pictures.
func differs(t *testing.T, one, two string, b fluidui.Rect, width float64) int {
	t.Helper()
	read := func(path string) image.Image {
		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		picture, err := png.Decode(file)
		if err != nil {
			t.Fatal(err)
		}
		return picture
	}
	first, second := read(one), read(two)
	scale := float64(first.Bounds().Dx()) / width
	count := 0
	for y := b.Y; y < b.Y+b.H; y += 4 {
		for x := b.X; x < b.X+b.W; x += 4 {
			if first.At(int(x*scale), int(y*scale)) != second.At(int(x*scale), int(y*scale)) {
				count++
			}
		}
	}
	return count
}

// TestLiveImageAndReplay is the Image tab with a file that is missing and then found,
// the Motion lists chosen from, and Replay actually playing. The native file dialog is
// proved on a lab desktop: a test here must not open one on someone's screen.
func TestLiveImageAndReplay(t *testing.T) {
	path := reorderProject(t)
	writeLeaf(t, filepath.Join(filepath.Dir(path), "leaf.png"))
	app := launchProject(t, path)
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design-hit:g").ID != "" })
	app.click(app.widget(state, "design-hit:g"))
	app.click(app.widget(app.inspectorHas("inspector:tab:Style"), "inspector:tab:Style"))
	app.click(app.widget(app.inspectorHas("inspector:fill:tab:Image"), "inspector:fill:tab:Image"))
	state = app.inspectorHas("inspector:fill:image")

	issue := func(s []fluidui.WidgetInfo) string {
		for _, w := range s {
			if strings.HasPrefix(w.ID, "inspector:fill:issue:") {
				return w.Text
			}
		}
		return ""
	}
	app.typeInto(app.widget(state, "inspector:fill:image"), "nothere.png")
	app.key("enter")
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return issue(s) != "" })
	if !strings.Contains(issue(state), "nothere.png") {
		t.Fatalf("the message is %q", issue(state))
	}
	app.screenshot("fill-missing.png")

	app.typeInto(app.widget(state, "inspector:fill:image"), "leaf.png")
	app.key("enter")
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "inspector:fill:image").Text == "leaf.png" && issue(s) == ""
	})
	app.scrolledTo("style:background-size")
	app.chooseLast("style:background-size")
	time.Sleep(200 * time.Millisecond)
	app.screenshot("fill-image.png")

	// The lists, from the catalogue.
	app.click(app.widget(app.inspectorHas("inspector:tab:Motion"), "inspector:tab:Motion"))
	app.scrolledTo("inspector:motion:enter")
	app.chooseLast("inspector:motion:enter")
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "inspector:motion:enter").Text != ""
	})
	preset := findConstructorWidget(state, "inspector:motion:enter").Text
	t.Logf("chose %q", preset)
	app.scrolledTo("inspector:motion:ease")
	app.chooseLast("inspector:motion:ease")
	app.typeInto(app.scrolledTo("inspector:motion:duration"), "2")
	app.key("enter")
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "inspector:motion:duration::input").Text == "2"
	})
	app.click(app.widget(app.inspect(), "editor:save"))
	var motion *viewdoc.NodeMotion
	for range 50 {
		var err error
		if motion, err = savedNode(t, path, "g").Motion(); err != nil {
			t.Fatal(err)
		}
		if motion != nil && motion.Transition != nil && motion.Transition.Duration == 2 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if motion == nil || motion.Enter.Preset != preset || motion.Transition == nil || motion.Transition.Ease == "" {
		t.Fatalf("the file has %+v, chose %q", motion, preset)
	}
	if style := savedNode(t, path, "g").Style; style["background-size"] != "100% 100%" || !strings.Contains(style["background"], "url(leaf.png)") {
		t.Fatalf("the file has %v", style)
	}

	// Play: the design moves, and comes to rest where it was.
	app.click(app.widget(app.inspect(), "editor:preview"))
	app.scrolledTo("inspector:motion:replay")
	time.Sleep(2600 * time.Millisecond) // past the entrance Preview plays
	app.screenshot("replay-rest.png")
	state = app.inspect()
	box, window := app.widget(state, "design:g").Bounds, app.widget(state, "editor:chrome").Bounds.W
	app.click(app.widget(app.inspect(), "inspector:motion:replay"))
	time.Sleep(400 * time.Millisecond)
	app.screenshot("replay-moving.png")
	time.Sleep(2600 * time.Millisecond)
	app.screenshot("replay-after.png")
	moved := differs(t, filepath.Join(app.directory, "replay-rest.png"), filepath.Join(app.directory, "replay-moving.png"), box, window)
	after := differs(t, filepath.Join(app.directory, "replay-rest.png"), filepath.Join(app.directory, "replay-after.png"), box, window)
	t.Logf("preset %s: %d samples differ moving, %d after", preset, moved, after)
	reduced, err := stage.SystemReducedMotion()
	reduced = reduced && err == nil
	if moved == 0 && !reduced {
		t.Fatal("Play played nothing")
	}
	if moved != 0 && reduced {
		t.Fatalf("Play moved with reduced motion on: %d differ", moved)
	}
	if after != 0 {
		t.Fatalf("it did not come to rest where it was: %d differ", after)
	}
}
