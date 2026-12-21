package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image/png"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestLiveConstructor launches the actual native editor and operates only its
// public MCP input device. Set FLUIDUI_CONSTRUCTOR_LIVE to a built binary path.
// FLUIDUI_CONSTRUCTOR_ARTIFACTS optionally retains before/after PNGs and the log.
func TestLiveConstructor(t *testing.T) {
	app := launchConstructor(t)
	initial := app.inspect()
	app.call("start_video", map[string]any{"fps": 12, "max_seconds": 30})
	app.screenshot("before.png")
	app.typeInto(app.widget(initial, "editor:search"), "button")
	filtered := app.waitFor(func(state []fluidui.WidgetInfo) bool {
		w := findConstructorWidget(state, "palette:button")
		return w.ID != "" && w.Bounds.Y < 400
	})
	button := app.widget(filtered, "palette:button")
	page := app.widget(filtered, "design-hit:page")
	app.drag(button.Bounds, page.Bounds.X+12, page.Bounds.Y+page.Bounds.H-16)
	added := app.waitFor(func(state []fluidui.WidgetInfo) bool { return findConstructorWidget(state, "design:button_1").ID != "" })
	if got := app.widget(added, "inspector:type").Text; got != "button · button_1" {
		t.Fatalf("drop did not select new node: %q", got)
	}
	if strings.SplitN(app.widget(added, "design:button_1").Parent, "::", 2)[0] != "design:page" {
		t.Fatal("palette drop did not insert into page")
	}
	// It landed past the end of a scrolling page, and is brought into view.
	added = app.waitFor(func(s []fluidui.WidgetInfo) bool {
		w := findConstructorWidget(s, "design-hit:button_1")
		return !w.Hidden && w.Bounds.H >= 10
	})
	// Reparent by dragging into the card's inset, outside its child controls.
	card := app.widget(added, "design-hit:preferences")
	app.drag(app.widget(added, "design-hit:button_1").Bounds, card.Bounds.X+10, card.Bounds.Y+card.Bounds.H*.5)
	app.waitFor(func(state []fluidui.WidgetInfo) bool {
		return findConstructorWidget(state, "design:button_1").Parent == "design:preferences"
	})
	app.editHeading()
	app.checkPreview()
	app.click(app.widget(app.inspect(), "editor:save"))
	app.waitForSavedProject()
	app.screenshot("after.png")
	app.checkDarkTheme()
	app.saveVideo()
	t.Logf("Native MCP verified palette drag, component reparenting, right-click properties, text editing, preview, and project save; artifacts: %s", app.directory)
}

// liveNamesSize is off for the test of a window nobody gave a size to.
var liveNamesSize = true

// liveLimit bounds a whole session with the editor, and liveCaptureW and H are the
// smallest screenshot that shows a whole window.
var (
	liveLimit                  = 45 * time.Second
	liveCaptureW, liveCaptureH = smallestWidth, smallestHeight
)

type constructorLive struct {
	t                  *testing.T
	ctx                context.Context
	client             *mcp.ClientSession
	directory, project string
	exited             <-chan error
	process            *os.Process
}

// showStage presses one of the navbar's four tabs.
func (a *constructorLive) showStage(name string) {
	a.t.Helper()
	a.click(a.widget(a.inspect(), "editor:stage:"+name))
	a.settled()
}

func launchConstructor(t *testing.T) *constructorLive {
	t.Helper()
	return launchProject(t, filepath.Join(t.TempDir(), "constructor.json"))
}

