package constructor

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type dropIntent struct {
	parent string
	index  int
	valid  bool
	bounds fluidui.Rect
	inside bool
	// beside is the control to wrap in a new Row with what is dropped, which goes
	// before it or after it.
	beside string
	before bool
	over   string // the control under the pointer
	layer  bool   // a row of Layers, which draws its own line
	live   bool   // the canvas is showing it, so it needs no line
}

const (
	canvasScroll     = "editor:canvas-scroll"
	canvasBackground = "editor:canvas-background" // the panel's content, corner to corner
	canvasWindow     = "editor:canvas-window"     // the frame's box, which the design sits in
	canvasMarks      = "editor:canvas-marks"      // what is on the design: see mountCanvasMarks
	canvasMargin     = 40

	besideEdge          = 48 // how far in a control's edge reaches, at most
	besideContainerEdge = 8
	besideReach         = 64 // how far past a short control still means beside it

	componentDrag = "constructor-component"
	nodeDrag      = "constructor-node"
)

var nodeDropTypes = []string{componentDrag, nodeDrag}

// canvasAccepts lets a drop that missed every control land on the page, so the
// space around the window is never a dead zone.
func (e *Editor) canvasAccepts(d fluidui.DragEvent) bool {
	return !e.Preview && e.intent(e.Document.CurrentWindow().Root.ID, d).valid
}

// canvasDragEvent routes drags the canvas itself received to the page, and says
// why when a drag ended without landing anywhere.
func (e *Editor) canvasDragEvent(ev fluidui.Event) {
	switch ev.Type {
	case fluidui.DragEnter, fluidui.DragOver, fluidui.DragLeave, fluidui.Drop:
		if ev.ID == canvasScroll {
			e.nodeEvent(e.Document.CurrentWindow().Root.ID, ev)
		}
	case fluidui.DragEnd:
		d, ok := ev.Value.(fluidui.DragEvent)
		if ok && !d.Dropped && !d.Cancelled && slices.Contains(nodeDropTypes, d.DataType) && !e.overDraggedNode(d) {
			e.Status = e.dropRefusal(d)
		}
	}
}

// dropRefusal says why a drag landed nowhere.
func (e *Editor) dropRefusal(d fluidui.DragEvent) string {
	verb := "Not added"
	if d.DataType == nodeDrag {
		verb = "Not moved"
	}
	if e.Preview {
		return verb + ": Preview is on. Choose Edit design to change the window"
	}
	typeName, ok := e.dragTypeName(d)
	if !ok {
		return verb + ": that component is locked"
	}
	root := e.Document.CurrentWindow().Root
	spec, _ := viewdoc.Component(typeName)
	view, _ := e.UI.Bounds(canvasScroll)
	switch {
	case len(spec.AllowedParents) > 0 && !slices.Contains(spec.AllowedParents, root.Type):
		return fmt.Sprintf("%s: %s only goes inside %s", verb, spec.Label, strings.Join(spec.AllowedParents, " or "))
	case !view.Contains(d.X, d.Y):
		return verb + ": drop on the canvas, or on a layer"
	case e.Document.IsLocked(root.ID):
		return verb + ": the page is locked. Unlock it in the Inspector"
	case d.DataType == nodeDrag:
		return verb + ": drag components that share a parent, and none of them locked"
	case e.canvasAccepts(d):
		return verb + ": drop on the canvas, or on a layer" // a panel over the canvas had it
	}
	return fmt.Sprintf("%s: this window cannot hold %s", verb, spec.Label)
}

// nodeDragPayload is pointer-backed so modifier selection can update the drag
// group after the UI has copied a widget into its live tree.
type nodeDragPayload struct {
	ID  string
	IDs []string
}

func draggedNodeIDs(data any) []string {
	switch value := data.(type) {
	case *nodeDragPayload:
		if value != nil && len(value.IDs) > 0 {
			return value.IDs
		}
		if value != nil && value.ID != "" {
			return []string{value.ID}
		}
	case []string:
		return value
	case string:
		if value != "" {
			return []string{value}
		}
	}
	return nil
}

// renderingNotes is how the status line says a build of the canvas had notes.
const renderingNotes = " rendering notes: "

