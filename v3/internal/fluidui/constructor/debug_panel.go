package constructor

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/workspaces"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	debugPanelID = "debug"

	debugBody       = "debug:body"
	debugRows       = "debug:rows"
	debugInstall    = "debug:install"
	debugWatchAdd   = "debug:watch-add"
	debugThreadPick = "debug:thread"
	debugFrames     = "debug:frames"
	debugVariables  = "debug:variables"
	debugGoroutines = "debug:goroutines"
	debugRuntime    = "debug:runtime"

	debugRowH    = 24.
	debugTreeRow = 22.
	debugValueAt = 160  // characters of a value a row shows
	debugSplitAt = 560. // narrower than this, the frames go above the variables
)

// mountPanel builds the debugger's tool windows: Threads & Variables, with the
// goroutine chosen over its frames beside the variables and watches, as in GoLand;
// Goroutines; and Breakpoints. Their toolbar is in their tab strip (withPanelActions).
func (d *debugState) mountPanel() error {
	e := d.e
	host := e.Workspace.ContentID(debugPanelID)
	d = d.ready()
	if err := e.add(&fluidui.Widget{ID: debugThreadPick, Parent: host, Kind: fluidui.SelectKind, Size: 12, Bounds: fluidui.Rect{W: 200, H: 28}, OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Change {
			if thread, err := strconv.Atoi(fmt.Sprint(ev.Value)); err == nil && thread != e.debug.thread {
				e.debug.selectThread(thread)
			}
		}
	}}); err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: debugInstall, Parent: host, Kind: fluidui.ButtonKind, Variant: fluidui.Outline, Text: "Install Delve", Hidden: true, Bounds: fluidui.Rect{W: 120, H: 28}, OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Click {
			e.debug.installDelve()
		}
	}}); err != nil {
		return err
	}
	var err error
	d.frameTree, err = e.UI.AddTreeView(fluidui.TreeViewOptions{ID: debugFrames, Parent: host, Bounds: fluidui.Rect{W: 4, H: 4}, RowHeight: debugTreeRow, FixedRowHeight: true, TextSize: 12, Indent: 6,
		OnSelect: func(id string) {
			if index, err := strconv.Atoi(strings.TrimPrefix(id, "f:")); err == nil && index != e.debug.frame {
				e.debug.selectFrame(index, true)
			}
		}})
	if err != nil {
		return err
	}
	d.varTree, err = e.UI.AddTreeView(fluidui.TreeViewOptions{ID: debugVariables, Parent: host, Bounds: fluidui.Rect{W: 4, H: 4}, RowHeight: debugTreeRow, FixedRowHeight: true, TextSize: 12, Indent: 14, Guides: true,
		RowTooltip: e.debug.variableTooltip, OnExpand: e.debug.expandVariable, OnSelect: e.debug.showMoreVariables, OnActivate: e.debug.showMoreVariables})
	if err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: debugWatchAdd, Parent: host, Kind: fluidui.InputKind, Placeholder: "Evaluate an expression, or Enter to watch it", Size: 12, FontFamily: fluidui.MonospaceFont, Bounds: fluidui.Rect{W: 200, H: 28}, OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Commit {
			e.debug.addWatch(strings.TrimSpace(e.widgets[debugWatchAdd].Text))
		}
	}}); err != nil {
		return err
	}

	goroutines := e.Workspace.ContentID(goroutinesPanelID)
	d.goTree, err = e.UI.AddTreeView(fluidui.TreeViewOptions{ID: debugGoroutines, Parent: goroutines, Bounds: fluidui.Rect{W: 4, H: 4}, RowHeight: debugTreeRow, FixedRowHeight: true, TextSize: 12, Indent: 14,
		RowTooltip: e.debug.goroutineTooltip, OnActivate: e.debug.chooseGoroutine, OnSelect: e.debug.chooseGoroutine})
	if err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: debugRuntime, Parent: goroutines, Kind: fluidui.CheckboxKind, Bounds: fluidui.Rect{W: 18, H: 18}, OnEvent: func(ev fluidui.Event) {
		if on, ok := ev.Value.(bool); ok && ev.Type == fluidui.Change {
			e.debug.showRuntime = on
			e.debug.dirty = true
		}
	}}); err != nil {
		return err
	}
	if err := e.add(fluidui.Element{Widget: &fluidui.Widget{ID: debugRuntime + "-label", Parent: goroutines, Kind: fluidui.LabelKind, Text: "Show the runtime's goroutines", Size: 12, Bounds: fluidui.Rect{W: 200, H: 18}}}.For(debugRuntime).Widget); err != nil {
		return err
	}

	breakpoints := e.Workspace.ContentID(breakpointsPanelID)
	if err := e.add(&fluidui.Widget{ID: debugBody, Parent: breakpoints, Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{W: 200, H: 200}}); err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: debugRows, Parent: debugBody, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(200), Padding: fluidui.Edges{Left: 6, Right: 6, Bottom: 10}, Gap: 1}}); err != nil {
		return err
	}
	// The trees' roots, so that the panels place and show them as their other parts.
	e.widgets[debugFrames], e.widgets[debugVariables], e.widgets[debugGoroutines] = d.frameTree.Root(), d.varTree.Root(), d.goTree.Root()
	for _, tree := range []*fluidui.TreeView{d.frameTree, d.varTree, d.goTree} {
		tree.Root().ScrollArea = workspaces.Firm()
	}
	d.dirty = true
	return nil
}

