//go:build !production

package constructor

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
	"github.com/wailsapp/wails/v3/internal/fluidui/workspaces"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

// timelineRun is a recording of a click on Save: the action runs, the status changes
// and reaches its control, and it fails.
func timelineRun() []viewtrace.Record {
	value := func(data any, kind string) *viewtrace.Value { return &viewtrace.Value{Type: kind, Data: data} }
	return []viewtrace.Record{
		{Seq: 1, Time: 1_000, Kind: viewtrace.KindSession, Format: viewtrace.Format, Wall: "2026-11-05T10:00:00Z", PID: 7},
		{Seq: 2, Time: 2_000_000, Kind: viewtrace.KindEvent, View: "main.view.json", Node: "page", Event: "click", Value: value(true, "bool")},
		{Seq: 3, Time: 3_000_000, Kind: viewtrace.KindAction, Phase: viewtrace.PhaseStart, View: "main.view.json", Name: "notes.save", Cause: 2, Arg: "notes.name", In: value("Ada", "string")},
		{Seq: 4, Time: 4_000_000, Kind: viewtrace.KindProperty, View: "main.view.json", Name: "notes.status", Cause: 3, Attribution: viewtrace.During, Before: value("old", "string"), After: value("Saved", "string")},
		{Seq: 5, Time: 4_500_000, Kind: viewtrace.KindControl, View: "main.view.json", Name: "notes.status", Node: "page", Target: "text", Cause: 4, Phase: viewtrace.PhaseApplied},
		{Seq: 6, Time: 15_000_000, Kind: viewtrace.KindAction, Phase: viewtrace.PhaseEnd, View: "main.view.json", Name: "notes.save", Cause: 3, Arg: "notes.name", Duration: 12_000_000, Error: "the disk is full", Out: value("the disk is full", "text")},
		{Seq: 7, Time: 20_000_000, Kind: viewtrace.KindProperty, Name: "notes.ticker", Attribution: viewtrace.Background, Before: value(0.0, "float64"), After: value(1.0, "float64")},
		{Seq: 8, Time: 21_000_000, Kind: viewtrace.KindEvent, View: "main.view.json", Node: "pin", Event: "change", Redacted: true},
	}
}

func timelineFile(t *testing.T, records []viewtrace.Record) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "trace.jsonl")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := viewtrace.WriteRecords(file, records); err != nil {
		t.Fatal(err)
	}
	return path
}

// tickUntil lets the Tail's goroutine get there.
func tickUntil(t *testing.T, e *Editor, ready func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); !ready(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("timed out: %s, status %q", e.timeline.summary(), e.Status)
		}
		e.Tick()
	}
	e.Tick()
}

func timelineEditor(t *testing.T, records []viewtrace.Record) *Editor {
	t.Helper()
	e := consoleEditor(t)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	e.Workspace.Transition = fluidui.Transition{}
	e.reportBuild(e.Workspace.Activate(timelinePanel))
	e.FollowTrace(timelineFile(t, records))
	tickUntil(t, e, func() bool { return e.timeline.log.Len() == len(records) })
	return e
}

func timelinePos(e *Editor, seq uint64) uint64 { return e.timeline.log.Find(1, seq) }

func shownDetail(e *Editor) string { return e.timeline.detail.Root().Text }

func TestTimelineSitsBesideTheConsole(t *testing.T) {
	e := chromeEditor(t)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	if !editorInfo(e, "editor:timeline-clear").Hidden && editorInfo(e, "editor:timeline-clear").ID != "" {
		t.Fatal("a constructor.json project offers a Timeline")
	}
	e.SetPath("main" + viewdoc.ViewFileSuffix)
	e.ShowStage(stageTest)
	e.Tick()
	beside := func() {
		t.Helper()
		var tabs []string
		var walk func(*workspaces.LayoutNode)
		walk = func(n *workspaces.LayoutNode) {
			if slices.Contains(n.Tabs, consolePanel) {
				tabs = n.Tabs
			}
			for _, child := range n.Children {
				walk(child)
			}
		}
		state := e.Workspace.Snapshot()
		walk(state.Root)
		if !slices.Equal(tabs, []string{consolePanel, timelinePanel, statePanel}) {
			t.Fatalf("the Console's group holds %v", tabs)
		}
	}
	beside()
	if !e.Workspace.Showing(consolePanel) || e.Workspace.Showing(timelinePanel) {
		t.Fatal("the Console should be the tab that shows")
	}
	e.RunMenuCommand("reset")
	beside()
}

func TestAConsoleProblemComesOutFromBehindTheTimeline(t *testing.T) {
	e := consoleEditor(t)
	if err := e.Workspace.Activate(timelinePanel); err != nil {
		t.Fatal(err)
	}
	e.ConsoleProblem("views/main.go:3:1: undefined: x")
	if !e.Workspace.Showing(consolePanel) {
		t.Fatal("the problem is behind the Timeline")
	}
}

func TestRunLeavesTheTimelineInFront(t *testing.T) {
	e := consoleEditor(t)
	e.Workspace.Transition = fluidui.Transition{}
	if err := e.Workspace.Activate(timelinePanel); err != nil {
		t.Fatal(err)
	}
	job := running(e, RunJob)
	if !e.Workspace.Showing(timelinePanel) {
		t.Fatal("Run took the Timeline away from the person reading it")
	}
	job.say(e, "views/main.go:3:1: undefined: x")
	if !e.Workspace.Showing(consolePanel) {
		t.Fatal("a compile error stayed behind the Timeline")
	}
}

func TestNoRunMeansNoWork(t *testing.T) {
	e := consoleEditor(t)
	if e.timeline.log != nil || e.timeline.tail != nil || e.timelineBusy() {
		t.Fatal("the panel is doing something with nothing to show")
	}
	if !editorInfo(e, "editor:timeline-save").Disabled || !editorInfo(e, "editor:timeline-clear").Disabled {
		t.Fatal("the panel offers to save nothing")
	}
	if e.pollTimeline() {
		t.Fatal("an idle panel asks for frames")
	}
	if e.NextTick() >= 0 {
		t.Fatalf("an idle panel keeps Tick going: %v", e.NextTick())
	}
}