func launchProject(t *testing.T, project string, flags ...string) *constructorLive {
	t.Helper()
	// Named, because a default window keeps to the screen, which a lab's can be small.
	if liveNamesSize && !slices.ContainsFunc(flags, func(flag string) bool { return strings.HasPrefix(flag, "--width=") }) {
		flags = append([]string{"--width=1440", "--height=900"}, flags...)
	}
	binary := os.Getenv("FLUIDUI_CONSTRUCTOR_LIVE")
	if binary == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_LIVE to an absolute Constructor binary path")
	}
	if !filepath.IsAbs(binary) {
		t.Fatal("FLUIDUI_CONSTRUCTOR_LIVE must be an absolute binary path")
	}
	directory := os.Getenv("FLUIDUI_CONSTRUCTOR_ARTIFACTS")
	if directory == "" {
		directory = t.TempDir()
	}
	if err := os.MkdirAll(directory, 0700); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	listener.Close()
	ctx, cancel := context.WithTimeout(t.Context(), liveLimit)
	t.Cleanup(cancel)
	logFile, err := os.Create(filepath.Join(directory, "constructor.log"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(ctx, binary, append([]string{"--project=" + project, "--mcp=" + address, "--capture-dir=" + directory, "--state=" + t.TempDir(), "--appearance=light"}, flags...)...)
	cmd.Stdout, cmd.Stderr = logFile, logFile
	if err := cmd.Start(); err != nil {
		logFile.Close()
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	t.Cleanup(func() {
		cancel()
		_ = cmd.Process.Kill()
		select {
		case <-exited:
		case <-time.After(time.Second):
		}
		logFile.Close()
		if t.Failed() {
			// A crash says why only here: the folder goes with the test.
			if data, err := os.ReadFile(logFile.Name()); err == nil && len(data) > 0 {
				lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
				t.Logf("Constructor's output ends:\n%s", strings.Join(lines[max(0, len(lines)-60):], "\n"))
				if artifacts := os.Getenv("FLUIDUI_CONSTRUCTOR_ARTIFACTS"); artifacts != "" {
					name := strings.NewReplacer("/", "-", "\\", "-").Replace(t.Name()) + "-constructor.log"
					if os.WriteFile(filepath.Join(artifacts, name), data, 0o644) == nil {
						t.Logf("all of it is in %s", filepath.Join(artifacts, name))
					}
				}
			}
		}
		// Killed, it could not stop what it ran, which then holds the test's folder.
		stopProcess(builtDevApp)
	})
	endpoint := "http://" + address + "/mcp"
	client := connectConstructor(t, ctx, endpoint, exited)
	t.Cleanup(func() { client.Close() })
	return &constructorLive{t: t, ctx: ctx, client: client, directory: directory, project: project, exited: exited, process: cmd.Process}
}

func connectConstructor(t *testing.T, ctx context.Context, endpoint string, exited <-chan error) *mcp.ClientSession {
	t.Helper()
	// GTK waits about 25 s for a desktop portal that cannot start, as in a Linux VM with
	// no desktop session, so Constructor can take that long to answer.
	deadline := time.NewTimer(time.Minute)
	defer deadline.Stop()
	retry := time.NewTicker(100 * time.Millisecond)
	defer retry.Stop()
	for {
		client, err := mcp.NewClient(&mcp.Implementation{Name: "constructor-live-test", Version: "1"}, nil).Connect(ctx, &mcp.StreamableClientTransport{Endpoint: endpoint}, nil)
		if err == nil {
			return client
		}
		select {
		case err := <-exited:
			t.Fatalf("Constructor exited before MCP connection: %v", err)
		case <-deadline.C:
			t.Fatalf("Constructor MCP did not start: %v", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-retry.C:
		}
	}
}

func (a *constructorLive) call(name string, args any) *mcp.CallToolResult {
	a.t.Helper()
	if args == nil {
		args = map[string]any{}
	}
	result, err := a.client.CallTool(a.ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		a.t.Fatalf("%s: %v", name, err)
	}
	if result.IsError {
		raw, _ := json.Marshal(result.Content)
		a.t.Fatalf("%s: %s", name, raw)
	}
	return result
}

func (a *constructorLive) inspect() []fluidui.WidgetInfo {
	a.t.Helper()
	var state struct {
		Widgets []fluidui.WidgetInfo `json:"widgets"`
	}
	raw, err := json.Marshal(a.call("inspect", nil).StructuredContent)
	if err != nil {
		a.t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &state); err != nil {
		a.t.Fatal(err)
	}
	return state.Widgets
}

func findConstructorWidget(state []fluidui.WidgetInfo, id string) fluidui.WidgetInfo {
	for _, w := range state {
		if w.ID == id {
			return w
		}
	}
	return fluidui.WidgetInfo{}
}

func (a *constructorLive) widget(state []fluidui.WidgetInfo, id string) fluidui.WidgetInfo {
	a.t.Helper()
	w := findConstructorWidget(state, id)
	if w.ID == "" {
		a.t.Fatalf("native widget %q is absent", id)
	}
	return w
}

func (a *constructorLive) input(events ...automation.InputEvent) {
	a.t.Helper()
	a.call("input", map[string]any{"events": events})
}

func (a *constructorLive) click(w fluidui.WidgetInfo) {
	a.t.Helper()
	a.input(automation.InputEvent{Type: "click", X: w.Bounds.X + w.Bounds.W/2, Y: w.Bounds.Y + w.Bounds.H/2})
}

// showLibrary chooses what the Library shows, in the drop-down in its header, with the
// keyboard as a person can.
func (a *constructorLive) showLibrary(view string) {
	a.t.Helper()
	a.click(a.widget(a.inspect(), "panel-view:library"))
	a.input(automation.InputEvent{Type: "key", Key: "home"})
	if view == "Layers" {
		a.input(automation.InputEvent{Type: "key", Key: "down"})
	}
	a.input(automation.InputEvent{Type: "key", Key: "enter"})
}

// pickAppearance chooses System, Light or Dark in the Appearance menu, with the keyboard
// as a person can, and does not wait for the look to change.
func (a *constructorLive) pickAppearance(name string) {
	a.t.Helper()
	a.click(a.widget(a.inspect(), "editor:theme"))
	a.input(automation.InputEvent{Type: "key", Key: "home"})
	for range slices.Index([]string{"System", "Light", "Dark"}, name) {
		a.input(automation.InputEvent{Type: "key", Key: "down"})
	}
	a.input(automation.InputEvent{Type: "key", Key: "enter"})
}

// chooseAppearance is pickAppearance, waiting until the window has the look: the menu
// does not say which is chosen, so this reads the colour of the window's own corner.
func (a *constructorLive) chooseAppearance(name string) {
	a.t.Helper()
	a.pickAppearance(name)
	deadline := time.Now().Add(6 * time.Second)
	for a.chromeDark() != (name == "Dark") {
		if time.Now().After(deadline) {
			a.t.Fatalf("the window did not take the %s look", name)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// chromeDark is whether the window's corner, which is the toolbar's, is dark.
func (a *constructorLive) chromeDark() bool {
	a.t.Helper()
	a.screenshot("appearance.png")
	file, err := os.Open(filepath.Join(a.directory, "appearance.png"))
	if err != nil {
		a.t.Fatal(err)
	}
	defer file.Close()
	shot, err := png.Decode(file)
	if err != nil {
		a.t.Fatal(err)
	}
	r, g, b, _ := shot.At(shot.Bounds().Min.X+8, shot.Bounds().Min.Y+8).RGBA()
	return (r+g+b)/3 < 0x8000
}

func (a *constructorLive) typeInto(w fluidui.WidgetInfo, text string) {
	a.t.Helper()
	a.click(w)
	a.input(automation.InputEvent{Type: "key", Key: "a", Control: true}, automation.InputEvent{Type: "text", Text: text})
}

func (a *constructorLive) drag(from fluidui.Rect, x, y float64) {
	a.t.Helper()
	sx, sy := from.X+from.W/2, from.Y+from.H/2
	a.input(automation.InputEvent{Type: "move", X: sx, Y: sy}, automation.InputEvent{Type: "down", X: sx, Y: sy}, automation.InputEvent{Type: "move", X: sx + 12, Y: sy, DurationMS: 100}, automation.InputEvent{Type: "move", X: x, Y: y, DurationMS: 400}, automation.InputEvent{Type: "up", X: x, Y: y})
}

// describeState is what a failure's log keeps. The inspection file is in a temporary
// folder unless FLUIDUI_CONSTRUCTOR_ARTIFACTS is set, and a failure seen once is gone with it.
func describeState(state []fluidui.WidgetInfo) string {
	var hovered, focused, open []string
	for _, w := range state {
		switch {
		case w.Hovered:
			hovered = append(hovered, w.ID)
		case w.Focused:
			focused = append(focused, w.ID)
		case w.Open:
			open = append(open, w.ID)
		}
	}
	return fmt.Sprintf("inspector %q, hovered %v, focused %v, open %v", findConstructorWidget(state, "inspector:type").Text, hovered, focused, open)
}

func (a *constructorLive) waitFor(test func([]fluidui.WidgetInfo) bool) []fluidui.WidgetInfo {
	a.t.Helper()
	deadline := time.Now().Add(4 * time.Second)
	for {
		state := a.inspect()
		if test(state) {
			return state
		}
		if time.Now().After(deadline) {
			raw, _ := json.MarshalIndent(state, "", "  ")
			_ = os.WriteFile(filepath.Join(a.directory, "failed-inspection.json"), raw, 0600)
			a.t.Log(describeState(state))
			a.t.Fatal("native editor did not reach expected state; see failed-inspection.json")
		}
		select {
		case <-time.After(30 * time.Millisecond):
		case <-a.ctx.Done():
			a.t.Fatal(a.ctx.Err())
		}
	}
}

// settled waits until no widget has moved between two inspections.
func (a *constructorLive) settled() []fluidui.WidgetInfo {
	a.t.Helper()
	previous := a.inspect()
	for range 100 {
		time.Sleep(30 * time.Millisecond)
		state := a.inspect()
		if slices.EqualFunc(state, previous, func(x, y fluidui.WidgetInfo) bool { return x.ID == y.ID && x.Bounds == y.Bounds }) {
			return state
		}
		previous = state
	}
	a.t.Fatal("layout did not settle")
	return nil
}

func (a *constructorLive) editHeading() {
	a.t.Helper()
	// A wheel zooms the canvas: what a page has scrolled past is reached from Layers.
	a.showLibrary("Layers")
	a.clickLayer(a.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "layers:tree") }), 1)
	a.waitFor(func(s []fluidui.WidgetInfo) bool {
		w := findConstructorWidget(s, "design-hit:heading")
		return !w.Hidden && w.Bounds.H > 10
	})
	heading := a.widget(a.inspect(), "design-hit:heading")
	a.input(automation.InputEvent{Type: "click", Button: "right", X: heading.Bounds.X + 20, Y: heading.Bounds.Y + heading.Bounds.H/2})
	a.waitFor(func(s []fluidui.WidgetInfo) bool {
		return strings.HasSuffix(findConstructorWidget(s, "inspector:type").Text, " · heading")
	})
	a.screenshot("context-menu.png")
	a.input(automation.InputEvent{Type: "key", Key: "down"}, automation.InputEvent{Type: "key", Key: "enter"})
	state := a.waitFor(func(s []fluidui.WidgetInfo) bool {
		return strings.HasSuffix(findConstructorWidget(s, "inspector:type").Text, " · heading")
	})
	a.typeInto(a.widget(state, "property:text"), "Built with the native Constructor")
	a.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "design:heading").Text == "Built with the native Constructor"
	})
}

