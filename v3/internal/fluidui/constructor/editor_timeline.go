//go:build !production

package constructor

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/syntax"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
	"github.com/wailsapp/wails/v3/internal/fluidui/workspaces"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// This file and the two beside it are development tools, so they build only where
// viewtrace is linked anyway: pkg/fluidui/view imports this package in production builds,
// where the recorder must not exist. editor_timeline_production.go takes their place.

const (
	traceDialog   = "editor:trace-dialog"
	timelineLanes = "editor:timeline-lanes"
	timelineBox   = "editor:timeline-lanes-box"
	timelineBar   = "editor:timeline-bar"

	timelineRow   = 26.
	timelineInset = 8.
	timelineGap   = 6.
	timelineSide  = 300.
	// The bar under the lanes, which shows and moves the stretch of the recording on show.
	timelineBarHeight = 12.
	timelineBarSlop   = .5 // points apart before the bar and the view disagree
	timelinePanShare  = .25
	timelinePageShare = .8
	timelineZoomStep  = 2.
	// From this height the lanes take the width, with the record and the cause graph
	// side by side below. A shorter panel puts them behind tabs beside the lanes.
	timelineStackFrom  = 280.
	timelineStartShare = .4  // a Bottom panel's, against what is above it
	timelineTabs       = 40. // the tab strip above it, which the split also shares out

	timelineRecordTab = "record"
	timelineStateTab  = "state"
	timelineCausesTab = "causes"

	timelineAllKinds = "all"
	traceFileName    = "trace.jsonl"
	traceFileMode    = 0o600 // what a run gives the file it writes
)

// timeline is the panel's state. A Tail reads the recording off the UI goroutine, and
// everything here runs on it.
type timeline struct {
	// e is the editor whose timeline this is, which its methods reach through it.
	e         *Editor
	tail      *viewtrace.Tail
	live      *viewtrace.Log // this run's records
	log       *viewtrace.Log // what is shown: live, or a saved trace
	savedName string         // the file log came from, when it is not live
	seen      uint64         // the newest Pos in lanes
	lanes     [laneCount][]uint64
	selected  uint64
	dark      bool // the appearance the graph was built for
	view      timelineView
	paused    bool
	held      []viewtrace.Record // what arrived while paused
	heldLost  uint64
	kind      string
	filter    string
	tab       string
	dirty     bool // the detail and the graph are out of date
	stale     bool // the panel needs painting

	element   *timelineElement
	detail    *fluidui.TextView
	graph     *fluidui.Flow
	graphSize [2]float64
	run       int // the run the graph's sequence numbers belong to
	dialog    traceDialogMode
	draft     string
	sources   map[string]*timelineSource
	located   chan timelineLocated
	loads     chan timelineLoad
	saves     chan timelineSaved
}

type traceDialogMode int

const (
	saveTraceDialog traceDialogMode = iota
	openTraceDialog
)

func timelinePanels() []workspaces.Panel {
	return []workspaces.Panel{{ID: timelinePanel, Title: "Timeline", Side: workspaces.Bottom, Beside: consolePanel}}
}