func (e *Editor) buildCanvas() error {
	e.finishInline(true, false) // the hits it sits over are about to be replaced
	offsets := e.canvasScrollOffsets()

	window := e.Document.CurrentWindow()
	canvasTheme := e.canvasTheme()
	if e.lightPreview != nil {
		canvasTheme.Lights = *e.lightPreview
	}
	e.syncFrameControls()
	if device, ok := e.frameDevice(); ok {
		shown := *window
		shown.Width, shown.Height = device.Width, device.Height
		window = &shown
	}
	window = e.componentShown(window)
	options := e.designOptions(&canvasTheme)
	options.Design = !e.Preview
	options.BoundRows = e.previewRows(window)
	options.Waiting = e.previewWaiting(window)
	options.BoundFormats = e.previewFormats(window)
	options.BoundLists = e.previewLists(window)
	options.Expressions = datalogic.Expressions{} // a table's where, highlight and row buttons
	e.previewForms = nil
	e.previewOptions(e.previewData(window), window, &options)
	options.Remembered = e.previewRememberedValues() // editor_conditions.go
	options.View = e.conditionView()                 // editor_conditions.go
	controls := e.previewControls()
	e.dropRememberedControls(controls, window) // editor_conditions.go
	defs, issues, err := viewdoc.BuildWidgetsWithOptions(window, canvasWindow, options)
	if err != nil {
		return err
	}

	root := defs[0]
	root.Theme = &canvasTheme
	if e.look != nil {
		e.look.canvas = canvasTheme
	}
	e.syncCanvasMode()
	e.placeOnCanvas(root)
	inputs := e.canvasInputs(window, options)
	whole := e.updateCanvasInPlace(window, defs, inputs) // editor_canvas_in_place.go
	inPlace := whole == ""
	if !inPlace {
		e.canvasBuilt = nil
		if err := e.installCanvas(defs); err != nil {
			return err
		}
	}
	e.canvasBuilt = &canvasBuild{root: window.Root, inputs: inputs, defs: defs, whole: whole}
	if e.Preview {
		e.restorePreviewControls(controls, window)
	}
	e.mountPreviewConditions(window, options.BoundRows) // editor_conditions.go

	// What is wrong with a value is shown beside the field, and this is when it is known.
	e.inspectorDirty = e.inspectorDirty || !slices.Equal(e.Issues, issues)
	e.Issues = issues
	if len(issues) > 0 {
		e.Status = fmt.Sprintf("%d"+renderingNotes+"%s", len(issues), issues[0].Message)
	} else if strings.Contains(e.Status, renderingNotes) {
		// Notes of an earlier build, such as the first, before the project's pictures
		// could be found, no longer stand.
		e.Status = ""
	}
	e.canvasNodes = map[string]*fluidui.Widget{}
	for _, w := range defs {
		e.canvasNodes[w.ID] = w
	}
	e.canvasRoot = root.ID
	for id, offset := range offsets {
		if _, ok := e.canvasNodes[id]; ok {
			_ = e.UI.ScrollTo(id, offset.X, offset.Y)
		}
	}
	// An edit leaves the zoom where it is; another page, or another size of it, is fitted.
	if showing := fmt.Sprintf("%s %s %dx%d", e.Path, window.ID, window.Width, window.Height); e.canvasFitted && showing != e.canvasFitFor {
		e.canvasFitFor, e.canvasFitWiring = showing, true
		e.fitCanvas()
	}
	if e.Preview {
		return nil
	}
	// A change to the design is no reason to move the canvas under the person. Only
	// something newly chosen, or moved, has to be brought into view.
	if e.Document.Selected != e.revealed {
		e.revealNode(e.Document.Selected)
		e.revealLaidOut = true // something new has no place to go to until it is laid out
	}
	if inPlace {
		// The components are where they were, so the hits are the ones they had. Tick
		// puts them over the components when it has laid them out.
		return nil
	}
	if err := e.mountCanvasHits(); err != nil {
		e.canvasBuilt = nil
		return err
	}
	return nil
}

// canvasTheme is the project's look with its settings applied. lookSkin tells the
// project's paint from the chrome's by this very theme.
func (e *Editor) canvasTheme() fluidui.Theme {
	theme := e.designTheme()
	if settings, err := e.Document.Project.Settings(); err == nil {
		if applied, err := settings.Theme.Apply(theme); err == nil {
			return applied
		}
	}
	return theme
}

// previewRows are the samples of the data files beside a view, which its tables and
// lists bound to a data-source show on the canvas and in Preview. They are worked out
// by the code a running application uses for its own rows, computed values included.
func (e *Editor) previewRows(window *viewdoc.Window) map[string][]map[string]string {
	if !viewdoc.IsViewFile(e.Path) || window == nil {
		return nil
	}
	return datalogic.PreviewRows(os.DirFS(filepath.Dir(e.Path)), ".", window.Root)
}

