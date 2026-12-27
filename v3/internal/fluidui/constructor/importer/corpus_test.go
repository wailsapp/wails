package importer_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/importer"
	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

var update = flag.Bool("update", false, "rewrite the golden files")

func init() {
	if _, set := os.LookupEnv(features.FluidUIEnv); !set {
		os.Setenv(features.FluidUIEnv, "1")
	}
}

// corpus is every Constructor project in testdata/projects: the editor's starters,
// its examples, and the projects its walkthroughs and dogfood runs built.
func corpus(t *testing.T) map[string][]byte {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("testdata", "projects", "*.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no projects: %v", err)
	}
	projects := map[string][]byte{}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		projects[strings.TrimSuffix(filepath.Base(path), ".json")] = data
	}
	return projects
}

// viewFiles is a converted project as the views folder it would be.
func viewFiles(result *importer.Result) fstest.MapFS {
	files := fstest.MapFS{}
	for name, data := range result.Files {
		files[name] = &fstest.MapFile{Data: data}
	}
	return files
}

// Every project in the corpus converts into views that load as wails3 edit check
// loads them, and nothing the check would find is left to find.
func TestEveryProjectConvertsToViewsThatLoad(t *testing.T) {
	totals := map[importer.Kind]int{}
	for _, name := range slices.Sorted(maps.Keys(corpus(t))) {
		data := corpus(t)[name]
		t.Run(name, func(t *testing.T) {
			result, err := importer.Convert(data, nil, importer.Options{Name: "Starter"})
			if err != nil {
				t.Fatal(err)
			}
			for _, note := range result.Notes {
				totals[note.Kind]++
				if note.Kind == importer.Invalid {
					t.Errorf("left invalid: %s", note)
				}
			}
			files := viewFiles(result)
			for _, file := range result.Views {
				page, err := view.LoadView(files, file, view.NewBindings())
				if err != nil {
					t.Errorf("%s does not load: %v", file, err)
					continue
				}
				for _, warning := range page.Warnings() {
					t.Errorf("%s warns: %s", file, warning)
				}
			}
		})
	}
	var lines []string
	for _, kind := range slices.Sorted(maps.Keys(totals)) {
		lines = append(lines, fmt.Sprintf("%s %d", kind, totals[kind]))
	}
	t.Logf("notes over the corpus: %s", strings.Join(lines, ", "))
}

// Converting a project twice gives the same bytes, so a converted project can be
// checked in and converted again without a diff.
func TestConvertingTwiceGivesTheSameBytes(t *testing.T) {
	for name, data := range corpus(t) {
		first, err := importer.Convert(data, nil, importer.Options{Name: "Starter"})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		second, err := importer.Convert(data, nil, importer.Options{Name: "Starter"})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !maps.EqualFunc(first.Files, second.Files, bytes.Equal) || !slices.Equal(first.Notes, second.Notes) {
			t.Errorf("%s converts differently the second time", name)
		}
	}
}

// goldenProjects are the projects whose converted files, notes and headless layout
// are kept, converted as wails3 edit import converts them, tables and Database forms
// included: a starter, an example with a database, a multi-window project with menus
// and window settings, and walkthrough and dogfood projects that use most of what a
// Table and a Database form can do.
var goldenProjects = []string{"template-dashboard", "example-contacts", "settings-hub", "example-pomodoro", "walkthrough-cafe", "dogfood18-charity",
	"dogfood19-cafe", "dogfood18-helpdesk", "dogfood20-hire"}

// recordedAt are the clocks the source Constructor recorded its dogfood apps' values
// at, which the golden layouts are drawn at so that a stat of today's rows shows what
// it showed. Another project is drawn at the later of them.
var recordedAt = map[string]time.Time{
	"dogfood18-charity":  time.Date(2026, 3, 18, 10, 30, 0, 0, time.UTC),
	"dogfood18-helpdesk": time.Date(2026, 3, 18, 10, 30, 0, 0, time.UTC),
}