func (e *Editor) mountTimeline() error {
	host := e.Workspace.ContentID(timelinePanel)
	t := &e.timeline
	t.tab, t.kind = timelineRecordTab, timelineAllKinds
	t.view.fitted = true
	t.element = &timelineElement{e: e}
	label := "Timeline of recorded events, actions and property changes"
	// Sideways pans and up and down zooms, so one gesture has to stay one of them.
	element := fluidui.NewCustomElement(t.element, fluidui.CustomElementOptions{Focusable: true, KeepWheelAxis: true, Accessibility: &fluidui.AccessibilityOptions{Label: &label}}).ID(timelineLanes)
	// A custom element takes an absolute place only from a flex parent, and a panel is not one.
	if err := e.add(&fluidui.Widget{ID: timelineBox, Parent: host, Kind: fluidui.FlexKind, Flex: absolute(0, 0, 4, 4)}); err != nil {
		return err
	}
	if err := e.UI.AddChildTree(timelineBox, element); err != nil {
		return err
	}
	e.widgets[timelineLanes] = element.Widget
	if err := e.add(&fluidui.Widget{ID: "editor:timeline-state", Parent: host, Kind: fluidui.TextKind, Size: 12, Flex: absolute(0, 0, 4, 4)}); err != nil {
		return err
	}
	for _, button := range []struct {
		id, text, tip string
		action        func()
	}{
		{"pause", "Pause", "Stop showing new records. They are kept and arrive on Resume", e.timeline.togglePause},
		{"clear", "Clear", "Forget what is shown", e.timeline.clearTimeline},
		{"fit", "Fit", "Show the whole recording", e.timeline.fit},
		{"save", "Save trace…", "Write what is shown to a file that can be opened later", func() { e.showTraceDialog(saveTraceDialog) }},
		{"open", "Open trace…", "Show a trace saved here or sent by someone else", func() { e.showTraceDialog(openTraceDialog) }},
		{"live", "Live", "Go back to this run", e.timeline.showLive},
		{"tab-record", "Record", "", func() { e.timeline.showTab(timelineRecordTab) }},
		{"tab-state", "State", "Property values at the selected record, from the recording", func() { e.timeline.showTab(timelineStateTab) }},
		{"tab-causes", "Causes", "What led to the selected record, and what it led to", func() { e.timeline.showTab(timelineCausesTab) }},
		{"only-control", "Only this control", "Show only what happened to this control. Left and Right step through it", e.timeline.onlyControl},
		{"show-control", "Show on canvas", "Select this control in the design", e.showTimelineControl},
		{"open-code", "Open code", "Open this action's method", e.timeline.openCode},
	} {
		action := button.action
		if err := e.add(&fluidui.Widget{ID: "editor:timeline-" + button.id, Parent: host, Kind: fluidui.ButtonKind, Text: button.text, Tooltip: button.tip, Variant: fluidui.Outline, Flex: absolute(0, 0, 4, 4), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				action()
			}
		}}); err != nil {
			return err
		}
	}
	for _, button := range []struct {
		id, tip string
		icon    lucide.Icon
		action  func()
	}{
		{"earlier", "Show earlier records", lucide.ChevronLeft, func() { e.timeline.pan(-timelinePanShare) }},
		{"later", "Show later records", lucide.ChevronRight, func() { e.timeline.pan(timelinePanShare) }},
		{"zoom-out", "Zoom out", lucide.ZoomOut, func() { e.timeline.zoom(timelineZoomStep) }},
		{"zoom-in", "Zoom in", lucide.ZoomIn, func() { e.timeline.zoom(1 / timelineZoomStep) }},
	} {
		action, label := button.action, button.tip
		if err := e.add(&fluidui.Widget{ID: "editor:timeline-" + button.id, Parent: host, Kind: fluidui.ButtonKind, Icons: fluidui.IconSlots{Leading: button.icon}, Tooltip: button.tip, Variant: fluidui.Outline, Accessibility: &fluidui.AccessibilityOptions{Label: &label}, Flex: absolute(0, 0, 4, 4), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				action()
			}
		}}); err != nil {
			return err
		}
	}
	barLabel := "Position in the recording"
	if err := e.add(&fluidui.Widget{ID: timelineBar, Parent: host, Kind: fluidui.ScrollAreaKind, Disabled: true, Accessibility: &fluidui.AccessibilityOptions{Label: &barLabel}, Bounds: fluidui.Rect{W: 4, H: 4}, Flex: absolute(0, 0, 4, 4),
		ScrollArea: &fluidui.ScrollAreaOptions{Behavior: fluidui.ScrollInstant, HorizontalElasticity: fluidui.ScrollElasticNone, VerticalElasticity: fluidui.ScrollElasticNone},
		OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Scroll {
				e.timeline.barMoved()
			}
		}}); err != nil {
		return err
	}
	options := []fluidui.SelectOption{{Value: timelineAllKinds, Label: "All kinds"}}
	for _, kind := range []viewtrace.Kind{viewtrace.KindEvent, viewtrace.KindAction, viewtrace.KindProperty, viewtrace.KindControl, viewtrace.KindComponent, viewtrace.KindReload, viewtrace.KindRebuild, viewtrace.KindSession, viewtrace.KindDropped} {
		options = append(options, fluidui.SelectOption{Value: string(kind), Label: string(kind)})
	}
	if err := e.add(&fluidui.Widget{ID: "editor:timeline-kind", Parent: host, Kind: fluidui.SelectKind, Choice: timelineAllKinds, Options: options, Tooltip: "Show one kind of record", Flex: absolute(0, 0, 4, 4), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Change {
			e.timeline.setFilter(fmt.Sprint(ev.Value), t.filter)
		}
	}}); err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: "editor:timeline-filter", Parent: host, Kind: fluidui.InputKind, Placeholder: "Control or name", Flex: absolute(0, 0, 4, 4), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Change || ev.Type == fluidui.Commit {
			e.timeline.setFilter(t.kind, fmt.Sprint(ev.Value))
		}
	}}); err != nil {
		return err
	}
	detail, err := e.UI.AddTextView(fluidui.TextViewOptions{ID: "editor:timeline-detail", Parent: host, Language: syntax.Plain, Flex: absolute(0, 0, 4, 4)})
	if err != nil {
		return err
	}
	t.detail = detail
	e.widgets[detail.Root().ID] = detail.Root()
	firm(detail.Root())
	t.graph = fluidui.NewFlow("editor:timeline-graph", fluidui.FlowProps{
		Label: "What caused the selected record, and what it caused", FitView: true, FitPadding: .12, MinZoom: .25, MaxZoom: 1.5,
		Interaction: &fluidui.FlowInteraction{PanOnDrag: true, ZoomOnScroll: true, ElementsSelectable: true},
		HideMiniMap: true, HideControls: true, HideHandles: true, Background: fluidui.FlowBackgroundNone,
		DefaultMarkerEnd: flow.MarkerArrowClosed, DefaultEdgeType: flow.EdgeSmoothStep,
		NodeStyle:   &fluidui.FlowNodeStyle{FontSize: 15, DescriptionSize: 13, BadgeSize: 11},
		OnNodeClick: e.timeline.nodeClick, OnNodeDoubleClick: e.timeline.nodeActivate,
	})
	if err := e.UI.AddChildTree(host, t.graph.Element); err != nil {
		return err
	}
	root := t.graph.Root()
	root.Flex = absolute(0, 0, 4, 4)
	e.widgets[root.ID] = root
	if err := e.mountTraceDialog(); err != nil {
		return err
	}
	t.stale = true
	e.timeline.showDetail()
	return nil
}