func TestTimelineFollowsARunAndStopsWithIt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "trace.jsonl")
	e := consoleEditor(t)
	job := running(e, RunJob)
	e.FollowTrace(path) // The file comes when the application has something to say.
	records := timelineRun()
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := viewtrace.WriteRecords(file, records[:3]); err != nil {
		t.Fatal(err)
	}
	tickUntil(t, e, func() bool { return e.timeline.log.Len() == 3 })
	if summary := editorInfo(e, timelineLanes).Text; summary != "3 records · live" {
		t.Fatalf("summary %q", summary)
	}
	if e.NextTick() < 0 {
		t.Fatal("nothing will look for more of the file")
	}
	if err := viewtrace.WriteRecords(file, records[3:]); err != nil {
		t.Fatal(err)
	}
	job.end(e, nil)
	tickUntil(t, e, func() bool { return e.timeline.tail == nil })
	if got := e.timeline.log.Len(); got != len(records) {
		t.Fatalf("%d records after the run ended", got)
	}
	if editorInfo(e, "editor:timeline-pause").Disabled != true {
		t.Fatal("Pause has nothing to pause")
	}
	if wait := e.NextTick(); wait >= 0 && wait != e.noticeWait() {
		t.Fatalf("the panel keeps Tick going after the run: %v", wait)
	}
}

func TestASecondRunShowsAfterTheFirst(t *testing.T) {
	two := append(timelineRun(), timelineRun()...)
	e := timelineEditor(t, two)
	if e.timeline.log.Runs() != 2 {
		t.Fatalf("%d runs", e.timeline.log.Runs())
	}
	if summary := e.timeline.summary(); !strings.Contains(summary, "2 runs") {
		t.Fatalf("summary %q", summary)
	}
	e.timeline.selectRecord(e.timeline.log.Find(2, 3))
	e.Tick()
	if detail := shownDetail(e); !strings.Contains(detail, "#3 of run 2") {
		t.Fatalf("detail:\n%s", detail)
	}
	if nodes := e.timeline.graph.Nodes(); len(nodes) != 4 {
		t.Fatalf("the graph reached the other run: %d nodes", len(nodes))
	}
}

func TestDetailShowsWhatWasSentAndWhatCameBack(t *testing.T) {
	e := timelineEditor(t, timelineRun())
	code := &fakeCode{t: t, manifest: &ViewManifest{}}
	e.SetCode(code)
	e.Path = filepath.Join(filepath.Dir(e.Path), "main"+viewdoc.ViewFileSuffix)
	e.timeline.selectRecord(timelinePos(e, 3))
	e.Tick()
	tickUntil(t, e, func() bool { return e.timeline.located == nil })
	detail := shownDetail(e)
	for _, want := range []string{
		"action notes.save", "#3 of run 1", `Sent     "Ada" from notes.name`, "Error    the disk is full", "Took     12 ms",
		"Cause    #2 event page click", "Source   /p/views/notes.go:9",
	} {
		if !strings.Contains(detail, want) {
			t.Fatalf("no %q in:\n%s", want, detail)
		}
	}
	if editorInfo(e, "editor:timeline-open-code").Hidden {
		t.Fatal("an action does not offer its code")
	}
	if !editorInfo(e, "editor:timeline-show-control").Hidden {
		t.Fatal("an action offers a control")
	}
}

func TestDetailWhereTheMethodCannotBeFound(t *testing.T) {
	e := timelineEditor(t, timelineRun())
	e.SetCode(&fakeCode{t: t, manifest: &ViewManifest{}, fail: errors.New("no such method")})
	e.timeline.selectRecord(timelinePos(e, 3))
	tickUntil(t, e, func() bool { return e.timeline.located == nil })
	if detail := shownDetail(e); !strings.Contains(detail, "Source   not found: no such method") {
		t.Fatalf("detail:\n%s", detail)
	}
}

// An action with no end is honest about it: the run stopped with it going.
func TestAnActionWithNoEnd(t *testing.T) {
	e := timelineEditor(t, timelineRun()[:3])
	e.timeline.selectRecord(timelinePos(e, 3))
	e.Tick()
	if detail := shownDetail(e); !strings.Contains(detail, "no end recorded") || strings.Contains(detail, "Took") {
		t.Fatalf("detail:\n%s", detail)
	}
}

func TestDetailSaysHowFarACauseCanBeTrusted(t *testing.T) {
	e := timelineEditor(t, timelineRun())
	for seq, want := range map[uint64]string{
		4: "during: it changed while #3 was running",
		7: "background: nothing was running",
	} {
		e.timeline.selectRecord(timelinePos(e, seq))
		e.Tick()
		if detail := shownDetail(e); !strings.Contains(detail, want) {
			t.Fatalf("no %q in:\n%s", want, detail)
		}
	}
}

func TestSecretsStayOutOfTheDetail(t *testing.T) {
	e := timelineEditor(t, timelineRun())
	e.timeline.selectRecord(timelinePos(e, 8))
	e.Tick()
	if detail := shownDetail(e); !strings.Contains(detail, "redacted") {
		t.Fatalf("detail:\n%s", detail)
	}
}

func graphEdge(t *testing.T, e *Editor, id string) flow.Edge {
	t.Helper()
	for _, edge := range e.timeline.graph.Edges() {
		if edge.ID == id {
			return edge
		}
	}
	t.Fatalf("no edge %s in %+v", id, e.timeline.graph.Edges())
	return flow.Edge{}
}

func TestCauseGraphShowsAttributionAndSelects(t *testing.T) {
	e := timelineEditor(t, timelineRun())
	e.timeline.selectRecord(timelinePos(e, 4))
	e.Tick()
	nodes := e.timeline.graph.Nodes()
	if len(nodes) != 4 {
		t.Fatalf("nodes %+v", nodes)
	}
	during := graphEdge(t, e, "3-4")
	if during.Label != "during" || len(during.Style.Dash) == 0 {
		t.Fatalf("a change during an action reads as certain: %+v", during)
	}
	if direct := graphEdge(t, e, "2-3"); direct.Label != "" || len(direct.Style.Dash) != 0 {
		t.Fatalf("direct %+v", direct)
	}
	action, _ := flow.NodeByID(nodes, graphNodeID(3))
	data := action.Data.(flow.NodeData)
	if data.Label != "notes.save" || !strings.HasPrefix(data.Description, "action #3") || !strings.Contains(data.Description, "12 ms") || data.Badge != "error" {
		t.Fatalf("action node %+v", data)
	}
	selected, _ := flow.NodeByID(nodes, graphNodeID(4))
	if !selected.Selected {
		t.Fatal("the selected record is not marked")
	}
	e.timeline.nodeClick(action)
	e.Tick()
	if e.timeline.selected != timelinePos(e, 3) {
		t.Fatalf("selected %d", e.timeline.selected)
	}

	// Nothing was running, so there is nothing to draw an edge from.
	e.timeline.selectRecord(timelinePos(e, 7))
	e.Tick()
	if edges := e.timeline.graph.Edges(); len(edges) != 0 {
		t.Fatalf("edges %+v", edges)
	}
	background, _ := flow.NodeByID(e.timeline.graph.Nodes(), graphNodeID(7))
	if data := background.Data.(flow.NodeData); data.Badge != "background" {
		t.Fatalf("background node %+v", data)
	}
}