// previewWaiting is what the canvas's tables and lists say in place of rows that
// follow a record nothing has chosen, which nothing is on the canvas.
func (e *Editor) previewWaiting(window *viewdoc.Window) map[string]string {
	if !viewdoc.IsViewFile(e.Path) || window == nil {
		return nil
	}
	return datalogic.PreviewWaiting(os.DirFS(filepath.Dir(e.Path)), ".", window.Root)
}

// previewFormats are the formats of the fields of the data files beside a view, money
// and the locale's numbers, which its tables, stats and charts show them in.
func (e *Editor) previewFormats(window *viewdoc.Window) map[string]map[string]viewdoc.CellFormat {
	if !viewdoc.IsViewFile(e.Path) || window == nil {
		return nil
	}
	return datalogic.PreviewFormats(os.DirFS(filepath.Dir(e.Path)), ".", window.Root)
}

// previewLists are the choices of the fields of the data files beside a view, which
// its selects bound to them show on the canvas and in Preview.
func (e *Editor) previewLists(window *viewdoc.Window) map[string][]string {
	if !viewdoc.IsViewFile(e.Path) || window == nil {
		return nil
	}
	return datalogic.PreviewChoices(os.DirFS(filepath.Dir(e.Path)), ".", window.Root)
}

// designOptions compiles a design as the canvas does, in theme.
func (e *Editor) designOptions(theme *fluidui.Theme) viewdoc.RenderOptions {
	databaseSchema, _ := e.Document.Project.Database()
	return viewdoc.RenderOptions{Design: true, SampleRows: true, Theme: theme, Skin: e.style.Skin, UI: e.UI, ResolveImage: e.ResolveImage, DatabaseSchema: &databaseSchema, TargetPlatform: e.simulationPlatform, DesignPanes: e.designPanes}
}

// canvasContentBottom is how far down the design goes, in its own pixels. A page with
// Scroll off runs past its window, and a control down there has to be on the canvas;
// one in a scroll area is that area's.
func (e *Editor) canvasContentBottom() float64 {
	view, ok := e.UI.Bounds(canvasScroll)
	if !ok {
		return 0
	}
	offset := e.canvas.Viewport().Y
	bottom := 0.
	for id, w := range e.canvasNodes {
		if e.insideScrollArea(w) {
			continue
		}
		if b, ok := e.UI.Bounds(id); ok {
			bottom = max(bottom, (b.Y+b.H-view.Y-offset)/e.zoom)
		}
	}
	return bottom
}

func (e *Editor) insideScrollArea(w *fluidui.Widget) bool {
	for p := e.canvasNodes[w.Parent]; p != nil; p = e.canvasNodes[p.Parent] {
		if p.Kind == fluidui.ScrollAreaKind {
			return true
		}
	}
	return false
}

// mountCanvasMarks adds the layer for everything put on the design rather than in it: the
// hits, the handles, the pins and the inline editor. It is in the canvas's own panel, so
// it is painted and hit where that panel is, whatever is over it and wherever it has been
// moved, and the panel clips it. What is on it is measured in the window, as the design's
// bounds are, so the layer is placed to cancel out where the panel is. It has no size of
// its own, so that a mark past the panel's edge gives the panel nothing to scroll to. Its
// marks are absolute, as anything else in it would be laid out: see placeMark. A look
// that eases what a layout moves would have them slide after the design as the canvas
// scrolls, so they go straight where they are put.
func (e *Editor) mountCanvasMarks(host string) error {
	return e.add(&fluidui.Widget{ID: canvasMarks, Parent: host, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Width: fluidui.Px(0), Height: fluidui.Px(0)}, LayoutGroup: &fluidui.Transition{}, PresentationBounds: func() fluidui.Rect {
		corner, _ := e.UI.Bounds(canvasBackground)
		return fluidui.Rect{X: -corner.X, Y: -corner.Y}
	}})
}

// placeMark puts a mark that has no PresentationBounds where it goes, for the layout too.
func placeMark(w *fluidui.Widget, b fluidui.Rect) {
	w.Bounds, w.Flex = b, absolute(b.X, b.Y, b.W, b.H)
}