func (e *Editor) mountTraceDialog() error {
	const width = 480.
	t := &e.timeline
	for _, w := range []*fluidui.Widget{
		{ID: traceDialog, Kind: fluidui.DialogKind, Text: "Save trace", Dialog: &fluidui.DialogOptions{ContentID: "editor:trace-body", FooterID: "editor:trace-footer"}},
		{ID: "editor:trace-body", Parent: traceDialog, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: width, H: 64}, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8}},
		{ID: "editor:trace-label", Parent: "editor:trace-body", Kind: fluidui.TextKind, Text: "File path", Bounds: fluidui.Rect{W: width, H: 20}},
		{ID: "editor:trace-path", Parent: "editor:trace-body", Kind: fluidui.InputKind, Bounds: fluidui.Rect{W: width, H: 34}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Change || ev.Type == fluidui.Commit {
				t.draft = fmt.Sprint(ev.Value)
			}
		}},
		{ID: "editor:trace-footer", Parent: traceDialog, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: width, H: 38}, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8}},
	} {
		if err := e.add(w); err != nil {
			return err
		}
	}
	for _, button := range []struct {
		id, text string
		variant  fluidui.Variant
		action   func()
	}{
		{"editor:trace-confirm", "Save", fluidui.Default, e.timeline.confirmTraceDialog},
		{"editor:trace-cancel", "Cancel", fluidui.Outline, func() { e.report(e.UI.CloseOverlay(traceDialog)) }},
	} {
		action := button.action
		if err := e.add(&fluidui.Widget{ID: button.id, Parent: "editor:trace-footer", Kind: fluidui.ButtonKind, Text: button.text, Variant: button.variant, Bounds: fluidui.Rect{W: 96, H: 34}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				action()
			}
		}}); err != nil {
			return err
		}
	}
	return nil
}

// syncTimelinePanel offers the panel to the projects that can be run.
func (e *Editor) syncTimelinePanel() {
	e.timeline.sources = nil // a method's place belongs to its project
}