func TestCauseGraphKeepsItsPlaceWhileARunGoesOn(t *testing.T) {
	e := timelineEditor(t, timelineRun())
	e.timeline.selectRecord(timelinePos(e, 7))
	e.Tick()
	view := flow.Viewport{X: 40, Y: 12, Zoom: .5}
	e.timeline.graph.SetViewport(view)
	e.timeline.live.Add(viewtrace.Record{Seq: 9, Time: 30_000_000, Kind: viewtrace.KindEvent, Node: "other"})
	e.timeline.extend()
	e.Tick()
	if got := e.timeline.graph.Viewport(); got != view {
		t.Fatalf("the graph moved to %+v", got)
	}
}

func TestRecordsGoToTheirControlAndCode(t *testing.T) {
	e := timelineEditor(t, timelineRun())
	page := e.Document.CurrentWindow().Root.ID
	records := timelineRun()
	records[1].Node = page
	e = timelineEditor(t, records)
	e.timeline.selectRecord(timelinePos(e, 2))
	e.Tick()
	if editorInfo(e, "editor:timeline-show-control").Hidden {
		t.Fatal("an event does not offer its control")
	}
	e.Document.Select(e.Document.CurrentWindow().Root.Children[0].ID, false)
	e.showTimelineControl()
	if e.Document.Selected != page {
		t.Fatalf("selected %q", e.Document.Selected)
	}

	// A control only exists on this canvas if the record is from this view.
	item := e.timeline.selectedRecord()
	item.View = "other.view.json"
	if e.timelineControl(item) != "" {
		t.Fatal("a control from another view was offered")
	}
	item.View, item.Node = "main.view.json", "not-in-this-project"
	if e.timelineControl(item) != "" {
		t.Fatal("a control that does not exist was offered")
	}

	code := &fakeCode{t: t, manifest: &ViewManifest{}, method: MethodCode{SourceLocation: SourceLocation{File: "/p/views/notes.go", Line: 9}, Source: "func (n *Notes) Save() error {\n\treturn nil\n}\n"}}
	e.SetCode(code)
	e.timeline.selectRecord(timelinePos(e, 3))
	e.Tick()
	tickUntil(t, e, func() bool { return e.timeline.located == nil })
	e.timeline.openCode()
	if e.code.panel == nil || e.code.panel.name != "notes.save" {
		t.Fatalf("code panel %+v, status %q", e.code.panel, e.Status)
	}
}

func TestStateAtARecord(t *testing.T) {
	e := timelineEditor(t, timelineRun())
	e.timeline.selectRecord(timelinePos(e, 3))
	e.timeline.showTab(timelineStateTab)
	e.Tick()
	table := shownDetail(e)
	for _, want := range []string{"Nothing was run again", `notes.status  "old"  (unchanged until #4)`, "0  (unchanged until #7)"} {
		if !strings.Contains(table, want) {
			t.Fatalf("no %q in:\n%s", want, table)
		}
	}
	e.timeline.selectRecord(timelinePos(e, 4))
	e.Tick()
	if table := shownDetail(e); !strings.Contains(table, `notes.status  "Saved"  (set at #4)`) {
		t.Fatalf("table:\n%s", table)
	}
}

func TestStateTableSaysWhatItCannotKnow(t *testing.T) {
	text := stateTable(viewtrace.State{Horizon: 40, Properties: []viewtrace.PropertyState{{Name: "pin", Redacted: true, Source: viewtrace.FromChange, Seq: 41}}})
	for _, want := range []string{"redacted", "before #40", "never changed", "before #40"} {
		if !strings.Contains(text, want) {
			t.Fatalf("no %q in:\n%s", want, text)
		}
	}
	if !strings.Contains(stateTable(viewtrace.State{}), "no values are known") {
		t.Fatal("an empty state claims to know something")
	}
}

func TestPauseHoldsRecordsAndResumeBringsThem(t *testing.T) {
	records := timelineRun()
	e := timelineEditor(t, records[:4])
	editorClick(t, e, "editor:timeline-pause")
	if !e.timeline.paused || editorInfo(e, "editor:timeline-pause").Text != "Resume" {
		t.Fatal("not paused")
	}
	e.timeline.receiveRecords(records[4:], 0)
	e.Tick()
	if e.timeline.log.Len() != 4 || !strings.Contains(e.timeline.summary(), "4 waiting") {
		t.Fatalf("%d shown, %q", e.timeline.log.Len(), e.timeline.summary())
	}
	editorClick(t, e, "editor:timeline-pause")
	if e.timeline.paused || e.timeline.log.Len() != len(records) {
		t.Fatalf("paused %v with %d", e.timeline.paused, e.timeline.log.Len())
	}
}

func TestPauseBoundsWhatItHolds(t *testing.T) {
	e := timelineEditor(t, timelineRun())
	e.timeline.togglePause()
	many := make([]viewtrace.Record, viewtrace.SessionCapacity+30)
	for i := range many {
		many[i] = viewtrace.Record{Seq: uint64(i) + 100, Kind: viewtrace.KindEvent}
	}
	e.timeline.receiveRecords(many, 0)
	if len(e.timeline.held) != viewtrace.SessionCapacity || e.timeline.heldLost != 30 {
		t.Fatalf("%d held, %d lost", len(e.timeline.held), e.timeline.heldLost)
	}
	e.timeline.togglePause()
	e.timeline.receiveRecords([]viewtrace.Record{{Seq: 90_000, Kind: viewtrace.KindEvent}}, 12)
	lane := e.timeline.lanes[laneRun]
	if len(lane) == 0 || e.timeline.log.Item(lane[len(lane)-1]).Dropped != 12 {
		t.Fatalf("the loss went unrecorded: %v", lane)
	}
}

