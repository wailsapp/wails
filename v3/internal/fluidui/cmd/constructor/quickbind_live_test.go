package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const liveQuickView = `{
  "version": 1,
  "name": "Notes",
  "theme": {"family": %q, "mode": %q},
  "windows": [{
    "id": "main", "name": "Notes", "title": "Notes", "width": 560, "height": 420,
    "root": {"id": "content", "type": "page", "props": {"padding": "32px", "gap": "16px"}, "children": [
      {"id": "title", "type": "heading", "props": {"text": "Notes", "level": 2}}
    ]}
  }]
}`

// menuRow clicks a row of the open context menu, counting rows and not separators. Rows
// are read from the menu, which moves to stay on screen wherever it is opened.
func (a *constructorLive) menuRow(_, _ float64, index, _ int) {
	a.t.Helper()
	rows := func(state []fluidui.WidgetInfo) []fluidui.WidgetInfo {
		var found []fluidui.WidgetInfo
		for _, w := range state {
			if w.Kind == fluidui.MenuRowKind && w.Text != "" {
				found = append(found, w)
			}
		}
		return found
	}
	state := a.waitFor(func(s []fluidui.WidgetInfo) bool { return len(rows(s)) > index })
	a.click(rows(state)[index])
}

func (a *constructorLive) rightClick(id string) (float64, float64) {
	a.t.Helper()
	w := a.widget(a.inspect(), id)
	x, y := w.Bounds.X+w.Bounds.W/2, w.Bounds.Y+w.Bounds.H/2
	a.input(automation.InputEvent{Type: "click", Button: "right", X: x, Y: y})
	time.Sleep(200 * time.Millisecond) // let the menu finish opening
	return x, y
}

func (a *constructorLive) waitQuickOpen() {
	a.t.Helper()
	a.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:quick").Open })
	a.settled()
}

func (a *constructorLive) waitQuickClosed() {
	a.t.Helper()
	a.waitFor(func(s []fluidui.WidgetInfo) bool { return !findConstructorWidget(s, "editor:quick").Open })
}

func (a *constructorLive) insert(name, id string) {
	a.t.Helper()
	a.typeInto(a.widget(a.inspect(), "editor:search"), name)
	state := a.waitFor(func(s []fluidui.WidgetInfo) bool {
		w := findConstructorWidget(s, "palette:"+name)
		return w.ID != "" && w.Bounds.Y < 400
	})
	a.click(a.widget(state, "palette:"+name))
	a.waitFor(func(s []fluidui.WidgetInfo) bool {
		w := findConstructorWidget(s, "design-hit:"+id)
		return w.ID != "" && !w.Hidden && w.Bounds.H >= 10
	})
	a.settled()
}

func waitForText(t *testing.T, path string, want ...string) string {
	t.Helper()
	deadline := time.Now().Add(6 * time.Second)
	for {
		data, _ := os.ReadFile(path)
		text, missing := string(data), ""
		for _, part := range want {
			if !strings.Contains(text, part) {
				missing = part
			}
		}
		if missing == "" {
			return text
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s lacks %q:\n%s", path, missing, text)
		}
		time.Sleep(30 * time.Millisecond)
	}
}