// layoutTimeline fits the panel to its size: controls on top, the lanes on the left,
// and the record, state and causes beside them. A narrow panel gives the causes a tab.
func (e *Editor) layoutTimeline() {
	b, ok := e.Workspace.ContentBounds(timelinePanel)
	if !ok {
		return
	}
	t := &e.timeline
	y := timelineInset - 2
	x := timelineInset
	button := func(id string, width float64) {
		place(e.widgets["editor:timeline-"+id], x, y, width, timelineRow)
		x += width + timelineGap
	}
	button("pause", e.buttonWidth("Pause", "Resume"))
	button("clear", e.buttonWidth("Clear"))
	for _, id := range []string{"earlier", "later", "zoom-out", "zoom-in"} {
		button(id, timelineRow)
	}
	button("fit", e.buttonWidth("Fit"))
	filter := max(120, min(220, b.W/5))
	if x+110+timelineGap+filter > b.W-timelineInset { // A narrow panel takes a row for these.
		x = timelineInset
		y += timelineRow + timelineGap
	}
	button("kind", 110)
	button("filter", filter)
	right := b.W - timelineInset
	saving := e.buttonWidth("Open trace…") + e.buttonWidth("Save trace…") + timelineGap
	if live := e.widgets["editor:timeline-live"]; !live.Hidden {
		saving += e.buttonWidth("Live") + timelineGap
	}
	if x+saving > right { // A narrow panel takes a second row for these.
		x = timelineInset
		y += timelineRow + timelineGap
	}
	trailing := func(id string, width float64) {
		right -= width
		place(e.widgets["editor:timeline-"+id], right, y, width, timelineRow)
		right -= timelineGap
	}
	trailing("open", e.buttonWidth("Open trace…"))
	trailing("save", e.buttonWidth("Save trace…"))
	live := e.widgets["editor:timeline-live"]
	live.Hidden = t.savedName == "" || t.live == nil
	if !live.Hidden {
		trailing("live", e.buttonWidth("Live"))
	}
	state := e.widgets["editor:timeline-state"]
	state.Hidden = right-x < 60
	place(state, x+2, y+5, max(0, right-x-4), timelineRow-6)

	top := y + timelineRow + timelineGap
	height := max(0, b.H-top-timelineInset)
	width := max(0, b.W-2*timelineInset)
	stacked := b.H >= timelineStackFrom
	lanes := fluidui.Rect{X: timelineInset, Y: top, W: width, H: height}
	column := fluidui.Rect{}
	if stacked {
		lanes.H = height * .42
		column = fluidui.Rect{X: timelineInset, Y: top + lanes.H + timelineGap, W: max((width-timelineGap)*.4, min(timelineSide+40, width/2)), H: height - lanes.H - timelineGap}
	} else {
		lanes.W = max(0, width-timelineSide-timelineGap)
		column = fluidui.Rect{X: timelineInset + lanes.W + timelineGap, Y: top, W: timelineSide, H: height}
	}
	place(e.widgets[timelineBox], 0, 0, b.W, b.H)
	// The lanes keep their size whatever the zoom, with the bar in a strip of its own that
	// lines up with the plot, so that the thumb stands over the time it shows.
	plotHeight := max(0, lanes.H-timelineBarHeight-2)
	place(e.widgets[timelineLanes], lanes.X, lanes.Y, lanes.W, plotHeight)
	place(e.widgets[timelineBar], lanes.X+laneGutter, lanes.Y+plotHeight+2, max(4, lanes.W-laneGutter), timelineBarHeight)
	e.timeline.syncBar()

	x = column.X
	y = column.Y
	tab := func(id string, hidden bool) {
		w := e.widgets["editor:timeline-tab-"+id]
		w.Hidden = hidden
		if !hidden {
			width := e.buttonWidth(w.Text)
			place(w, x, y, width, timelineRow)
			x += width + 4
		}
	}
	tab(timelineRecordTab, false)
	tab(timelineStateTab, false)
	tab(timelineCausesTab, stacked)
	if stacked && t.tab == timelineCausesTab {
		t.tab = timelineRecordTab
		t.dirty = true
	}
	// The tabs must stay reachable, so the buttons that come and go with the record go
	// beside them only if they fit, and otherwise have a row beneath.
	needed := 0.
	for _, id := range []string{"open-code", "only-control", "show-control"} {
		if w := e.widgets["editor:timeline-"+id]; !w.Hidden {
			needed += e.buttonWidth(w.Text) + 4
		}
	}
	below := column.Y + timelineRow + 4
	end := column.X + column.W
	if needed > 0 && end-needed < x {
		y = below
		below += timelineRow + 4
	}
	action := func(id string) {
		w := e.widgets["editor:timeline-"+id]
		if !w.Hidden {
			width := e.buttonWidth(w.Text)
			place(w, end-width, y, width, timelineRow)
			end -= width + 4
		}
	}
	action("open-code")
	action("only-control")
	action("show-control")

	rest := max(0, column.Y+column.H-below)
	showDetail := t.tab != timelineCausesTab
	view, graph := t.detail.Root(), t.graph.Root()
	view.Hidden, graph.Hidden = !showDetail, showDetail && !stacked
	place(view, column.X, below, column.W, rest)
	if stacked {
		place(graph, column.X+column.W+timelineGap, column.Y, width-column.W-timelineGap, column.H)
	} else {
		place(graph, column.X, below, column.W, rest)
	}
	if size := [2]float64{graph.Bounds.W, graph.Bounds.H}; size != t.graphSize {
		t.graphSize = size
		t.graph.FitView()
	}
	e.timeline.markTabs()
}

