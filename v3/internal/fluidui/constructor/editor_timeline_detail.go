//go:build !production

package constructor

import (
	"fmt"
	"image/color"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

const (
	timelineGraphLimit  = 48
	timelineNodeWidth   = 184.
	timelineNodeHeight  = 58.
	timelineNodeColumn  = timelineNodeWidth + 76
	timelineNodeRow     = timelineNodeHeight + 14
	timelineRedacted    = "redacted: the value is secret and was not stored"
	timelineNothing     = "Select a record to inspect it."
	timelineStateHeader = "As recorded just after this record. Nothing was run again."
)

// showDetail brings the record, state and cause graph up to date with the
// selection. A run's records arrive often, so what has not changed is left alone,
// along with wherever the person scrolled it to.
func (t *timeline) showDetail() {
	e := t.e
	item := t.selectedRecord()
	text := timelineNothing
	switch {
	case item != nil && t.tab == timelineStateTab:
		text = stateTable(t.log.StateAt(item.Pos))
	case item != nil:
		text = t.recordDetail(item)
	}
	root := t.detail.Root()
	if t.detail.Text() != text {
		e.reportBuild(t.detail.SetText(text))
		root.Text = text // what automation reads, as the lines are only painted
	}
	t.showCauseGraph(item)
	control := e.widgets["editor:timeline-show-control"]
	code := e.widgets["editor:timeline-open-code"]
	only := e.widgets["editor:timeline-only-control"]
	hideControl := e.timelineControl(item) == ""
	hideOnly := item == nil || item.Node == "" || t.filter == strings.ToLower(item.Node)
	hideCode := item == nil || item.Kind != viewtrace.KindAction || !actionMethod(item.Name) || !e.goCode()
	if control.Hidden != hideControl || code.Hidden != hideCode || only.Hidden != hideOnly {
		control.Hidden, code.Hidden, only.Hidden = hideControl, hideCode, hideOnly
		e.geometryDirty = true
	}
}

// timelineDuration shows a time with the precision that tells at that size.
func timelineDuration(nanoseconds int64) string {
	d := time.Duration(nanoseconds)
	switch {
	case d < time.Microsecond:
		return fmt.Sprintf("%d ns", d.Nanoseconds())
	case d < time.Millisecond:
		return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(d)/float64(time.Microsecond)), ".0") + " µs"
	case d < time.Second:
		return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(d)/float64(time.Millisecond)), ".0") + " ms"
	case d < time.Minute:
		return strings.TrimSuffix(fmt.Sprintf("%.2f", d.Seconds()), ".00") + " s"
	}
	return d.Round(100 * time.Millisecond).String()
}

// timelineTitle is what a record is, for the detail.
func timelineTitle(item *viewtrace.Item) string {
	return strings.TrimSpace(string(item.Kind) + " " + timelineName(item))
}

// timelineName tells a record from others of its kind.
func timelineName(item *viewtrace.Item) string {
	name := item.Name
	switch item.Kind {
	case viewtrace.KindEvent:
		name = strings.TrimSpace(item.Node + " " + item.Event)
	case viewtrace.KindControl:
		name = item.Node
		if item.Target != "" {
			name += "." + item.Target
		}
	case viewtrace.KindComponent:
		name = strings.TrimSpace(item.Node + " " + item.Event)
	case viewtrace.KindReload:
		name = string(item.Phase)
	case viewtrace.KindRebuild:
		name = "rebuild"
		if item.Name != "" {
			name = item.Name + " not kept"
		}
	case viewtrace.KindSession:
		name = "run " + strconv.Itoa(item.Run)
	case viewtrace.KindDropped:
		name = strconv.FormatUint(item.Dropped, 10) + " records"
	}
	return name
}

// timelineEnd is an action's end record, if it is known.
func (t *timeline) timelineEnd(item *viewtrace.Item) *viewtrace.Item {
	if item.Kind == viewtrace.KindAction && item.Phase == viewtrace.PhaseStart {
		return t.log.Item(item.End)
	}
	return nil
}

