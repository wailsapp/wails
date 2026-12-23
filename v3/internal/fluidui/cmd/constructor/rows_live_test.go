package main

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// liveNotes makes what a person writes once a list is connected: the rows Load gives
// are the customer's, two notes with one title, and Save and Delete go by the ID.
const liveNotes = `
// Load gives the list its rows.
func (h *Home) Load() error {
	h.Notes.Set([]Note{{ID: "1", Title: "Shopping list", Body: "Milk and eggs"}, {ID: "2", Title: "Shopping list", Body: "Flour and butter"}})
	return nil
}

// Save writes the chosen note back over the note with its ID.
func (h *Home) Save() error {
	chosen := h.Selected.Get()
	notes := append([]Note(nil), h.Notes.Get()...)
	for i := range notes {
		if notes[i].ID == chosen.ID {
			notes[i] = chosen
		}
	}
	h.Notes.Set(notes)
	return nil
}

// Opened hears which row was clicked, and is given all of it.
func (h *Home) Opened(row Note) error {
	h.Heard.Set("Opened " + row.ID + ": " + row.Body)
	return nil
}
`

func keyedProject(t *testing.T, wails3 string) (root, page, source string) {
	t.Helper()
	directory, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(wails3, "init", "-n", "cnotes", "-t", "views-blank")
	cmd.Dir = directory
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("wails3 init: %v\n%s", err, output)
	}
	root = filepath.Join(directory, "cnotes")
	page = filepath.Join(root, "views", "home.view.json")
	data, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	// Room for the form below the list, within the canvas.
	writeFile(t, page, []byte(strings.Replace(string(data), `"height": 360`, `"height": 620`, 1)))
	return root, page, filepath.Join(root, "views", "home.go")
}

func (a *constructorLive) syncProject(wails3, root string) {
	a.t.Helper()
	cmd := exec.Command(wails3, "edit", "sync")
	cmd.Dir = root
	if output, err := cmd.CombinedOutput(); err != nil {
		a.t.Fatalf("wails3 edit sync: %v\n%s", err, output)
	}
	time.Sleep(1300 * time.Millisecond) // Constructor looks at the manifest once a second
}

// menuChoose presses a row of the open context menu by what it says.
func (a *constructorLive) menuChoose(label string) {
	a.t.Helper()
	state := a.waitFor(func(s []fluidui.WidgetInfo) bool { return menuRow(s, label).ID != "" })
	a.click(menuRow(state, label))
}

func menuRow(state []fluidui.WidgetInfo, label string) fluidui.WidgetInfo {
	for _, w := range state {
		if w.Kind == fluidui.MenuRowKind && w.Text == label {
			return w
		}
	}
	return fluidui.WidgetInfo{}
}

// openQuick opens a control's popover from its menu, right-clicking the page by its
// own edge, as its middle is under what it holds.
func (a *constructorLive) openQuick(id, label string) {
	a.t.Helper()
	w := a.widget(a.inspect(), id)
	x, y := w.Bounds.X+w.Bounds.W/2, w.Bounds.Y+w.Bounds.H/2
	if strings.HasSuffix(id, ":content") {
		x, y = w.Bounds.X+12, w.Bounds.Y+12
	}
	a.input(automation.InputEvent{Type: "click", Button: "right", X: x, Y: y})
	a.menuChoose(label)
	a.waitQuickOpen()
}

// quickChoose types into the open popover to narrow it, then takes the first match
// below New.
func (a *constructorLive) quickChoose(filter string) {
	a.t.Helper()
	a.input(automation.InputEvent{Type: "text", Text: filter})
	a.settled()
	a.input(automation.InputEvent{Type: "key", Key: "down"}, automation.InputEvent{Type: "key", Key: "enter"})
	a.waitQuickClosed()
}