// TestLiveQuickBind wires a button and an input from their menus and writes the
// method in the code panel, in each skin, with the real wails3. Set
// FLUIDUI_CONSTRUCTOR_LIVE and FLUIDUI_CONSTRUCTOR_WAILS3 to built binaries.
func TestLiveQuickBind(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 binary path")
	}
	t.Setenv("PATH", filepath.Dir(wails3)+string(os.PathListSeparator)+os.Getenv("PATH"))
	for _, tc := range []struct {
		family, mode  string
		width, height int
	}{
		{"borealis", "light", 1440, 900},
		{"australis", "dark", 1100, 860},
	} {
		name := fmt.Sprintf("%s-%s", tc.family, tc.mode)
		t.Run(name, func(t *testing.T) {
			directory := filepath.Join(t.TempDir(), "views")
			if err := os.Mkdir(directory, 0o755); err != nil {
				t.Fatal(err)
			}
			page := filepath.Join(directory, "notes.view.json")
			if err := os.WriteFile(page, fmt.Appendf(nil, liveQuickView, tc.family, tc.mode), 0o644); err != nil {
				t.Fatal(err)
			}
			source := filepath.Join(directory, "notes.go")
			app := launchProject(t, page, "--width="+strconv.Itoa(tc.width), "--height="+strconv.Itoa(tc.height))

			// Nothing has a model yet: the first New creates views/notes.go.
			app.insert("button", "button_1")
			x, y := app.rightClick("design-hit:button_1")
			app.screenshot(name + "-menu.png")
			app.menuRow(x, y, 0, 0)
			app.waitQuickOpen()
			app.screenshot(name + "-popover.png")
			app.input(automation.InputEvent{Type: "key", Key: "enter"})
			app.waitQuickClosed()
			waitForText(t, source, "// Button is an action notes.view.json can call.", "func (n *Notes) Button() error {")
			waitForText(t, page, `"events": {`, `"click": "notes.button"`)

			app.insert("input", "input_1")
			x, y = app.rightClick("design-hit:input_1")
			app.menuRow(x, y, 1, 1) // Bind value, past On change
			app.waitQuickOpen()
			app.input(automation.InputEvent{Type: "text", Text: "body text"})
			app.settled()
			app.screenshot(name + "-named.png")
			app.input(automation.InputEvent{Type: "key", Key: "enter"})
			app.waitQuickClosed()
			waitForText(t, source, "BodyText fluidui.Property[string]", `"github.com/wailsapp/wails/v3/pkg/fluidui"`)
			waitForText(t, page, `"source": "notes.bodyText"`, `"mode": "twoWay"`)

			// The name exists now, so New becomes the offer to use it.
			x, y = app.rightClick("design-hit:button_1")
			app.menuRow(x, y, 1, 1) // Bind label
			app.waitQuickOpen()
			app.input(automation.InputEvent{Type: "text", Text: "body text"})
			app.settled()
			app.screenshot(name + "-existing.png")
			// The first may only dismiss a tooltip under the system's pointer.
			app.input(automation.InputEvent{Type: "key", Key: "escape"}, automation.InputEvent{Type: "key", Key: "escape"})
			app.waitQuickClosed()

			x, y = app.rightClick("design-hit:button_1")
			app.screenshot(name + "-bound-menu.png")
			app.menuRow(x, y, 4, 3) // Edit code follows On click and three bindings, in groups
			state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "code:source").ID != "" })
			app.settled()
			app.screenshot(name + "-code.png")

			// A syntax error is reported and nothing is written.
			before, err := os.ReadFile(source)
			if err != nil {
				t.Fatal(err)
			}
			app.input(automation.InputEvent{Type: "text", Text: "if {\n"})
			app.click(app.widget(state, "editor:save"))
			app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return strings.Contains(findConstructorWidget(s, "code:message").Text, "notes.go:")
			})
			app.settled()
			app.screenshot(name + "-syntax-error.png")
			if after, _ := os.ReadFile(source); string(after) != string(before) {
				t.Fatalf("a syntax error reached the file:\n%s", after)
			}
			for range len("if {\n") {
				app.input(automation.InputEvent{Type: "key", Key: "backspace"})
			}

			app.input(automation.InputEvent{Type: "text", Text: `m.BodyText.Set("Clicked")` + "\n"})
			app.input(automation.InputEvent{Type: "key", Key: "s", Meta: true})
			waitForText(t, source, "\tm.BodyText.Set(\"Clicked\")\n\treturn nil\n}\n")
			app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return !strings.Contains(findConstructorWidget(s, "code:message").Text, "notes.go:")
			})
			app.settled()
			app.screenshot(name + "-saved.png")

			// A control removed from the view takes nothing out of the Go.
			doc, err := constructor.Load(page)
			if err != nil {
				t.Fatal(err)
			}
			if doc.Node("button_1") == nil || doc.Node("input_1") == nil {
				t.Fatal("the view lost a control")
			}
		})
	}
}

// flowClock counts what a person does and how long the machine takes.
type flowClock struct {
	t             *testing.T
	start, last   time.Time
	clicks, typed int
}

func (c *flowClock) step(name string, clicks, keys int) {
	now := time.Now()
	c.clicks += clicks
	c.typed += keys
	c.t.Logf("%-34s %d clicks %2d keys  %6.2fs", name, clicks, keys, now.Sub(c.last).Seconds())
	c.last = now
}