func (e *Editor) mountCanvasHits() error {
	var mountErr error
	e.Document.CurrentWindow().Root.Walk(func(n *viewdoc.Node) bool {
		if mountErr != nil {
			return false
		}
		if e.Document.IsLocked(n.ID) {
			return false
		}
		hits := []*fluidui.Widget{e.canvasHit(n)}
		parent := e.Document.Parent(n.ID)
		isTab := parent != nil && parent.Type == "tabs" && n.Type == "tab"
		if isTab {
			hits = append(hits, e.tabHeaderHit(n))
		}
		// A page of a pages node, like a tab, takes clicks only while it shows.
		isPane := isTab || parent != nil && parent.Type == viewdoc.PagesType
		shown := !isPane || viewdoc.Panes(parent)[viewdoc.ActivePane(parent, viewdoc.NodeProps(parent), e.designPanes)] == n
		if !shown {
			hits = hits[1:]
		}
		for _, hit := range hits {
			if err := e.UI.Add(hit); err != nil {
				mountErr = err
				return false
			}
			e.hits = append(e.hits, hit)
		}
		return shown
	})
	if mountErr != nil {
		return mountErr
	}
	// Over the hits, because a pin is on a component, and under the handles.
	if err := e.mountWiringPins(); err != nil {
		return err
	}
	// Last in the layer, so that the handles are over every hit, the selection's among them.
	for _, hit := range e.resizeHits() {
		if err := e.UI.Add(hit); err != nil {
			return err
		}
		e.overlays = append(e.overlays, hit.ID)
	}
	e.syncHits()
	return nil
}

// tabHeaderSuffix ends the ID of a tab header's hit region. It is the header
// widget's own suffix, so the region follows the header.
const tabHeaderSuffix = "::tab"

// tabHeaderHit selects a tab from its header, which shows it: see showSelectedPane.
func (e *Editor) tabHeaderHit(n *viewdoc.Node) *fluidui.Widget {
	hit := e.canvasHit(n)
	hit.ID += tabHeaderSuffix
	header := n.ID + tabHeaderSuffix
	hit.PresentationBounds = func() fluidui.Rect { return e.canvasHitBounds(header) }
	return hit
}

// showSelectedPane brings the tab, slide or page holding the selection into view,
// because the canvas shows one child of a tabs, carousel or pages node.
func (e *Editor) showSelectedPane() {
	if e.Preview {
		return
	}
	for id := e.Document.Selected; ; {
		parent := e.Document.Parent(id)
		if parent == nil {
			return
		}
		if (parent.Type == "tabs" || parent.Type == "carousel" || parent.Type == viewdoc.PagesType) && slices.ContainsFunc(viewdoc.Panes(parent), func(pane *viewdoc.Node) bool { return pane.ID == id }) && e.designPanes[parent.ID] != id {
			if e.designPanes == nil {
				e.designPanes = map[string]string{}
			}
			e.designPanes[parent.ID] = id
			e.sceneDirty = true
		}
		id = parent.ID
	}
}

func intersection(a, b fluidui.Rect) fluidui.Rect {
	x, y := max(a.X, b.X), max(a.Y, b.Y)
	return fluidui.Rect{X: x, Y: y, W: max(0, min(a.X+a.W, b.X+b.W)-x), H: max(0, min(a.Y+a.H, b.Y+b.H)-y)}
}
func (e *Editor) syncHits() {
	e.syncCanvasWindow()
	for _, hit := range e.hits {
		id := strings.TrimPrefix(hit.ID, "design-hit:")
		_, ok := e.UI.Bounds(viewdoc.WidgetID(id))
		hit.Hidden = !ok || !e.onCanvas()
		hit.Bounds = e.canvasHitBounds(id)
	}
	e.syncResizeHits()
	e.syncInline()
	e.syncWiring()
}

func (e *Editor) canvasHitBounds(id string) fluidui.Rect {
	viewport, visible := e.UI.Bounds("editor:canvas-scroll")
	host, hosted := e.UI.Bounds(e.Workspace.ContentID("canvas"))
	bounds, found := e.UI.Bounds(viewdoc.WidgetID(id))
	if !visible || !hosted || !found {
		return fluidui.Rect{}
	}
	// The panel is what clips the canvas on screen, whatever size the scroll area
	// is presenting while it animates.
	return e.clippedBounds(id, intersection(intersection(bounds, viewport), host))
}