// TestLiveKeyedNotes is the customer's Notes, built the way a person now lands on:
// a list's menu leads to records, and two notes titled the same stay two notes. Set
// FLUIDUI_CONSTRUCTOR_LIVE and FLUIDUI_CONSTRUCTOR_WAILS3 to built binaries.
func TestLiveKeyedNotes(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 binary path")
	}
	useSmallScreen(t)
	t.Setenv("PATH", filepath.Dir(wails3)+string(os.PathListSeparator)+os.Getenv("PATH"))
	root, page, source := keyedProject(t, wails3)
	app := launchProject(t, page, "--wails3="+wails3, "--width=1320", "--height=1100")
	app.settled()

	// Rows are offered with nothing to bind them to yet: that is how the Go gets made.
	app.insert("list", "list_1")
	app.rightClick("design-hit:list_1")
	app.screenshot("rows-menu-empty.png")
	app.input(automation.InputEvent{Type: "key", Key: "escape"}, automation.InputEvent{Type: "key", Key: "escape"})
	app.settled()
	app.openQuick("design-hit:list_1", "Bind rows (records)…")
	app.input(automation.InputEvent{Type: "text", Text: "notes"})
	app.settled()
	app.screenshot("rows-new.png")
	app.input(automation.InputEvent{Type: "key", Key: "enter"})
	app.waitQuickClosed()
	waitForText(t, source, "Notes   fluidui.Property[[]Note]", "type Note struct {", "ID    string", "Title string")
	waitForText(t, page, `"source": "home.notes"`, `"rowKey": "id"`, `"text": "{row.title}"`)

	// One gesture wrote all that, so one Undo takes it all away, and Redo puts it back.
	app.click(app.widget(app.inspect(), "editor:undo"))
	deadline := time.Now().Add(8 * time.Second)
	for strings.Contains(string(mustRead(t, source)), "Note") {
		if time.Now().After(deadline) {
			t.Fatalf("Undo left Go behind:\n%s", mustRead(t, source))
		}
		time.Sleep(50 * time.Millisecond)
	}
	app.click(app.widget(app.settled(), "editor:redo"))
	waitForText(t, source, "Notes   fluidui.Property[[]Note]", "type Note struct {")
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design-hit:text_1").ID != "" })
	app.settled()

	// The canvas shows sample rows at once, from the template it made.
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasText(s, "Title 2") && hasText(s, "Title 3") })
	app.settled()
	app.screenshot("rows-canvas.png")
	if hasText(state, "{row.title}") && !strings.Contains(app.widget(state, "design:text_1").Text, "Title 1") {
		t.Fatalf("the canvas shows the template, not a sample: %q", app.widget(state, "design:text_1").Text)
	}

	// Selected holds what the rows are made of, and the key is already there.
	app.rightClick("design-hit:list_1")
	app.screenshot("rows-menu-bound.png")
	app.input(automation.InputEvent{Type: "key", Key: "escape"}, automation.InputEvent{Type: "key", Key: "escape"})
	app.settled()
	app.openQuick("design-hit:list_1", "Bind selected (the chosen record)…")
	app.screenshot("rows-selected.png")
	app.input(automation.InputEvent{Type: "key", Key: "enter"})
	app.waitQuickClosed()
	waitForText(t, source, "fluidui.Property[Note]")
	waitForText(t, page, `"selected": {`, `"source": "home.selected"`, `"mode": "twoWay"`)

	// A field is offered in a row, without typing it. Body is new, as a person adds one.
	text, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	body := strings.Replace(string(text), "\tTitle string\n", "\tTitle string\n\tBody  string\n", 1)
	body = strings.Replace(body, "Selected fluidui.Property[Note]\n", "Selected fluidui.Property[Note]\n\tHeard    fluidui.Property[string]\n", 1)
	writeFile(t, source, []byte(body+liveNotes))
	app.syncProject(wails3, root)
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design-hit:text_1").ID != "" })
	app.settled()

	// A row's control is offered the fields it can show, with nothing to type.
	app.openQuick("design-hit:text_1", "Show a row field…")
	app.screenshot("rows-field.png")
	app.input(automation.InputEvent{Type: "text", Text: "body"}, automation.InputEvent{Type: "key", Key: "enter"})
	app.waitQuickClosed()
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasText(s, "Body 2") })
	app.settled()
	app.screenshot("rows-field-inspector.png")
	app.openQuick("design-hit:text_1", "Show a row field…")
	app.input(automation.InputEvent{Type: "text", Text: "title"}, automation.InputEvent{Type: "key", Key: "enter"})
	app.waitQuickClosed()
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasText(s, "Title 2") })

	// The form reads the chosen record's fields, which quick-bind offers by name. It
	// goes on the page: with the row's text selected, the Library would add to the row.
	edge := app.widget(app.inspect(), "design-hit:content")
	app.input(automation.InputEvent{Type: "click", X: edge.Bounds.X + 12, Y: edge.Bounds.Y + 12})
	app.settled()
	for _, input := range []struct{ id, label, field string }{{"input_1", "Title", "selected.title"}, {"input_2", "Body", "selected.body"}} {
		app.insert("input", input.id)
		app.openQuick("design-hit:"+input.id, "Bind value…")
		app.screenshot("rows-quick-" + input.id + ".png")
		app.quickChoose(input.field)
	}
	app.insert("text", "text_2")
	app.openQuick("design-hit:text_2", "Bind text…")
	app.quickChoose("heard")

	// Save is a plain action; a row's click is given the row.
	app.insert("button", "button_1")
	app.openQuick("design-hit:button_1", "On click…")
	app.quickChoose("save")
	app.openQuick("design-hit:list_1", "On click…")
	app.screenshot("rows-click.png")
	app.quickChoose("opened")

	app.openQuick("design-hit:content", "On load…")
	app.quickChoose("load")

	// Preview shows the same sample rows.
	app.settled()
	app.screenshot("rows-designed.png")
	state = app.inspect()
	app.click(app.widget(state, "editor:preview"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "design-hit:text_1").ID == "" && hasText(s, "Title 2")
	})
	app.settled()
	app.screenshot("rows-preview.png")
	app.click(app.widget(app.inspect(), "editor:preview"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design-hit:text_1").ID != "" })
	app.settled()
	app.click(app.widget(app.inspect(), "editor:save"))
	waitForText(t, page, `"source": "home.selected.title"`, `"source": "home.selected.body"`, `"source": "home.heard"`, `"click": "home.save"`, `"click": "home.opened"`, `"load": "home.load"`)

	// In the running application, the second of two notes with one title is the second.
	running := app.run()
	running.waitForText(t, "Shopping list")
	state2 := running.waitForRows(t, 2)
	running.click(t, state2[1])
	time.Sleep(500 * time.Millisecond)
	saveLive(t, running, "rows-clicked.png")
	if dump := os.Getenv("FLUIDUI_ROWS_DUMP"); dump != "" {
		raw, _ := json.MarshalIndent(running.call("inspect", nil).StructuredContent, "", " ")
		writeFile(t, dump, raw)
	}
	running.waitForText(t, "Flour and butter")
	running.waitForText(t, "Opened 2: Flour and butter")
	app.screenshot("rows-running.png")
	saveLive(t, running, "rows-app.png")
	if got := running.controlText(t, "design:input_1"); got != "Shopping list" {
		t.Fatalf("the title field shows %q", got)
	}
	running.typeInto(t, "design:input_1", "Baking list")
	running.click(t, "design:button_1")
	running.waitForText(t, "Baking list")
	if rows := running.rowTexts(t); len(rows) != 2 || rows[0] != "Shopping list" || rows[1] != "Baking list" {
		t.Fatalf("Save reached the wrong row: %q", rows)
	}
	saveLive(t, running, "rows-saved.png")
	app.click(app.widget(app.inspect(), "editor:stop-app"))
	app.waitRunnable()

	// The tools that draw and check with no window read the same rows.
	directory := os.Getenv("FLUIDUI_CONSTRUCTOR_ARTIFACTS")
	if directory == "" {
		directory = t.TempDir()
	}
	for _, command := range [][]string{
		{"shot", "--out", filepath.Join(directory, "rows-shot.png")},
		{"edit", "shot", "--out", filepath.Join(directory, "rows-edit-shot.png")},
		{"edit", "check", "--json"},
	} {
		cmd := exec.Command(wails3, command...)
		cmd.Dir = root
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("wails3 %v: %v\n%s", command, err, output)
		}
	}

	// The keyed list ejects to the fluidui.List it was, and compiles.
	eject := exec.Command(wails3, "edit", "eject", "--view", "home.view.json")
	eject.Dir = root
	if output, err := eject.CombinedOutput(); err != nil {
		t.Fatalf("eject: %v\n%s", err, output)
	}
	waitForText(t, filepath.Join(root, "views", "home_view.go"), "fluidui.List(", "Key(func(row Note) string { return row.ID })", "Select(&home.Selected)", "OnRow(home.Opened)")
	build := exec.Command("go", "build", "./...")
	build.Dir = root
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("the ejected list does not compile: %v\n%s", err, output)
	}
}