func TestClearForgetsWhatIsShown(t *testing.T) {
	e := timelineEditor(t, timelineRun())
	e.timeline.selectRecord(timelinePos(e, 3))
	e.Tick()
	editorClick(t, e, "editor:timeline-clear")
	if e.timeline.log.Len() != 0 || e.timeline.selected != 0 {
		t.Fatalf("%d records, selected %d", e.timeline.log.Len(), e.timeline.selected)
	}
	if shownDetail(e) != timelineNothing || len(e.timeline.graph.Nodes()) != 0 {
		t.Fatalf("detail %q, %d nodes", shownDetail(e), len(e.timeline.graph.Nodes()))
	}
	e.timeline.live.Add(viewtrace.Record{Seq: 9, Kind: viewtrace.KindEvent, Node: "later"})
	e.timeline.extend()
	if len(e.timeline.lanes[laneEvents]) != 1 {
		t.Fatalf("lanes %v", e.timeline.lanes)
	}
}

// A click on the lanes reaches the element through the window, as a person's does.
func TestClickingALaneSelects(t *testing.T) {
	e := timelineEditor(t, timelineRun())
	e.Tick()
	lanes := editorBounds(t, e, timelineLanes)
	l := e.timeline.element
	e.timeline.view.settle(e.timeline.log)
	item := e.timeline.log.Item(timelinePos(e, 7))
	x := lanes.X + laneGutter + l.x(&e.timeline.view, float64(item.At))
	y := lanes.Y + laneRuler + (float64(laneProperties)+.5)*l.rowHeight()
	e.UI.PointerDown(x, y)
	e.UI.PointerUp(x, y)
	e.Tick()
	if e.timeline.selected != item.Pos {
		t.Fatalf("selected %d, want %d", e.timeline.selected, item.Pos)
	}
}

func TestFilterByKindAndControl(t *testing.T) {
	e := timelineEditor(t, timelineRun())
	e.timeline.setFilter(string(viewtrace.KindProperty), "")
	e.Tick()
	if len(e.timeline.lanes[laneProperties]) != 2 || len(e.timeline.lanes[laneEvents]) != 0 || len(e.timeline.lanes[laneActions]) != 0 {
		t.Fatalf("by kind %v", e.timeline.lanes)
	}
	if summary := editorInfo(e, timelineLanes).Text; !strings.HasPrefix(summary, "2 of 8 records") {
		t.Fatalf("summary %q", summary)
	}
	e.timeline.setFilter(timelineAllKinds, " PIN ")
	if got := e.timeline.lanes[laneEvents]; len(got) != 1 || e.timeline.log.Item(got[0]).Node != "pin" {
		t.Fatalf("by control %v", e.timeline.lanes)
	}
	e.timeline.setFilter(timelineAllKinds, "")
	shown := 0
	for _, lane := range e.timeline.lanes {
		shown += len(lane)
	}
	if shown != 7 { // An action's end is its start's bar.
		t.Fatalf("%d shown", shown)
	}
}

func TestSaveAndOpenATrace(t *testing.T) {
	e := timelineEditor(t, timelineRun())
	path := filepath.Join(t.TempDir(), "sent.jsonl")
	e.showTraceDialog(saveTraceDialog)
	e.Tick()
	e.timeline.draft = path
	e.timeline.confirmTraceDialog()
	tickUntil(t, e, func() bool { return e.timeline.saves == nil })
	if !strings.Contains(e.Status, "Saved 8 records") {
		t.Fatalf("status %q", e.Status)
	}
	info, err := os.Stat(path)
	// Only the owner may read it; Windows keeps that in ACLs, not mode bits.
	if err != nil || runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("%v, %v", info, err)
	}
	// Saving again leaves what is there.
	e.timeline.saveTrace(path)
	tickUntil(t, e, func() bool { return e.timeline.saves == nil })
	if !strings.Contains(e.Status, "Could not save") {
		t.Fatalf("status %q", e.Status)
	}

	e.showTraceDialog(openTraceDialog)
	e.Tick()
	if e.widgets["editor:trace-confirm"].Text != "Open" {
		t.Fatal("the dialog still says Save")
	}
	e.timeline.draft = path
	e.timeline.confirmTraceDialog()
	tickUntil(t, e, func() bool { return e.timeline.loads == nil })
	if e.timeline.savedName != "sent.jsonl" || e.timeline.log == e.timeline.live || e.timeline.log.Len() != 8 {
		t.Fatalf("shown %q with %d records", e.timeline.savedName, e.timeline.log.Len())
	}
	if !strings.Contains(editorInfo(e, timelineLanes).Text, "sent.jsonl") {
		t.Fatal("the panel does not say this is a saved trace")
	}
	e.timeline.selectRecord(timelinePos(e, 3))
	e.Tick()
	if detail := shownDetail(e); !strings.Contains(detail, "the disk is full") {
		t.Fatalf("detail:\n%s", detail)
	}
	if editorInfo(e, "editor:timeline-live").Hidden {
		t.Fatal("no way back to the run")
	}
	editorClick(t, e, "editor:timeline-live")
	if e.timeline.log != e.timeline.live || e.timeline.savedName != "" {
		t.Fatal("still showing the saved trace")
	}
}

