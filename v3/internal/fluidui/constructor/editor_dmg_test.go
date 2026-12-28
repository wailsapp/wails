package constructor

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/dmgdesign"
	"github.com/wailsapp/wails/v3/internal/wake/manifest"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const dmgProject = `# my project
version: 3
project:
  name: notes
  product_name: Notes
  identifier: com.example.notes
  version: 1.0.0
darwin:
  formats: [dmg]
packages:
  dmg:
    background: art/backdrop.png # mine
    window_width: 600
    volume_icon: art/volume.icns
`

// dmgFixture is a project whose disk image the manifest still describes itself.
func dmgFixture(t *testing.T) (*Editor, string) {
	t.Helper()
	e, config := targetFixture(t, dmgProject, "", fakeTools("go"))
	root := filepath.Dir(config)
	if err := os.MkdirAll(filepath.Join(root, "art"), 0o755); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(filepath.Join(root, "art", "backdrop.png"))
	if err != nil {
		t.Fatal(err)
	}
	picture := image.NewRGBA(image.Rect(0, 0, 600, 352))
	for i := range picture.Pix {
		picture.Pix[i] = 0x20
	}
	if err := png.Encode(file, picture); err != nil {
		t.Fatal(err)
	}
	file.Close()
	if err := os.WriteFile(filepath.Join(root, "art", "volume.icns"), []byte("icns"), 0o644); err != nil {
		t.Fatal(err)
	}
	return e, config
}

func savedDesign(t *testing.T, config string) dmgdesign.Design {
	t.Helper()
	design, err := dmgdesign.Load(filepath.Join(filepath.Dir(config), filepath.FromSlash(dmgdesign.File)))
	if err != nil {
		t.Fatal(err)
	}
	return design
}

// press, move and release are the pointer on the designer's window, at a point of the
// design's content.
func dmgPointer(t *testing.T, e *Editor, phase fluidui.PointerPhase, x, y int, modifiers fluidui.Modifiers) {
	t.Helper()
	w := lookup(t, e, dmgPreview)
	bounds, _ := e.UI.Bounds(dmgPreview)
	local := fluidui.Rect{W: bounds.W, H: bounds.H}
	view := viewDiskImage(e.dmg.design, local, dmgMargin)
	px, py := view.at(dmgdesign.Point{X: x, Y: y})
	w.OnPointer(fluidui.PointerEvent{Phase: phase, X: px, Y: py, Bounds: local, Modifiers: modifiers})
}

func TestMacOSLeavesTheWindowToTheDesigner(t *testing.T) {
	e, config := dmgFixture(t)
	openPage(t, e, "darwin")
	for _, gone := range []string{"dmg.background", "dmg.window_width", "dmg.window_height"} {
		if _, shown := e.UI.Lookup(fieldWidgetID(gone) + ":box"); shown {
			t.Errorf("%s is still a field beside the designer", gone)
		}
	}
	if _, shown := e.UI.Lookup("settings:backdrop"); shown {
		t.Error("the picture is still chosen here")
	}
	if got := lookup(t, e, "target:dmg:facts").Text; got != "600 × 380, image background" {
		t.Errorf("the page says %q", got)
	}
	if got := lookup(t, e, fieldWidgetID("dmg.volume_icon")).Text; got != "art/volume.icns" {
		t.Errorf("the volume's icon shows %q", got)
	}
	// Looking is not designing: nothing is written until something is changed.
	lookup(t, e, "target:dmg:open").OnEvent(fluidui.Event{Type: fluidui.Click})
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 800})
	if e.targets.page != pageDiskImage {
		t.Fatalf("the button opened %q", e.targets.page)
	}
	lookup(t, e, dmgPreview)
	if _, err := os.Stat(filepath.Join(filepath.Dir(config), filepath.FromSlash(dmgdesign.File))); err == nil {
		t.Fatal("opening the designer wrote a design")
	}
	// The defaults are for projects without a design, and keep their fields.
	openPage(t, e, pageDefaults)
	lookup(t, e, fieldWidgetID("dmg.window_width")+":box")
}