// showPanel brings the debugger's Threads & Variables forward, on the Code stage.
func (d *debugState) showPanel() {
	e := d.e
	if e.stage != stageCode {
		e.ShowStage(stageCode)
	}
	e.syncStagePanels()
	e.reportBuild(e.Workspace.Activate(debugPanelID))
	e.geometryDirty = true
}

// layoutPanel places the debugger's parts in their tool windows.
func (d *debugState) layoutPanel() {
	e := d.e
	if e.widgets[debugThreadPick] == nil {
		return
	}
	// A panel places its children by their bounds; it is not a flex container.
	place := func(id string, x, y, width, height float64) {
		if w := e.widgets[id]; w != nil {
			w.Bounds = fluidui.Rect{X: x, Y: y, W: max(0, width), H: max(0, height)}
		}
	}
	if b, ok := e.Workspace.ContentBounds(debugPanelID); ok {
		top := 6.
		if b.W >= debugSplitAt {
			left := max(240, b.W*.42)
			place(debugThreadPick, 6, top, left-12, 28)
			place(debugInstall, 6, top, 130, 28)
			place(debugFrames, 4, top+34, left-8, b.H-top-38)
			place(debugWatchAdd, left+4, top, b.W-left-10, 28)
			place(debugVariables, left, top+34, b.W-left-4, b.H-top-38)
		} else {
			frames := float64(min(max(len(d.frames), 1), 5))*debugTreeRow + 4
			place(debugThreadPick, 6, top, b.W-12, 28)
			place(debugInstall, 6, top, 130, 28)
			place(debugFrames, 4, top+34, b.W-8, frames)
			y := top + 34 + frames + 6
			place(debugWatchAdd, 6, y, b.W-12, 28)
			place(debugVariables, 4, y+34, b.W-8, b.H-y-38)
		}
	}
	if b, ok := e.Workspace.ContentBounds(goroutinesPanelID); ok {
		place(debugRuntime, 10, 8, 18, 18)
		place(debugRuntime+"-label", 34, 8, b.W-44, 18)
		place(debugGoroutines, 4, 32, b.W-8, b.H-36)
	}
	if b, ok := e.Workspace.ContentBounds(breakpointsPanelID); ok {
		place(debugBody, 0, 4, max(4, b.W), max(4, b.H-4))
		e.widgets[debugRows].Flex.Width = fluidui.Px(max(100, b.W-10))
	}
}