func TestOpenRefusesWhatIsNotATrace(t *testing.T) {
	skipSlow(t)
	directory := t.TempDir()
	notTrace := filepath.Join(directory, "main.go")
	newer := filepath.Join(directory, "newer.jsonl")
	if err := os.WriteFile(notTrace, []byte("package main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(newer, []byte(fmt.Sprintf(`{"seq":1,"kind":"session","format":%d}`+"\n", viewtrace.Format+1)), 0o600); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{notTrace: "holds no trace records", newer: "reads format", filepath.Join(directory, "missing"): "Could not open"} {
		e := timelineEditor(t, timelineRun())
		e.timeline.openTrace(path)
		tickUntil(t, e, func() bool { return e.timeline.loads == nil })
		if !strings.Contains(e.Status, want) {
			t.Fatalf("%s: status %q", path, e.Status)
		}
		if e.timeline.savedName != "" || e.timeline.log.Len() != 8 {
			t.Fatal("a bad file replaced what was shown")
		}
	}
}

func TestTimelineViewZoomsAboutThePointerAndStaysOnTheRecording(t *testing.T) {
	log := viewtrace.NewLog(16)
	log.Add(viewtrace.Record{Seq: 1, Time: 0, Kind: viewtrace.KindSession})
	log.Add(viewtrace.Record{Seq: 2, Time: int64(time.Second), Kind: viewtrace.KindEvent})
	view := timelineView{fitted: true}
	view.settle(log)
	if view.start != 0 || view.span < float64(time.Second) {
		t.Fatalf("%+v", view)
	}
	at := view.start + view.span*.25
	view.zoom(log, .5, .25)
	if got := view.start + view.span*.25; math.Abs(got-at) > 1 || view.fitted {
		t.Fatalf("zoom moved the point under the pointer: %v, was %v, %+v", got, at, view)
	}
	view.pan(log, -float64(time.Hour))
	if view.start != 0 {
		t.Fatalf("panned off the start: %+v", view)
	}
	view.pan(log, float64(time.Hour))
	if view.start+view.span > float64(time.Second)*laneRoomRight+1 || !view.following {
		t.Fatalf("panned off the end: %+v", view)
	}
	log.Add(viewtrace.Record{Seq: 3, Time: 2 * int64(time.Second), Kind: viewtrace.KindEvent})
	view.settle(log)
	if view.start+view.span < 2*float64(time.Second) {
		t.Fatalf("stopped following the newest: %+v", view)
	}
	view.zoom(log, 1e9, .5)
	if !view.fitted {
		t.Fatalf("zooming all the way out does not fit: %+v", view)
	}
	view.zoom(log, 1e-12, .5)
	if view.span < float64(laneMinSpan) {
		t.Fatalf("zoomed past a useful span: %+v", view)
	}
}

func TestRevealBringsTheSelectionIntoView(t *testing.T) {
	e := timelineEditor(t, timelineRun())
	view := &e.timeline.view
	view.zoom(e.timeline.log, .01, 0)
	e.timeline.selectRecord(timelinePos(e, 8))
	item := e.timeline.selectedRecord()
	if at := float64(item.At); at < view.start || at > view.start+view.span {
		t.Fatalf("record at %v, view %+v", at, view)
	}
}

func TestLanesFindAndStepThroughRecords(t *testing.T) {
	e := timelineEditor(t, timelineRun())
	l := e.timeline.element
	l.size = fluidui.ElementSize{Width: 800, Height: 180}
	e.timeline.view.settle(e.timeline.log)
	view := &e.timeline.view
	spot := func(seq uint64) (float64, float64) {
		item := e.timeline.log.Item(timelinePos(e, seq))
		lane := laneOf(item.Kind)
		return laneGutter + l.x(view, float64(item.At)), laneRuler + (float64(lane)+.5)*l.rowHeight()
	}
	x, y := spot(7)
	if got := l.recordAt(x, y); got != timelinePos(e, 7) {
		t.Fatalf("hit %d", got)
	}
	// Anywhere along an action's bar is the action.
	start, _ := spot(3)
	end, _ := spot(6)
	_, y = spot(3)
	if got := l.recordAt((start+end)/2, y); got != timelinePos(e, 3) {
		t.Fatalf("bar hit %d", got)
	}
	if got := l.recordAt(start-40, y); got != 0 {
		t.Fatalf("empty row hit %d", got)
	}
	if got := l.recordAt(4, y); got != 0 {
		t.Fatalf("gutter hit %d", got)
	}

	// The ruler takes the last record at or before where it is scrubbed.
	x, _ = spot(5)
	l.scrub(x + .5)
	if e.timeline.selected != timelinePos(e, 5) {
		t.Fatalf("scrub selected %d", e.timeline.selected)
	}

	// The keys go through every lane in order, past the action's end.
	if got := e.timeline.neighbour(timelinePos(e, 5), true); got != timelinePos(e, 7) {
		t.Fatalf("next %d", got)
	}
	if got := e.timeline.neighbour(timelinePos(e, 5), false); got != timelinePos(e, 4) {
		t.Fatalf("previous %d", got)
	}
	if got := e.timeline.neighbour(0, true); got != timelinePos(e, 1) {
		t.Fatalf("first %d", got)
	}
	if got := e.timeline.neighbour(e.timeline.seen+1, false); got != timelinePos(e, 8) {
		t.Fatalf("last %d", got)
	}
	if got := e.timeline.neighbour(e.timeline.seen, true); got != 0 {
		t.Fatalf("past the last %d", got)
	}
}

// actionsLog is a full buffer, as a busy run leaves it.
func actionsLog(capacity int) []viewtrace.Record {
	records := []viewtrace.Record{{Seq: 1, Kind: viewtrace.KindSession, Format: viewtrace.Format}}
	seq, at := uint64(1), int64(0)
	add := func(record viewtrace.Record) uint64 {
		seq++
		at += 37_000
		record.Seq, record.Time = seq, at
		records = append(records, record)
		return seq
	}
	for len(records) < capacity {
		event := add(viewtrace.Record{Kind: viewtrace.KindEvent, Node: "save", Event: "click", View: "main.view.json"})
		start := add(viewtrace.Record{Kind: viewtrace.KindAction, Phase: viewtrace.PhaseStart, Name: "notes.save", Cause: event})
		for range 5 {
			property := add(viewtrace.Record{Kind: viewtrace.KindProperty, Name: "notes.status", Cause: start, Attribution: viewtrace.During, After: &viewtrace.Value{Type: "string", Data: "Saved"}})
			add(viewtrace.Record{Kind: viewtrace.KindControl, Name: "notes.status", Node: "status", Target: "text", Cause: property})
		}
		add(viewtrace.Record{Kind: viewtrace.KindAction, Phase: viewtrace.PhaseEnd, Name: "notes.save", Cause: start, Duration: 400_000})
	}
	return records[:capacity]
}

// TestAFullBufferWrapsCheaply feeds a run past the ring's size, and the panel follows
// it without holding more than the ring.
func TestAFullBufferWraps(t *testing.T) {
	e := timelineEditor(t, timelineRun())
	records := actionsLog(viewtrace.SessionCapacity + 2000)
	for i := range records {
		records[i].Seq += 100
	}
	e.timeline.receiveRecords(records, 0)
	e.Tick()
	held := 0
	for _, lane := range e.timeline.lanes {
		held += len(lane)
		for _, pos := range lane {
			if e.timeline.log.Item(pos) == nil {
				t.Fatalf("a lane kept %d, which has left the ring", pos)
			}
		}
	}
	if held > viewtrace.SessionCapacity || e.timeline.log.Len() != viewtrace.SessionCapacity {
		t.Fatalf("%d in lanes, %d in the ring", held, e.timeline.log.Len())
	}
}

// fullTimeline is an editor showing a whole buffer, in the size the panel has.
func fullTimeline(b *testing.B) (*Editor, *fluidui.Renderer) {
	b.Helper()
	doc, err := NewDocument(viewdoc.NewProject())
	if err != nil {
		b.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralDark())
	if err != nil {
		b.Fatal(err)
	}
	e.SetPath(filepath.Join(b.TempDir(), "main"+viewdoc.ViewFileSuffix))
	e.Workspace.Activate(timelinePanel)
	e.timeline.live = viewtrace.NewLog(viewtrace.SessionCapacity)
	e.timeline.showLog(e.timeline.live, "")
	for _, record := range actionsLog(viewtrace.SessionCapacity) {
		e.timeline.live.Add(record)
	}
	e.timeline.extend()
	e.timeline.element.size = fluidui.ElementSize{Width: 1000, Height: 200}
	renderer, err := testrender.New(1040, 240, 1, fluidui.NeutralDark())
	if err != nil {
		b.Fatal(err)
	}
	return e, renderer
}

func BenchmarkTimelinePaintWhole(b *testing.B) {
	e, r := fullTimeline(b)
	b.ReportAllocs()
	for range b.N {
		e.timeline.element.Paint(r, fluidui.CustomPaintContext{Bounds: fluidui.Rect{W: 1000, H: 200}})
	}
}

func BenchmarkTimelinePaintZoomed(b *testing.B) {
	e, r := fullTimeline(b)
	e.timeline.view.zoom(e.timeline.log, .02, .5)
	b.ReportAllocs()
	for range b.N {
		e.timeline.element.Paint(r, fluidui.CustomPaintContext{Bounds: fluidui.Rect{W: 1000, H: 200}})
	}
}

func BenchmarkTimelineSelect(b *testing.B) {
	e, _ := fullTimeline(b)
	middle := e.timeline.log.Oldest() + viewtrace.SessionCapacity/2
	b.ReportAllocs()
	for i := range b.N {
		e.timeline.selectRecord(middle + uint64(i%8)*2)
		e.timeline.showDetail()
	}
}

func BenchmarkTimelineFilter(b *testing.B) {
	e, _ := fullTimeline(b)
	b.ReportAllocs()
	for range b.N {
		e.timeline.setFilter(timelineAllKinds, "status")
	}
}

// What Package made is in the Console, so it comes forward as a problem does, and a
// compile error after it takes the banner and the list with it.
func TestAPackageAndThenAProblemBothReachTheConsole(t *testing.T) {
	e := consoleEditor(t)
	directory, _ := ProjectDirectory(e.Path)
	bin := filepath.Join(directory, "bin")
	if err := os.Mkdir(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := e.Workspace.Activate(timelinePanel); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if !e.Workspace.Showing(timelinePanel) {
		t.Fatal("the Timeline is not in front")
	}
	job := running(e, PackageJob, "Packaged .deb and AppImage packages in bin")
	for _, name := range []string{"x.AppImage", "x.deb"} {
		if err := os.WriteFile(filepath.Join(bin, name), nil, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if !e.Workspace.Showing(timelinePanel) {
		t.Fatal("starting a command took the Timeline away")
	}
	job.end(e, nil)
	e.Tick()
	if !e.Workspace.Showing(consolePanel) || e.widgets[consoleMadeList].Hidden {
		t.Fatalf("what was made is out of sight: console %v", e.Workspace.Showing(consolePanel))
	}
	if err := e.Workspace.Activate(timelinePanel); err != nil {
		t.Fatal(err)
	}
	e.ConsoleProblem("views/notes.go:3:1: syntax error")
	e.Tick()
	if !e.Workspace.Showing(consolePanel) {
		t.Fatal("a compile error stayed behind the Timeline")
	}
	if !e.widgets[consoleMadeList].Hidden {
		t.Fatal("the list outlived the banner that headed it")
	}
}

// zoomedTimeline shows the middle of a recording that has room both ways.
func zoomedTimeline(t *testing.T) *Editor {
	t.Helper()
	e := timelineEditor(t, timelineRun())
	e.timeline.view.zoom(e.timeline.log, .25, .5)
	e.timeline.stale = true
	e.Tick()
	if err := e.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	return e
}

func TestTimelineButtonsPanAndZoom(t *testing.T) {
	e := timelineEditor(t, timelineRun())
	t.Run("a fitted view has nowhere to go", func(t *testing.T) {
		for _, id := range []string{"earlier", "later", "zoom-out"} {
			if !editorInfo(e, "editor:timeline-"+id).Disabled {
				t.Fatalf("%s is enabled with the whole recording showing", id)
			}
		}
		if editorInfo(e, "editor:timeline-zoom-in").Disabled {
			t.Fatal("zoom in is off")
		}
	})
	view := &e.timeline.view
	whole := view.span
	middle := view.start + view.span/2
	editorClick(t, e, "editor:timeline-zoom-in")
	if view.fitted || math.Abs(view.span-whole/timelineZoomStep) > 1 {
		t.Fatalf("zoom in left %+v of %v", *view, whole)
	}
	if at := view.start + view.span/2; math.Abs(at-middle) > 1 {
		t.Fatalf("zoom in moved the middle to %v, was %v", at, middle)
	}
	start := view.start
	editorClick(t, e, "editor:timeline-later")
	if want := start + view.span*timelinePanShare; math.Abs(view.start-want) > 1 {
		t.Fatalf("later went to %v, want %v", view.start, want)
	}
	editorClick(t, e, "editor:timeline-earlier")
	if math.Abs(view.start-start) > 1 {
		t.Fatalf("earlier went to %v, want %v", view.start, start)
	}
	for range 8 {
		if !editorInfo(e, "editor:timeline-later").Disabled {
			editorClick(t, e, "editor:timeline-later")
		}
	}
	if !editorInfo(e, "editor:timeline-later").Disabled || editorInfo(e, "editor:timeline-earlier").Disabled {
		t.Fatalf("at the end of the recording: %+v", *view)
	}
	editorClick(t, e, "editor:timeline-zoom-out")
	if !view.fitted {
		t.Fatalf("zooming out from half did not fit: %+v", *view)
	}
	editorClick(t, e, "editor:timeline-zoom-in")
	editorClick(t, e, "editor:timeline-fit")
	if !view.fitted {
		t.Fatal("Fit did not fit")
	}
}

func TestTimelineZoomButtonsKeepTheSelectionStill(t *testing.T) {
	e := zoomedTimeline(t)
	e.timeline.selectRecord(timelinePos(e, 5))
	e.Tick()
	view := &e.timeline.view
	at := float64(e.timeline.selectedRecord().At)
	before := (at - view.start) / view.span
	editorClick(t, e, "editor:timeline-zoom-in")
	if after := (at - view.start) / view.span; math.Abs(after-before) > 1e-6 {
		t.Fatalf("the record moved from %v to %v of the width", before, after)
	}
}

func TestTimelineBarShowsTheView(t *testing.T) {
	e := timelineEditor(t, timelineRun())
	bar, lanes := e.widgets[timelineBar], editorBounds(t, e, timelineLanes)
	if !bar.Disabled || bar.ContentWidth > bar.Bounds.W+1e-6 {
		t.Fatalf("a fitted timeline has a bar to scroll: %+v", bar.Bounds)
	}
	height := lanes.H
	e = zoomedTimeline(t)
	bar, lanes = e.widgets[timelineBar], editorBounds(t, e, timelineLanes)
	if lanes.H != height {
		t.Fatalf("zooming changed the lanes from %v to %v", height, lanes.H)
	}
	b := editorBounds(t, e, timelineBar)
	if bar.Disabled || b.X != lanes.X+laneGutter || b.X+b.W != lanes.X+lanes.W || b.Y < lanes.Y+lanes.H {
		t.Fatalf("bar %+v under lanes %+v", b, lanes)
	}
	view := &e.timeline.view
	first, whole := view.reach(e.timeline.log)
	if want := whole / view.span * b.W; math.Abs(bar.ContentWidth-want) > 1e-6 {
		t.Fatalf("content %v, want %v", bar.ContentWidth, want)
	}
	if want := (view.start - first) / view.span * b.W; math.Abs(bar.ScrollX-want) > timelineBarSlop {
		t.Fatalf("offset %v, want %v", bar.ScrollX, want)
	}
	editorClick(t, e, "editor:timeline-later")
	e.Tick()
	if want := (view.start - first) / view.span * b.W; math.Abs(bar.ScrollX-want) > timelineBarSlop {
		t.Fatalf("the bar did not follow the view: offset %v, want %v", bar.ScrollX, want)
	}
}

// A mouse is enough: the thumb drags the view, and a press beside it jumps there.
func TestTimelineBarMovesTheView(t *testing.T) {
	e := zoomedTimeline(t)
	view := &e.timeline.view
	b := editorBounds(t, e, timelineBar)
	y := b.Y + b.H - 4
	thumb := b.X + b.W*.375 + 20 // (the view is the middle quarter of the recording)
	e.UI.PointerMove(thumb, y)
	e.UI.PointerDown(thumb, y)
	start := view.start
	e.UI.PointerMove(thumb+b.W*.1, y)
	want := start + view.span*4*.1
	if math.Abs(view.start-want) > view.span*.02 {
		t.Fatalf("dragging the thumb went to %v, want %v", view.start, want)
	}
	e.UI.PointerUp(thumb+b.W*.1, y)
	e.Tick()
	if view.fitted || view.following {
		t.Fatalf("%+v", *view)
	}

	e.UI.PointerDown(b.X+1, y)
	e.UI.PointerUp(b.X+1, y)
	e.Tick()
	if !view.atStart(e.timeline.log) {
		t.Fatalf("a press at the start of the bar left %+v", *view)
	}
}

func TestTimelineStaysPinnedToTheNewestThroughTheBar(t *testing.T) {
	e := zoomedTimeline(t)
	e.timeline.view.pan(e.timeline.log, math.Inf(1)/2) // (settle clamps it to the end)
	e.timeline.stale = true
	e.Tick()
	view := &e.timeline.view
	if !view.following {
		t.Fatalf("%+v", *view)
	}
	last := e.timeline.log.Item(e.timeline.log.Newest()).At
	e.timeline.receiveRecords([]viewtrace.Record{{Seq: 99, Time: last + int64(time.Second), Kind: viewtrace.KindEvent}}, 0)
	e.Tick()
	e.Tick()
	if !view.following {
		t.Fatalf("the bar's own scroll took the view off the newest: %+v", *view)
	}
}

func TestTimelineGestureEitherPansOrZooms(t *testing.T) {
	e := zoomedTimeline(t)
	view := &e.timeline.view
	b := editorBounds(t, e, timelineLanes)
	x, y := b.X+b.W/2, b.Y+b.H/2
	send := func(phase fluidui.ScrollPhase, dx, dy float64) {
		e.UI.HandleScroll(fluidui.ScrollInput{X: x, Y: y, DeltaX: dx, DeltaY: dy, Phase: phase, Precise: true})
	}
	span, start := view.span, view.start
	send(fluidui.ScrollBegin, 0, 0)
	send(fluidui.ScrollUpdate, 30, 10)
	send(fluidui.ScrollUpdate, 10, 30) // (it has drifted, and is still a pan)
	send(fluidui.ScrollEnd, 0, 0)
	if view.span != span || view.start <= start {
		t.Fatalf("a sideways gesture left %+v, from span %v, start %v", *view, span, start)
	}
	start = view.start
	send(fluidui.ScrollBegin, 0, 0)
	send(fluidui.ScrollUpdate, 10, -30)
	send(fluidui.ScrollUpdate, 30, -10)
	send(fluidui.ScrollEnd, 0, 0)
	if view.span >= span {
		t.Fatalf("an upward gesture did not zoom in: %+v, from %v", *view, span)
	}
}

func TestTimelineZoomKeepsThePointerStill(t *testing.T) {
	e := zoomedTimeline(t)
	view := &e.timeline.view
	b := editorBounds(t, e, timelineLanes)
	const share = .25
	x := b.X + laneGutter + (b.W-laneGutter)*share
	at := view.start + view.span*share
	e.UI.Wheel(x, b.Y+b.H/2, 0, -40)
	if got := view.start + view.span*share; math.Abs(got-at) > view.span*1e-6 {
		t.Fatalf("the time under the pointer went from %v to %v", at, got)
	}
}

func TestTimelineKeysPanAndZoom(t *testing.T) {
	e := zoomedTimeline(t)
	view := &e.timeline.view
	l := e.timeline.element
	span, start := view.span, view.start
	if !l.key(fluidui.CustomElementContext{}, fluidui.KeyPageDown) || view.start <= start {
		t.Fatalf("page down left %+v", *view)
	}
	if !l.key(fluidui.CustomElementContext{}, fluidui.KeyEqual) || view.span >= span {
		t.Fatalf("plus left %+v", *view)
	}
}

func TestNarrowTimelineKeepsItsControlsApart(t *testing.T) {
	e := timelineEditor(t, timelineRun())
	layoutEditor(t, e, fluidui.Rect{W: 560, H: 900})
	e.Tick()
	ids := []string{"pause", "clear", "earlier", "later", "zoom-out", "zoom-in", "fit", "kind", "filter"}
	var boxes []fluidui.Rect
	for _, id := range ids {
		w := e.widgets["editor:timeline-"+id]
		boxes = append(boxes, w.Bounds)
		if b := w.Bounds; b.X+b.W > e.bounds.W {
			t.Fatalf("%s runs off the panel: %+v", id, b)
		}
	}
	for i := range boxes {
		for j := i + 1; j < len(boxes); j++ {
			a, b := boxes[i], boxes[j]
			if a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H {
				t.Fatalf("%s and %s overlap: %+v %+v", ids[i], ids[j], a, b)
			}
		}
	}
}

func TestTimelineBarReachesTheNewest(t *testing.T) {
	e := zoomedTimeline(t)
	bar := e.widgets[timelineBar]
	if err := e.UI.ScrollTo(timelineBar, bar.ContentWidth, 0); err != nil {
		t.Fatal(err)
	}
	offset := bar.ScrollX
	e.Tick()
	view := &e.timeline.view
	if !view.following || !view.atEnd(e.timeline.log) || bar.ScrollX != offset {
		t.Fatalf("the thumb was pulled back from the end: %v, was %v, %+v", bar.ScrollX, offset, *view)
	}
}

func TestTimelinePansAwayFromTheEndALittleAtATime(t *testing.T) {
	e := zoomedTimeline(t)
	log, view := e.timeline.log, &e.timeline.view
	view.moveTo(log, view.latest(log))
	if !view.following {
		t.Fatalf("%+v", *view)
	}
	start := view.start
	const steps = 40
	step := view.span / 500 // (a trackpad's few points)
	for range steps {
		view.pan(log, -step)
	}
	if want := start - steps*step; math.Abs(view.start-want) > 1 || view.following {
		t.Fatalf("small pans went to %v, want %v: %+v", view.start, want, *view)
	}
}

func TestTimelineZoomKeepsThePointerStillAtTheEnd(t *testing.T) {
	e := zoomedTimeline(t)
	log, view := e.timeline.log, &e.timeline.view
	view.moveTo(log, view.latest(log))
	const share = .25
	at := view.start + view.span*share
	view.zoom(log, .5, share)
	if got := view.start + view.span*share; math.Abs(got-at) > 1 || view.following {
		t.Fatalf("the time under the pointer went from %v to %v: %+v", at, got, *view)
	}
}

// Shift is how a mouse pans, and letting go of it goes back to zooming, however quick.
func TestTimelineWheelFollowsShiftWithinABurst(t *testing.T) {
	e := zoomedTimeline(t)
	view := &e.timeline.view
	b := editorBounds(t, e, timelineLanes)
	x, y := b.X+b.W/2, b.Y+b.H/2
	span, start := view.span, view.start
	e.UI.Wheel(x, y, 40, 0)
	if view.span != span || view.start <= start {
		t.Fatalf("shift and the wheel did not pan: %+v", *view)
	}
	e.UI.Wheel(x, y, 0, -40)
	if view.span >= span {
		t.Fatalf("the wheel did not go back to zooming: %+v", *view)
	}
}

func TestOneControlsHistoryIsOneClickAway(t *testing.T) {
	e := timelineEditor(t, []viewtrace.Record{
		{Kind: viewtrace.KindEvent, Node: "save", Event: "click"},
		{Kind: viewtrace.KindEvent, Node: "name", Event: "change"},
		{Kind: viewtrace.KindEvent, Node: "save", Event: "click"},
	})
	if !editorInfo(e, "editor:timeline-only-control").Hidden {
		t.Fatal("offered with no record selected")
	}
	e.timeline.selectRecord(timelinePos(e, 0))
	e.Tick()
	if editorInfo(e, "editor:timeline-only-control").Hidden {
		t.Fatal("not offered for a record with a control")
	}
	e.timeline.onlyControl()
	e.Tick()
	if got := e.widgets["editor:timeline-filter"].Text; got != "save" {
		t.Fatalf("the filter says %q", got)
	}
	shown := 0
	for _, lane := range e.timeline.lanes {
		shown += len(lane)
	}
	if shown != 2 {
		t.Fatalf("%d records", shown)
	}
	if !editorInfo(e, "editor:timeline-only-control").Hidden {
		t.Fatal("still offered with the filter on")
	}
	before := e.timeline.selected
	if pos := e.timeline.neighbour(before, true); pos == 0 || e.timeline.log.Item(pos).Node != "save" {
		t.Fatalf("the next record is %d", pos)
	}
}

// TestALaneMarkCanBeAimedAtFromBesideIt: a record is a line a pixel or two wide, so a
// click a few pixels off still takes it, and the pointer rings what a click would take.
func TestALaneMarkCanBeAimedAtFromBesideIt(t *testing.T) {
	e := timelineEditor(t, timelineRun())
	l := e.timeline.element
	l.size = fluidui.ElementSize{Width: 800, Height: 180}
	e.timeline.view.settle(e.timeline.log)
	item := e.timeline.log.Item(timelinePos(e, 7))
	x := laneGutter + l.x(&e.timeline.view, float64(item.At))
	y := laneRuler + (float64(laneOf(item.Kind))+.5)*l.rowHeight()
	if got := l.recordAt(x+10, y); got != timelinePos(e, 7) {
		t.Fatalf("10px beside the mark took %d", got)
	}
	l.pointer(fluidui.CustomElementContext{}, fluidui.PointerEvent{Phase: fluidui.PointerMove, X: x + 10, Y: y})
	if l.hover != timelinePos(e, 7) {
		t.Fatalf("hovering beside the mark rings %d", l.hover)
	}
	l.HandleEvent(fluidui.CustomElementContext{}, fluidui.CustomElementEvent{Kind: fluidui.CustomPointerLeave})
	if l.hover != 0 {
		t.Fatal("the ring stays after the pointer leaves")
	}
}