func TestTheFirstChangeMovesTheDiskImageIntoItsDesign(t *testing.T) {
	e, config := dmgFixture(t)
	openPage(t, e, pageDiskImage)
	lookup(t, e, "target:dmg:kind:"+dmgdesign.Gradient).OnEvent(fluidui.Event{Type: fluidui.Click})
	e.Tick()
	if !strings.HasPrefix(e.Status, "Saved build/darwin/dmg.json") {
		t.Fatalf("status is %q", e.Status)
	}
	data, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, `template: "build/darwin/dmg.json"`) || !strings.Contains(text, "# my project") {
		t.Fatalf("the manifest is:\n%s", text)
	}
	for _, gone := range []string{"background:", "window_width:", "volume_icon:"} {
		if strings.Contains(text, gone) {
			t.Errorf("the manifest still says %s:\n%s", gone, text)
		}
	}
	// Wake reads it: a template beside anything else would be refused.
	if _, err := manifest.Load(filepath.Dir(config), ""); err != nil {
		t.Fatalf("Wake does not take the manifest: %v", err)
	}
	design := savedDesign(t, config)
	if design.WindowWidth != 600 || design.Look.Type != dmgdesign.Gradient || design.Background != dmgdesign.GradientPicture || design.Look.Image != "art/backdrop.png" {
		t.Fatalf("the design is %+v", design)
	}
	if string(design.Other["volume_icon"]) != `"art/volume.icns"` {
		t.Fatalf("the volume's icon did not come with it: %s", design.Other["volume_icon"])
	}
	file, err := os.Open(filepath.Join(filepath.Dir(config), filepath.FromSlash(dmgdesign.GradientPicture)))
	if err != nil {
		t.Fatal(err)
	}
	size, _, err := image.DecodeConfig(file)
	file.Close() // the next change replaces the picture, which Windows refuses while it is open
	if err != nil || size.Width != 600 || size.Height != 380 {
		t.Fatalf("the gradient is %+v (%v)", size, err)
	}

	// Another editor opening the project finds the design as it was left.
	again := (&Editor{}).bind()
	again.dmg.load(targetFacts{configPath: config, directory: filepath.Dir(config), wake: true, document: mustDocument(t, config)})
	if !again.dmg.named || again.dmg.design.Look.Type != dmgdesign.Gradient || again.dmg.design.WindowWidth != 600 {
		t.Fatalf("read back %+v", again.dmg)
	}

	// The icons the manifest can no longer hold are edited on macOS's page as before.
	openPage(t, e, "darwin")
	leave(t, e, fieldWidgetID("dmg.volume_icon"), "art/other.icns")
	if got := string(savedDesign(t, config).Other["volume_icon"]); got != `"art/other.icns"` {
		t.Fatalf("the volume's icon is %s; status %q", got, e.Status)
	}
	leave(t, e, fieldWidgetID("dmg.file_icon"), "art/volume.icns")
	leave(t, e, fieldWidgetID("dmg.volume_icon"), "")
	design = savedDesign(t, config)
	if _, still := design.Other["volume_icon"]; still || string(design.Other["file_icon"]) != `"art/volume.icns"` {
		t.Fatalf("the design keeps %v", design.Other)
	}
	if _, err := manifest.Load(filepath.Dir(config), ""); err != nil {
		t.Fatalf("Wake does not take the manifest: %v", err)
	}
}

func mustDocument(t *testing.T, config string) map[string]any {
	t.Helper()
	document, err := readTargetValues(config)
	if err != nil {
		t.Fatal(err)
	}
	return document
}