func (a *constructorLive) checkPreview() {
	a.t.Helper()
	a.click(a.widget(a.inspect(), "editor:preview"))
	state := a.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "editor:preview").Text == "Edit design" && findConstructorWidget(s, "design-hit:heading").ID == ""
	})
	field := a.widget(state, "design:display-name::control")
	if field.Disabled {
		a.t.Fatal("preview input remained disabled")
	}
	a.typeInto(field, "Preview interaction")
	a.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "design:display-name::control").Text == "Preview interaction"
	})
	a.click(a.widget(a.inspect(), "editor:preview"))
	a.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design-hit:heading").ID != "" })
}

func (a *constructorLive) waitForSavedProject() {
	a.t.Helper()
	deadline := time.Now().Add(4 * time.Second)
	for {
		doc, err := constructor.Load(a.project)
		if err == nil {
			if doc.Node("heading").Props["text"] != "Built with the native Constructor" {
				a.t.Fatal("saved project did not contain edited heading")
			}
			if doc.Parent("button_1") == nil || doc.Parent("button_1").ID != "preferences" {
				a.t.Fatal("saved project lost dragged component hierarchy")
			}
			if doc.Node("display-name").Props["value"] == "Preview interaction" {
				a.t.Fatal("preview changed saved design defaults")
			}
			if err := doc.Save(filepath.Join(a.directory, "edited-constructor.json")); err != nil {
				a.t.Fatal(err)
			}
			return
		}
		if time.Now().After(deadline) {
			a.t.Fatalf("Save did not write project: %v", err)
		}
		select {
		case <-time.After(30 * time.Millisecond):
		case <-a.ctx.Done():
			a.t.Fatal(a.ctx.Err())
		}
	}
}