func (t *timeline) markTabs() {
	e := t.e
	for _, id := range []string{timelineRecordTab, timelineStateTab, timelineCausesTab} {
		w := e.widgets["editor:timeline-tab-"+id]
		w.Variant = fluidui.Ghost
		if t.tab == id {
			w.Variant = fluidui.Secondary
		}
	}
}

// FollowTrace shows the recording a run is writing to path. It replaces what was
// shown: a Run starts afresh, and Save trace keeps what should outlive it.
func (e *Editor) FollowTrace(path string) {
	t := &e.timeline
	if t.tail != nil {
		t.tail.Stop()
	}
	t.live = viewtrace.NewLog(viewtrace.SessionCapacity)
	t.held, t.heldLost, t.paused = nil, 0, false
	e.timeline.showLog(t.live, "")
	t.tail = viewtrace.TailFile(path)
}

// stopTrace has the Tail finish once its run has ended, which leaves the file's last
// lines to arrive. A wails3 dev that rebuilds is still one job, and so still one Tail.
func (e *Editor) stopTrace() {
	if e.timeline.tail != nil {
		e.timeline.tail.Stop()
	}
}

// timelineBusy reports work in the background that needs Tick to look for it.
func (e *Editor) timelineBusy() bool {
	t := &e.timeline
	return t.tail != nil || t.loads != nil || t.saves != nil || t.located != nil
}

// pollTimeline brings in what the background has done. It costs nothing without a
// run or a saved trace, and what it adds is what a frame can afford: at most a ring.
func (e *Editor) pollTimeline() bool {
	t := &e.timeline
	if t.tail != nil {
		done := t.tail.Done() // before the Drain, so that nothing can slip past it
		records, lost := t.tail.Drain()
		e.timeline.receiveRecords(records, lost)
		if done {
			t.tail, t.stale = nil, true
		}
	}
	e.timeline.collectWork()
	if t.dark != e.themeTarget.Dark { // The graph's colours are chosen when it is built.
		t.dark, t.dirty = e.themeTarget.Dark, true
	}
	if t.selected != 0 && t.log != nil && t.log.Item(t.selected) == nil {
		t.selected, t.dirty = 0, true
	}
	changed := false
	if t.dirty {
		t.dirty = false
		e.timeline.showDetail()
		changed = true
	}
	if t.stale {
		t.stale = false
		e.timeline.syncControls()
		changed = changed || e.Workspace.Showing(timelinePanel)
	}
	return changed
}

func (t *timeline) receiveRecords(records []viewtrace.Record, lost uint64) {
	if lost > 0 {
		records = append([]viewtrace.Record{{Kind: viewtrace.KindDropped, Dropped: lost}}, records...)
	}
	if len(records) == 0 {
		return
	}
	if t.paused {
		t.held = append(t.held, records...)
		if extra := len(t.held) - viewtrace.SessionCapacity; extra > 0 {
			t.held = t.held[extra:]
			t.heldLost += uint64(extra)
		}
		t.stale = true
		return
	}
	for _, record := range records {
		t.live.Add(record)
	}
	if t.log == t.live {
		t.extend()
	}
}

func (t *timeline) togglePause() {
	t.paused = !t.paused
	if !t.paused {
		held, lost := t.held, t.heldLost
		t.held, t.heldLost = nil, 0
		if t.live != nil {
			t.receiveRecords(held, lost)
		}
	}
	t.stale = true
}

func (t *timeline) clearTimeline() {
	t.held, t.heldLost = nil, 0
	if t.log == nil {
		return
	}
	t.log.Clear()
	if t.savedName != "" {
		t.showLog(t.live, "")
		return
	}
	t.showLog(t.log, "")
}

func (t *timeline) fit() {
	t.view.fitted = true
	t.stale = true
}

// pan moves the view by a share of what it shows, negative for earlier.
func (t *timeline) pan(share float64) {
	t.view.pan(t.log, share*t.view.span)
	t.stale = true
}

// zoom zooms about the selected record if it is in view, and otherwise about the
// middle, as a button or a key has no pointer to keep still.
func (t *timeline) zoom(factor float64) {
	t.view.settle(t.log)
	fraction := .5
	if item := t.selectedRecord(); item != nil {
		if at := (float64(item.At) - t.view.start) / t.view.span; at >= 0 && at <= 1 {
			fraction = at
		}
	}
	t.view.zoom(t.log, factor, fraction)
	t.stale = true
}