func (t *timeline) recordDetail(item *viewtrace.Item) string {
	var lines []string
	line := func(label, text string) { lines = append(lines, fmt.Sprintf("%-9s%s", label, text)) }
	lines = append(lines, timelineTitle(item))
	if item.Seq == 0 {
		line("Record", fmt.Sprintf("in run %d", item.Run))
	} else {
		line("Record", fmt.Sprintf("#%d of run %d", item.Seq, item.Run))
	}
	if item.View != "" {
		line("View", item.View)
	}
	line("At", "+"+timelineDuration(item.Time)+" into the run")
	switch item.Kind {
	case viewtrace.KindEvent:
		if item.Redacted {
			line("Sent", timelineRedacted)
		} else {
			line("Sent", viewtrace.FormatValue(item.Value))
		}
	case viewtrace.KindAction:
		t.actionDetail(item, line)
	case viewtrace.KindProperty:
		if item.Redacted {
			line("Value", timelineRedacted)
		} else {
			line("Before", viewtrace.FormatValue(item.Before))
			line("After", viewtrace.FormatValue(item.After))
		}
		line("Trust", attributionText(item))
	case viewtrace.KindControl:
		line("Control", item.Node)
		line("Target", item.Target)
		line("Property", item.Name)
		if item.Phase == viewtrace.PhaseDeferred {
			line("Held", "the control's text is the person's until it loses focus")
		}
	case viewtrace.KindComponent:
		line("Component", item.Name)
		line("Node", item.Node)
		line("Event", item.Event)
		if item.Action != "" {
			line("Action", item.Action)
		}
	case viewtrace.KindReload:
		line("Outcome", string(item.Phase))
		line("Reason", item.Reason)
	case viewtrace.KindRebuild:
		if item.Name != "" {
			line("Property", item.Name)
		}
		line("Kept", map[bool]string{true: "no", false: "yes"}[item.Phase == viewtrace.PhaseRefused])
		line("Reason", item.Reason)
	case viewtrace.KindSession:
		line("Format", strconv.Itoa(item.Format))
		line("Started", item.Wall)
		line("Process", strconv.Itoa(item.PID))
	case viewtrace.KindDropped:
		line("Lost", fmt.Sprintf("%d records never reached the file", item.Dropped))
	}
	if item.Cause != 0 && item.Attribution == "" {
		cause := t.log.Item(t.log.Find(item.Run, item.Cause))
		if cause == nil {
			line("Cause", fmt.Sprintf("#%d, which has left the buffer", item.Cause))
		} else {
			line("Cause", fmt.Sprintf("#%d %s", item.Cause, timelineTitle(cause)))
		}
	}
	return strings.Join(lines, "\n") + "\n" // a row for the horizontal scrollbar to cover
}

func (t *timeline) actionDetail(item *viewtrace.Item, line func(label, text string)) {
	e := t.e
	start, end := item, t.timelineEnd(item)
	if item.Phase == viewtrace.PhaseEnd {
		end = item
	}
	switch {
	case start.Redacted:
		line("Sent", timelineRedacted)
	case start.In == nil:
		line("Sent", "nothing")
	case start.Arg != "":
		line("Sent", viewtrace.FormatValue(start.In)+" from "+start.Arg)
	default:
		line("Sent", viewtrace.FormatValue(start.In))
	}
	switch {
	case end == nil:
		line("Returned", "no end recorded: it is running, or the run stopped first")
	case end.Panic != "":
		line("Panicked", end.Panic)
	case end.Error != "":
		line("Error", end.Error)
	case end.Out != nil:
		line("Returned", viewtrace.FormatValue(end.Out))
	default:
		line("Returned", "nil: it succeeded")
	}
	if end != nil {
		line("Took", timelineDuration(end.Duration))
	}
	if source := t.sources[item.Name]; source != nil && !source.waiting {
		if source.err != nil {
			line("Source", "not found: "+source.err.Error())
			return
		}
		name := source.location.File
		if project, err := ProjectDirectory(e.Path); err == nil {
			if relative, err := filepath.Rel(project, name); err == nil && !strings.HasPrefix(relative, "..") {
				name = relative
			}
		}
		line("Source", fmt.Sprintf("%s:%d", filepath.ToSlash(name), source.location.Line))
	}
}