func TestDraggingAndNudgingPlaceAnIconInsideTheWindow(t *testing.T) {
	e, config := dmgFixture(t)
	openPage(t, e, pageDiskImage)
	start := e.dmg.design.App
	dmgPointer(t, e, fluidui.PointerPress, start.X+10, start.Y+5, fluidui.Modifiers{})
	if e.dmg.selected != dmgApp {
		t.Fatalf("pressing the app selected %q", e.dmg.selected)
	}
	dmgPointer(t, e, fluidui.PointerMove, start.X+10+60, start.Y+5+40, fluidui.Modifiers{Alt: true})
	dmgPointer(t, e, fluidui.PointerRelease, start.X+10+60, start.Y+5+40, fluidui.Modifiers{Alt: true})
	e.Tick()
	want := dmgdesign.Point{X: start.X + 60, Y: start.Y + 40}
	if got := savedDesign(t, config).App; got != want {
		t.Fatalf("dragged to %v, want %v", got, want)
	}
	if got := lookup(t, e, "target:dmg:places").Text; !strings.HasPrefix(got, "App 228, 204") {
		t.Errorf("the page says %q", got)
	}

	// Near the other icon's row it snaps into line, and says so with a guide.
	other := e.dmg.design.Applications
	dmgPointer(t, e, fluidui.PointerPress, want.X, want.Y, fluidui.Modifiers{})
	dmgPointer(t, e, fluidui.PointerMove, want.X, other.Y+3, fluidui.Modifiers{})
	if !e.dmg.guideY || e.dmg.design.App.Y != other.Y {
		t.Fatalf("at %v with the other at %v, guide %v", e.dmg.design.App, other, e.dmg.guideY)
	}
	// Dragged out of the window it stops at the edge, whole.
	dmgPointer(t, e, fluidui.PointerMove, -500, 5000, fluidui.Modifiers{})
	dmgPointer(t, e, fluidui.PointerRelease, -500, 5000, fluidui.Modifiers{})
	e.Tick()
	design := savedDesign(t, config)
	if design.App != (dmgdesign.Point{X: 48, Y: design.ContentHeight() - 48 - design.LabelHeight()}) {
		t.Fatalf("dragged out to %v", design.App)
	}

	// The arrow keys move the selected icon, and stop at the edge as well.
	key := lookup(t, e, dmgPreview).OnKey
	if !key(fluidui.KeyRight, fluidui.Modifiers{}) || !key(fluidui.KeyUp, fluidui.Modifiers{Shift: true}) {
		t.Fatal("the arrow keys were not taken")
	}
	e.Tick()
	if got := savedDesign(t, config).App; got != (dmgdesign.Point{X: 49, Y: design.App.Y - 10}) {
		t.Fatalf("nudged to %v", got)
	}
	for range 60 {
		lookup(t, e, dmgPreview).OnKey(fluidui.KeyLeft, fluidui.Modifiers{Shift: true})
	}
	if got := savedDesign(t, config).App.X; got != 48 {
		t.Fatalf("nudged out to %d", got)
	}

	// Undo goes back a change at a time, and a cancelled drag is not one.
	before := savedDesign(t, config).App
	dmgPointer(t, e, fluidui.PointerPress, before.X, before.Y, fluidui.Modifiers{})
	dmgPointer(t, e, fluidui.PointerMove, before.X+90, before.Y, fluidui.Modifiers{Alt: true})
	dmgPointer(t, e, fluidui.PointerCancel, before.X+90, before.Y, fluidui.Modifiers{})
	if e.dmg.design.App != before {
		t.Fatalf("a cancelled drag left it at %v", e.dmg.design.App)
	}
	e.Tick()
	lookup(t, e, "target:dmg:undo").OnEvent(fluidui.Event{Type: fluidui.Click})
	e.Tick()
	if got := savedDesign(t, config).App.X; got != 49 {
		t.Fatalf("undo left it at %d", got)
	}
	lookup(t, e, "target:dmg:redo").OnEvent(fluidui.Event{Type: fluidui.Click})
	if got := savedDesign(t, config).App.X; got != 48 {
		t.Fatalf("redo left it at %d", got)
	}
}

func TestTheDesignersControlsAreSavedAndResetGoesBack(t *testing.T) {
	e, config := dmgFixture(t)
	openPage(t, e, pageDiskImage)
	// A number is committed as its field commits it.
	commit := func(id string, value float64) {
		t.Helper()
		lookup(t, e, id+"::input")
		lookup(t, e, id).OnEvent(fluidui.Event{Type: fluidui.Commit, ID: id, Value: fluidui.NumberValue{Number: value}})
		e.Tick()
	}
	commit("target:dmg:width", 300)
	commit("target:dmg:icon-size", 128)
	commit("target:dmg:text-size", 99)
	design := savedDesign(t, config)
	if design.WindowWidth != 300 || design.IconSize != 128 || design.TextSize != dmgdesign.MaxTextSize {
		t.Fatalf("saved %+v", design)
	}
	// A narrower window brings its icons in with it.
	if design.Applications.X != 300-64 {
		t.Fatalf("Applications is at %v in a window 300 wide", design.Applications)
	}

	lookup(t, e, "target:dmg:kind:"+dmgdesign.Solid).OnEvent(fluidui.Event{Type: fluidui.Click})
	e.Tick()
	// A colour is typed into the picker's field: the window follows it as it is
	// typed, and it is saved when the field is left.
	lookup(t, e, "target:dmg:color:swatch")
	hex := lookup(t, e, "target:dmg:color:hex")
	hex.OnEvent(fluidui.Event{Type: fluidui.Change, ID: hex.ID, Value: "#336699"})
	if e.dmg.design.Look.Color != "#336699" || savedDesign(t, config).BackgroundColor == "#336699" {
		t.Fatalf("while typing the window shows %s", e.dmg.design.Look.Color)
	}
	hex.OnEvent(fluidui.Event{Type: fluidui.Commit, ID: hex.ID})
	e.Tick()
	design = savedDesign(t, config)
	if design.Background != "" || design.BackgroundColor != "#336699" {
		t.Fatalf("a colour saved as %q and %q", design.Background, design.BackgroundColor)
	}

	lookup(t, e, "target:dmg:kind:"+dmgdesign.Image).OnEvent(fluidui.Event{Type: fluidui.Click})
	e.Tick()
	if got := savedDesign(t, config).Background; got != "art/backdrop.png" {
		t.Fatalf("the picture the project had is %q", got)
	}
	chosen := filepath.Join(t.TempDir(), "new.png")
	file, err := os.Create(chosen)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	file.Close()
	e.OnChooseImage = func(use func(string)) { use(chosen) }
	lookup(t, e, "target:dmg:choose").OnEvent(fluidui.Event{Type: fluidui.Click})
	e.Tick()
	want, _ := os.ReadFile(chosen)
	if got, _ := os.ReadFile(filepath.Join(filepath.Dir(config), "art", "backdrop.png")); string(got) != string(want) {
		t.Fatal("the chosen picture is not where the design names it")
	}
	if got := lookup(t, e, "target:dmg:picture-note").Text; !strings.Contains(got, "8 × 8") {
		t.Errorf("the page says %q of a small picture", got)
	}

	lookup(t, e, "target:dmg:reset").OnEvent(fluidui.Event{Type: fluidui.Click})
	e.Tick()
	design = savedDesign(t, config)
	fresh := dmgdesign.Default()
	if design.WindowWidth != fresh.WindowWidth || design.IconSize != fresh.IconSize || design.App != fresh.App || design.Applications != fresh.Applications || design.BackgroundColor != dmgdesign.DefaultColor || design.Background != "" {
		t.Fatalf("reset to %+v", design)
	}
	if string(design.Other["volume_icon"]) != `"art/volume.icns"` {
		t.Fatal("reset dropped the volume's icon, which is not the designer's")
	}
}

