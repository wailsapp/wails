package constructor

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/wake/events"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

// linuxPlan is a Wake package for every Linux format, the largest plan one target has.
func linuxPlan() []events.Step {
	plan := []events.Step{
		{ID: "project:views", Kind: wakeViews},
		{ID: "target:linux/amd64:assets", Kind: wakeAssets, Target: "linux/amd64", DependsOn: []string{"project:views"}},
		{ID: "target:linux/amd64:compile", Kind: wakeCompile, Target: "linux/amd64", DependsOn: []string{"project:views"}},
	}
	for _, format := range []string{"deb", "rpm", "archlinux", "appimage"} {
		plan = append(plan, events.Step{ID: "package:linux/amd64:" + format, Kind: wakePackage, Format: format, DependsOn: []string{"target:linux/amd64:compile", "target:linux/amd64:assets"}})
	}
	return plan
}

func plannedSteps(plan []events.Step) []PlannedStep {
	planned := make([]PlannedStep, len(plan))
	for i, step := range plan {
		planned[i] = PlannedStep{Step: step}
	}
	return planned
}

func arrangedPipeline(t *testing.T, e *Editor, plan []events.Step, width, height float64) {
	t.Helper()
	e.pipeline.layout(fluidui.Rect{W: width, H: height})
	e.pipeline.showWakePlan(plannedSteps(plan))
}

func TestThePlansShapeChoosesTheWayItFlows(t *testing.T) {
	e, _ := wakeEditor(t)
	arrangedPipeline(t, e, macPlan, 924, 422)
	if got := e.pipeline.arranged.direction; got != flow.LayoutLeftToRight {
		t.Fatalf("a wide short panel flows %s", got)
	}
	nodes := e.pipeline.graph.Nodes()
	if nodes[0].SourcePosition != flow.PositionRight {
		t.Fatalf("handles: %+v", nodes[0])
	}
	e.pipeline.layout(fluidui.Rect{W: 420, H: 760})
	if got := e.pipeline.arranged.direction; got != flow.LayoutTopToBottom {
		t.Fatalf("a narrow tall panel flows %s", got)
	}
	nodes = e.pipeline.graph.Nodes()
	if nodes[0].SourcePosition != flow.PositionBottom {
		t.Fatalf("handles: %+v", nodes[0])
	}
}

func TestAPanelNearTheLineKeepsTheWayItHas(t *testing.T) {
	var nodes []flow.Node
	var edges []flow.Edge
	for i, id := range []string{"a", "b", "c", "d", "e", "f"} {
		nodes = append(nodes, flow.Node{ID: id, Width: pipelineNodeWidth, Height: pipelineNodeHeight})
		if i > 0 {
			edges = append(edges, flow.Edge{ID: id, Source: nodes[i-1].ID, Target: id})
		}
	}
	gain := func(panel fluidui.Rect) float64 {
		return pipelineFit(flow.Layout(nodes, edges, pipelineOptions(flow.LayoutTopToBottom)), panel) /
			pipelineFit(flow.Layout(nodes, edges, pipelineOptions(flow.LayoutLeftToRight)), panel)
	}
	panel := fluidui.Rect{W: 800, H: 300}
	for gain(panel) < (pipelineDownGain+pipelineDownKeep)/2 {
		panel.H += 2
	}
	if got := gain(panel); got >= pipelineDownGain {
		t.Fatalf("the panel went past the line: %v", got)
	}
	if got := pipelineDirection(nodes, edges, panel, flow.LayoutLeftToRight); got != flow.LayoutLeftToRight {
		t.Fatalf("across gave way at %+v", panel)
	}
	if got := pipelineDirection(nodes, edges, panel, flow.LayoutTopToBottom); got != flow.LayoutTopToBottom {
		t.Fatalf("down gave way at %+v", panel)
	}
}