// syncBar has the bar show the view: its content is the recording, at the scale of
// the view, so the thumb is as long as the view is and stands where it does.
func (t *timeline) syncBar() {
	e := t.e
	bar := e.widgets[timelineBar]
	t.view.settle(t.log)
	first, whole := t.view.reach(t.log)
	scale := bar.Bounds.W / t.view.span
	bar.ContentWidth, bar.Disabled = whole*scale, t.view.fitted
	if at := (t.view.start - first) * scale; !t.view.fitted && math.Abs(at-bar.ScrollX) > timelineBarSlop {
		e.reportBuild(e.UI.ScrollTo(timelineBar, at, 0))
	}
}

// barMoved has the view follow the bar. What syncBar has just set is
// already where the view is, so it ends there.
func (t *timeline) barMoved() {
	e := t.e
	bar := e.widgets[timelineBar]
	t.view.settle(t.log)
	first, _ := t.view.reach(t.log)
	scale := bar.Bounds.W / t.view.span
	if at := (t.view.start - first) * scale; !t.view.fitted && math.Abs(at-bar.ScrollX) > timelineBarSlop {
		t.view.moveTo(t.log, first+bar.ScrollX/scale)
		t.stale = true
	}
}

func (t *timeline) showLive() { t.showLog(t.live, "") }

// showLog puts a log in the panel, from the start.
func (t *timeline) showLog(log *viewtrace.Log, saved string) {
	e := t.e
	t.log, t.savedName = log, saved
	t.selected, t.seen = 0, 0
	t.view = timelineView{fitted: true}
	t.lanes = [laneCount][]uint64{}
	t.dirty, t.stale = true, true
	t.extend()
	e.geometryDirty = true
}

// matches applies the filters. An action's end shows as the bar of its start.
func (t *timeline) matches(item *viewtrace.Item) bool {
	if item.Kind == viewtrace.KindAction && item.Phase == viewtrace.PhaseEnd && t.log.Item(item.Start) != nil {
		return false
	}
	if t.kind != timelineAllKinds && string(item.Kind) != t.kind {
		return false
	}
	if t.filter == "" {
		return true
	}
	return slices.ContainsFunc([]string{item.Node, item.Name, item.Action, item.Target, item.Event}, func(text string) bool {
		return strings.Contains(strings.ToLower(text), t.filter)
	})
}

// extend adds what is new to the lanes, and lets go of what left the ring.
func (t *timeline) extend() {
	t.stale = true
	if t.log == nil {
		return
	}
	first := max(t.seen+1, t.log.Oldest())
	for pos := first; pos <= t.log.Newest(); pos++ {
		if item := t.log.Item(pos); t.matches(item) {
			lane := laneOf(item.Kind)
			t.lanes[lane] = append(t.lanes[lane], pos)
		}
	}
	t.seen = t.log.Newest()
	oldest := t.log.Oldest()
	for lane := range t.lanes {
		gone, _ := slices.BinarySearch(t.lanes[lane], oldest)
		t.lanes[lane] = t.lanes[lane][gone:]
	}
	// An action selected while it ran gains its end, and State and Causes look ahead.
	t.dirty = t.dirty || t.selected != 0
}

func (t *timeline) setFilter(kind, filter string) {
	t.kind, t.filter = kind, strings.ToLower(strings.TrimSpace(filter))
	t.lanes = [laneCount][]uint64{}
	t.seen = 0
	if t.log != nil {
		t.seen = t.log.Oldest() - 1
	}
	t.extend()
}

func (t *timeline) showTab(tab string) {
	e := t.e
	t.tab = tab
	t.dirty = true
	e.geometryDirty = true
}

// selectRecord shows a record, or its action's start when given an end.
func (t *timeline) selectRecord(pos uint64) {
	item := t.log.Item(pos)
	if item == nil {
		return
	}
	if start := t.log.Item(item.Start); start != nil {
		pos = start.Pos
	}
	if t.selected != pos {
		t.selected, t.dirty = pos, true
	}
	t.stale = true
	t.view.reveal(t.log.Item(pos).At, t.log)
	t.locateAction(t.log.Item(pos))
}