func (e *Editor) intent(targetID string, d fluidui.DragEvent) dropIntent {
	typeName, ok := e.dragTypeName(d)
	if !ok {
		return dropIntent{}
	}
	if e.overDraggedNode(d) {
		if e.reordered() {
			return e.liveDrop() // it has moved, and the pointer has come with it
		}
		return dropIntent{}
	}
	target := e.Document.Node(targetID)
	if target == nil || e.Document.IsLocked(targetID) {
		return dropIntent{}
	}
	result, beside := e.besideIntent(target, targetID, typeName, d)
	if !beside {
		result = e.dropPosition(target, targetID, typeName, d)
		if !e.dropParentValid(result, d, typeName) {
			return dropIntent{}
		}
	}
	result.valid = true
	if e.reordered() && result.parent == e.reorder.parent && !beside {
		return e.liveDrop()
	}
	return result
}

// overDraggedNode reports a drag still over what it picked up. Letting go there
// means nothing: the control cannot be its own target, so the page beneath it
// would take the drop and send it to the end.
func (e *Editor) overDraggedNode(d fluidui.DragEvent) bool {
	if d.DataType != nodeDrag {
		return false
	}
	return slices.ContainsFunc(draggedNodeIDs(d.Data), func(id string) bool {
		b, ok := e.UI.Bounds(viewdoc.WidgetID(id))
		return ok && b.Contains(d.X, d.Y)
	})
}

// besideIntent finds a drop that sets two controls side by side: on the left or
// right edge of a control in a vertical stack, or just past the end of a short one
// that leaves the rest of its line empty.
func (e *Editor) besideIntent(target *viewdoc.Node, targetID, typeName string, d fluidui.DragEvent) (dropIntent, bool) {
	if !strings.HasPrefix(d.Target, "design-hit:") {
		return dropIntent{}, false
	}
	b, _ := e.UI.Bounds(d.Target)
	container := canHold(target, typeName)
	if parent := e.Document.Parent(targetID); parent != nil && e.canPlaceBeside(parent, target, typeName, d) {
		zone := min(b.W*.25, besideEdge)
		if container {
			zone = besideContainerEdge // the rest of its inset is for dropping inside
		}
		if d.X < b.X+zone {
			return besideDrop(parent, targetID, b, true), true
		}
		if d.X > b.X+b.W-zone {
			return besideDrop(parent, targetID, b, false), true
		}
	}
	if !container || flowsAcross(target.Type) {
		return dropIntent{}, false
	}
	for _, child := range target.Children {
		spec, _ := viewdoc.Component(child.Type)
		c, ok := e.UI.Bounds(viewdoc.WidgetID(child.ID))
		if ok && !spec.Container && d.Y >= c.Y && d.Y <= c.Y+c.H && d.X > c.X+c.W && d.X <= c.X+c.W+besideReach &&
			c.W < b.W/2 && e.canPlaceBeside(target, child, typeName, d) {
			return besideDrop(target, child.ID, c, false), true
		}
	}
	return dropIntent{}, false
}

func besideDrop(parent *viewdoc.Node, id string, b fluidui.Rect, before bool) dropIntent {
	line := fluidui.Rect{X: b.X + b.W - 1, Y: b.Y, W: 3, H: b.H}
	if before {
		line.X = b.X - 2
	}
	return dropIntent{parent: parent.ID, index: -1, bounds: line, beside: id, before: before}
}

func (e *Editor) canPlaceBeside(parent, target *viewdoc.Node, typeName string, d fluidui.DragEvent) bool {
	if flowsAcross(parent.Type) || parent.Type == "grid" || !viewdoc.CanContain(parent.Type, "row") || !viewdoc.CanContain("row", target.Type) || !viewdoc.CanContain("row", typeName) {
		return false
	}
	if e.Document.IsLocked(parent.ID) || e.Document.IsLocked(target.ID) {
		return false
	}
	if d.DataType != nodeDrag {
		return true
	}
	dragged := draggedNodeIDs(d.Data)
	return !slices.Contains(dragged, target.ID) && e.canMoveNodes(dragged, parent)
}

// flowsAcross reports a container that lays its children out in a line already.
func flowsAcross(typeName string) bool {
	return slices.Contains([]string{"row", "toolbar", "titlebar", "statusbar"}, typeName)
}

func (e *Editor) dragTypeName(d fluidui.DragEvent) (string, bool) {
	if d.DataType != nodeDrag {
		return fmt.Sprint(d.Data), true
	}
	ids := draggedNodeIDs(d.Data)
	if len(ids) == 0 {
		return "", false
	}
	n := e.Document.Node(ids[0])
	if n == nil || e.Document.IsLocked(ids[0]) {
		return "", false
	}
	return n.Type, true
}