func (a *constructorLive) checkDarkTheme() {
	a.t.Helper()
	a.chooseAppearance("Dark")
	a.screenshot("dark.png")
	a.chooseAppearance("Light")
}

func (a *constructorLive) saveVideo() {
	a.t.Helper()
	result := a.call("stop_video", nil)
	for _, content := range result.Content {
		if link, ok := content.(*mcp.ResourceLink); ok && link.MIMEType == "video/x-msvideo" {
			resource, err := a.client.ReadResource(a.ctx, &mcp.ReadResourceParams{URI: link.URI})
			if err != nil {
				a.t.Fatal(err)
			}
			if len(resource.Contents) != 1 {
				a.t.Fatal("video resource missing")
			}
			data := resource.Contents[0].Blob
			if len(data) < 224 || string(data[:4]) != "RIFF" || string(data[8:12]) != "AVI " {
				a.t.Fatal("video resource is not a finalised AVI")
			}
			if err := os.WriteFile(filepath.Join(a.directory, "rehearsal.avi"), data, 0600); err != nil {
				a.t.Fatal(err)
			}
			return
		}
	}
	a.t.Fatal("MCP video did not return a capture resource")
}

func (a *constructorLive) screenshot(name string) {
	a.t.Helper()
	result := a.call("screenshot", nil)
	for _, content := range result.Content {
		if image, ok := content.(*mcp.ImageContent); ok && image.MIMEType == "image/png" {
			pixels, err := png.Decode(bytes.NewReader(image.Data))
			if err != nil {
				a.t.Fatal(err)
			}
			if pixels.Bounds().Dx() < liveCaptureW || pixels.Bounds().Dy() < liveCaptureH {
				a.t.Fatalf("capture too small: %v", pixels.Bounds())
			}
			if err := os.WriteFile(filepath.Join(a.directory, name), image.Data, 0600); err != nil {
				a.t.Fatal(err)
			}
			a.t.Log(fmt.Sprintf("%s: %dx%d native pixels", name, pixels.Bounds().Dx(), pixels.Bounds().Dy()))
			return
		}
	}
	a.t.Fatal("MCP screenshot did not return PNG pixels")
}

// liveWails3Path is the wails3 binary the live tests run. FLUIDUI_WAILS3 is the name some
// of them used to read, and still works.
func liveWails3Path() string {
	if path := os.Getenv("FLUIDUI_CONSTRUCTOR_WAILS3"); path != "" {
		return path
	}
	return os.Getenv("FLUIDUI_WAILS3")
}