// syncControls says what the buttons can do, and what is being shown.
func (t *timeline) syncControls() {
	e := t.e
	held := t.log != nil && t.log.Len() > 0
	e.widgets["editor:timeline-save"].Disabled = !held
	e.widgets["editor:timeline-clear"].Disabled = !held && len(t.held) == 0
	e.widgets["editor:timeline-fit"].Disabled = !held
	t.view.settle(t.log)
	e.widgets["editor:timeline-earlier"].Disabled = t.view.fitted || t.view.atStart(t.log)
	e.widgets["editor:timeline-later"].Disabled = t.view.fitted || t.view.atEnd(t.log)
	e.widgets["editor:timeline-zoom-out"].Disabled = t.view.fitted
	e.widgets["editor:timeline-zoom-in"].Disabled = !held || t.view.span <= float64(laneMinSpan)
	t.syncBar()
	e.widgets["editor:timeline-pause"].Disabled = t.tail == nil && !t.paused
	e.widgets["editor:timeline-pause"].Text = "Pause"
	if t.paused {
		e.widgets["editor:timeline-pause"].Text = "Resume"
	}
	summary := t.summary()
	e.widgets["editor:timeline-state"].Text = summary
	e.widgets[timelineLanes].Text = summary
}

func (t *timeline) summary() string {
	shown := 0
	for _, lane := range t.lanes {
		shown += len(lane)
	}
	held := 0
	if t.log != nil {
		held = t.log.Len()
	}
	parts := []string{fmt.Sprintf("%d records", held)}
	if shown != held && (t.kind != timelineAllKinds || t.filter != "") {
		parts[0] = fmt.Sprintf("%d of %d records", shown, held)
	}
	if t.log != nil && t.log.Runs() > 1 {
		parts = append(parts, fmt.Sprintf("%d runs", t.log.Runs()))
	}
	switch {
	case t.savedName != "":
		parts = append(parts, t.savedName)
	case t.paused:
		parts = append(parts, fmt.Sprintf("paused, %d waiting", len(t.held)))
	case t.tail != nil:
		parts = append(parts, "live")
	}
	return strings.Join(parts, " · ")
}

// showTraceDialog asks for a path, there being no file dialog in the toolkit.
func (e *Editor) showTraceDialog(mode traceDialogMode) {
	t := &e.timeline
	t.dialog = mode
	dialog, confirm := e.widgets[traceDialog], e.widgets["editor:trace-confirm"]
	t.draft = ""
	dialog.Text, dialog.Content, confirm.Text = "Save trace", "Secret values were never recorded, so they are not in the file.", "Save"
	if mode == saveTraceDialog {
		if directory, err := ProjectDirectory(e.Path); err == nil {
			t.draft = filepath.Join(directory, traceFileName)
		}
	} else {
		dialog.Text, dialog.Content, confirm.Text = "Open trace", "Open a trace from Save trace, or the file WAILS_FLUIDUI_TRACE writes.", "Open"
	}
	e.widgets["editor:trace-path"].Text = t.draft
	e.report(e.UI.OpenOverlay(traceDialog))
}

func (t *timeline) confirmTraceDialog() {
	e := t.e
	path := strings.TrimSpace(t.draft)
	if path == "" {
		return
	}
	e.report(e.UI.CloseOverlay(traceDialog))
	if t.dialog == saveTraceDialog {
		t.saveTrace(path)
		return
	}
	t.openTrace(path)
}

type timelineSaved struct {
	path  string
	count int
	err   error
}

// saveTrace writes what is shown, on another goroutine: not the run's file, which may
// hold more, or values that have since turned out to be secret. An existing file is
// somebody's, so it is left alone.
func (t *timeline) saveTrace(path string) {
	if t.log == nil {
		return
	}
	records := t.log.Records()
	saves := make(chan timelineSaved, 1)
	t.saves = saves
	go func() {
		saves <- timelineSaved{path, len(records), writeTrace(path, records)}
	}()
}

func writeTrace(path string, records []viewtrace.Record) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, traceFileMode)
	if err != nil {
		return err
	}
	if err := viewtrace.WriteRecords(file, records); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

type timelineLoad struct {
	path string
	log  *viewtrace.Log
	bad  int
	err  error
}

func (t *timeline) openTrace(path string) {
	e := t.e
	loads := make(chan timelineLoad, 1)
	t.loads = loads
	e.Status = "Opening " + filepath.Base(path) + "…"
	go func() { loads <- loadTrace(path) }()
}

func loadTrace(path string) timelineLoad {
	loaded := timelineLoad{path: path}
	file, err := os.Open(path)
	if err != nil {
		loaded.err = err
		return loaded
	}
	defer file.Close()
	log := viewtrace.NewLog(viewtrace.SessionCapacity)
	var newer int
	loaded.bad, loaded.err = viewtrace.Decode(file, func(record viewtrace.Record) {
		if record.Kind == viewtrace.KindSession && record.Format > viewtrace.Format {
			newer = record.Format
		}
		log.Add(record)
	})
	switch {
	case loaded.err != nil:
	case newer != 0:
		loaded.err = fmt.Errorf("%s is trace format %d, and this Constructor reads format %d", filepath.Base(path), newer, viewtrace.Format)
	case log.Len() == 0:
		loaded.err = fmt.Errorf("%s holds no trace records", filepath.Base(path))
	}
	loaded.log = log
	return loaded
}