func TestStepsStayPutThroughABuild(t *testing.T) {
	e, _ := wakeEditor(t)
	arrangedPipeline(t, e, macPlan, 924, 422)
	e.pipeline.graph.SetViewport(flow.Viewport{X: 17, Y: 23, Zoom: 1.5})
	places := func() (map[string]flow.XYPosition, map[string][]flow.XYPosition) {
		nodes, edges := map[string]flow.XYPosition{}, map[string][]flow.XYPosition{}
		for _, node := range e.pipeline.graph.Nodes() {
			nodes[node.ID] = node.Position
		}
		for _, edge := range e.pipeline.graph.Edges() {
			edges[edge.ID] = edge.Waypoints
		}
		return nodes, edges
	}
	nodes, edges := places()
	if len(nodes) != 6 {
		t.Fatalf("steps: %v", nodes)
	}
	job := startWake(t, e, PackageJob)
	hear(e, job, planned())
	for _, event := range []events.Event{
		{Kind: events.StepStarted, Step: "project:views"},
		{Kind: events.StepFinished, Step: "project:views", Duration: time.Second},
		{Kind: events.StepStarted, Step: "target:darwin/arm64:compile"},
		{Kind: events.StepCached, Step: "target:darwin/arm64:assets"},
		{Kind: events.StepFailed, Step: "target:darwin/arm64:compile", Error: "exit status 1", Output: "broken"},
		{Kind: events.StepSkipped, Step: "assemble:darwin/arm64", Message: events.Blocked},
	} {
		hear(e, job, event)
		e.pipeline.tick(time.Now().Add(time.Second))
		movedNodes, movedEdges := places()
		if !reflect.DeepEqual(nodes, movedNodes) || !reflect.DeepEqual(edges, movedEdges) {
			t.Fatalf("after %s: %v, was %v", event.Kind, movedNodes, nodes)
		}
	}
	if got := e.pipeline.stepByID("target:darwin/arm64:compile").state; got != stepFailed {
		t.Fatalf("compile is %v", got)
	}
	if got := e.pipeline.stepByID("assemble:darwin/arm64").state; got != stepSkipped {
		t.Fatalf("assemble is %v", got)
	}
	if view := e.pipeline.graph.Viewport(); view != (flow.Viewport{X: 17, Y: 23, Zoom: 1.5}) {
		t.Fatalf("the view moved under the person using it: %+v", view)
	}
}

func TestTheSamePlanInAnotherOrderStaysWhereItIs(t *testing.T) {
	e, _ := wakeEditor(t)
	arrangedPipeline(t, e, macPlan, 924, 422)
	before := e.pipeline.graph.Edges()
	place := func(edges []flow.Edge) map[string][]flow.XYPosition {
		places := map[string][]flow.XYPosition{}
		for _, edge := range edges {
			places[edge.ID] = edge.Waypoints
		}
		return places
	}
	step := e.pipeline.stepByID("assemble:darwin/arm64")
	slices.Reverse(step.after)
	e.pipeline.draw(time.Now())
	if after := e.pipeline.graph.Edges(); !reflect.DeepEqual(place(before), place(after)) {
		t.Fatalf("edges changed routes: %v, was %v", place(after), place(before))
	}
}

func TestAPlanThatChangesIsFittedAgain(t *testing.T) {
	e, _ := wakeEditor(t)
	arrangedPipeline(t, e, macPlan, 924, 422)
	before := e.pipeline.arranged.key
	e.pipeline.showWakePlan(plannedSteps(linuxPlan()))
	if e.pipeline.arranged.key == before {
		t.Fatal("the arrangement stayed on the old plan")
	}
	if layers := e.pipeline.arranged.layout.Layers; len(layers) != 3 || len(layers[2]) != 4 {
		t.Fatalf("layers %v", layers)
	}
}

func TestAPlanSpreadsToFillThePanel(t *testing.T) {
	short := []events.Step{{ID: "a", Kind: wakeViews}, {ID: "b", Kind: wakeCompile, DependsOn: []string{"a"}}}
	e, _ := wakeEditor(t)
	arrangedPipeline(t, e, short, 924, 422)
	nodes := e.pipeline.graph.Nodes()
	if gap := nodes[1].Position.X - nodes[0].Position.X - pipelineNodeWidth; gap != pipelineLayerGapMax {
		t.Fatalf("gap %v", gap)
	}
	arrangedPipeline(t, e, linuxPlan(), 924, 422)
	layout := e.pipeline.arranged.layout
	if fit := pipelineFit(layout, fluidui.Rect{W: 924, H: 422}); fit < .99 {
		t.Fatalf("the Linux plan fits at %v: %+v", fit, layout.Bounds)
	}
	for _, layer := range layout.Layers {
		if len(layer) == 4 {
			first, _ := flow.NodeByID(layout.Nodes, layer[0])
			second, _ := flow.NodeByID(layout.Nodes, layer[1])
			if gap := second.Position.Y - first.Position.Y - pipelineNodeHeight; gap < pipelineNodeGap {
				t.Fatalf("gap %v", gap)
			}
		}
	}
}