func (e *Editor) dropPosition(target *viewdoc.Node, targetID, typeName string, d fluidui.DragEvent) dropIntent {
	parent := e.Document.Parent(targetID)
	if strings.HasPrefix(d.Target, "layer:") {
		b, _ := e.layerBounds(targetID)
		return layerDrop(target, parent, targetID, canHold(target, typeName), b, d)
	}
	b, _ := e.UI.Bounds(d.Target)
	inside := canHold(target, typeName) && (parent == nil || (d.Y > b.Y+b.H*.25 && d.Y < b.Y+b.H*.75))
	result := dropIntent{parent: targetID, index: -1, inside: true, bounds: b}
	if !inside {
		result = siblingIntent(parent, targetID, b, d)
	} else if gap, ok := e.nearestGap(target, d); ok {
		result = gap
	}
	return result
}

// gapPull is how far past its edges the gap between two controls draws a drop in.
const gapPull = 8.

// nearestGap is the magnet of a container: a drop in the room between two of its
// children, or within gapPull of it, goes into that gap, along the way they are laid
// out, and not to the end.
// Its inset, and the canvas around the page, still take a drop at the end, and
// containers whose children are pages or cells keep the plain drop.
func (e *Editor) nearestGap(target *viewdoc.Node, d fluidui.DragEvent) (dropIntent, bool) {
	if len(target.Children) < 2 || slices.Contains([]string{"grid", "tabs", "carousel", viewdoc.PagesType}, target.Type) {
		return dropIntent{}, false
	}
	if box, ok := e.UI.Bounds(viewdoc.WidgetID(target.ID)); !ok || !box.Contains(d.X, d.Y) {
		return dropIntent{}, false
	}
	across := flowsAcross(target.Type)
	along := func(r fluidui.Rect) (float64, float64) {
		if across {
			return r.X, r.W
		}
		return r.Y, r.H
	}
	pointer := d.Y
	if across {
		pointer = d.X
	}
	bounds := make([]fluidui.Rect, len(target.Children))
	for i, child := range target.Children {
		b, ok := e.UI.Bounds(viewdoc.WidgetID(child.ID))
		if !ok {
			return dropIntent{}, false
		}
		bounds[i] = b
	}
	index := 0
	for _, b := range bounds {
		if start, size := along(b); pointer > start+size/2 {
			index++
		}
	}
	// The line sits halfway across the gap, spanning the children's cross extent.
	from, to := math.Inf(1), math.Inf(-1)
	for _, b := range bounds {
		if across {
			from, to = min(from, b.Y), max(to, b.Y+b.H)
		} else {
			from, to = min(from, b.X), max(to, b.X+b.W)
		}
	}
	cross := d.X
	if across {
		cross = d.Y
	}
	if index == 0 || index == len(bounds) || cross < from || cross > to {
		return dropIntent{}, false // before the first, past the last or in the inset: the plain drop
	}
	start, size := along(bounds[index-1])
	next, _ := along(bounds[index])
	if pointer < start+size-gapPull || pointer > next+gapPull {
		return dropIntent{}, false // beside a control rather than between two
	}
	at := (start+size+next)/2 - 1
	line := fluidui.Rect{X: from, Y: at, W: to - from, H: 2}
	if across {
		line = fluidui.Rect{X: at, Y: from, W: 2, H: to - from}
	}
	return dropIntent{parent: target.ID, index: index, bounds: line}, true
}

// layerDrop reads a drop in Layers, where the rows are the order. Over the middle of
// a container is into it, at the end. The edge between two rows means between them,
// so below a container that shows its children is above the first of them, and below
// the page is the top of the page.
func layerDrop(target, parent *viewdoc.Node, targetID string, container bool, b fluidui.Rect, d fluidui.DragEvent) dropIntent {
	const edge = .3
	first := dropIntent{parent: targetID, index: 0, bounds: fluidui.Rect{X: b.X, Y: b.Y + b.H - 1, W: b.W, H: 2}}
	switch {
	case parent == nil && d.Y > b.Y+b.H/2:
		return first
	case parent == nil || container && d.Y >= b.Y+b.H*edge && d.Y <= b.Y+b.H*(1-edge):
		return dropIntent{parent: targetID, index: -1, inside: true, bounds: b}
	case container && len(target.Children) > 0 && d.Y > b.Y+b.H/2:
		return first
	}
	return siblingIntent(parent, targetID, b, d)
}