// clockFor pins the data logic's clock, which a where's now reads, at the time a
// project's values were recorded at.
func clockFor(t *testing.T, name string) {
	at, ok := recordedAt[name]
	if !ok {
		at = time.Date(2026, 12, 26, 14, 0, 0, 0, time.UTC)
	}
	t.Cleanup(datalogic.SetClock(func() time.Time { return at }))
}

func TestGoldenProjects(t *testing.T) {
	projects := corpus(t)
	for _, name := range goldenProjects {
		t.Run(name, func(t *testing.T) {
			clockFor(t, name)
			result, err := importer.Convert(projects[name], nil, importer.Options{Name: "Starter", Data: importer.NewObjects()})
			if err != nil {
				t.Fatal(err)
			}
			folder := filepath.Join("testdata", "golden", name)
			got := map[string][]byte{}
			for file, data := range result.Files {
				got[filepath.FromSlash(file)] = data
			}
			notes, err := json.MarshalIndent(result.Notes, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			got["notes.json"] = append(notes, '\n')
			files := viewFiles(result)
			for _, file := range result.Views {
				got[strings.TrimSuffix(file, viewdoc.ViewFileSuffix)+".layout.txt"] = []byte(anyHost(layout(t, files, file)))
			}
			compareGolden(t, folder, got)
		})
	}
}

// anyHost is a layout with what a system-info control reads from the machine drawing
// it, its platform, architecture and Go version, written as <os>, <arch> and <go>, so
// that a golden layout holds on every machine.
func anyHost(layout string) string {
	platform := runtime.GOOS
	if platform == "darwin" {
		platform = "macos"
	}
	return strings.NewReplacer("os · "+platform, "os · <os>", "arch · "+runtime.GOARCH, "arch · <arch>", "version · "+runtime.Version(), "version · <go>").Replace(layout)
}

// layout shows a view headless and lists what it drew: each widget of the view, its
// kind and its text, indented by its parent.
func layout(t *testing.T, files fstest.MapFS, file string) string {
	t.Helper()
	widgets, window := drawn(t, files, file)
	nodes := map[string]bool{}
	window.Root.Walk(func(n *viewdoc.Node) bool {
		nodes[viewdoc.WidgetID(n.ID)] = true
		return true
	})
	parents := map[string]string{}
	for _, widget := range widgets {
		parents[widget.ID] = widget.Parent
	}
	depth := map[string]int{}
	var out strings.Builder
	for _, widget := range widgets {
		if !nodes[widget.ID] {
			continue
		}
		level := 0
		for parent := widget.Parent; parent != ""; parent = parents[parent] {
			if above, ok := depth[parent]; ok {
				level = above + 1
				break
			}
		}
		depth[widget.ID] = level
		laidOut := "laid out"
		if widget.Bounds.W <= 0 && widget.Bounds.H <= 0 {
			laidOut = "no size"
		}
		if widget.Hidden {
			laidOut = "hidden"
		}
		fmt.Fprintf(&out, "%s%s %s %q (%s)%s\n", strings.Repeat("  ", level), strings.TrimPrefix(widget.ID, viewdoc.WidgetID("")), widget.Kind, widget.Text, laidOut, shownInside(widgets, parents, nodes, widget.ID))
	}
	return out.String()
}

// seeded is a views folder whose data objects seed their samples, so that a view
// drawn over a fresh database shows the rows the canvas shows, and a stat adds them
// up.
func seeded(t *testing.T, files fstest.MapFS) fstest.MapFS {
	t.Helper()
	out := maps.Clone(files)
	for name, file := range files {
		if !strings.HasPrefix(name, dataobject.Folder+"/") || !strings.HasSuffix(name, dataobject.Extension) {
			continue
		}
		object, err := dataobject.Parse(strings.TrimSuffix(filepath.Base(name), dataobject.Extension), file.Data)
		if err != nil {
			t.Fatal(err)
		}
		object.Seed = len(object.Samples) > 0
		data, err := dataobject.Marshal(object)
		if err != nil {
			t.Fatal(err)
		}
		out[name] = &fstest.MapFile{Data: data}
	}
	return out
}

// drawn shows a view headless, over a fresh database its samples seed, and returns
// what it drew and its window.
func drawn(t *testing.T, files fstest.MapFS, file string) ([]fluidui.WidgetInfo, *viewdoc.Window) {
	t.Helper()
	b := view.NewBindings()
	openData(t, b)
	page, err := view.LoadView(seeded(t, files), file, b)
	if err != nil {
		t.Fatal(err)
	}
	var project viewdoc.Project
	if err := json.Unmarshal(files[file].Data, &project); err != nil {
		t.Fatal(err)
	}
	window := project.Windows[0]
	host := fluidui.NewUI()
	renderer, err := testrender.New(window.Width, window.Height, 1, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { renderer.Close() })
	t.Cleanup(host.Close)
	host.MeasureWidget = renderer.MeasureWidget
	host.Viewport = fluidui.Rect{W: float64(window.Width), H: float64(window.Height)}
	if err := host.AddTree(fluidui.FlexColumn(page.Element("shown")).ID("host").Size(float64(window.Width), float64(window.Height))); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		host.Flush()
		if err := host.Layout(host.Viewport); err != nil {
			t.Fatal(err)
		}
		host.Update(0)
	}
	return host.Inspect(), window
}