func (t *timeline) collectWork() {
	e := t.e
	if t.saves != nil {
		select {
		case saved := <-t.saves:
			t.saves = nil
			e.Status = fmt.Sprintf("Saved %d records to %s", saved.count, filepath.Base(saved.path))
			if saved.err != nil {
				e.Status = "Could not save the trace: " + saved.err.Error()
			}
		default:
		}
	}
	if t.loads != nil {
		select {
		case loaded := <-t.loads:
			t.loads = nil
			if loaded.err != nil {
				e.Status = "Could not open the trace: " + loaded.err.Error()
				break
			}
			name := filepath.Base(loaded.path)
			t.showLog(loaded.log, name)
			e.Status = fmt.Sprintf("Opened %s", name)
			if loaded.bad > 0 {
				e.Status = fmt.Sprintf("Opened %s, leaving out %d lines that were not records", name, loaded.bad)
			}
			e.reportBuild(e.Workspace.Activate(timelinePanel))
		default:
		}
	}
	if t.located != nil {
		for pending := true; pending; {
			select {
			case found := <-t.located:
				if t.sources != nil {
					t.sources[found.name] = found.source
				}
				t.dirty = true
				if !t.locating() {
					t.located = nil
					pending = false
				}
			default:
				pending = false
			}
		}
	}
}

// timelineSource is where an action's method is, once that is known.
type timelineSource struct {
	location SourceLocation
	err      error
	waiting  bool
}

type timelineLocated struct {
	name   string
	source *timelineSource
}

func (t *timeline) locating() bool {
	for _, source := range t.sources {
		if source.waiting {
			return true
		}
	}
	return false
}

// locateAction asks viewgen where a method is. That runs the CLI, so it happens once
// a name, off the UI goroutine. An action such as open:settings has no method.
func (t *timeline) locateAction(item *viewtrace.Item) {
	e := t.e
	if item.Kind != viewtrace.KindAction || !e.goCode() || !actionMethod(item.Name) || t.sources[item.Name] != nil {
		return
	}
	if t.sources == nil {
		t.sources = map[string]*timelineSource{}
	}
	if t.located == nil {
		t.located = make(chan timelineLocated, 32)
	}
	t.sources[item.Name] = &timelineSource{waiting: true}
	code, view, name, located := e.Code, e.Path, item.Name, t.located
	go func() {
		location, err := code.Where(view, name)
		located <- timelineLocated{name, &timelineSource{location: location, err: err}}
	}()
}

// actionMethod tells a model's method, model.member, from any other action name.
func actionMethod(name string) bool {
	model, member, found := strings.Cut(name, ".")
	return found && model != "" && member != "" && !strings.ContainsAny(name, ": ")
}

// timelineControl is the canvas node a record is about, if this project has it.
func (e *Editor) timelineControl(item *viewtrace.Item) string {
	if item == nil || item.Node == "" || e.Document.Node(item.Node) == nil {
		return ""
	}
	if item.View != "" && filepath.Base(item.View) != filepath.Base(e.Path) {
		return ""
	}
	return item.Node
}

// onlyControl is the question a person usually comes with: what happened to this
// one? It goes through the filter, so what it did is on show and is undone by clearing it.
func (t *timeline) onlyControl() {
	e := t.e
	item := t.selectedRecord()
	if item == nil || item.Node == "" {
		return
	}
	e.widgets["editor:timeline-filter"].Text = item.Node
	t.setFilter(t.kind, item.Node)
	t.dirty = true
	e.report(e.UI.Focus(timelineLanes)) // Left and Right now step through its history
}

func (e *Editor) showTimelineControl() {
	if id := e.timelineControl(e.timeline.selectedRecord()); id != "" {
		e.ShowStage(stageDesign)
		e.selectNode(id)
		e.Status = "Selected " + id
	}
}

func (t *timeline) openCode() {
	e := t.e
	if item := t.selectedRecord(); item != nil && item.Kind == viewtrace.KindAction && actionMethod(item.Name) {
		e.openCode(item.Name)
	}
}

func (t *timeline) selectedRecord() *viewtrace.Item {
	if t.log == nil {
		return nil
	}
	return t.log.Item(t.selected)
}