func (e *Editor) dropParentValid(result dropIntent, d fluidui.DragEvent, typeName string) bool {
	parent := e.Document.Node(result.parent)
	if parent == nil || e.Document.IsLocked(parent.ID) {
		return false
	}
	if d.DataType == nodeDrag {
		return e.canMoveNodes(draggedNodeIDs(d.Data), parent)
	}
	return canHold(parent, typeName)
}

func (e *Editor) canMoveNodes(ids []string, target *viewdoc.Node) bool {
	if target == nil || e.Document.IsLocked(target.ID) || len(ids) == 0 {
		return false
	}
	parentID := ""
	for _, id := range ids {
		n, parent := e.Document.locate(id)
		if n == nil || parent == nil || e.Document.IsLocked(id) || hasLockedNode(n) || !canHold(target, n.Type) {
			return false
		}
		if parentID != "" && parent.ID != parentID {
			return false
		}
		parentID = parent.ID
		for ancestor := target; ancestor != nil; ancestor = e.Document.Parent(ancestor.ID) {
			if ancestor.ID == id {
				return false
			}
		}
	}
	return true
}

func siblingIntent(parent *viewdoc.Node, targetID string, b fluidui.Rect, d fluidui.DragEvent) dropIntent {
	if parent == nil {
		return dropIntent{}
	}
	horizontal := flowsAcross(parent.Type) && !strings.HasPrefix(d.Target, "layer:")
	after := d.Y > b.Y+b.H/2
	if horizontal {
		after = d.X > b.X+b.W/2
	}
	index := childIndex(parent, targetID)
	if after {
		index++
	}
	line := fluidui.Rect{X: b.X, Y: b.Y - 1, W: b.W, H: 2}
	if horizontal {
		line = fluidui.Rect{X: b.X - 1, Y: b.Y, W: 2, H: b.H}
		if after {
			line.X += b.W
		}
	} else if after {
		line.Y += b.H
	}
	return dropIntent{parent: parent.ID, index: index, bounds: line}
}

func (e *Editor) canvasHit(n *viewdoc.Node) *fluidui.Widget {
	id := n.ID
	payload := &nodeDragPayload{ID: id, IDs: []string{id}}
	hit := &fluidui.Widget{ID: "design-hit:" + id, Parent: canvasMarks, Flex: &fluidui.FlexStyle{Position: fluidui.Absolute}, Kind: fluidui.ContextMenuKind, Draggable: e.Document.Parent(id) != nil, DragType: "constructor-node", DragData: payload, DropTypes: []string{"constructor-component", "constructor-node"}}
	// Asked as the menu opens, because a group's menu is not one component's.
	hit.OptionsAt = func(_, _ float64) []fluidui.SelectOption { return e.contextOptions(id) }
	hit.OnPointer = func(ev fluidui.PointerEvent) bool {
		if ev.Phase != fluidui.PointerPress {
			return false
		}
		e.noteCanvasPress(ev)
		e.selectNodeWithModifiers(id, ev.Modifiers)
		payload.IDs = e.selectionDragData(id)
		return false
	}
	// Read the same presentation geometry for drawing and input. Copying these
	// rectangles during Tick would trail StepEffects and animate them twice.
	hit.PresentationBounds = func() fluidui.Rect { return e.canvasHitBounds(id) }
	hit.CanDrop = func(d fluidui.DragEvent) bool { return e.intent(id, d).valid }
	hit.DragPicture = viewdoc.WidgetID(id)
	hit.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		if slices.Contains(e.Document.SelectedIDs(), id) {
			// All of it, cut off by the panel over it rather than stopping at that panel.
			r.Clip(e.canvasShows(), 0, func() { r.Border(e.selectionBox(id), 2, 1.5, editorAccent()) })
		}
		if e.drop.valid && strings.TrimPrefix(e.drop.parent, "design:") == id && e.drop.inside {
			r.Border(b.Inset(3), 2, 2, editorAccent())
		}
		if e.drop.valid && !e.drop.inside && !e.drop.layer && !e.drop.live {
			r.Fill(e.drop.bounds, 1, editorAccent())
		}
		if e.drop.valid && e.drop.beside == id {
			paintBesideDrop(r, b, e.drop)
		}
	}
	return hit
}