func TestAPlanStaysReadableInASmallPanel(t *testing.T) {
	e, _ := wakeEditor(t)
	arrangedPipeline(t, e, macPlan, 700, 300)
	layout := e.pipeline.arranged.layout
	if width := layout.Bounds.Width; width*pipelineReadableZoom <= 700 {
		t.Fatalf("this plan should have to pan: %v", width)
	}
	options := e.pipeline.graph.Root().Flow
	if options.FitMinZoom != pipelineReadableZoom || options.MinZoom >= pipelineReadableZoom {
		t.Fatalf("fit stops at %v and pinching at %v", options.FitMinZoom, options.MinZoom)
	}
	if !options.Interaction.PanOnDrag || !options.Interaction.ZoomOnScroll {
		t.Fatalf("gestures: %+v", options.Interaction)
	}
}

func TestClickingAStepWhereItWasPlacedRevealsIt(t *testing.T) {
	e, _ := wakeEditor(t)
	arrangedPipeline(t, e, macPlan, 924, 422)
	const dmg = "package:darwin/arm64:dmg"
	e.pipeline.stepByID(dmg).made = "/somewhere/hello.dmg"
	var revealed string
	e.OnReveal = func(path string) { revealed = path }
	box, ok := e.pipeline.graph.NodeScreenRect(dmg)
	if !ok {
		t.Fatal("the step is not on the graph")
	}
	root := e.pipeline.graph.Root()
	x, y, bounds := box.X+box.W/2, box.Y+box.H/2, fluidui.Rect{W: 4000, H: 2000}
	root.OnPointer(fluidui.PointerEvent{Phase: fluidui.PointerPress, X: x, Y: y, Bounds: bounds})
	e.pipeline.draw(time.Now()) // a running step's clock does this between press and release
	root.OnPointer(fluidui.PointerEvent{Phase: fluidui.PointerRelease, X: x, Y: y, Bounds: bounds})
	if revealed != "/somewhere/hello.dmg" {
		t.Fatalf("revealed %q", revealed)
	}
}

func TestABlockedStepSaysSoInAFewWords(t *testing.T) {
	e, _ := wakeEditor(t)
	job := startWake(t, e, PackageJob)
	const dmg = "package:darwin/arm64:dmg"
	hear(e, job, planned(), events.Event{Kind: events.StepSkipped, Step: dmg, Message: events.Blocked})
	if got := stepNote(e.pipeline.stepByID(dmg), time.Now()); got != "Blocked" {
		t.Fatalf("note %q", got)
	}
}

func TestPackageStepsFallInLayersOfTheirOwn(t *testing.T) {
	layers := func(steps []pipelineStep) map[string]int {
		var nodes []flow.Node
		var edges []flow.Edge
		for _, step := range steps {
			nodes = append(nodes, flow.Node{ID: step.id, Width: pipelineNodeWidth, Height: pipelineNodeHeight})
			for _, source := range step.after {
				edges = append(edges, flow.Edge{ID: source + ">" + step.id, Source: source, Target: step.id})
			}
		}
		found := map[string]int{}
		for l, layer := range flow.Layout(nodes, edges, pipelineOptions(flow.LayoutLeftToRight)).Layers {
			for _, id := range layer {
				found[id] = l
			}
		}
		return found
	}
	mac := layers(packageSteps("darwin", []string{"dmg"}))
	if mac["icons"] != mac["compile"] || mac["app"] != mac["compile"]+1 || mac["dmg"] != mac["sign"]+1 {
		t.Fatalf("Icons belongs beside Compile, because its line goes past it to the bundle: %v", mac)
	}
	windows := layers(packageSteps("windows", []string{"nsis"}))
	if windows["resources"] != windows["icons"]+1 || windows["installer"] != windows["compile"]+1 {
		t.Fatalf("windows: %v", windows)
	}
}