var liveRowID = regexp.MustCompile(`:row:\d+:`)

// rowIDs finds the row text of a running list, in the order on screen.
func (l *liveApplication) rowTexts(t *testing.T) []string {
	t.Helper()
	var rows []string
	for _, id := range l.waitForRows(t, 1) {
		rows = append(rows, l.controlText(t, id))
	}
	return rows
}

// waitForRows waits for count rows of text, and returns their widget IDs.
func (l *liveApplication) waitForRows(t *testing.T, count int) []string {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for {
		var ids []string
		var tops []float64
		var state struct {
			Widgets []fluidui.WidgetInfo `json:"widgets"`
		}
		if result := l.call("inspect", nil); result != nil {
			raw, _ := json.Marshal(result.StructuredContent)
			_ = json.Unmarshal(raw, &state)
		}
		for _, w := range state.Widgets {
			if strings.HasSuffix(w.ID, ":design:text_1") && liveRowID.MatchString(w.ID) {
				at := 0
				for at < len(tops) && tops[at] < w.Bounds.Y {
					at++
				}
				ids = append(ids[:at:at], append([]string{w.ID}, ids[at:]...)...)
				tops = append(tops[:at:at], append([]float64{w.Bounds.Y}, tops[at:]...)...)
			}
		}
		if len(ids) >= count {
			return ids
		}
		if time.Now().After(deadline) {
			t.Fatalf("the list never showed %d rows", count)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (l *liveApplication) controlText(t *testing.T, id string) string {
	t.Helper()
	return l.control(t, id).Text
}

// saveLive keeps a picture of the running application, for whoever reads the run.
func saveLive(t *testing.T, l *liveApplication, name string) {
	t.Helper()
	directory := os.Getenv("FLUIDUI_CONSTRUCTOR_ARTIFACTS")
	if directory == "" {
		return
	}
	result := l.call("screenshot", nil)
	if result == nil {
		return
	}
	for _, content := range result.Content {
		if image, ok := content.(*mcp.ImageContent); ok {
			writeFile(t, filepath.Join(directory, name), image.Data)
		}
	}
}

// TestLiveTextListIsHonestAboutTwins is the older form, which stays for lists of
// strings: the menu and the Inspector say what it cannot do, and two rows that say the
// same thing show as one choice in the running application, with a warning in the
// Console. Set FLUIDUI_CONSTRUCTOR_LIVE and FLUIDUI_CONSTRUCTOR_WAILS3.
func TestLiveTextListIsHonestAboutTwins(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 binary path")
	}
	useSmallScreen(t)
	t.Setenv("PATH", filepath.Dir(wails3)+string(os.PathListSeparator)+os.Getenv("PATH"))
	root, page, source := keyedProject(t, wails3)
	app := launchProject(t, page, "--wails3="+wails3, "--width=1320", "--height=1100")
	app.settled()
	app.insert("list", "list_1")
	app.openQuick("design-hit:list_1", "Bind items (plain text)…")
	app.screenshot("text-items.png")
	if note := findConstructorWidget(app.inspect(), "editor:quick:note").Text; !strings.Contains(note, "Records need Bind rows") {
		t.Fatalf("binding items said %q", note)
	}
	app.input(automation.InputEvent{Type: "text", Text: "titles"})
	app.input(automation.InputEvent{Type: "key", Key: "enter"})
	app.waitQuickClosed()
	waitForText(t, source, "Titles  fluidui.Property[[]string]")
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "inspector:list:use-rows").ID != "" })
	app.settled()
	app.screenshot("text-steer.png")

	app.openQuick("design-hit:list_1", "Bind value (the chosen text)…")
	app.input(automation.InputEvent{Type: "text", Text: "chosen"})
	app.input(automation.InputEvent{Type: "key", Key: "enter"})
	app.waitQuickClosed()
	waitForText(t, source, "Chosen  fluidui.Property[string]")
	text, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, source, append(text, []byte(`
// Load gives the list two rows that say the same thing.
func (h *Home) Load() error {
	h.Titles.Set([]string{"Shopping list", "Shopping list", "Other"})
	return nil
}
`)...))
	app.syncProject(wails3, root)
	app.settled()
	app.openQuick("design-hit:content", "On load…")
	app.quickChoose("load")
	app.click(app.widget(app.inspect(), "editor:save"))
	waitForText(t, page, `"load": "home.load"`)

	running := app.run()
	running.waitForText(t, "Other")
	running.click(t, "::item1")
	time.Sleep(300 * time.Millisecond)
	saveLive(t, running, "text-twins.png")
	app.waitLonger(10*time.Second, func(s []fluidui.WidgetInfo) bool {
		return strings.Contains(app.console(s), "two rows say")
	})
	app.screenshot("text-console.png")
	app.click(app.widget(app.inspect(), "editor:stop-app"))
	app.waitRunnable()
}