func TestTheDesignerFitsTheSmallestWindow(t *testing.T) {
	e, _ := dmgFixture(t)
	size := fluidui.Rect{W: 900, H: 600}
	for _, kind := range []string{dmgdesign.Solid, dmgdesign.Gradient, dmgdesign.Image} {
		e.ShowTargets(pageDiskImage)
		layoutEditor(t, e, size)
		layoutEditor(t, e, size)
		lookup(t, e, "target:dmg:kind:"+kind).OnEvent(fluidui.Event{Type: fluidui.Click})
		e.Tick()
		layoutEditor(t, e, size)
		form, _ := e.UI.Bounds(targetsForm)
		stage, _ := e.UI.Bounds(dmgPreview)
		if stage.W < 200 || stage.H < 160 {
			t.Fatalf("%s: the window has %+v", kind, stage)
		}
		for _, w := range e.UI.Inspect() {
			if !strings.HasPrefix(w.ID, "target:") || strings.Contains(w.ID, ":popover") || strings.Contains(w.ID, ":viewport") || strings.Contains(w.ID, ":body") {
				continue
			}
			b, ok := e.UI.Bounds(w.ID)
			if !ok || b.W <= 0 {
				continue
			}
			if b.X < form.X-1 || b.X+b.W > form.X+form.W+1 {
				t.Errorf("%s: %s runs from %.0f to %.0f in a page from %.0f to %.0f", kind, w.ID, b.X, b.X+b.W, form.X, form.X+form.W)
			}
		}
	}
}

func TestFilesTheManifestAddsGoIntoTheDesignWithTheRest(t *testing.T) {
	root := t.TempDir()
	config := filepath.Join(root, wakeConfigName)
	text := strings.Replace(dmgProject, "    volume_icon: art/volume.icns\n", "    files:\n      Read Me: README.md\n      Licence: LICENSE\n", 1) + "  deb:\n    maintainer: me\n"
	if err := os.WriteFile(config, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	kept, err := manifestDiskImage(config)
	if err != nil {
		t.Fatal(err)
	}
	if string(kept["files"]) != `"Licence=LICENSE,Read Me=README.md"` {
		t.Fatalf("files are %s", kept["files"])
	}
	if err := nameDiskImage(config, dmgdesign.File); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(config)
	want := "packages:\n  dmg:\n    template: \"build/darwin/dmg.json\"\n  deb:\n    maintainer: me\n"
	if !strings.HasSuffix(string(data), want) {
		t.Fatalf("the manifest ends:\n%s", data)
	}
}

func TestATaskfileProjectKeepsItsPictureSlot(t *testing.T) {
	facts := targetFacts{configPath: "/somewhere/build/config.yml"}
	if diskImageOffered(facts) {
		t.Fatal("a Taskfile project has no template to name a design with")
	}
}

// Finder writes the names in black in Light mode, so a dark background gets a warning
// and a light one does not.
func TestADarkBackgroundSaysItsNamesAreHardToRead(t *testing.T) {
	e, _ := dmgFixture(t)
	openPage(t, e, pageDiskImage)
	for _, tc := range []struct {
		colour string
		warns  bool
	}{{"#1d3557", true}, {"#f8fafc", false}} {
		e.dmg.change(func(d *dmgdesign.Design) {
			d.Look.Type, d.Look.Color = dmgdesign.Solid, tc.colour
		})
		e.Tick()
		if _, shown := e.UI.Lookup("target:dmg:names"); shown != tc.warns {
			t.Fatalf("%s: the warning shows: %v", tc.colour, shown)
		}
	}
}