// attributionText says what a property record's cause is worth. Go cannot say which
// goroutine called Set, so most of what is known is a coincidence in time.
func attributionText(item *viewtrace.Item) string {
	switch item.Attribution {
	case viewtrace.Certain:
		return fmt.Sprintf("certain: #%d wrote it, through a two-way binding", item.Cause)
	case viewtrace.During:
		text := fmt.Sprintf("during: it changed while #%d was running, which may have changed it", item.Cause)
		if len(item.Also) > 0 {
			text += fmt.Sprintf(". Also running: %v", item.Also)
		}
		return text
	case viewtrace.Background:
		return "background: nothing was running, so nothing is known to have caused it"
	}
	return "not recorded"
}

// stateTable shows a run's properties at a moment. The table is text because the
// panel holds it in one scrolling view, where a row of widgets would be rebuilt on
// every step of a scrub.
func stateTable(state viewtrace.State) string {
	if len(state.Properties) == 0 {
		return timelineStateHeader + "\n\nNo property changed in this run, so no values are known."
	}
	width := len("Property")
	for _, property := range state.Properties {
		width = max(width, len(property.Name))
	}
	lines := []string{timelineStateHeader, "", fmt.Sprintf("%-*s  %s", width, "Property", "Value")}
	for _, property := range state.Properties {
		value := viewtrace.FormatValue(property.Value)
		if property.Redacted {
			value = "redacted"
		}
		note := fmt.Sprintf("  (set at #%d)", property.Seq)
		if property.Source == viewtrace.FromNext {
			note = fmt.Sprintf("  (unchanged until #%d)", property.Seq)
		}
		lines = append(lines, fmt.Sprintf("%-*s  %s%s", width, property.Name, value, note))
	}
	lines = append(lines, "", "A property that never changed is not listed.")
	if state.Horizon != 0 {
		lines = append(lines, fmt.Sprintf("Records before #%d have left, so what last changed then may be missing too.", state.Horizon))
	}
	return strings.Join(lines, "\n")
}

// kindInk is the colour of a kind of record, from the theme's chart colours so that
// each skin and appearance chooses its own.
func kindInk(theme fluidui.Theme, kind viewtrace.Kind) color.NRGBA {
	switch laneOf(kind) {
	case laneEvents:
		return theme.Chart[1]
	case laneActions:
		return theme.Chart[0]
	case laneProperties:
		return theme.Chart[2]
	}
	return theme.Chart[4]
}

func graphNodeID(seq uint64) string { return "record:" + strconv.FormatUint(seq, 10) }

// showCauseGraph draws the selected record's causes and effects. The graph keeps its
// viewport unless the records in it changed, so a live run does not fight a pan.
func (t *timeline) showCauseGraph(item *viewtrace.Item) {
	e := t.e
	var graph viewtrace.Graph
	if item != nil {
		graph = t.log.Graph(item.Pos, timelineGraphLimit)
		t.run = item.Run
	}
	nodes, edges := t.graphNodes(graph), graphEdges(graph)
	if slices.EqualFunc(nodes, t.graph.Nodes(), sameGraphNode) && slices.EqualFunc(edges, t.graph.Edges(), sameGraphEdge) {
		return
	}
	e.reportBuild(t.graph.SetData(nodes, edges))
	t.graph.FitView()
}

func sameGraphNode(a, b flow.Node) bool {
	return a.ID == b.ID && a.Selected == b.Selected && a.Position == b.Position && a.Data == b.Data
}

func sameGraphEdge(a, b flow.Edge) bool { return a.ID == b.ID && a.Label == b.Label }