// stateLine says where the debugger is, for when there is nothing to list.
func (d *debugState) stateLine() string {
	switch {
	case d.install:
		return "Installing Delve…"
	case d.missing:
		return "Debug needs Delve, the Go debugger"
	case d.session != nil && !d.connected:
		return "Building, then starting the app under the debugger…"
	case d.paused:
		return "Loading…"
	case d.session != nil:
		return "Running: the app stops at a breakpoint, or press Pause"
	}
	return "Not debugging: click a line number for a breakpoint, then Debug"
}

// syncPanel shows the debugger as it is.
func (d *debugState) syncPanel() {
	e := d.e
	if e.widgets[debugThreadPick] == nil {
		return
	}
	pick := e.widgets[debugThreadPick]
	pick.Hidden = d.missing || d.install
	pick.Disabled = !d.paused || len(d.threads) == 0
	pick.Options, pick.Choice = nil, ""
	if d.paused && len(d.threads) > 0 {
		for _, thread := range d.threads {
			label := fmt.Sprintf("Goroutine %d", thread.ID)
			if place, ok := d.places[thread.ID]; ok {
				label += "  " + shortFunction(cmp.Or(place.own, place.top).Name)
			} else if name := strings.TrimSpace(thread.Name); name != "" {
				if at := strings.Index(name, "] "); at >= 0 {
					label += "  " + strings.Fields(name[at+2:] + " ")[0]
				}
			}
			pick.Options = append(pick.Options, fluidui.SelectOption{Value: strconv.Itoa(thread.ID), Label: label})
		}
		pick.Choice = strconv.Itoa(d.thread)
	} else {
		pick.Options = []fluidui.SelectOption{{Value: "", Label: e.debug.stateLine()}}
	}
	e.widgets[debugInstall].Hidden = !d.missing && !d.install
	e.widgets[debugInstall].Disabled = d.install
	if d.paused && e.Workspace.Showing(goroutinesPanelID) {
		e.debug.loadGoroutinePlaces()
	}
	e.debug.layoutPanel()
	rows := e.debug.rows()
	e.reportBuild(e.UI.Replace(debugRows, rows...))
	e.widgets[debugRows] = rows[0]
	if d.focusCondition && d.selected != "" {
		d.focusCondition = false
		for _, row := range rows {
			if strings.HasSuffix(row.ID, ":condition") {
				e.reportBuild(e.UI.Focus(row.ID))
			}
		}
	}
	e.debug.syncTrees()
}

// rows is the panel's lists, rebuilt whenever what they show changes.
func (d *debugState) rows() []*fluidui.Widget {
	e := d.e
	container := &fluidui.Widget{ID: debugRows, Parent: debugBody, Kind: fluidui.FlexKind, Flex: e.widgets[debugRows].Flex}
	rows := []*fluidui.Widget{container}
	add := func(w *fluidui.Widget) {
		if w.Parent == "" {
			w.Parent = debugRows
		}
		rows = append(rows, w)
	}
	heading := func(id, text string) {
		add(&fluidui.Widget{ID: "debug:heading:" + id, Kind: fluidui.TextKind, Text: text, Size: 11, Weight: 600, Flex: &fluidui.FlexStyle{Height: fluidui.Px(26), Padding: fluidui.Edges{Top: 10, Left: 4}, NoShrink: true}})
	}
	note := func(id, text string) {
		add(&fluidui.Widget{ID: "debug:note:" + id, Kind: fluidui.TextKind, Text: text, Size: 12, Flex: &fluidui.FlexStyle{AlignSelf: fluidui.AlignStretch, Padding: fluidui.Edges{Left: 6, Top: 3, Bottom: 3}, NoShrink: true}})
	}

	heading("breakpoints", "Breakpoints")
	add(&fluidui.Widget{ID: "debug:panics-row", Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, AlignItems: fluidui.AlignCenter, Gap: 8, Height: fluidui.Px(26), NoShrink: true, Padding: fluidui.Edges{Left: 6}}})
	add(&fluidui.Widget{ID: "debug:panics", Parent: "debug:panics-row", Kind: fluidui.CheckboxKind, Checked: d.panics, Flex: &fluidui.FlexStyle{NoShrink: true}, OnEvent: func(ev fluidui.Event) {
		if on, ok := ev.Value.(bool); ok && ev.Type == fluidui.Change {
			e.debug.setPanicBreak(on)
		}
	}})
	add(fluidui.Element{Widget: &fluidui.Widget{ID: "debug:panics-label", Parent: "debug:panics-row", Kind: fluidui.LabelKind, Text: "Pause on panics", Size: 12}}.For("debug:panics").Widget)
	files := make([]string, 0, len(d.breakpoints))
	for file := range d.breakpoints {
		files = append(files, file)
	}
	slices.Sort(files)
	count := 0
	for _, file := range files {
		for _, b := range d.breakpoints[file] {
			count++
			e.debug.breakpointRows(add, file, b)
		}
	}
	if count == 0 {
		note("breakpoints", "Click a line number in the editor, or press F9 on a line")
	}
	return rows
}