// TestLiveMixesGoAndViews is a go-element from the Library, filled by a method the
// Inspector offers, then a view inside Go, then the view ejected to Go, each running.
func TestLiveMixesGoAndViews(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 binary path")
	}
	useSmallScreen(t)
	t.Setenv("PATH", filepath.Dir(wails3)+string(os.PathListSeparator)+os.Getenv("PATH"))
	root, page, source := keyedProject(t, wails3)
	text, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, source, append(text, []byte(`
// Stamp is Go inside the view.
func (h *Home) Stamp() fluidui.Element {
	return fluidui.Button("Drawn by Go").ID("stamp").Do(func() error {
		h.Message.Set("Pressed in Go")
		return nil
	})
}
`)...))
	cmd := exec.Command(wails3, "edit", "sync")
	cmd.Dir = root
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("sync: %v\n%s", err, output)
	}
	app := launchProject(t, page, "--wails3="+wails3, "--width=1320", "--height=1100")
	app.settled()

	app.typeInto(app.widget(app.inspect(), "editor:search"), "go element")
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "palette:go-element").ID != "" })
	app.click(app.widget(state, "palette:go-element"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "property:slot").ID != "" })
	app.settled()
	if hasText(state, "home.stamp") {
		t.Fatal("a slot was chosen before anyone chose it")
	}
	app.screenshot("slot-empty.png")
	app.click(app.widget(state, "property:slot"))
	app.settled()
	app.input(automation.InputEvent{Type: "key", Key: "down"}, automation.InputEvent{Type: "key", Key: "enter"})
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasText(s, "Go element · home.stamp") })
	app.settled()
	app.screenshot("slot-canvas.png")

	app.click(app.widget(app.inspect(), "editor:preview"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "editor:preview").Text == "Edit design" && hasText(s, "Go element · home.stamp")
	})
	app.settled()
	app.screenshot("slot-preview.png")
	app.click(app.widget(app.inspect(), "editor:preview"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:preview").Text == "Preview" })
	app.click(app.widget(app.inspect(), "editor:save"))
	waitForText(t, page, `"slot": "home.stamp"`)

	running := app.run()
	running.waitForText(t, "Drawn by Go")
	running.click(t, "stamp")
	running.waitForText(t, "Pressed in Go")
	saveLive(t, running, "slot-running.png")
	app.click(app.widget(app.inspect(), "editor:stop-app"))
	app.waitRunnable()

	// A view inside a window built in Go: its bindings and Go's own controls both work.
	mainFile := filepath.Join(root, "main.go")
	module := strings.TrimPrefix(strings.SplitN(string(mustRead(t, filepath.Join(root, "go.mod"))), "\n", 2)[0], "module ")
	writeFile(t, mainFile, []byte(strings.ReplaceAll(liveHostMain, "MODULE", module)))
	second := app.run()
	second.waitForText(t, "Beside a view, from Go")
	second.waitForText(t, "Hello")
	second.click(t, "greet")
	second.waitForText(t, "Hello from Go")
	second.click(t, "side")
	second.waitForText(t, "Set by the Go around it")
	saveLive(t, second, "element-running.png")
	app.click(app.widget(app.inspect(), "editor:stop-app"))
	app.waitRunnable()

	shot := filepath.Join(t.TempDir(), "shot.png")
	cmd = exec.Command(wails3, "shot", "--out", shot)
	cmd.Dir = root
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("wails3 shot: %v\n%s", err, output)
	}
	if info, err := os.Stat(shot); err != nil || info.Size() == 0 {
		t.Fatalf("wails3 shot wrote nothing: %v", err)
	}

	// One way out: the view as Go, which then runs with no view in the window at all.
	cmd = exec.Command(wails3, "edit", "eject", "--view", "home.view.json")
	cmd.Dir = root
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("eject: %v\n%s", err, output)
	}
	if !strings.Contains(string(output), "until home.message had a value") {
		t.Fatalf("eject said nothing of what did not carry over:\n%s", output)
	}
	ejected := filepath.Join(root, "views", "home_view.go")
	waitForText(t, ejected, "func HomeView(home *Home) fluidui.Element", "Stamp")
	if data := mustRead(t, ejected); strings.Contains(string(data), "Code generated") {
		t.Fatalf("an ejected file is the person's, and says generated:\n%s", data)
	}
	writeFile(t, mainFile, []byte(strings.ReplaceAll(liveEjectedMain, "MODULE", module)))
	third := app.run()
	third.waitForText(t, "Say hello")
	third.click(t, "greet")
	third.waitForText(t, "Hello from Go")
	saveLive(t, third, "ejected-running.png")
	app.click(app.widget(app.inspect(), "editor:stop-app"))
	app.waitRunnable()
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

