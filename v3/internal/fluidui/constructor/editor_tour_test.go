package constructor

import (
	"cmp"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const tourHome = `{"version": 1, "requires": ["wails.native-views/1"], "name": "Home", "theme": {"family": "borealis", "mode": "light"},
 "windows": [{"id": "main", "name": "Home", "title": "Home", "width": 560, "height": 360,
  "root": {"id": "content", "type": "page", "props": {"padding": "32px", "gap": "16px"}, "children": [
   {"id": "title", "type": "heading", "props": {"text": "Hello", "level": 2}},
   {"id": "greet", "type": "button", "props": {"label": "Say hello"}},
   {"id": "count", "type": "button", "props": {"label": "Count"}},
   {"id": "start", "type": "button", "props": {"label": "Start"}}]}}]}`

const tourGo = "package views\n\n// Home is the state.\ntype Home struct{}\n\n// Greet answers the button.\nfunc (h *Home) Greet() error {\n\treturn nil\n}\n"

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// tourTest is a person with a project of their own, who starts the tour from it.
type tourTest struct {
	e        *Editor
	code     *fakeCode
	own      string // their project
	view     string // its view
	made     []ProjectRequest
	failMake error
	jobs     []*fakeJob
	script   []string
	saved    string // the Code step's text before anything was typed
	seq      uint64 // of what the app has recorded
}

func tourFixture(t *testing.T) *tourTest {
	t.Helper()
	t.Setenv(StateEnv, t.TempDir())
	viewdoc.UseProjectComponents(viewdoc.ProjectComponents{})
	t.Cleanup(func() { viewdoc.UseProjectComponents(nil) })
	base := t.TempDir()
	own := filepath.Join(base, "work", "theirs")
	writeTree(t, own, map[string]string{"go.mod": "module theirs\n", "views/notes.view.json": quickView, "views/notes.go": "package views\n", "build/config.yml": "version: '3'\n\ninfo:\n  productName: Theirs\n"})
	view := filepath.Join(own, "views", "notes.view.json")
	doc, err := Load(view)
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	if err := e.SetRecentProjectsFile(filepath.Join(base, "recent.json")); err != nil {
		t.Fatal(err)
	}
	e.SetPath(view)
	code := &fakeCode{t: t, dir: filepath.Join(own, "views"), checks: make(chan struct{}, 64), manifest: &ViewManifest{}, method: MethodCode{SourceLocation: SourceLocation{File: filepath.Join(own, "views", "notes.go"), Line: 1}, Source: "func (h *Home) Greet() error {\n\treturn nil\n}", Hash: "h1"}}
	code.file = FileCode{MethodCode: MethodCode{SourceLocation: code.method.SourceLocation, Source: tourGo, Hash: "f1"}}
	code.writeManifest()
	e.LoadViewManifest(code.dir)
	e.SetCode(code)
	f := &tourTest{e: e, code: code, own: own, view: view}
	e.tour.noWait = true
	e.OnTourProject = func(request ProjectRequest) {
		f.made = append(f.made, request)
		if f.failMake != nil {
			e.TourProjectFailed(f.failMake)
			return
		}
		path := request.Path()
		writeTree(t, path, map[string]string{"go.mod": "module " + request.Name + "\n", "views/home.view.json": tourHome, "views/home.go": tourGo, "build/config.yml": "version: '3'\n\ninfo:\n  productName: " + request.Name + "\n"})
		code.dir = filepath.Join(path, "views")
		code.manifest = &ViewManifest{Properties: []ViewProperty{{Name: "home.message", Type: viewdoc.KindString}}, Actions: []string{"home.greet"}}
		code.writeManifest()
		code.method.File = filepath.Join(path, "views", "home.go")
		code.file.File = code.method.File
		e.TourProgress([]string{"Copying the template"})
		e.TourProjectMade()
	}
	e.OnProjectChange = func(path string) { e.LoadViewManifest(filepath.Dir(path)) }
	e.OnRun = func() { f.start(RunJob) }
	e.OnPackage = func() { f.start(PackageJob) }
	e.OnStop = func() {
		for _, job := range f.jobs {
			job.done = true
		}
	}
	e.Workspace.Transition = fluidui.Transition{}
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	e.UseTour(TourOptions{Folder: filepath.Join(base, "home")})
	if err := os.MkdirAll(filepath.Join(base, "home"), 0o755); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *tourTest) start(kind JobKind) {
	job := &fakeJob{}
	f.jobs = append(f.jobs, job)
	f.e.StartJob(kind, job, "wails3 "+string(kind))
}

func (f *tourTest) job() *fakeJob { return f.jobs[len(f.jobs)-1] }

// pressInApp is a press of a control in the running app, as its recording reports it.
func (f *tourTest) pressInApp(t *testing.T, node string) {
	t.Helper()
	e := f.e
	if e.timeline.live == nil {
		e.timeline.live = viewtrace.NewLog(viewtrace.SessionCapacity)
		e.timeline.showLog(e.timeline.live, "")
	}
	f.seq++
	e.timeline.receiveRecords([]viewtrace.Record{{Seq: f.seq, Kind: viewtrace.KindEvent, Node: node, Event: "click"}}, 0)
	f.settle(t)
}

func (f *tourTest) step() string {
	if !f.e.tour.active {
		return ""
	}
	return f.e.tour.steps[f.e.tour.step].id
}

func (f *tourTest) settle(t *testing.T) {
	t.Helper()
	for range 4 {
		f.e.Tick()
		if err := f.e.UI.Layout(f.e.bounds); err != nil {
			t.Fatal(err)
		}
	}
}

func (f *tourTest) press(t *testing.T, id string) {
	t.Helper()
	f.settle(t)
	editorClick(t, f.e, id)
	f.settle(t)
}

func (f *tourTest) wantStep(t *testing.T, id string) {
	t.Helper()
	f.settle(t)
	if got := f.step(); got != id {
		t.Fatalf("on step %q, want %q; card says %q, status %q", got, id, f.e.tour.view.text, f.e.Status)
	}
}

// began starts the first tutorial and gets it to its first real step.
func (f *tourTest) began(t *testing.T) {
	t.Helper()
	f.e.StartTour()
	f.settle(t)
	f.settle(t)
	f.wantStep(t, tourFirstStep)
}

// beganWith starts the tutorial that has step, and gets it to its first real step.
func (f *tourTest) beganWith(t *testing.T, step string) tutorial {
	t.Helper()
	u, ok := tutorialWith(step)
	if !ok {
		t.Fatalf("no tutorial has %q", step)
	}
	f.e.StartTutorial(u.id)
	f.settle(t)
	f.settle(t)
	f.wantStep(t, u.steps[0])
	return u
}

// tourPerson does each step as a person does, in the real editor. Every step in the
// table needs a row here, so a new step cannot go unwalked.
var tourPerson = map[string]func(*testing.T, *tourTest){
	tourFirstStep: func(t *testing.T, f *tourTest) {
		e := f.e
		page := editorBounds(t, e, e.canvasRoot)
		dragTo(t, e, "palette:button", page.X+page.W/2, page.Y+page.H/2)
	},
	"label": func(t *testing.T, f *tourTest) { typeInto(t, f.e, "property:label", "Press me") },
	"size": func(t *testing.T, f *tourTest) {
		e := f.e
		f.press(t, "inspector:tab:Style")
		f.settle(t)
		w, ok := e.UI.Lookup("style:width::input")
		if !ok {
			t.Fatal("no Width field")
		}
		change(t, w, "240")
	},
	"run": func(t *testing.T, f *tourTest) {
		f.press(t, "editor:run-app")
		if !f.e.TourStatusNow().Waiting {
			t.Fatal("the card does not say it is working")
		}
		f.job().say(f.e, "task: [sync] wails3 edit sync", "task: [run] ./bin/app")
		f.settle(t)
		if key := f.e.tour.view.key; key != "run:try" || f.e.tour.view.secondary != "Show app" {
			t.Fatalf("with the app up the card is on %q, offering %q", key, f.e.tour.view.secondary)
		}
		f.pressInApp(t, cmp.Or(f.e.tour.record.Node, "greet"))
	},
	"wire": func(t *testing.T, f *tourTest) {
		e := f.e
		id := f.e.tour.record.Node
		e.Document.Select(id, false)
		e.revealed = id
		settleWiring(t, e)
		tray := openPins(t, e)
		row := tray.rows[slices.IndexFunc(tray.rows, func(r pinRow) bool { return r.pin.name == "click" })]
		e.UI.PointerMove(row.x, row.y)
		settleWiring(t, e)
		e.UI.PointerDown(row.x, row.y)
		e.UI.PointerMove(row.x+20, row.y+4)
		view := editorBounds(t, e, canvasScroll)
		x, y := view.X+8, view.Y+view.H-8
		e.UI.PointerMove(x, y)
		e.UI.PointerUp(x, y)
		f.settle(t)
		if e.code.quick == nil {
			t.Fatalf("nothing offered; status %q", e.Status)
		}
		if f.e.tour.view.key != "wire:action" {
			t.Fatalf("the card is on %q", f.e.tour.view.key)
		}
		// The card names what the menu says.
		if !strings.Contains(f.e.tour.view.text, "New…") {
			t.Fatalf("the card says %q", f.e.tour.view.text)
		}
		e.UI.KeyDown(fluidui.KeyEnter, false)
		f.settle(t)
	},
	"code": func(t *testing.T, f *tourTest) {
		e := f.e
		f.press(t, stageID(stageCode))
		if e.code.panel == nil {
			t.Fatalf("no code showing; status %q", e.Status)
		}
		typeInto(t, e, codeSource, strings.Replace(e.widgets[codeSource].Text, "return nil", tourGoLine+"\n\treturn nil", 1))
		f.settle(t)
		if got := e.tour.view.ids; len(got) != 1 || got[0] != "editor:save" {
			t.Fatalf("after typing it points at %v", got)
		}
		running := e.AppRunning()
		f.press(t, "editor:save")
		if !running {
			return // nothing to reload: saved is done
		}
		if f.step() != "code" {
			t.Fatal("moved on before the app reloaded")
		}
		f.job().say(e, "task: [sync] wails3 edit sync")
		f.settle(t)
		f.job().say(e, "task: [run] ./bin/app")
		f.settle(t)
		if v := e.tour.view; v.key != "code:reloaded" || v.busy || v.note != "Rebuilt and reloaded" {
			t.Fatalf("after the rebuild the card is on %q: %q", v.key, v.note)
		}
		f.pressInApp(t, e.tour.record.Node)
	},
	"enter": func(t *testing.T, f *tourTest) {
		e := f.e
		f.press(t, stageID(stageDesign))
		f.settle(t)
		if e.Document.Selected != f.e.tour.record.Node {
			f.press(t, viewdoc.WidgetID(f.e.tour.record.Node))
		}
		f.press(t, "inspector:tab:Motion")
		w, ok := e.UI.Lookup("inspector:motion:enter")
		if !ok {
			t.Fatal("no Enter")
		}
		w.OnEvent(fluidui.Event{Type: fluidui.Change, ID: w.ID, Value: "fadeInUp"})
	},
	"play": func(t *testing.T, f *tourTest) {
		f.press(t, "inspector:motion:replay")
		// It waits for the button to finish coming in.
		if f.e.motionPlay == nil && !f.e.UI.ReducedMotion {
			t.Fatal("nothing plays")
		}
		if f.e.motionPlay != nil {
			if f.step() != "play" || f.e.tour.view.key != "play:playing" {
				t.Fatalf("while it plays the card is on %q", f.e.tour.view.key)
			}
			f.e.motionPlay.steps, f.e.motionPlay.next = nil, time.Time{}
		}
	},
	"component": func(t *testing.T, f *tourTest) {
		e := f.e
		f.press(t, paletteNewComponent)
		if !e.wizard.open {
			t.Fatalf("no wizard; status %q", e.Status)
		}
		// The card goes on working over the wizard.
		if got := e.tour.view.ids; len(got) != 1 || got[0] != wizardNext {
			t.Fatalf("points at %v", got)
		}
		f.press(t, wizardNext)
		f.press(t, wizardNext)
		if e.component == nil || e.component.name != tourComponentName {
			t.Fatalf("component %+v; status %q", e.component, e.Status)
		}
		f.settle(t)
		if got := e.tour.view.ids; len(got) != 1 || got[0] != componentSave {
			t.Fatalf("points at %v, not at the component's own Save", got)
		}
		f.press(t, componentSave)
	},
	"place": func(t *testing.T, f *tourTest) {
		e := f.e
		f.press(t, stageID(stageDesign))
		page := editorBounds(t, e, e.canvasRoot)
		dragTo(t, e, "palette:"+tourComponentType(e), page.X+page.W/2, page.Y+page.H-40)
	},
	"timeline": func(t *testing.T, f *tourTest) {
		e := f.e
		f.press(t, stageID(stageTest))
		f.settle(t)
		// The button was pressed in the app in the Code step, which left its mark.
		f.pressInApp(t, "greet")
		if f.e.tour.view.key != "timeline:pick" {
			t.Fatalf("the card is on %q", f.e.tour.view.key)
		}
		// A mark of the other button is not the one asked for.
		e.timeline.selectRecord(e.timeline.lastClick("greet"))
		f.settle(t)
		if f.e.tour.view.key != "timeline:other" {
			t.Fatalf("with another control's mark the card is on %q", f.e.tour.view.key)
		}
		f.press(t, "editor:timeline-only-control")
		if f.step() != "timeline" {
			t.Fatal("only another control counted")
		}
		e.timeline.selectRecord(e.timeline.lastClick(e.tour.record.Node))
		f.settle(t)
		f.press(t, "editor:timeline-only-control")
	},
	"name": func(t *testing.T, f *tourTest) {
		e := f.e
		f.press(t, stageID(stageDeploy))
		f.settle(t)
		w, ok := e.UI.Lookup("settings:productName")
		if !ok {
			t.Fatalf("no name field; status %q", e.Status)
		}
		w.Text = "Press Me"
		w.OnEvent(fluidui.Event{Type: fluidui.Commit, ID: w.ID})
	},
	"package": func(t *testing.T, f *tourTest) {
		e := f.e
		running := e.AppRunning()
		f.press(t, deployPackage)
		f.wantStep(t, "package")
		if running {
			// Packaging waits for the running app to stop, and the card says where.
			if got := e.tour.view.ids; len(got) != 1 || got[0] != "editor:console-action" {
				t.Fatalf("with the app running it points at %v", got)
			}
			f.press(t, "editor:console-action")
			f.settle(t)
		}
		if e.console.kind != PackageJob {
			t.Fatalf("not packaging: %s", e.console.headline)
		}
		if got := e.tour.view.ids; len(got) != 1 || got[0] != pipelineGraph {
			t.Fatalf("while packaging it points at %v", got)
		}
		f.job().end(e, nil)
	},
}

func TestEveryStepHasAConditionAndWordsAndIsWalked(t *testing.T) {
	seen := map[string]bool{}
	for i, s := range tourStepTable {
		if s.id == "" || seen[s.id] {
			t.Fatalf("step %d has id %q", i, s.id)
		}
		seen[s.id] = true
		if s.title == "" {
			t.Errorf("%s has no title", s.id)
		}
		if s.id == "project" || s.id == tourFinish { // the end says what its tutorial made
			continue
		}
		if s.text == "" || len(s.text) > 240 {
			t.Errorf("%s says %d characters", s.id, len(s.text))
		}
		if s.done == nil && !s.ack {
			t.Errorf("%s has no condition", s.id)
		}
		if s.id != tourFinish && tourPerson[s.id] == nil {
			t.Errorf("%s is never walked", s.id)
		}
	}
}

func TestEveryTutorialByDoingIt(t *testing.T) {
	skipSlow(t)
	f := tourFixture(t)
	before := snapshotTree(t, f.own)
	for i, u := range tutorials {
		f.e.StartTutorial(u.id)
		f.settle(t)
		f.settle(t)
		if len(f.made) != i+1 || f.made[i].Template != u.template || !f.e.tour.inProject() {
			t.Fatalf("%s: made %+v, open %s", u.id, f.made, f.e.Path)
		}
		for _, id := range u.steps {
			f.wantStep(t, id)
			tourPerson[id](t, f)
			f.settle(t)
			if f.step() == id {
				t.Fatalf("%s/%s did not move on by itself; card says %q, status %q", u.id, id, f.e.tour.view.text, f.e.Status)
			}
		}
		f.wantStep(t, tourFinish)
		if !strings.Contains(f.e.tour.view.text, u.made) {
			t.Fatalf("%s: the finish says %+v", u.id, f.e.tour.view)
		}
		if next, ok := u.next(); ok && f.e.tour.view.primary != "Next: "+next.title {
			t.Fatalf("%s: the finish offers %q", u.id, f.e.tour.view.primary)
		}
		f.e.tour.finish()
		f.settle(t)
		if f.e.TourRunning() || !f.e.tour.done(u.id) {
			t.Fatalf("%s: running %v, done %v", u.id, f.e.TourRunning(), f.e.tour.done(u.id))
		}
		if !slices.Contains(readTourRecord(tourStateFilePath()).Done, u.id) {
			t.Fatalf("%s: finishing was not remembered", u.id)
		}
		// The app from one tutorial is stopped before the next, as Run on another project does.
		f.e.OnStop()
		f.settle(t)
		f.e.console.ended = time.Now().Add(-time.Minute) // a person takes longer than the guard on Run
	}
	if diff := diffTree(before, snapshotTree(t, f.own)); diff != "" {
		t.Fatalf("their project changed: %s", diff)
	}
}

func snapshotTree(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		files[path] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func diffTree(a, b map[string]string) string {
	for path, text := range a {
		if b[path] != text {
			return path
		}
	}
	for path := range b {
		if _, known := a[path]; !known {
			return "new " + path
		}
	}
	return ""
}

func TestThePracticeProjectGoesNowhereAnythingIs(t *testing.T) {
	f := tourFixture(t)
	name := "tutorial-" + tutorials[0].id
	there := filepath.Join(f.e.tour.options.Folder, tutorialFolder, name)
	writeTree(t, there, map[string]string{"keep.txt": "mine"})
	f.began(t)
	if got := f.made[0]; got.Name != name+"-2" || got.Folder != filepath.Dir(there) {
		t.Fatalf("made %+v", got)
	}
	if data, err := os.ReadFile(filepath.Join(there, "keep.txt")); err != nil || string(data) != "mine" {
		t.Fatal("what was there has changed")
	}
}

func TestAFolderInsideTheirProjectIsNeverUsed(t *testing.T) {
	f := tourFixture(t)
	f.e.tour.options.Folder = filepath.Join(f.own, "views")
	f.began(t)
	if insideFolder(f.made[0].Path(), f.own) {
		t.Fatalf("made in %s", f.made[0].Path())
	}
}

func TestBackHoldsADoneStepUntilNext(t *testing.T) {
	f := tourFixture(t)
	f.began(t)
	tourPerson[tourFirstStep](t, f)
	f.wantStep(t, "label")
	f.press(t, tourBack)
	f.wantStep(t, tourFirstStep)
	if f.e.tour.view.primary != "Next" {
		t.Fatalf("the card offers %q", f.e.tour.view.primary)
	}
	f.settle(t)
	f.wantStep(t, tourFirstStep)
	f.press(t, tourPrimary)
	f.wantStep(t, "label")
}

func TestSkipLeavesWhatTheNextStepsNeed(t *testing.T) {
	f := tourFixture(t)
	f.began(t)
	f.press(t, tourSkip)
	f.wantStep(t, "label")
	node := f.e.tour.record.Node
	if node == "" || f.e.Document.Node(node) == nil {
		t.Fatalf("no button after skipping: %+v", f.e.tour.record)
	}
	f.press(t, tourSkip) // label
	f.press(t, tourSkip) // size
	f.wantStep(t, "run")
	f.press(t, tourSkip) // run, with no app
	f.wantStep(t, tourFinish)
	if got := f.e.tour.record.Skipped; len(got) != 4 {
		t.Fatalf("skipped %v", got)
	}
	f.e.tour.finish()
	// Do it for me on the wire writes a method of its own, as New… does.
	f.beganWith(t, "wire")
	if f.e.tour.view.secondary != "Do it for me" {
		t.Fatalf("the wire step offers %q", f.e.tour.view.secondary)
	}
	f.press(t, tourSkip)
	f.wantStep(t, "code")
	events, _ := f.e.Document.Node(f.e.tour.record.Node).Events()
	if events["click"] == "" {
		t.Fatalf("not wired: %v", events)
	}
	f.e.tour.finish()
	f.beganWith(t, "timeline")
	f.e.ShowStage(stageTest)
	f.e.tour.step = f.e.tour.index("timeline")
	f.settle(t)
	if f.e.tour.view.key != "timeline:run" {
		t.Fatalf("with no app the card is on %q", f.e.tour.view.key)
	}
}

func TestLeaveAndComeBackToTheSameStep(t *testing.T) {
	f := tourFixture(t)
	f.began(t)
	tourPerson[tourFirstStep](t, f)
	f.wantStep(t, "label")
	project := f.e.tour.record.Project
	if err := f.e.saveProjectForTest(); err != nil {
		t.Fatal(err)
	}
	f.press(t, tourLeave)
	f.settle(t)
	if f.e.TourRunning() || !f.e.widgets[tourLayer].Hidden {
		t.Fatal("the card is still up")
	}
	if f.e.Path != f.view {
		t.Fatalf("not back in their project: %s", f.e.Path)
	}
	// Later, and in a new session.
	again := readTourRecord(tourStateFilePath())
	if !again.Left || again.Step != "label" || again.Project != project {
		t.Fatalf("remembered %+v", again)
	}
	f.e.tour.tourState = tourState{noWait: true}
	f.e.UseTour(TourOptions{Folder: filepath.Dir(project)})
	f.settle(t)
	if f.e.TourRunning() {
		t.Fatal("it came back by itself after they left it")
	}
	if f.e.tour.entry() != "Continue: "+tutorials[0].title {
		t.Fatalf("offered as %q", f.e.tour.entry())
	}
	f.e.RunMenuCommand("tour")
	f.settle(t)
	f.settle(t)
	f.wantStep(t, "label")
	if len(f.made) != 1 {
		t.Fatalf("made %d projects", len(f.made))
	}
	if !f.e.tour.inProject() {
		t.Fatalf("open: %s", f.e.Path)
	}
}

func (e *Editor) saveProjectForTest() error { return e.SaveProject(e.Path) }

func TestClosingMidTourResumesWhenItsProjectOpens(t *testing.T) {
	f := tourFixture(t)
	f.began(t)
	tourPerson[tourFirstStep](t, f)
	f.wantStep(t, "label")
	if err := f.e.saveProjectForTest(); err != nil {
		t.Fatal(err)
	}
	f.e.tour.tourState = tourState{noWait: true}
	f.e.widgets[tourLayer].Hidden = true
	f.e.UseTour(TourOptions{})
	f.wantStep(t, "label")
}

func TestAProjectThatHasGoneMeansStartingAgain(t *testing.T) {
	f := tourFixture(t)
	f.began(t)
	if err := f.e.saveProjectForTest(); err != nil {
		t.Fatal(err)
	}
	project := f.e.tour.record.Project
	f.press(t, tourLeave)
	f.settle(t)
	if err := os.RemoveAll(project); err != nil {
		t.Fatal(err)
	}
	if f.e.tour.entry() != "Tutorials…" {
		t.Fatalf("offered as %q", f.e.tour.entry())
	}
	f.began(t)
	if len(f.made) != 2 {
		t.Fatalf("made %d", len(f.made))
	}
}

func TestATargetThatMovesIsFollowedAndAnAutoHiddenPanelComesOut(t *testing.T) {
	f := tourFixture(t)
	f.began(t)
	e := f.e
	holes := func() fluidui.Rect {
		t.Helper()
		f.settle(t)
		if len(e.tour.holes) == 0 {
			t.Fatalf("nothing is lit; card says %q %q", e.tour.view.text, e.tour.view.note)
		}
		return e.tour.holes[0]
	}
	wide := holes()
	if b := editorBounds(t, e, "palette:button"); !wide.Inset(1).Contains(b.X+b.W/2, b.Y+b.H/2) {
		t.Fatalf("lit %+v, button at %+v", wide, b)
	}
	layoutEditor(t, e, fluidui.Rect{W: 900, H: 600})
	small := holes()
	if b := editorBounds(t, e, "palette:button"); !small.Contains(b.X+b.W/2, b.Y+b.H/2) {
		t.Fatalf("at 900x600 lit %+v, button at %+v", small, b)
	}
	card := editorBounds(t, e, tourCard)
	if card.X < 0 || card.Y < 0 || card.X+card.W > 900 || card.Y+card.H > 600 {
		t.Fatalf("the card is off the window: %+v", card)
	}
	if overlaps(card, small) {
		t.Fatalf("the card covers its target: %+v over %+v", card, small)
	}
	if err := e.Workspace.SetAutoHide("library", true); err != nil {
		t.Fatal(err)
	}
	f.settle(t)
	e.UI.AnimationTime += 5
	e.tour.revealed = time.Time{}
	f.settle(t)
	got := holes()
	if b := editorBounds(t, e, "palette:button"); !got.Contains(b.X+b.W/2, b.Y+b.H/2) {
		t.Fatalf("auto-hidden: lit %+v, button at %+v", got, b)
	}
}

func TestATargetOutOfSightOffersToShowIt(t *testing.T) {
	f := tourFixture(t)
	f.began(t)
	e := f.e
	e.showLibraryTab("Layers")
	f.settle(t)
	if e.tour.view.primary != "Show me" {
		t.Fatalf("the card says %+v", e.tour.view)
	}
	f.press(t, tourPrimary)
	f.settle(t)
	if len(e.tour.holes) == 0 || e.tour.view.primary == "Show me" {
		t.Fatalf("not put right: %+v", e.tour.view)
	}
}

func TestWanderingOffIsOfferedTheWayBack(t *testing.T) {
	f := tourFixture(t)
	f.began(t)
	e := f.e
	f.press(t, stageID(stageCode))
	if e.tour.view.primary != "Take me there" || !slices.Contains(e.tour.view.ids, stageID(stageDesign)) {
		t.Fatalf("the card says %+v", e.tour.view)
	}
	f.press(t, tourPrimary)
	if e.stage != stageDesign {
		t.Fatalf("on %s", e.stage)
	}
	// Doing the step from somewhere else still counts.
	e.ShowStage(stageCode)
	e.onDesign(func() { fillButton(e, &e.tour.record) })
	f.wantStep(t, "label")
}

func TestAnotherProjectIsLeftAloneAndTheCardOffersTheWayBack(t *testing.T) {
	f := tourFixture(t)
	f.began(t)
	e := f.e
	if err := e.saveProjectForTest(); err != nil {
		t.Fatal(err)
	}
	before := snapshotTree(t, f.own)
	if err := e.OpenProject(f.view); err != nil {
		t.Fatal(err)
	}
	f.settle(t)
	if e.tour.view.primary != "Back to the tutorial" {
		t.Fatalf("the card says %+v", e.tour.view)
	}
	// A control of theirs satisfies nothing, and Skip step fills in nothing.
	e.selectNode("page")
	e.insert("button")
	f.settle(t)
	f.wantStep(t, tourFirstStep)
	f.press(t, tourSkip)
	if e.Document.Dirty() && len(e.Document.CurrentWindow().Root.Children) != 4 {
		t.Fatalf("skip changed their project: %d", len(e.Document.CurrentWindow().Root.Children))
	}
	e.Document.Undo()
	f.settle(t)
	if diff := diffTree(before, snapshotTree(t, f.own)); diff != "" {
		t.Fatalf("their project changed: %s", diff)
	}
	f.press(t, tourPrimary)
	f.settle(t)
	if !e.tour.inProject() {
		t.Fatalf("still in %s", e.Path)
	}
}

// withTutorials puts the tutorials' practice projects among the Start screen's templates.
func (f *startFixture) settle(t *testing.T) {
	t.Helper()
	for range 4 {
		f.e.Tick()
		if err := f.e.UI.Layout(f.e.bounds); err != nil {
			t.Fatal(err)
		}
	}
}

func (f *startFixture) withTutorials(t *testing.T) {
	t.Helper()
	view := f.e.start.Templates[0].View
	for _, u := range tutorials {
		f.e.start.Templates = append(f.e.start.Templates, StartTemplate{Name: u.template, Title: u.title, Description: u.summary, View: view, Tutorial: true})
	}
	f.e.start.dirty = true
	f.e.start.focused = false // as a page first built with them gives the focus
}

func TestSomeoneNewIsShownTheFirstTutorialAndNothingPopsUp(t *testing.T) {
	t.Setenv(StateEnv, t.TempDir())
	f := startEditor(t)
	asked := []ProjectRequest{}
	f.e.OnTourProject = func(r ProjectRequest) { asked = append(asked, r) }
	f.withTutorials(t)
	f.e.UseTour(TourOptions{Offer: true})
	f.settle(t)
	if f.e.tour.active || !f.e.widgets[tourLayer].Hidden {
		t.Fatal("something popped up over the Start screen")
	}
	for _, u := range tutorials {
		if _, ok := f.e.UI.Lookup("editor:start-tutorial:" + u.id); !ok {
			t.Fatalf("%s is not listed", u.id)
		}
	}
	if w, _ := f.e.UI.Lookup("editor:start-first-tutorial"); w == nil || w.Text != "Start the first tutorial" || f.e.UI.Focused() != w.ID {
		t.Fatalf("the button is %+v", w)
	}
	f.press(t, "editor:start-first-tutorial")
	f.e.Tick()
	if len(asked) != 1 || asked[0].Template != tutorials[0].template || !strings.Contains(asked[0].Folder, tutorialFolder) {
		t.Fatalf("asked %+v", asked)
	}
}

func TestSomeoneWithProjectsSeesThemFirst(t *testing.T) {
	t.Setenv(StateEnv, t.TempDir())
	f := startEditor(t)
	f.e.RecentProjects = []string{t.TempDir()}
	f.e.OnTourProject = func(ProjectRequest) {}
	f.withTutorials(t)
	f.settle(t)
	if f.e.start.Templates[f.e.start.selected].Tutorial {
		t.Fatal("a tutorial was chosen for someone with projects")
	}
	recent, _ := f.e.UI.Bounds("editor:start-recent-title")
	tutorial, _ := f.e.UI.Bounds("editor:start-tutorial-title")
	if tutorial.Y < recent.Y {
		t.Fatal("tutorials come before their projects")
	}
}

func TestAFinishedTutorialIsTickedAndCanBeDoneAgain(t *testing.T) {
	t.Setenv(StateEnv, t.TempDir())
	if err := writeFileAtomically(tourStateFilePath(), []byte(`{"offered":true,"done":["`+tutorials[0].id+`"]}`)); err != nil {
		t.Fatal(err)
	}
	f := startEditor(t)
	asked := 0
	f.e.OnTourProject = func(ProjectRequest) { asked++ }
	f.withTutorials(t)
	f.e.UseTour(TourOptions{Offer: true})
	f.settle(t)
	if f.e.tour.active || !f.e.widgets[tourLayer].Hidden {
		t.Fatal("it came back")
	}
	if w, _ := f.e.UI.Lookup("editor:start-tutorial-done:" + tutorials[0].id); w == nil {
		t.Fatal("the finished tutorial is not ticked")
	}
	if w, _ := f.e.UI.Lookup("editor:start-tutorial-state:" + tutorials[0].id); w == nil || !strings.HasPrefix(w.Text, "Done") {
		t.Fatalf("its card says %+v", w)
	}
	if w, _ := f.e.UI.Lookup("editor:start-first-tutorial"); w == nil || w.Text != "Start the next tutorial" {
		t.Fatalf("the welcome offers %+v", w)
	}
	f.press(t, "editor:start-tutorial:"+tutorials[0].id)
	f.e.Tick()
	if asked != 1 {
		t.Fatalf("asked %d times", asked)
	}
}

func TestAProjectThatCouldNotBeMadeIsNoDeadEnd(t *testing.T) {
	f := tourFixture(t)
	f.failMake = errors.New("permission denied")
	f.e.StartTour()
	f.settle(t)
	v := f.e.tour.view
	if !v.problem || !strings.Contains(v.note, "permission denied") || v.primary != "Try again" || v.leave == "" {
		t.Fatalf("the card says %+v", v)
	}
	f.failMake = nil
	f.press(t, tourPrimary)
	f.settle(t)
	f.wantStep(t, tourFirstStep)
}

func TestAFailedRunSaysWhatToDo(t *testing.T) {
	skipSlow(t)
	f := tourFixture(t)
	f.began(t)
	for _, id := range []string{tourFirstStep, "label", "size"} {
		tourPerson[id](t, f)
		f.settle(t)
	}
	f.wantStep(t, "run")
	f.press(t, "editor:run-app")
	v := f.e.tour.view
	if !v.busy || !strings.Contains(v.note, "first run") {
		t.Fatalf("while compiling the card says %+v", v)
	}
	f.job().end(f.e, errors.New("exit status 1"))
	f.settle(t)
	v = f.e.tour.view
	if !v.problem || v.primary == "" || !strings.Contains(v.note, "doctor") || v.secondary != "Skip step" {
		t.Fatalf("after failing the card says %+v", v)
	}
	f.press(t, tourPrimary)
	if f.e.stage != stageTest {
		t.Fatal("the way forward does not go to the Console")
	}
	f.e.ShowStage(stageDesign)
	f.e.console.ended = time.Now().Add(-time.Minute) // a person takes longer than the guard on Run
	f.press(t, "editor:run-app")
	f.job().say(f.e, "task: [run] ./bin/app")
	f.settle(t)
	f.press(t, tourPrimary) // Next, having looked at the app
	f.wantStep(t, tourFinish)
}

func TestItStaysInTheAccessibilityTreeAndSpeaks(t *testing.T) {
	f := tourFixture(t)
	f.began(t)
	found := false
	for _, a := range f.e.UI.AccessibilityAnnouncements(0) {
		found = found || strings.Contains(a.Text, "Add a button") && strings.Contains(a.Text, "F1") && strings.Contains(a.Text, "press "+enterKey)
	}
	if !found {
		t.Fatalf("not announced: %+v", f.e.UI.AccessibilityAnnouncements(0))
	}
	f.e.UI.KeyDown(fluidui.KeyF1, false)
	if got := f.e.UI.Focused(); !strings.HasPrefix(got, "tour:") {
		t.Fatalf("F1 went to %q", got)
	}
}

func TestReducedMotionMovesTheSpotlightAtOnce(t *testing.T) {
	f := tourFixture(t)
	f.e.UI.ReducedMotion = true
	f.began(t)
	tourPerson[tourFirstStep](t, f)
	f.e.Tick()
	if !f.e.tour.glideAt.IsZero() {
		t.Fatal("it eased")
	}
}

func TestTheSpotlightLeavesItsTargetClickable(t *testing.T) {
	f := tourFixture(t)
	f.began(t)
	before := len(f.e.Document.CurrentWindow().Root.Children)
	f.press(t, "palette:button")
	if got := len(f.e.Document.CurrentWindow().Root.Children); got != before+1 {
		t.Fatalf("%d children, status %q", got, f.e.Status)
	}
}

func TestTheCardWorksOverTheWizard(t *testing.T) {
	f := tourFixture(t)
	f.beganWith(t, "component")
	e := f.e
	f.settle(t)
	f.press(t, paletteNewComponent)
	if !e.wizard.open {
		t.Fatal("no wizard")
	}
	f.press(t, tourSkip)
	if f.step() == "component" {
		t.Fatal("the card is under the wizard")
	}
	if !e.wizard.open {
		t.Fatal("pressing the card closed the wizard")
	}
}

// walkTo does every step before id as a person does.
func (f *tourTest) walkTo(t *testing.T, id string) {
	t.Helper()
	f.beganWith(t, id)
	for f.step() != id {
		step := f.step()
		tourPerson[step](t, f)
		f.settle(t)
		if f.step() == step {
			t.Fatalf("%s did not move on; card says %q", step, f.e.tour.view.text)
		}
	}
}

// runApp starts the practice project's app, as Run does.
func (f *tourTest) runApp(t *testing.T) {
	t.Helper()
	f.e.console.ended = time.Now().Add(-time.Minute) // a person takes longer than the guard on Run
	f.press(t, "editor:run-app")
	f.job().say(f.e, "task: [run] ./bin/app")
	f.settle(t)
}

// saveCode puts line above the method's return, in place of whatever an earlier try
// put there, and saves.
func (f *tourTest) saveCode(t *testing.T, line string) {
	t.Helper()
	e := f.e
	if f.saved == "" {
		f.saved = e.widgets[codeSource].Text
	}
	typeInto(t, e, codeSource, strings.Replace(f.saved, "return nil", line+"\n\treturn nil", 1))
	f.settle(t)
	f.press(t, "editor:save")
	if e.tour.savedAt.IsZero() {
		t.Fatalf("the save was not seen; status %q", e.Status)
	}
}

// The customer typed the line with a mistake, fixed it and saved: the app rebuilt, and
// the card went back to "Put this line inside it" with nothing left to press.
func TestAFixedMistakeInTheCodeStepGoesOnOnceTheAppRebuilds(t *testing.T) {
	skipSlow(t)
	f := tourFixture(t)
	f.walkTo(t, "code")
	e := f.e
	f.runApp(t)
	f.press(t, stageID(stageCode))
	f.saveCode(t, `h.Message.Set("It works"`)
	f.job().say(e, "task: [sync] wails3 edit sync", "# practice/views", "views/home.go:9:30: syntax error: unexpected newline in argument list")
	f.settle(t)
	if key := e.tour.view.key; key != "code:problem" {
		t.Fatalf("after a broken save the card is on %q", key)
	}
	f.saveCode(t, tourGoLine)
	// The old error is still showing until the rebuild says otherwise, and is not this
	// save's.
	if key := e.tour.view.key; key != "code:reload" {
		t.Fatalf("after the fix the card is on %q: %q", key, e.tour.view.text)
	}
	f.job().say(e, "task: [sync] wails3 edit sync")
	f.settle(t)
	if key := e.tour.view.key; key != "code:reload" {
		t.Fatalf("while it rebuilds the card is on %q", key)
	}
	f.job().say(e, "task: [run] ./bin/app")
	f.settle(t)
	if key := e.tour.view.key; key != "code:reloaded" {
		t.Fatalf("after the rebuild the card is on %q", key)
	}
	f.press(t, tourPrimary)
	f.wantStep(t, "run")
}

// A second mistake is caught as the first was, and does not count as done.
func TestASecondMistakeIsStillAMistake(t *testing.T) {
	skipSlow(t)
	f := tourFixture(t)
	f.walkTo(t, "code")
	e := f.e
	f.runApp(t)
	f.press(t, stageID(stageCode))
	for _, line := range []string{"h.Message.Set(", `h.Message.Set("It works"`} {
		f.saveCode(t, line)
		f.job().say(e, "task: [sync] wails3 edit sync", "views/home.go:9:30: syntax error: unexpected newline")
		f.settle(t)
		if key := e.tour.view.key; key != "code:problem" {
			t.Fatalf("the card is on %q", key)
		}
	}
	e.tour.clock = func() time.Time { return time.Now().Add(time.Minute) }
	f.wantStep(t, "code")
}

// A rebuild that goes on and on says where to look, rather than only spinning.
func TestASlowRebuildSaysWhereToLook(t *testing.T) {
	skipSlow(t)
	f := tourFixture(t)
	f.walkTo(t, "code")
	e := f.e
	f.runApp(t)
	f.press(t, stageID(stageCode))
	f.saveCode(t, tourGoLine)
	f.job().say(e, "task: [sync] wails3 edit sync")
	f.settle(t)
	if key := e.tour.view.key; key != "code:reload" {
		t.Fatalf("the card is on %q", key)
	}
	e.tour.clock = func() time.Time { return time.Now().Add(time.Minute) }
	f.settle(t)
	if v := e.tour.view; v.key != "code:slow" || v.primary != "Open the Console" {
		t.Fatalf("a minute on the card is on %q with %q", v.key, v.primary)
	}
}

// The Timeline asked for a mark of the button when there might be none, and took a mark
// of any control.
func TestTheTimelineWaitsForAPressOfTheButton(t *testing.T) {
	skipSlow(t)
	f := tourFixture(t)
	f.walkTo(t, "timeline")
	e := f.e
	e.timeline.live = viewtrace.NewLog(viewtrace.SessionCapacity)
	e.timeline.showLog(e.timeline.live, "")
	f.press(t, stageID(stageTest))
	if v := e.tour.view; v.key != "timeline:wait" || v.primary != "Show app" || !v.busy {
		t.Fatalf("with nothing pressed the card is on %q offering %q", v.key, v.primary)
	}
	f.pressInApp(t, "greet")
	if key := e.tour.view.key; key != "timeline:wait" {
		t.Fatalf("after another control the card is on %q", key)
	}
	f.pressInApp(t, e.tour.record.Node)
	if key := e.tour.view.key; key != "timeline:pick" {
		t.Fatalf("after the button the card is on %q", key)
	}
	if len(e.tour.view.rects) != 1 {
		t.Fatalf("the mark is not lit: %v", e.tour.view.rects)
	}
}

// barFits checks the bar is its one height whatever it says, across the bottom of the
// window under the workspace, with its buttons inside it.
func (f *tourTest) barFits(t *testing.T, when string) {
	t.Helper()
	e := f.e
	f.settle(t)
	if !e.tour.active {
		return
	}
	bar, _ := e.UI.Bounds(tourCard)
	if bar.H != tourBarLowest || bar.Y+bar.H < e.bounds.Y+e.bounds.H-0.5 || bar.W < e.bounds.W-0.5 {
		t.Fatalf("%s: the bar is at %v in %v", when, bar, e.bounds)
	}
	if work, ok := e.UI.Bounds("editor:workspace"); ok && work.Y+work.H > bar.Y+0.5 {
		t.Fatalf("%s: the workspace at %v runs under the bar at %v", when, work, bar)
	}
	for _, id := range []string{tourBack, tourSkip, tourLeave, tourPrimary, tourText, tourNote} {
		if b, ok := e.UI.Bounds(id); ok && !e.widgets[id].Hidden && b.W > 0 && (b.X+b.W > bar.X+bar.W+0.5 || b.Y < bar.Y-0.5 || b.Y+b.H > bar.Y+bar.H+0.5) {
			t.Fatalf("%s: %s at %v is outside the bar at %v", when, id, b, bar)
		}
	}
}

func TestTheBarStaysStillAndHoldsItsButtons(t *testing.T) {
	skipSlow(t)
	f := tourFixture(t)
	f.began(t)
	for _, id := range tutorials[0].steps {
		f.barFits(t, id)
		tourPerson[id](t, f)
		f.barFits(t, id+" done")
	}
	f.barFits(t, "finish")
	layoutEditor(t, f.e, fluidui.Rect{W: 900, H: 600})
	f.barFits(t, "finish at 900")
}

// A floated Inspector came back over the page, over the button the card pointed at, and
// took the click meant for it.
func TestAFloatingPanelOverTheTargetIsNamedAndDocked(t *testing.T) {
	f := tourFixture(t)
	f.walkTo(t, "label")
	e := f.e
	node := e.tour.record.Node
	e.report(e.Document.Update(node, "Size", func(n *viewdoc.Node) { n.Style = map[string]string{"width": "120px"} }))
	e.Document.Select("", false)
	f.settle(t)
	button := editorBounds(t, e, viewdoc.WidgetID(node))
	// Floats are placed in the workspace, so find where its corner is first.
	if err := e.Workspace.Float("inspector", fluidui.Rect{W: 360, H: 300}); err != nil {
		t.Fatal(err)
	}
	f.settle(t)
	origin := e.Workspace.Floats()["inspector"]
	if err := e.Workspace.Float("inspector", fluidui.Rect{X: button.X - origin.X - 40, Y: button.Y - origin.Y - 40, W: 360, H: 300}); err != nil {
		t.Fatal(err)
	}
	f.settle(t)
	v := e.tour.view
	if v.key != "label:select" || v.note != "The floating Inspector is over it." || v.primary != "Dock the Inspector" {
		b, _ := e.UI.Bounds(viewdoc.WidgetID(e.tour.record.Node))
		c, _ := e.Workspace.ContentBounds("canvas")
		t.Fatalf("with the Inspector over the button the card says %q, %q, %q; button %v visible %v canvas %v floats %v", v.key, v.note, v.primary, b, e.UI.Visible(viewdoc.WidgetID(e.tour.record.Node)), c, e.Workspace.Floats())
	}
	f.press(t, tourPrimary)
	if floats := e.Workspace.Floats(); len(floats) != 0 {
		t.Fatalf("still floating: %v", floats)
	}
	if v := e.tour.view; v.note != "" {
		t.Fatalf("docked, the card still says %q", v.note)
	}
}

// The spotlight's ring around a field looks like focus, so the field has to have it:
// typing into Width and the product name went nowhere until they were clicked.
func TestARingedFieldHasTheKeyboard(t *testing.T) {
	skipSlow(t)
	f := tourFixture(t)
	f.walkTo(t, "size")
	e := f.e
	f.settle(t)
	if got := e.UI.Focused(); got != "style:width::input" {
		t.Fatalf("on Width the keyboard is at %q", got)
	}
	e.tour.finish()
	f.beganWith(t, "name") // which takes them to Deploy
	f.settle(t)
	if got := e.UI.Focused(); !strings.HasPrefix(got, "settings:productName") {
		t.Fatalf("on the name the keyboard is at %q", got)
	}
}

// After naming the app Hello FluidUI the window still said my-first-app: a new project's
// window is named after the project, and follows the name it is given.
func TestTheWindowFollowsTheProductName(t *testing.T) {
	skipSlow(t)
	f := tourFixture(t)
	f.walkTo(t, "name")
	e := f.e
	window := e.Document.Project.Windows[0]
	if err := e.Document.SetWindowTitle(window.ID, filepath.Base(e.projectFolder())); err != nil {
		t.Fatal(err)
	}
	if err := e.SaveProject(e.Path); err != nil {
		t.Fatal(err)
	}
	f.press(t, stageID(stageDeploy))
	w, ok := e.UI.Lookup("settings:productName")
	if !ok {
		t.Fatal("no name field")
	}
	w.Text = "Hello FluidUI"
	w.OnEvent(fluidui.Event{Type: fluidui.Commit, ID: w.ID})
	f.settle(t)
	if title := e.Document.Project.Windows[0].Title; title != "Hello FluidUI" {
		t.Fatalf("the window is called %q", title)
	}
	if e.Document.Dirty() {
		t.Fatal("the renamed window was left unsaved")
	}
	if !strings.Contains(e.Status, "the window is called Hello FluidUI too") {
		t.Fatalf("the status says %q", e.Status)
	}
	saved, err := os.ReadFile(e.Path)
	if err != nil || !strings.Contains(string(saved), `"title": "Hello FluidUI"`) {
		t.Fatalf("the view on disk: %s %v", saved, err)
	}
	// A window with a name of its own keeps it.
	if err := e.Document.SetWindowTitle(window.ID, "Greeter"); err != nil {
		t.Fatal(err)
	}
	w, _ = e.UI.Lookup("settings:productName")
	w.Text = "Hello Again"
	w.OnEvent(fluidui.Event{Type: fluidui.Commit, ID: w.ID})
	if title := e.Document.Project.Windows[0].Title; title != "Greeter" {
		t.Fatalf("a window named Greeter became %q", title)
	}
}

// A width of 0 made the button vanish, and the tour took it as wider.
func TestAWidthOfNothingIsNotWider(t *testing.T) {
	f := tourFixture(t)
	f.walkTo(t, "size")
	e := f.e
	node := e.tour.record.Node
	for _, width := range []string{"0", "0px", "0.0px"} {
		e.report(e.Document.Update(node, "Size", func(n *viewdoc.Node) { n.Style = map[string]string{"width": width} }))
		if tourSized(e, &e.tour.record) {
			t.Fatalf("a width of %q counted", width)
		}
	}
	for _, width := range []string{"240px", "240", "50%", "auto"} {
		e.report(e.Document.Update(node, "Size", func(n *viewdoc.Node) { n.Style = map[string]string{"width": width} }))
		if !tourSized(e, &e.tour.record) {
			t.Fatalf("a width of %q did not count", width)
		}
	}
}

// A second tour in a session found Package and the Timeline done, from what the first
// tour's project had left in the Console and the Timeline.
func TestASecondTourStartsFromNothing(t *testing.T) {
	skipSlow(t)
	f := tourFixture(t)
	f.walkTo(t, "package")
	tourPerson["package"](t, f)
	f.wantStep(t, tourFinish)
	if f.e.console.headline != "Packaged" {
		t.Fatalf("the first tutorial left %q", f.e.console.headline)
	}
	first := f.e.tour.record.Project
	f.press(t, tourPrimary) // Done
	f.e.StartTour()
	f.settle(t)
	f.settle(t)
	f.wantStep(t, tourFirstStep)
	if f.e.tour.record.Project == first {
		t.Fatal("the second tutorial is in the first one's project")
	}
	if len(f.e.console.made) != 0 || f.e.console.headline != consoleIdle {
		t.Fatalf("the Console still speaks for the first project: %q %v", f.e.console.headline, f.e.console.made)
	}
}

// Back into the Code step found it waiting for a rebuild that was over, with no Next.
func TestBackIntoTheCodeStepDoesNotWaitForARebuild(t *testing.T) {
	skipSlow(t)
	f := tourFixture(t)
	f.beganWith(t, "wire")
	for f.step() != "run" {
		tourPerson[f.step()](t, f)
		f.settle(t)
	}
	f.press(t, tourBack)
	f.wantStep(t, "code")
	f.press(t, stageID(stageCode))
	f.settle(t)
	if v := f.e.tour.view; v.busy || v.primary != "Next" {
		t.Fatalf("back on the step the card is busy=%v with %q: %q", v.busy, v.primary, v.text)
	}
	f.press(t, tourPrimary)
	f.wantStep(t, "run")
}

// A person on this step stays in Constructor. Nothing else may be opened for them, and a
// fake is the only thing here that can notice: the real one starts the system's editor.
func TestTheCodeStepNeverLeavesConstructor(t *testing.T) {
	f := tourFixture(t)
	f.beganWith(t, "code")
	fillWire(f.e, &f.e.tour.record)
	f.e.tour.enterStep(f.e.tour.index("code"))
	f.e.ShowStage(stageCode)
	f.settle(t)
	if f.e.code.panel == nil || !f.e.code.panel.file {
		t.Fatalf("not in the panel: %+v", f.e.code.panel)
	}
	f.code.mu.Lock()
	defer f.code.mu.Unlock()
	if len(f.code.opened) != 0 {
		t.Fatalf("opened outside Constructor: %v", f.code.opened)
	}
}

func TestStartingFromUnsavedWorkAsksAndCancelLeavesAWayBack(t *testing.T) {
	f := tourFixture(t)
	e := f.e
	e.selectNode("page")
	e.insert("button")
	before := snapshotTree(t, f.own)
	e.StartTour()
	f.settle(t)
	if !editorInfo(e, "editor:dirty-dialog").Open {
		t.Fatal("it went on without asking about unsaved work")
	}
	f.press(t, "editor:dirty-cancel")
	f.settle(t)
	if e.Path != f.view || !e.Document.Dirty() {
		t.Fatalf("their work went: %s", e.Path)
	}
	if v := e.tour.view; v.primary != "Open it" || v.leave == "" {
		t.Fatalf("the card says %+v", v)
	}
	f.press(t, tourLeave)
	if diff := diffTree(before, snapshotTree(t, f.own)); diff != "" {
		t.Fatalf("their project changed: %s", diff)
	}
}

func TestTheFinishDoesNotClaimWhatWasSkipped(t *testing.T) {
	f := tourFixture(t)
	f.began(t)
	f.e.tour.record.Skipped = []string{"run"}
	f.e.tour.enterStep(f.e.tour.index(tourFinish))
	f.settle(t)
	if strings.Contains(f.e.tour.view.text, tutorials[0].made) || !strings.Contains(f.e.tour.view.text, "skipped") {
		t.Fatalf("the finish says %q", f.e.tour.view.text)
	}
}

func TestACompileIsNotDimmedAndKeepsToTheCorner(t *testing.T) {
	f := tourFixture(t)
	f.began(t)
	f.e.tour.step = f.e.tour.index("run")
	f.press(t, "editor:run-app")
	f.wantStep(t, "run")
	if !f.e.widgets[tourDim].Hidden {
		t.Fatal("the window is dimmed for as long as a compile takes")
	}
	card := editorBounds(t, f.e, tourCard)
	if card.X+card.W < f.e.bounds.W-40 || card.Y+card.H < f.e.bounds.H-80 {
		t.Fatalf("the card is at %+v", card)
	}
}

// Run is on every stage now, Deploy included, as a project's README says.
func TestRunIsOnDeployToo(t *testing.T) {
	f := tourFixture(t)
	f.began(t)
	f.e.ShowStage(stageDeploy)
	f.e.tour.step = f.e.tour.index("run")
	f.settle(t)
	if v := f.e.tour.view; len(v.ids) != 1 || v.ids[0] != "editor:run-app" || v.primary != "" {
		t.Fatalf("on Deploy the card says %+v", v)
	}
	if !f.e.UI.Visible("editor:run-app") {
		t.Fatal("Deploy has no Run")
	}
}

func TestAnAgentCanFollowAndDriveTheTour(t *testing.T) {
	f := tourFixture(t)
	e := f.e
	if !IsTourTool(toolTourState) || len(TourTools()) != 2 {
		t.Fatal("no tools")
	}
	reply, err := e.InvokeTourTool(toolTourAction, json.RawMessage(`{"action":"start"}`))
	if err != nil {
		t.Fatal(err)
	}
	f.settle(t)
	reply, err = e.InvokeTourTool(toolTourState, nil)
	if err != nil {
		t.Fatal(err)
	}
	status := reply.Data.(TourStatus)
	if !status.Active || status.Step != tourFirstStep || len(status.Targets) == 0 || status.Targets[0].ID != "palette:button" || status.Targets[0].Bounds.W == 0 {
		t.Fatalf("status %+v", status)
	}
	if _, err := e.InvokeTourTool(toolTourAction, json.RawMessage(`{"action":"skip"}`)); err != nil {
		t.Fatal(err)
	}
	f.wantStep(t, "label")
	if _, err := e.InvokeTourTool(toolTourAction, json.RawMessage(`{"action":"fly"}`)); err == nil {
		t.Fatal("refused nothing")
	}
}

// shownAsNamed are the picture states whose card is the state of that name.
var shownAsNamed = []string{"play:playing", "run:try", "code:problem", "code:reload", "code:reloaded", "code:slow", "timeline:wait", "timeline:other"}

func TestEveryPictureStateCanBeShown(t *testing.T) {
	skipSlow(t)
	for _, s := range tourStepTable {
		if s.id == "project" {
			continue
		}
		if err := tourFixture(t).e.ShowTourStep(s.id); err != nil {
			t.Errorf("%s: %v", s.id, err)
		}
	}
	for name := range tourPictureStates {
		f := tourFixture(t)
		if err := f.e.ShowTourStep(name); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		f.settle(t)
		if key := f.e.tour.view.key; slices.Contains(shownAsNamed, name) && key != name {
			t.Errorf("%s shows %s", name, key)
		}
	}
	for _, s := range tourStepTable {
		if s.id == "project" {
			continue
		}
		f := tourFixture(t)
		if err := f.e.ShowTourStep(s.id + ":there"); err != nil {
			t.Errorf("%s: %v", s.id, err)
		}
		f.settle(t)
		if s.stage != "" && (f.e.stage != s.stage || f.e.tour.view.primary == "Take me there") {
			t.Errorf("%s:there is on %s: %+v", s.id, f.e.stage, f.e.tour.view)
		}
	}
	if err := tourFixture(t).e.ShowTourStep("nonsense"); !errors.Is(err, ErrNoTourStep) {
		t.Fatalf("%v", err)
	}
}

func TestAButtonNamedAsAnOldMethodIsToldItIsUsed(t *testing.T) {
	skipSlow(t)
	f := tourFixture(t)
	f.walkTo(t, "wire")
	e := f.e
	node := e.tour.record.Node
	e.report(e.Document.Update(node, "Set label", func(n *viewdoc.Node) { n.Props["label"] = "Greet" }))
	e.requestQuick(node, "click", true, fluidui.Rect{X: 700, Y: 400, W: 1, H: 1})
	f.settle(t)
	if v := e.tour.view; v.key != "wire:existing" || !strings.Contains(v.text, "already has a method called Greet") || strings.Contains(v.text, "writes the Go") {
		t.Fatalf("the card is on %q and says %q", v.key, v.text)
	}
	e.UI.KeyDown(fluidui.KeyEnter, false)
	f.wantStep(t, "code")
	f.press(t, stageID(stageCode))
	if text := e.tour.view.text; !strings.Contains(text, "the project came with") || strings.Contains(text, "Your wire wrote") {
		t.Fatalf("the Code step says %q", text)
	}
}

// A method the wire wrote is still called that.
func TestANewMethodIsSaidToBeWritten(t *testing.T) {
	skipSlow(t)
	f := tourFixture(t)
	f.walkTo(t, "code")
	f.press(t, stageID(stageCode))
	if text := f.e.tour.view.text; text != stepByID("code").text {
		t.Fatalf("the Code step says %q", text)
	}
}

// The Code step puts the caret on return nil, so the line typed comes after what the
// method already does and is what the app shows.
func TestTheCodeStepPutsTheCaretOnTheReturn(t *testing.T) {
	source := "package views\n\nfunc (h *Home) Greet() error {\n\th.Message.Set(\"Hello from Go\")\n\treturn nil\n}\n\nfunc (h *Home) Other() error {\n\treturn nil\n}\n"
	at, ok := returnPosition(source, 3)
	if want := strings.Index(source, "return nil"); !ok || at != want {
		t.Fatalf("the caret is at %d, and the first return is at %d", at, want)
	}
	if at, ok := returnPosition(source, 8); !ok || at != strings.LastIndex(source, "return nil") {
		t.Fatalf("the second method's caret is at %d", at)
	}
	if _, ok := returnPosition("func (h *Home) Greet() error {\n\treturn errors.New(\"no\")\n}\n", 1); ok {
		t.Fatal("a method with no return nil has a place for the line")
	}
}