// selectThread shows another goroutine's stack.
func (d *debugState) selectThread(thread int) {
	debugger := d.debugger
	if debugger == nil || !d.paused {
		return
	}
	d.thread, d.frames, d.scopes = thread, nil, nil
	clear(d.values)
	d.dirty = true
	go func() {
		frames, err := debugger.Stack(thread)
		d.post(func(e *Editor) {
			if e.debug.debugger != debugger || e.debug.thread != thread {
				return
			}
			e.debug.frames = frames
			if err != nil {
				e.debug.problem = err.Error()
			}
			e.debug.dirty = true
			e.debug.selectFrame(0, true)
		})
	}()
}

func (d *debugState) breakpointRows(add func(*fluidui.Widget), file string, b *Breakpoint) {
	e := d.e
	key := breakpointKey(file, b.Line)
	id := "debug:bp:" + strconv.Itoa(len(key)) + ":" + sanitizeID(key)
	line := &fluidui.Widget{ID: id, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, AlignItems: fluidui.AlignCenter, Height: fluidui.Px(debugRowH), AlignSelf: fluidui.AlignStretch, NoShrink: true, Gap: 2}}
	add(line)
	add(&fluidui.Widget{ID: id + ":on", Parent: id, Kind: fluidui.CheckboxKind, Checked: !b.Disabled, Tooltip: "Stop here", Flex: &fluidui.FlexStyle{NoShrink: true, Margin: fluidui.Edges{Left: 6, Right: 2}}, OnEvent: func(ev fluidui.Event) {
		if on, ok := ev.Value.(bool); ok && ev.Type == fluidui.Change {
			b.Disabled = !on
			e.debug.sendBreakpoints(file)
		}
	}})
	text := fmt.Sprintf("%s:%d", filepath.Base(file), b.Line)
	switch {
	case b.LogMessage != "":
		text += "  logs " + b.LogMessage
	case b.Condition != "":
		text += "  when " + b.Condition
	}
	if b.HitCondition != "" {
		text += "  after " + b.HitCondition
	}
	if result, ok := d.results[file][b.Line]; ok && d.connected && !result.Verified {
		text += "  · " + cmpOr(result.Message, "not placed")
	}
	add(&fluidui.Widget{ID: id + ":go", Parent: id, Kind: fluidui.ButtonKind, Text: text, Size: 12, Variant: map[bool]fluidui.Variant{true: fluidui.Secondary, false: fluidui.Ghost}[d.selected == key], LabelStart: true, FontFamily: fluidui.MonospaceFont, Tooltip: file + "\nClick for its settings", Flex: &fluidui.FlexStyle{Grow: 1, Shrink: 1, Height: fluidui.Px(debugRowH)}, OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Click {
			if d.selected == key {
				d.selected = ""
			} else {
				d.selected = key
			}
			d.dirty = true
			e.debug.showLine(file, b.Line)
		}
	}})
	add(&fluidui.Widget{ID: id + ":remove", Parent: id, Kind: fluidui.ButtonKind, Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: lucide.X}, Tooltip: "Remove the breakpoint", Flex: &fluidui.FlexStyle{Width: fluidui.Px(debugRowH), Height: fluidui.Px(debugRowH), NoShrink: true}, OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Click {
			e.debug.removeBreakpoint(file, b.Line)
		}
	}})
	if d.selected != key {
		return
	}
	field := func(suffix, placeholder, value string, set func(string)) {
		add(&fluidui.Widget{ID: id + ":" + suffix, Kind: fluidui.InputKind, Text: value, Placeholder: placeholder, Size: 12, FontFamily: fluidui.MonospaceFont, Tooltip: placeholder, Flex: &fluidui.FlexStyle{Height: fluidui.Px(28), AlignSelf: fluidui.AlignStretch, NoShrink: true, Margin: fluidui.Edges{Left: 28}}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Commit || ev.Type == fluidui.Blur {
				if text, ok := ev.Value.(string); ok || ev.Type == fluidui.Blur {
					if !ok {
						if w, found := e.UI.Lookup(id + ":" + suffix); found {
							text = w.Text
						}
					}
					text = strings.TrimSpace(text)
					if text != value {
						set(text)
						e.debug.sendBreakpoints(file)
					}
				}
			}
		}})
	}
	field("condition", "Stop only when this is true, such as count > 3", b.Condition, func(text string) { b.Condition = text })
	field("hits", "Stop only after so many passes, such as > 5", b.HitCondition, func(text string) { b.HitCondition = text })
	field("log", "Log this and go on, such as count is {count}", b.LogMessage, func(text string) { b.LogMessage = text })
}