// graphNodes places records in columns by how far they are from the selected one.
func (t *timeline) graphNodes(graph viewtrace.Graph) []flow.Node {
	columns := map[int][]viewtrace.GraphNode{}
	for _, node := range graph.Nodes {
		columns[node.Depth] = append(columns[node.Depth], node)
	}
	nodes := make([]flow.Node, 0, len(graph.Nodes)+1)
	lowest := 0
	for depth, column := range columns {
		lowest = min(lowest, depth)
		for row, node := range column {
			position := flow.XYPosition{
				X: float64(depth) * timelineNodeColumn,
				Y: (float64(row) - float64(len(column)-1)/2) * timelineNodeRow,
			}
			nodes = append(nodes, flow.Node{
				ID: graphNodeID(node.Seq), Data: t.graphNodeData(node), Position: position,
				Width: timelineNodeWidth, Height: timelineNodeHeight, Selected: node.Seq == graph.Selected,
				Draggable: flow.Enabled(false), Connectable: flow.Enabled(false), Deletable: flow.Enabled(false),
				Selectable: flow.Enabled(node.Item != nil),
			})
		}
	}
	slices.SortFunc(nodes, func(a, b flow.Node) int { return strings.Compare(a.ID, b.ID) })
	if graph.Omitted > 0 {
		nodes = append(nodes, flow.Node{
			ID: "omitted", Data: flow.NodeData{Label: fmt.Sprintf("%d more", graph.Omitted), Description: "not shown"},
			Position: flow.XYPosition{X: float64(lowest) * timelineNodeColumn, Y: -timelineNodeRow * 2},
			Width:    timelineNodeWidth, Height: timelineNodeHeight, Selectable: flow.Enabled(false),
		})
	}
	return nodes
}

func (t *timeline) graphNodeData(node viewtrace.GraphNode) flow.NodeData {
	e := t.e
	if node.Item == nil {
		return flow.NodeData{Label: fmt.Sprintf("#%d", node.Seq), Description: "left the buffer"}
	}
	item := node.Item
	data := flow.NodeData{Label: timelineName(item), Accent: kindInk(e.Theme, item.Kind), Badge: string(item.Attribution)}
	description := string(item.Kind) + " #" + strconv.FormatUint(item.Seq, 10)
	if item.Kind == viewtrace.KindAction {
		end := t.timelineEnd(item)
		switch {
		case end == nil:
			description += " · no end recorded"
		default:
			description += " · " + timelineDuration(end.Duration)
			if end.Error != "" || end.Panic != "" {
				data.Accent, data.Badge = e.Theme.Destructive, "error"
			}
		}
	}
	data.Description = description
	return data
}

// graphEdges tells what was recorded from what only coincided: a line for a certain
// or direct cause, dashes for a change during an action, dots for what else ran.
func graphEdges(graph viewtrace.Graph) []flow.Edge {
	edges := make([]flow.Edge, 0, len(graph.Edges))
	for _, edge := range graph.Edges {
		style := flow.EdgeStyle{}
		label := ""
		switch edge.Link {
		case viewtrace.LinkCertain:
			label = string(viewtrace.Certain)
		case viewtrace.LinkDuring:
			label, style.Dash = string(viewtrace.During), []float64{6, 4}
		case viewtrace.LinkAlso:
			label, style.Dash = string(edge.Link), []float64{2, 4}
		}
		edges = append(edges, flow.Edge{
			ID: fmt.Sprintf("%d-%d", edge.From, edge.To), Source: graphNodeID(edge.From), Target: graphNodeID(edge.To),
			Label: label, Style: style, Deletable: flow.Enabled(false), Focusable: flow.Enabled(false),
		})
	}
	return edges
}

func (t *timeline) graphRecord(node flow.Node) *viewtrace.Item {
	seq, err := strconv.ParseUint(strings.TrimPrefix(node.ID, "record:"), 10, 64)
	if err != nil || t.log == nil {
		return nil
	}
	return t.log.Item(t.log.Find(t.run, seq))
}

func (t *timeline) nodeClick(node flow.Node) {
	if item := t.graphRecord(node); item != nil {
		t.selectRecord(item.Pos)
	}
}

// nodeActivate goes to what a record is about.
func (t *timeline) nodeActivate(node flow.Node) {
	e := t.e
	if item := t.graphRecord(node); item != nil {
		t.selectRecord(item.Pos)
		if item.Kind == viewtrace.KindAction {
			t.openCode()
		} else {
			e.showTimelineControl()
		}
	}
}