// TestLiveNotesFlow is the timed journey from a fresh fluid-views project to a
// running control, with Constructor's own Run doing what wails3 dev does. Set
// FLUIDUI_CONSTRUCTOR_WAILS3 and FLUIDUI_CONSTRUCTOR_LIVE to built binaries.
func TestLiveNotesFlow(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 binary path")
	}
	useSmallScreen(t)
	t.Setenv("PATH", filepath.Dir(wails3)+string(os.PathListSeparator)+os.Getenv("PATH"))
	project := newLiveProject(t, wails3)
	page := filepath.Join(project, "views", "preferences.view.json")
	source := filepath.Join(project, "views", "preferences.go")
	app := launchProject(t, page, "--wails3="+wails3, "--width=1440", "--height=900")
	app.settled()
	app.run()
	app.showStage("design")

	now := time.Now()
	clock := &flowClock{t: t, start: now, last: now}
	app.insert("button", "button_1")
	clock.step("Add a button (search the Library)", 2, 7)
	app.rightClick("design-hit:button_1")
	clock.step("Right-click it", 1, 0)
	app.menuChoose("On click…")
	app.waitQuickOpen()
	clock.step("On click…", 1, 0)
	app.input(automation.InputEvent{Type: "key", Key: "enter"})
	waitForText(t, source, "func (p *Preferences) Button() error {")
	waitForText(t, page, `"click": "preferences.button"`)
	app.waitQuickClosed()
	clock.step("Enter accepts New", 0, 1)

	app.insert("input", "input_1")
	clock.step("Add an input (search the Library)", 2, 6)
	app.rightClick("design-hit:input_1")
	clock.step("Right-click it", 1, 0)
	app.menuChoose("Bind value…")
	app.waitQuickOpen()
	clock.step("Bind value…", 1, 0)
	app.input(automation.InputEvent{Type: "key", Key: "enter"})
	waitForText(t, page, `"source": "preferences.`, `"mode": "twoWay"`)
	app.waitQuickClosed()
	clock.step("Enter accepts New", 0, 1)
	text := waitForText(t, source, "fluidui.Property[string]")
	field := ""
	for _, line := range strings.Split(text, "\n") {
		if fields := strings.Fields(line); len(fields) == 2 && fields[1] == "fluidui.Property[string]" {
			field = fields[0]
		}
	}

	started := len(automationAddress.FindAllString(app.console(app.inspect()), -1))
	app.rightClick("design-hit:button_1")
	clock.step("Right-click the button", 1, 0)
	app.menuChoose("Edit code")
	// Typing waits for the editor to have the caret: what comes before goes elsewhere.
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "code:source").Focused })
	app.settled()
	clock.step("Edit code", 1, 0)
	body := "p." + field + `.Set("Hello from Go")`
	app.input(automation.InputEvent{Type: "text", Text: body}, automation.InputEvent{Type: "key", Key: "enter"})
	clock.step("Type the body", 0, len(body)+1)
	app.input(automation.InputEvent{Type: "key", Key: "s", Meta: true})
	waitForText(t, source, "\tp."+field+`.Set("Hello from Go")`+"\n\treturn nil\n}")
	clock.step("Save (Cmd+S)", 0, 1)
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "code:message").ID != "" })
	app.screenshot("notes-saved.png")

	// The rebuilt application: press the new button and read the input.
	app.waitLonger(buildLimit, func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "editor:console-state").Text == "Running" && len(automationAddress.FindAllString(app.console(s), -1)) > started
	})
	running := connectRunning(t, app.automation().address, "design:button_1")
	clock.step("Run rebuilds and relaunches", 0, 0)
	if os.Getenv("FLUIDUI_NOTES_DUMP") != "" {
		raw, _ := json.MarshalIndent(running.inspect(), "", " ")
		_ = os.WriteFile(os.Getenv("FLUIDUI_NOTES_DUMP"), raw, 0o600)
	}
	time.Sleep(time.Second) // a just-launched window takes a moment to accept input
	// A rebuild under way when Save was pressed starts an app that the save's own rebuild
	// then replaces, so the one being pressed can go, and it is the next one's turn.
	deadline := time.Now().Add(30 * time.Second)
	for {
		state, answered := running.answering()
		if !answered {
			running = connectRunning(t, app.automation().address, "design:button_1")
			continue
		}
		if hasText(state, "Hello from Go") {
			break
		}
		if time.Now().After(deadline) {
			running.capture("notes-app-failed.png")
			t.Fatal("pressing the button did not reach the input")
		}
		running.press(findConstructorWidget(state, "design:button_1"))
		time.Sleep(200 * time.Millisecond)
	}
	running.capture("notes-app.png")
	clock.step("Press the button in the app", 1, 0)
	t.Logf("TOTAL %d clicks, %d keystrokes, %.1fs", clock.clicks, clock.typed, time.Since(clock.start).Seconds())

	// A mistake only the compiler can see is shown beside the method.
	app.input(automation.InputEvent{Type: "text", Text: "p.Missing.Set(1)"}, automation.InputEvent{Type: "key", Key: "enter"}, automation.InputEvent{Type: "key", Key: "s", Meta: true})
	waitForText(t, source, "p.Missing.Set(1)")
	deadline = time.Now().Add(30 * time.Second)
	for !strings.Contains(findConstructorWidget(app.inspect(), "code:message").Text, "Missing") {
		if time.Now().After(deadline) {
			app.screenshot("notes-compile-failed.png")
			t.Fatal("the compile error was not shown")
		}
		time.Sleep(100 * time.Millisecond)
	}
	app.settled()
	app.screenshot("notes-compile-error.png")
}