func (d *debugState) removeBreakpoint(file string, line int) {
	e := d.e
	d = d.ready()
	d.breakpoints[file] = slices.DeleteFunc(d.breakpoints[file], func(b *Breakpoint) bool { return b.Line == line })
	if len(d.breakpoints[file]) == 0 {
		delete(d.breakpoints, file)
	}
	if d.selected == breakpointKey(file, line) {
		d.selected = ""
	}
	e.debug.sendBreakpoints(file)
	e.syncStagePanels()
}

func (d *debugState) addWatch(expression string) {
	e := d.e
	d = d.ready()
	if expression == "" || slices.Contains(d.watches, expression) {
		return
	}
	d.watches = append(d.watches, expression)
	if w := e.widgets[debugWatchAdd]; w != nil {
		w.Text = ""
	}
	d.dirty = true
	e.syncStagePanels()
	e.debug.reevaluateWatches()
}

func (d *debugState) removeWatch(at int) {
	e := d.e
	if at < 0 || at >= len(d.watches) {
		return
	}
	delete(d.watched, d.watches[at])
	d.watches = slices.Delete(d.watches, at, at+1)
	d.dirty = true
	e.syncStagePanels()
}

func (d *debugState) reevaluateWatches() {
	if !d.paused || d.debugger == nil || d.frame >= len(d.frames) {
		return
	}
	debugger, frame, index := d.debugger, d.frames[d.frame].ID, d.frame
	go d.evaluateWatches(debugger, frame, index)
}

// shortFunction is a function's name without its package's path.
func shortFunction(name string) string {
	if slash := strings.LastIndex(name, "/"); slash >= 0 {
		return name[slash+1:]
	}
	return name
}

func clipValue(value string) string {
	value = strings.ReplaceAll(value, "\n", " ")
	if runes := []rune(value); len(runes) > debugValueAt {
		return string(runes[:debugValueAt]) + "…"
	}
	return value
}

func sanitizeID(text string) string {
	return strings.Map(func(r rune) rune {
		if r == ':' || r == '/' || r == '\\' || r == ' ' {
			return '_'
		}
		return r
	}, text)
}

// wanted is whether the Debug panel has something to show: a debug run, or the
// offer of the debugger it needs. Otherwise the editor has its room.
func (d *debugState) wanted() bool {
	return d.session != nil || d.missing || d.install || len(d.breakpoints) > 0 || len(d.watches) > 0
}