// paintBesideDrop outlines the control that will share a row and names the result,
// because it changes the layout where the other drop lines only choose a slot.
func paintBesideDrop(r *fluidui.Renderer, b fluidui.Rect, drop dropIntent) {
	r.Border(b, 2, 1, editorAccent())
	const width, height = 76, 18
	chip := fluidui.Rect{X: drop.bounds.X + drop.bounds.W + 4, Y: b.Y - height - 2, W: width, H: height}
	if drop.before {
		chip.X = drop.bounds.X - width - 4
	}
	r.Fill(chip, 4, editorAccent())
	r.Text(chip, "Side by side", 11, 600, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, true)
}

func (e *Editor) clippedBounds(nodeID string, b fluidui.Rect) fluidui.Rect {
	for w := e.canvasNodes[viewdoc.WidgetID(nodeID)]; w != nil; w = e.canvasNodes[w.Parent] {
		if w.Kind == fluidui.ScrollAreaKind || w.Kind == fluidui.CarouselKind || w.Kind == fluidui.ResizableKind {
			if clip, ok := e.UI.Bounds(w.ID); ok {
				b = intersection(b, clip)
			}
		}
	}
	return b
}
func (e *Editor) canvasScrollOffsets() map[string]fluidui.ScrollOffset {
	offsets := map[string]fluidui.ScrollOffset{}
	for id, w := range e.canvasNodes {
		if w.Kind == fluidui.ScrollAreaKind {
			if state, err := e.UI.ScrollState(id); err == nil {
				offsets[id] = state.Offset
			}
		}
	}
	return offsets
}
func (e *Editor) revealNode(id string) {
	e.revealed = id
	target := viewdoc.WidgetID(id)
	w := e.canvasNodes[target]
	if w == nil {
		return
	}
	for p := e.canvasNodes[w.Parent]; p != nil; p = e.canvasNodes[p.Parent] {
		if p.Kind != fluidui.ScrollAreaKind {
			continue
		}
		e.revealInViewport(target, p.ID, e.zoom)
	}
	// The page fills the canvas as fitted, and moving to it would undo that.
	if b, ok := e.UI.Bounds(target); ok && e.Document.Parent(id) != nil {
		e.revealOnCanvas(b)
	}
	e.syncHits()
}
func revealDelta(start, size, viewStart, viewSize float64) float64 {
	if start < viewStart || size > viewSize {
		return start - viewStart
	}
	if start+size > viewStart+viewSize {
		return start + size - viewStart - viewSize
	}
	return 0
}

func (e *Editor) revealInViewport(target, viewport string, scale float64) {
	b, ok := e.UI.Bounds(target)
	if !ok {
		return
	}
	view, _ := e.UI.Bounds(viewport)
	state, err := e.UI.ScrollState(viewport)
	if err != nil {
		return
	}
	dx, dy := revealDelta(b.X, b.W, view.X, view.W), revealDelta(b.Y, b.H, view.Y, view.H)
	if dx != 0 || dy != 0 {
		_ = e.UI.ScrollTo(viewport, state.Offset.X+dx/scale, state.Offset.Y+dy/scale)
	}
}

func (e *Editor) installCanvas(defs []*fluidui.Widget) error {
	e.motionPlay = nil // (the widgets it was playing on are going)
	if p := e.scenePreview; p != nil && p.started {
		// A scene plays on widgets that are going: it starts again on the new ones, held
		// where it was if the scrub bar holds it.
		p.started = false
		e.designPanes[p.pages] = p.from
	}
	root := defs[0]
	// A new root can keep the old tree's inner IDs, so the old tree goes first.
	if e.canvasRoot != "" && e.canvasRoot != root.ID {
		if err := e.UI.Remove(e.canvasRoot); err != nil {
			return err
		}
		e.canvasRoot = ""
	}
	if e.canvasRoot == "" {
		if err := e.UI.AddWidgets(defs...); err != nil {
			return err
		}
	} else if err := e.UI.Replace(e.canvasRoot, defs...); err != nil {
		return err
	}
	// The hits and what sits over them go together: one at a time, each removal looks
	// at every widget of the editor.
	gone := make([]string, 0, len(e.hits)+len(e.overlays))
	for _, h := range e.hits {
		gone = append(gone, h.ID)
	}
	gone = append(gone, e.overlays...)
	if err := e.UI.RemoveAll(gone...); err != nil {
		return err
	}
	e.hits, e.overlays = nil, nil
	return nil
}