// capture saves whatever size the window is; screenshot expects Constructor's.
func (a *constructorLive) capture(name string) {
	a.t.Helper()
	for _, content := range a.call("screenshot", nil).Content {
		if image, ok := content.(*mcp.ImageContent); ok {
			if err := os.WriteFile(filepath.Join(a.directory, name), image.Data, 0o600); err != nil {
				a.t.Fatal(err)
			}
		}
	}
}

func hasText(state []fluidui.WidgetInfo, text string) bool {
	for _, w := range state {
		if strings.Contains(w.Text, text) {
			return true
		}
	}
	return false
}

// connectRunning reaches the application wails3 dev started once it shows the
// widget, waiting out a rebuild and the old application ending.
// answering inspects an application that may have gone.
func (a *constructorLive) answering() ([]fluidui.WidgetInfo, bool) {
	result, err := a.client.CallTool(a.ctx, &mcp.CallToolParams{Name: "inspect", Arguments: map[string]any{}})
	if err != nil || result.IsError {
		return nil, false
	}
	var state struct {
		Widgets []fluidui.WidgetInfo `json:"widgets"`
	}
	raw, err := json.Marshal(result.StructuredContent)
	if err == nil {
		err = json.Unmarshal(raw, &state)
	}
	return state.Widgets, err == nil
}

// press clicks a widget of an application that may have gone, which answering finds out.
func (a *constructorLive) press(w fluidui.WidgetInfo) {
	click := automation.InputEvent{Type: "click", X: w.Bounds.X + w.Bounds.W/2, Y: w.Bounds.Y + w.Bounds.H/2}
	_, _ = a.client.CallTool(a.ctx, &mcp.CallToolParams{Name: "input", Arguments: map[string]any{"events": []automation.InputEvent{click}}})
}

func connectRunning(t *testing.T, address, id string) *constructorLive {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	t.Cleanup(cancel)
	endpoint := "http://" + address + "/mcp"
	directory := os.Getenv("FLUIDUI_CONSTRUCTOR_ARTIFACTS")
	if directory == "" {
		directory = t.TempDir()
	}
	deadline := time.Now().Add(3 * time.Minute)
	for time.Now().Before(deadline) {
		client, err := mcp.NewClient(&mcp.Implementation{Name: "constructor-live-test", Version: "1"}, nil).Connect(ctx, &mcp.StreamableClientTransport{Endpoint: endpoint}, nil)
		if err != nil {
			time.Sleep(100 * time.Millisecond)
			continue
		}
		result, err := client.CallTool(ctx, &mcp.CallToolParams{Name: "inspect", Arguments: map[string]any{}})
		if err == nil && !result.IsError {
			raw, _ := json.Marshal(result.StructuredContent)
			if strings.Contains(string(raw), `"`+id+`"`) {
				t.Cleanup(func() { client.Close() })
				return &constructorLive{t: t, ctx: ctx, client: client, directory: directory}
			}
		}
		client.Close()
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("the application never showed %s", id)
	return nil
}