const liveHostMain = `package main

import (
	"log"

	"MODULE/views"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	home := &views.Home{}
	bindings := view.NewBindings()
	views.Register(bindings, home)
	page, err := view.LoadView(views.Files, "home.view.json", bindings)
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "cnotes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "cnotes", Width: 760, Height: 640,
		Content: window.Content(func() fluidui.Element {
			return fluidui.FlexRow(
				fluidui.Button("Beside a view, from Go").ID("side").Variant(fluidui.Outline).Do(func() error {
					home.Message.Set("Set by the Go around it")
					return nil
				}),
				page.Element("home"),
			).Justify(fluidui.SpaceAround).Gap(12).Padding(12)
		}),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
`

const liveEjectedMain = `package main

import (
	"log"

	"MODULE/views"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	home := &views.Home{}
	app := application.New(application.Options{
		Name: "cnotes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "cnotes", Width: 560, Height: 620,
		Content: window.Content(func() fluidui.Element { return views.HomeView(home) }),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
`

// TestLiveRowsInGo runs the FluidUI guide's list of records, as a person who typed it in, and
// presses the second of two rows with one title.
func TestLiveRowsInGo(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 binary path")
	}
	readme := string(mustRead(t, filepath.Join("..", "..", "..", "..", "..", "docs", "mpress", "content", "experimental", "fluidui", "notes-app.md")))
	readme = strings.ReplaceAll(readme, "\r\n", "\n") // as Git on Windows may check it out
	_, block, found := strings.Cut(readme, "<!-- compile: rows -->\n```go\n")
	if !found {
		t.Fatal("the FluidUI guide has no rows block")
	}
	source, _, _ := strings.Cut(block, "```\n")
	directory, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	init := exec.Command(wails3, "init", "-n", "records", "-t", "fluid-starter", "--no-git")
	init.Dir = directory
	if output, err := init.CombinedOutput(); err != nil {
		t.Fatalf("wails3 init: %v\n%s", err, output)
	}
	root := filepath.Join(directory, "records")
	writeFile(t, filepath.Join(root, "main.go"), []byte(source))
	binary := executablePath(filepath.Join(directory, "records-app"))
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Dir = root
	build.Env = append(os.Environ(), "GOFLAGS=-mod=mod")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, output)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	listener.Close()
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary)
	cmd.Env = append(os.Environ(), "WAILS_FLUIDUI_MCP="+address)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	// The guide names nothing, so the rows are found by what they say.
	running := connectRunning(t, address, "Shopping list")
	state := running.inspect()
	var rows []fluidui.WidgetInfo
	for _, w := range state {
		if w.Kind == fluidui.TextKind && w.Text == "Shopping list" && !w.Hidden {
			rows = append(rows, w)
		}
	}
	if len(rows) != 2 || rows[0].Text != "Shopping list" || rows[1].Text != "Shopping list" {
		t.Fatalf("rows = %+v", rows)
	}
	app := &liveApplication{ctx: running.ctx, client: running.client, address: address}
	app.click(t, rows[1].ID)
	app.waitForText(t, "Flour and butter")
	app.waitForText(t, "Opened note 2")
	saveLive(t, app, "rows-go.png")
}