// shownInside is the text of the widgets a node's component drew inside it, which
// are not nodes of their own: a stat's value, a table's cells, a select's choice.
func shownInside(widgets []fluidui.WidgetInfo, parents map[string]string, nodes map[string]bool, id string) string {
	var texts []string
	for _, widget := range widgets {
		if nodes[widget.ID] || widget.Text == "" || widget.Hidden {
			continue
		}
		owner := widget.Parent
		for owner != "" && !nodes[owner] {
			owner = parents[owner]
		}
		if owner == id {
			texts = append(texts, widget.Text)
		}
	}
	if len(texts) == 0 {
		return ""
	}
	shown := strings.Join(texts, " | ")
	if runes := []rune(shown); len(runes) > 120 {
		shown = string(runes[:119]) + "…"
	}
	return " shows " + strconv.Quote(shown)
}

func compareGolden(t *testing.T, folder string, got map[string][]byte) {
	t.Helper()
	if *update {
		if err := os.RemoveAll(folder); err != nil {
			t.Fatal(err)
		}
		for name, data := range got {
			path := filepath.Join(folder, name)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, data, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return
	}
	want := map[string][]byte{}
	err := filepath.WalkDir(folder, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if err == nil {
			relative, _ := filepath.Rel(folder, path)
			want[relative] = data
		}
		return err
	})
	if err != nil {
		t.Fatalf("%v (run go test -update to write the golden files)", err)
	}
	for _, name := range slices.Sorted(maps.Keys(got)) {
		if _, ok := want[name]; !ok {
			t.Errorf("%s is new (run go test -update)", name)
		} else if !bytes.Equal(got[name], want[name]) {
			t.Errorf("%s differs from its golden file (run go test -update and review the diff)\n%s", name, firstDifference(want[name], got[name]))
		}
	}
	for name := range want {
		if _, ok := got[name]; !ok {
			t.Errorf("%s is no longer written", name)
		}
	}
}

func firstDifference(want, got []byte) string {
	wantLines, gotLines := strings.Split(string(want), "\n"), strings.Split(string(got), "\n")
	for i := range max(len(wantLines), len(gotLines)) {
		var w, g string
		if i < len(wantLines) {
			w = wantLines[i]
		}
		if i < len(gotLines) {
			g = gotLines[i]
		}
		if w != g {
			return fmt.Sprintf("line %d\nwant: %s\n got: %s", i+1, w, g)
		}
	}
	return ""
}
