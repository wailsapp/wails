package viewdoc

import (
	"fmt"
	"image/color"
	"maps"
	"math"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// Issue identifies design content that the native preview cannot fully display.
// The source document is never modified to accommodate a rendering limitation.
type Issue struct {
	NodeID, Message string
	// Property is the property or style at fault, if there is one.
	Property string
	// Note marks content that works as written but with less than it asks for,
	// such as a required field nothing enforces. A note never stops a view loading.
	Note bool
}

// RenderOptions supplies host services without making the document depend on
// a window system. ResolveImage should resolve project-relative assets; the
// compiler never performs network I/O. UI connects composed preview controls
// such as tab panels to the UI that will receive the returned tree.
type RenderOptions struct {
	Design       bool
	Theme        *fluidui.Theme
	ResolveImage func(string) (*fluidui.Bitmap, error)
	UI           *fluidui.UI
	// Skin supplies the sizes when they are not UI's, as on Constructor's canvas,
	// which shows the project's look inside Constructor's own.
	Skin fluidui.Skin
	// DatabaseRows supplies current rows for Table and List components whose
	// "source" property names a declared database table.
	DatabaseRows map[string]DatabaseRows
	// DatabaseSchema is used to build table-bound forms from declared columns.
	DatabaseSchema *DatabaseSchema
	// DatabaseActions lets a host perform CRUD operations.
	DatabaseActions *DatabaseActions
	// DatabaseForms preserves live form controls when data views refresh.
	DatabaseForms *DatabaseForms
	// TargetPlatform is the editor-only platform preview target. It affects
	// host-dependent preview content such as system information and is never
	// written to the document. Empty means the current host.
	TargetPlatform string
	// SystemInfo overrides system-info fields the compiler cannot know.
	SystemInfo map[string]string
	// ColorPickers receives each color-picker node's live picker, keyed by node
	// ID, so a host can set its colour. OnColorChange reports the user's edits.
	ColorPickers  map[string]*fluidui.ColorPicker
	OnColorChange func(nodeID string, value color.NRGBA)
	// DesignPanes names, by tabs or carousel node, the child the canvas shows.
	DesignPanes map[string]string
	// SampleRows shows a list's rows from its template, as the canvas does, for a
	// preview with no application behind it.
	SampleRows bool
	// Forms connects a host to the view's forms. Without it they validate and
	// submit to nothing, which is what a preview wants.
	Forms *fluidui.Forms
	// StandInRows says a list's rows are a tool's stand-ins, whose fields are their own
	// names. A row's picture is then no file to load or to report, and shows the
	// placeholder.
	StandInRows bool
	// BoundRows are what the canvas shows for a list or table bound to rows, by the
	// name it binds, as products.rows: a data file's samples, by the names a row uses.
	// A node without them shows its sampleRows, or stand-ins.
	BoundRows map[string][]map[string]string
	// BoundFormats are the formats of the fields of rows bound by the same name, from
	// a data file: money as money in its currency, and numbers in its locale. A view's
	// own format wins. See FieldFormats.
	BoundFormats map[string]map[string]CellFormat
	// BoundLists are what the canvas shows for a select's items bound to a list, by
	// the name bound, such as a data file's choices: members.choices.level.
	BoundLists map[string][]string
	// Waiting is what a table or list bound to rows says in place of them while they
	// follow a record nothing has chosen, by the name it binds: lines.rows says Choose
	// an invoice. See datalogic.PreviewWaiting.
	Waiting map[string]string
	// Expressions works out what a table bound to rows says in expressions: its where,
	// its highlight and its row buttons. Without it they hold for every row.
	Expressions Expressions
	// Remembered are the values components with remember set kept from an earlier
	// launch, by node ID: see remembered.go.
	Remembered map[string]any
	// View is the view's name, settings for settings.view.json, which a window
	// condition names the view by, as open:settings does. Empty is the window's ID,
	// as a project of several windows names them.
	View string
	// TableColumns keeps, by node ID, the Columns that line up a bound table's heading
	// with the rows a running view puts in. One is made for a table that has none.
	TableColumns map[string]*fluidui.Columns
	// Now is the time relative dates are counted from, the clock's when nil.
	Now func() time.Time
	// TableFilters is what the controls a table's filterValueFrom or searchBox names
	// hold on the canvas, by the control's ID. Without them the table shows its rows as
	// it does while those controls are empty.
	TableFilters map[string]string
	// RowButtons hears, outside a design, which row and button each row button of a
	// table bound to rows is, by the control's widget ID: the name the rows are bound
	// by (tasks.rows), the row as it is shown and the button. A preview that runs the
	// view's data does what the button does when that control is clicked, on its own
	// thread, as the canvas's other events are. Without it a row button does nothing.
	RowButtons func(id, rows string, row map[string]string, button RowButton)
	// Rows hears, outside a design, which row each row of a table or list bound to rows
	// is, by the row's widget ID, as RowButtons does: a preview that runs the view's
	// data chooses the record a row is pressed on, as the app does.
	Rows func(id, rows string, row map[string]string)
}

// DatabaseActions supplies a host's table operations.
// Callbacks run on the native UI event loop.
type DatabaseActions struct {
	Read          func(table string, id int64) (map[string]any, error)
	Perform       func(table, action string, id int64, values map[string]string) error
	ConfirmDelete func(table string, id int64)
	Refresh       func()
}

// WidgetID is the stable ID of a node's outermost native widget. Implementation
// children have a :: suffix; selection and document operations use the outer ID.
func WidgetID(id string) string { return "design:" + id }

// BuildWidgets compiles a Constructor window into ordinary FluidUI widgets.
// The caller adds them in order, beneath parent if supplied, and owns their
// lifetime. In design mode hidden nodes are dimmed and disclosure content is
// visible. The editor supplies hit regions above this tree; preview mode uses
// the native controls' normal input, focus, popup and keyboard handling.
func BuildWidgets(window *Window, parent string, design bool) ([]*fluidui.Widget, []Issue, error) {
	return BuildWidgetsWithOptions(window, parent, RenderOptions{Design: design})
}

// BuildWidgetsWithOptions is BuildWidgets with theme, asset and preview services.
func BuildWidgetsWithOptions(window *Window, parent string, options RenderOptions) ([]*fluidui.Widget, []Issue, error) {
	if window == nil || window.Root == nil {
		return nil, nil, fmt.Errorf("render requires a window with a root")
	}
	if window.Width <= 0 || window.Height <= 0 {
		return nil, nil, fmt.Errorf("window dimensions must be positive")
	}
	forms := options.DatabaseForms
	if forms == nil {
		forms = NewDatabaseForms()
	} else if forms.forms == nil {
		forms.forms = make(map[string][]*databaseFormState)
	}
	if options.Forms == nil && options.UI != nil {
		options.Forms = fluidui.NewForms(options.UI)
	}
	b := widgetCompiler{design: options.Design, options: options, seen: make(map[string]bool), databaseForms: forms, short: window.Height <= shortWindow}
	root, err := b.node(window.Root, parent)
	if err != nil {
		return nil, b.issues, err
	}
	root.Flex.Width, root.Flex.Height = fluidui.Px(float64(window.Width)), fluidui.Px(float64(window.Height))
	root.Bounds.W, root.Bounds.H = float64(window.Width), float64(window.Height)
	if options.Design {
		b.inertDesignControls()
	}
	if root.Surface == nil {
		root.Surface = &fluidui.SurfaceStyle{}
	}
	if window.Root.Style["background"] == "" && window.Root.Style["background-color"] == "" {
		root.Surface.Fill.Color = b.theme().Background
	}
	// On the canvas a hairline marks where the page ends. A running window has its own
	// edge, and a phone none, so there the page carries only the border it asks for.
	if options.Design && window.Root.Style["border"] == "" {
		root.Surface.BorderWidth = 1
		root.Surface.Border.Color = b.theme().Border
	}
	b.applyConditions(window) // conditions_build.go
	nameControls(b.widgets)   // render_names.go
	b.orderParents()
	return b.widgets, b.issues, nil
}

func (b *widgetCompiler) inertDesignControls() {
	// Containers stay interactive so their native scroll handling still works.
	// The editor's hit regions own selection; leaf controls cannot consume
	// clicks, keyboard input or focus while their normal appearance is retained.
	for _, w := range b.widgets {
		switch w.Kind {
		case fluidui.FlexKind, fluidui.CollapsibleKind, fluidui.CollapsibleContentKind, fluidui.ScrollAreaKind:
		default:
			w.Inert = true
		}
	}
}

type widgetCompiler struct {
	design        bool
	options       RenderOptions
	widgets       []*fluidui.Widget
	issues        []Issue
	seen          map[string]bool
	databaseForms *DatabaseForms
	// accordions lists, by group, the accordions that close one another.
	accordions map[string][]string
	// form is the form being compiled.
	form *formScope
	// short is a window too low to give a field's error a line of its own.
	short bool
	// inRow is a row of a running list, made for one value: its pictures load off
	// the UI thread, as rows come into view.
	inRow bool
	// rowPictures are the nodes of the canvas's sample rows whose picture a row's
	// field names. A stand-in for a field is no file, which is not a problem to report.
	rowPictures map[*Node]bool
	// liveRows is the rows a running view shows a node bound to rows with (table_bound.go).
	liveRows *RowReader
}

// DatabaseForms retains live form controls across data-view refreshes.
// Pass the same registry to each BuildWidgetsWithOptions call that replaces
// bound Table or List subtrees.
type DatabaseForms struct {
	forms map[string][]*databaseFormState
}

// NewDatabaseForms creates a registry for the live database forms in a window.
func NewDatabaseForms() *DatabaseForms {
	return &DatabaseForms{forms: make(map[string][]*databaseFormState)}
}

type databaseFormState struct {
	table                  string
	id                     int64
	fields                 map[string]*fluidui.Widget
	status                 *fluidui.Widget
	title                  *fluidui.Widget
	titleText              string
	create, update, cancel *fluidui.Widget
}

func (b *widgetCompiler) issue(n *Node, message string) { b.issueOn(n, "", message) }

func (b *widgetCompiler) issueOn(n *Node, property, message string) {
	b.issues = append(b.issues, Issue{NodeID: n.ID, Property: property, Message: message})
}

func (b *widgetCompiler) note(n *Node, property, message string) {
	b.issues = append(b.issues, Issue{NodeID: n.ID, Property: property, Message: message, Note: true})
}

func (b *widgetCompiler) theme() fluidui.Theme {
	if b.options.Theme != nil {
		return *b.options.Theme
	}
	return fluidui.NeutralLight()
}

// metrics returns the sizes of the skin the view will run under. A zero field
// keeps the built-in size, through skinSize.
func (b *widgetCompiler) metrics() fluidui.Metrics {
	if b.options.Skin != nil {
		return b.options.Skin.Metrics()
	}
	if b.options.UI != nil && b.options.UI.Skin() != nil {
		return b.options.UI.Skin().Metrics()
	}
	return fluidui.Metrics{}
}
func skinSize(metric, builtin float64) float64 {
	if metric > 0 {
		return metric
	}
	return builtin
}
func (b *widgetCompiler) add(w *fluidui.Widget) *fluidui.Widget {
	b.widgets = append(b.widgets, w)
	return w
}
func (b *widgetCompiler) part(w *fluidui.Widget, suffix string, kind fluidui.Kind, text string, height float64) *fluidui.Widget {
	return b.add(&fluidui.Widget{ID: w.ID + "::" + suffix, Parent: w.ID, Kind: kind, Text: text, Flex: &fluidui.FlexStyle{Height: fluidui.Px(height), NoShrink: true}})
}

func (b *widgetCompiler) node(n *Node, parent string) (*fluidui.Widget, error) {
	if n == nil || n.ID == "" {
		return nil, fmt.Errorf("node requires an ID")
	}
	if _, ok := projectComponents[n.Type]; ok {
		expanded, err := projectComponents.Expand(n)
		if err != nil {
			return nil, err
		}
		n = expanded
	}
	if b.seen[n.ID] {
		return nil, fmt.Errorf("duplicate or cyclic node %q", n.ID)
	}
	b.seen[n.ID] = true
	sp, known := Component(n.Type)
	p := Props{}
	for k, v := range sp.Defaults {
		p[k] = v
	}
	for k, v := range n.Props {
		p[k] = v
	}
	b.remembered(n, p) // remembered.go
	if n.Type == "form" {
		defer b.enterForm(n, p)()
	}
	w := b.add(&fluidui.Widget{ID: WidgetID(n.ID), Parent: parent, Kind: fluidui.FlexKind, Tooltip: n.Tooltip, Disabled: p.flag("disabled"), Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, NoShrink: true}})
	if n.Hidden {
		if b.design {
			opacity := .35
			w.Opacity = &opacity
		} else {
			w.Hidden = true
		}
	}
	childParent := w.ID
	if !known {
		b.issueOn(n, "type", "Unknown component: "+n.Type)
		w.Variant = fluidui.Outline
		w.Flex.Padding = fluidui.AllEdges(12)
		b.part(w, "unsupported", fluidui.LabelKind, "Unsupported component · "+n.Type, 24)
	} else if build := compilers[n.Type]; build != nil {
		if parent := build(b, n, w, p); sp.Container {
			childParent = parent
		}
	} else {
		w.Kind = fluidui.LabelKind
		w.Text = n.Type
		b.issue(n, "No native renderer for "+n.Type)
	}
	b.applyStyle(n, w, p)
	b.applyMotion(n, w)
	if err := b.nodeChildren(n, w, p, childParent); err != nil {
		return nil, err
	}
	b.alignWithFields(n, w, p) // render_row_fields.go
	return w, nil
}

// hugChild drops a control's default start alignment when its parent aligns its
// children itself. The default exists to stop stretching, not to override that.
func (b *widgetCompiler) hugChild(child *Node, w *fluidui.Widget, parent string) {
	if w.Flex.AlignSelf != fluidui.AlignStart || child.Style["align-self"] != "" {
		return
	}
	for _, candidate := range b.widgets {
		if candidate.ID == parent && candidate.Flex != nil {
			if candidate.Flex.AlignItems != fluidui.AlignAuto && candidate.Flex.AlignItems != fluidui.AlignStretch {
				w.Flex.AlignSelf = fluidui.AlignAuto
			}
			return
		}
	}
}

// sidebarSide puts a right-hand sidebar at the end of the row it is in, wherever
// the file places it, so a layout can say which side its navigation is on. A
// left-hand one stays where it is placed, as it always has, so a file that put
// its sidebar after the content keeps it there.
func (b *widgetCompiler) sidebarSide(child *Node, w *fluidui.Widget, parent string) {
	if child.Type != "sidebar" || Props(child.Props).str("side") != "right" {
		return
	}
	for _, candidate := range b.widgets {
		if candidate.ID == parent && candidate.Flex != nil {
			if direction := candidate.Flex.Direction; direction == fluidui.Row || direction == fluidui.RowReverse {
				w.Flex.Order = rowEnd
			}
			return
		}
	}
}

// rowEnd is the flex order that puts an item after every other in its row.
const rowEnd = 1000

// wrapInRow lets text narrow and wrap in a row, instead of pushing what follows
// it out of the row, and the same goes for a column of things with text in them. In
// a column it must keep its height.
func (b *widgetCompiler) wrapInRow(child *Node, w *fluidui.Widget, parent string) {
	switch child.Type {
	case "text", "heading", "label", "code", "form", "column", "card":
	default:
		return
	}
	if child.Style["flex-shrink"] != "" || child.Style["flex"] != "" {
		return
	}
	for _, candidate := range b.widgets {
		if candidate.ID == parent && candidate.Flex != nil {
			if direction := candidate.Flex.Direction; direction == fluidui.Row || direction == fluidui.RowReverse {
				w.Flex.NoShrink = false
			}
			return
		}
	}
}

func (b *widgetCompiler) nodeChildren(n *Node, w *fluidui.Widget, p Props, childParent string) error {
	if n.Type == "list" {
		return nil // Its child is its row template, which it compiled itself.
	}
	pane := 0
	for _, child := range n.Children {
		parent := childParent
		// A tabs node's toolbar sits in its strip, after the tabs.
		tool := n.Type == "tabs" && child.Type == "toolbar"
		if tool {
			parent = w.ID + "::tabs"
		}
		// Window bars stay put while the page scrolls between them.
		pinned := n.Type == "page" && (child.Type == "titlebar" || child.Type == "statusbar")
		if pinned {
			parent = w.ID
		}
		cw, err := b.node(child, parent)
		if err != nil {
			return err
		}
		if child.Type == "titlebar" {
			cw.WindowDrag = Draggable(child) && !b.design // (on a canvas it is the design's to select)
		}
		b.hugChild(child, cw, parent)
		b.wrapInRow(child, cw, parent)
		b.sidebarSide(child, cw, parent)
		if pinned && child.Type == "titlebar" {
			b.before(cw, w.ID+"::viewport")
		}
		if tool {
			cw.Flex.Order, cw.Flex.NoShrink, cw.Flex.Grow = 1000, true, 0
			cw.Flex.Margin.Left = 8
		} else if n.Type == "tabs" {
			b.tabPanel(n, w, cw, child, p, pane)
			pane++
		}
		b.layoutChild(n, child, cw, p)
	}
	if n.Type == "grid" {
		if value := strings.TrimSpace(p.str("minColumnWidth")); value != "" {
			b.issueOn(n, "minColumnWidth", "Grid minColumnWidth auto-fit is not supported; preview uses the configured column count")
		}
		b.grid(n, w, p)
	}
	if spec, ok := Component(n.Type); ok && spec.Container && len(n.Children) == 0 && b.design {
		w.Flex.MinHeight = fluidui.Px(48)
		b.dropArea(childParent)
	}
	return nil
}

const (
	dropAreaHint   = "Drop components here"
	DropAreaWidth  = 160.
	DropAreaHeight = 44.
)

// dropArea shows where an empty container is, on the canvas only: with nothing in
// it, it has no size of its own and nothing to see.
func (b *widgetCompiler) dropArea(parent string) {
	b.add(&fluidui.Widget{ID: parent + "::drop-area", Parent: parent, Kind: fluidui.CustomKind, Paint: paintDropArea, Flex: &fluidui.FlexStyle{
		Grow: 1, AlignSelf: fluidui.AlignStretch, MinWidth: fluidui.Px(DropAreaWidth), Height: fluidui.Px(DropAreaHeight), NoShrink: true,
	}})
}

func paintDropArea(r *fluidui.Renderer, b fluidui.Rect) {
	const dash, gap = 6., 4.
	ink := r.Theme.Border
	for x := b.X; x < b.X+b.W; x += dash + gap {
		width := min(dash, b.X+b.W-x)
		r.Fill(fluidui.Rect{X: x, Y: b.Y, W: width, H: 1}, 0, ink)
		r.Fill(fluidui.Rect{X: x, Y: b.Y + b.H - 1, W: width, H: 1}, 0, ink)
	}
	for y := b.Y; y < b.Y+b.H; y += dash + gap {
		height := min(dash, b.Y+b.H-y)
		r.Fill(fluidui.Rect{X: b.X, Y: y, W: 1, H: height}, 0, ink)
		r.Fill(fluidui.Rect{X: b.X + b.W - 1, Y: y, W: 1, H: height}, 0, ink)
	}
	r.Text(fluidui.Rect{X: b.X, Y: b.Y + (b.H-16)/2, W: b.W, H: 16}, dropAreaHint, 11, 500, r.Theme.MutedForeground, true)
}

// before moves w ahead of its sibling, which decides their flex order.
func (b *widgetCompiler) before(w *fluidui.Widget, sibling string) {
	for _, candidate := range b.widgets {
		if candidate.ID == sibling {
			b.widgets = slices.DeleteFunc(b.widgets, func(other *fluidui.Widget) bool { return other == w })
			index := slices.IndexFunc(b.widgets, func(other *fluidui.Widget) bool { return other.ID == sibling })
			b.widgets = slices.Insert(b.widgets, index, w)
			return
		}
	}
}

func (b *widgetCompiler) page(n *Node, w *fluidui.Widget, p Props) string {
	if p.flag("center") {
		w.Flex.AlignItems = fluidui.AlignCenter
		w.Flex.Justify = fluidui.JustifyCenter
	}
	body := w
	if p.flag("scroll") {
		body = b.pageViewport(w)
	}
	return b.pageWidth(n, body, p.str("maxWidth")).ID
}

// pageWidth holds a page's content in a column no wider than maxWidth, centred
// in the page, which still reaches the window's edges with its background and
// scroll bar. Empty is the page's whole width.
func (b *widgetCompiler) pageWidth(n *Node, body *fluidui.Widget, maxWidth string) *fluidui.Widget {
	if strings.TrimSpace(maxWidth) == "" {
		return body
	}
	width, ok := parseLength(maxWidth)
	if !ok || width.Value <= 0 {
		b.issueOn(n, "maxWidth", fmt.Sprintf("Max content width %q is not a length such as 720px; the page uses its whole width", maxWidth))
		return body
	}
	frame := b.part(body, "frame", fluidui.FlexKind, "", 0)
	frame.Flex.Height = fluidui.Length{}
	frame.Flex.Width, frame.Flex.MaxWidth = fluidui.Percent(100), width
	frame.Flex.AlignSelf = fluidui.AlignCenter
	frame.Flex.Direction = fluidui.Column
	frame.Flex.Gap, frame.Flex.AlignItems, frame.Flex.Justify = body.Flex.Gap, body.Flex.AlignItems, body.Flex.Justify
	frame.Flex.Grow = 1
	body.Flex.AlignItems = fluidui.AlignStretch
	return frame
}

// card is fluidui.NewCard, with a title and description that wrap.
func (b *widgetCompiler) card(n *Node, w *fluidui.Widget, p Props) string {
	b.adopt(w, fluidui.NewCard(fluidui.CardProps{Layout: w.Flex}).ID(w.ID))
	return b.titled(n, w, p)
}

func (b *widgetCompiler) titled(n *Node, w *fluidui.Widget, p Props) string {
	if title := p.str("title"); title != "" && n.Type != "sidebar" {
		b.prose(w, "title", title, 600, 28)
		if description := p.str("description"); description != "" {
			b.prose(w, "description", description, 400, 24)
		}
	}
	return w.ID
}

// overlayPanel is a dialog or sheet. On the canvas it is a card to edit.
func (b *widgetCompiler) overlayPanel(n *Node, w *fluidui.Widget, p Props) string {
	w.Variant = fluidui.Outline
	if !b.design {
		return b.modal(n, w, p)
	}
	return b.titled(n, w, p)
}

func (b *widgetCompiler) emptyState(_ *Node, w *fluidui.Widget, p Props) string {
	message := b.part(w, "message", fluidui.EmptyKind, "", 180)
	b.adopt(message, fluidui.NewEmpty(p.str("title"), fluidui.EmptyProps{Description: p.str("description")}).ID(message.ID))
	message.Icons.Leading = renderIcon(p.str("icon"))
	w.Flex.AlignItems = fluidui.AlignCenter
	return w.ID
}

// tabs holds a row of buttons, which its tab nodes add. It is parts and not
// fluidui.NewTabs: a tab's panel is a node of its own, with an ID the file gave it, and
// the head's size is the catalogue's. The panels fill the tabs' width, as the
// buttons fill their row, whatever align a file holds (it is not offered: see
// runtimeIgnored), so a table or form in a tab is as wide as the tabs.
func (b *widgetCompiler) tabs(_ *Node, w *fluidui.Widget, _ Props) string {
	w.Flex.AlignItems = fluidui.AlignStretch
	head := b.part(w, "tabs", fluidui.FlexKind, "", 36)
	head.Flex.Direction = fluidui.Row
	head.Flex.Gap = 4
	head.Flex.AlignItems = fluidui.AlignCenter
	return w.ID
}

// collapsible is parts and not fluidui.NewCollapsible, whose trigger is the caller's: here
// it comes from the node's title.
func (b *widgetCompiler) collapsible(_ *Node, w *fluidui.Widget, p Props) string {
	w.Kind = fluidui.CollapsibleKind
	w.Open = b.design || p.flag("open")
	b.accordionGroup(w, p.str("group"))
	header := b.part(w, "trigger", fluidui.ButtonKind, "", 40)
	b.adopt(header, fluidui.NewButton(p.str("title"), fluidui.ButtonProps{Variant: fluidui.Ghost, Trigger: w.ID, Icons: fluidui.IconSlots{Trailing: lucide.ChevronDown}}).ID(header.ID))
	header.Flex.AlignSelf = fluidui.AlignStart
	body := b.part(w, "content", fluidui.CollapsibleContentKind, "", 0)
	body.Flex.Height = fluidui.Length{}
	body.Flex.Direction = fluidui.Column
	body.Flex.Gap = w.Flex.Gap
	return body.ID
}

// scroll is parts and not fluidui.NewScrollArea, which sizes its content by its own rules.
func (b *widgetCompiler) scroll(_ *Node, w *fluidui.Widget, p Props) string {
	w.Kind = fluidui.ScrollAreaKind
	w.Flex.Height = fluidui.Px(cssPixels(p.str("maxHeight"), 220))
	w.Bounds = fluidui.Rect{W: 320, H: w.Flex.Height.Value}
	body := b.part(w, "content", fluidui.FlexKind, "", 0)
	body.Flex.Height = fluidui.Length{}
	body.Flex.Width = fluidui.Percent(100)
	body.Flex.Direction = fluidui.Column
	body.Flex.Padding = w.Flex.Padding
	body.Flex.Gap = w.Flex.Gap
	return body.ID
}

// prose adds a line of text that wraps. minHeight keeps a single line's spacing.
func (b *widgetCompiler) prose(w *fluidui.Widget, suffix, text string, weight int, minHeight float64) *fluidui.Widget {
	const size = 14.
	part := b.part(w, suffix, fluidui.CustomKind, text, 0)
	part.Flex.Height, part.Flex.MinHeight = fluidui.Length{}, fluidui.Px(minHeight)
	part.Size, part.Weight = size, weight
	part.MeasureWrappedText(size, weight, fluidui.TextLineHeight(size), fluidui.Edges{})
	part.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) {
		for i, line := range r.WrapText(text, bounds.W, size, weight) {
			r.Text(fluidui.Rect{X: bounds.X, Y: bounds.Y + float64(i)*fluidui.TextLineHeight(size), W: bounds.W, H: fluidui.TextLineHeight(size)}, line, size, weight, r.Theme.Foreground, false)
		}
	}
	return part
}

// accordionGroup makes the accordions of a group close one another, so at most
// one of them is open. In design mode every accordion stays open to edit.
func (b *widgetCompiler) accordionGroup(w *fluidui.Widget, group string) {
	if group == "" || b.design {
		return
	}
	if b.accordions == nil {
		b.accordions = map[string][]string{}
	}
	if w.Open {
		// The file may open several; the first one wins.
		for _, other := range b.accordions[group] {
			for _, candidate := range b.widgets {
				if candidate.ID == other && candidate.Open {
					w.Open = false
				}
			}
		}
	}
	b.accordions[group] = append(b.accordions[group], w.ID)
	id := w.ID
	w.OnEvent = func(event fluidui.Event) {
		if opened, ok := event.Value.(bool); !ok || !opened || event.Type != fluidui.OpenChange || b.options.UI == nil {
			return
		}
		for _, other := range b.accordions[group] {
			if other != id {
				_ = b.options.UI.SetCollapsibleOpen(other, false)
			}
		}
	}
}

func (b *widgetCompiler) pageViewport(w *fluidui.Widget) *fluidui.Widget {
	viewport := b.part(w, "viewport", fluidui.ScrollAreaKind, "", 0)
	viewport.Bounds = fluidui.Rect{W: 320, H: 240}
	viewport.Flex.Height = fluidui.Length{}
	viewport.Flex.Grow = 1
	viewport.Flex.NoShrink = false
	body := b.part(viewport, "content", fluidui.FlexKind, "", 0)
	body.Flex.Height = fluidui.Length{}
	body.Flex.Width = fluidui.Percent(100)
	body.Flex.Direction = fluidui.Column
	body.Flex.Gap = w.Flex.Gap
	body.Flex.AlignItems = w.Flex.AlignItems
	body.Flex.Justify = w.Flex.Justify
	// The padding scrolls with the content, so the viewport reaches the window's
	// edge and its scrollbar stays clear of the controls.
	body.Flex.Padding = w.Flex.Padding
	w.Flex.Padding = fluidui.AllEdges(0)
	w.Flex.AlignItems = fluidui.AlignStretch
	w.Flex.Justify = fluidui.JustifyStart
	w.Flex.Gap = 0
	return body
}

func (b *widgetCompiler) modal(n *Node, w *fluidui.Widget, p Props) string {
	w.Kind = fluidui.DialogKind
	w.Open = p.flag("open")
	w.Text = p.str("title")
	w.Content = p.str("description")
	// No height: a dialog takes its content's height, and a sheet its edge's.
	w.Bounds = fluidui.Rect{X: 48, Y: 48, W: 480}
	w.HideClose = !p.flag("closeButton")
	stayOpen := !p.flag("outsideClose")
	if n.Type == "sheet" {
		w.Kind = fluidui.SheetKind
		extents := map[string]float64{"sm": 300, "lg": 520}
		extent, sized := extents[p.str("size")]
		if !sized {
			extent = 380
		}
		w.Sheet = &fluidui.SheetOptions{Side: fluidui.SheetSide(p.str("side")), Extent: extent, StayOpen: stayOpen}
	}
	body := b.part(w, "body", fluidui.FlexKind, "", 0)
	if n.Type == "dialog" {
		// Options make it a modal panel, which centres in the window wherever
		// the node sits in the page. Its body is in a scroll area, which the
		// dialog makes as tall as the body, up to the window, and past that it
		// scrolls. A scroll area needs some size to start with.
		scroll := b.part(w, "scroll", fluidui.ScrollAreaKind, "", 0)
		scroll.Bounds = fluidui.Rect{W: 320, H: 240}
		scroll.Flex.Height = fluidui.Length{}
		body.Parent = scroll.ID
		w.Dialog = &fluidui.DialogOptions{ContentID: scroll.ID, StayOpen: stayOpen}
		if width, sized := map[string]float64{"sm": 384, "lg": 720}[p.str("size")]; sized {
			w.Bounds.W = width
			w.Flex.MaxWidth = fluidui.Px(width)
		}
	}
	body.Flex.Height = fluidui.Length{}
	body.Flex.Width = fluidui.Percent(100)
	body.Flex.Direction = fluidui.Column
	// The panel pads a dialog's body itself; a sheet's lines up with its title.
	if n.Type == "sheet" {
		body.Flex.Padding = fluidui.AllEdges(16)
		// The sheet gives the scroll area the room under its title, so content
		// taller than the sheet scrolls, as a dialog's does.
		scroll := b.part(w, "scroll", fluidui.ScrollAreaKind, "", 0)
		scroll.Bounds = fluidui.Rect{W: 320, H: 240}
		scroll.Flex.Height = fluidui.Length{}
		body.Parent = scroll.ID
		w.Sheet.ContentID = scroll.ID
	}
	body.Flex.Gap = w.Flex.Gap
	body.Bounds.Y = 80
	return body.ID
}

func (b *widgetCompiler) tabPanel(n *Node, w, cw *fluidui.Widget, child *Node, p Props, index int) {
	active := ActivePane(n, p, b.options.designPanes())
	label := Props(child.Props).str("label")
	if label == "" {
		label = child.Name
	}
	if label == "" {
		label = "Tab"
	}
	button := &fluidui.Widget{ID: cw.ID + "::tab", Parent: w.ID + "::tabs", Kind: fluidui.TabKind, Text: label, Group: w.ID, Choice: child.ID, Checked: index == active, Flex: &fluidui.FlexStyle{Height: fluidui.Px(32), Grow: 1}}
	button.Icons.Leading = renderIcon(Props(child.Props).str("icon"))
	if p.str("variant") == "underline" {
		button.Variant = fluidui.Line
	}
	if b.design {
		cw.Hidden = index != active
	} else {
		cw.Kind = fluidui.CollapsibleKind
		cw.Open = index == active
		b.wrapTabContents(cw)
	}
	button.OnEvent = func(e fluidui.Event) {
		if e.Type != fluidui.Change || b.options.UI == nil {
			return
		}
		for _, tab := range n.Children {
			_ = b.options.UI.SetCollapsibleOpen(WidgetID(tab.ID), tab.ID == child.ID)
		}
	}
	b.add(button)
}

func (b *widgetCompiler) wrapTabContents(panel *fluidui.Widget) {
	body := &fluidui.Widget{ID: panel.ID + "::panel", Parent: panel.ID, Kind: fluidui.CollapsibleContentKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Gap: panel.Flex.Gap, Padding: panel.Flex.Padding}}
	panel.Flex.Padding = fluidui.Edges{}
	panel.Flex.Gap = 0
	for _, child := range b.widgets {
		if child.Parent == panel.ID {
			child.Parent = body.ID
		}
	}
	b.add(body)
}

func (b *widgetCompiler) grid(n *Node, w *fluidui.Widget, p Props) {
	columns, widths := b.gridColumns(n, p) // grid_columns.go
	var children []*fluidui.Widget
	for _, candidate := range b.widgets {
		if candidate.Parent == w.ID {
			children = append(children, candidate)
		}
	}
	// Equal-width rows use the same native flex engine as all other layouts.
	// Wrapping groups are implementation details, not document nodes. The grid's
	// align is for the cells in a row: the rows themselves always fill the grid.
	align := w.Flex.AlignItems
	w.Flex.AlignItems = fluidui.AlignStretch
	for i := 0; i < len(children); i += columns {
		row := b.part(w, fmt.Sprintf("row%d", i/columns), fluidui.FlexKind, "", 0)
		row.Flex.Height = fluidui.Length{}
		row.Flex.Direction = fluidui.Row
		row.Flex.Gap = w.Flex.Gap
		row.Flex.AlignItems = fluidui.AlignStretch
		if align != fluidui.AlignAuto {
			row.Flex.AlignItems = align
		}
		for j, child := range children[i:min(i+columns, len(children))] {
			child.Parent = row.ID
			child.Flex.Grow = share(widths, j)
			child.Flex.Basis = fluidui.Px(0)
			child.Flex.NoShrink = false
		}
		for j := min(i+columns, len(children)); j < i+columns; j++ {
			spacer := b.part(row, fmt.Sprintf("empty%d", j), fluidui.FlexKind, "", 0)
			spacer.Flex.Height = fluidui.Length{}
			spacer.Flex.Grow = share(widths, j-i)
			spacer.Flex.Basis = fluidui.Px(0)
		}
	}
	// Parents must precede their children in UI.Add order.
	b.orderParents()
}

func (b *widgetCompiler) orderParents() {
	byParent := map[string][]*fluidui.Widget{}
	ids := map[string]bool{}
	for _, w := range b.widgets {
		ids[w.ID] = true
		byParent[w.Parent] = append(byParent[w.Parent], w)
	}
	var ordered []*fluidui.Widget
	var appendTree func(*fluidui.Widget)
	appendTree = func(w *fluidui.Widget) {
		ordered = append(ordered, w)
		for _, child := range byParent[w.ID] {
			appendTree(child)
		}
	}
	for _, w := range b.widgets {
		if !ids[w.Parent] {
			appendTree(w)
		}
	}
	b.widgets = ordered
}

// text is painted, and is not fluidui.NewText or fluidui.NewTypography: a view's text wraps as
// a Text does, with the same measuring and wrap cache (MeasureWrappedText), but at the
// catalogue's sizes and line height, in the style the file gave it.
func (b *widgetCompiler) text(n *Node, w *fluidui.Widget, p Props) {
	if n.Type == "code" && p.flag("copyable") {
		w = b.copyableCode(w)
	}
	w.Kind = fluidui.TextKind
	w.Text = p.str("text")
	w.Size = textSize(p.str("size"))
	w.Weight = fontWeight(p.str("weight"))
	if n.Type == "heading" {
		levels := []float64{34, 28, 24, 20, 18, 16}
		w.Size = levels[max(0, min(5, int(p.num("level", 2))-1))]
		w.Weight = 600
		w.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityHeading, Level: int(p.num("level", 2))}
	}
	if n.Type == "label" {
		w.Weight = 500
	}
	b.textPaint(n, w, p)
}

// link is a button: it takes focus, activates from the keyboard and shows its
// pointer, which painted text cannot.
func (b *widgetCompiler) link(_ *Node, w *fluidui.Widget, p Props) {
	b.adopt(w, fluidui.NewButton(p.str("text"), fluidui.ButtonProps{Variant: fluidui.Link}).ID(w.ID))
	w.Tooltip = p.str("href")
	w.Flex.Height = fluidui.Px(fluidui.TextLineHeight(14))
	w.Flex.AlignSelf = fluidui.AlignStart
}

func (b *widgetCompiler) badge(_ *Node, w *fluidui.Widget, p Props) {
	look, tone := badgeLook(p.str("variant"))
	b.adopt(w, fluidui.NewBadge(p.str("text"), look).ID(w.ID).Tone(tone))
	w.Flex.Height = fluidui.Px(24)
	if p.str("size") == "sm" {
		w.Flex.Height = fluidui.Px(20)
	}
	w.Flex.AlignSelf = fluidui.AlignStart
}

// copyableCode turns the node into a holder for its text and a copy button, and
// returns the text's widget. Bindings find it as the node's control.
func (b *widgetCompiler) copyableCode(w *fluidui.Widget) *fluidui.Widget {
	control := b.part(w, "control", fluidui.TextKind, "", 0)
	control.Flex.Height = fluidui.Length{}
	copyText := b.part(w, "copy", fluidui.ButtonKind, "", 24)
	copyText.Variant = fluidui.Ghost
	copyText.Icons.Leading = lucide.Copy
	copyText.Tooltip = "Copy"
	copyText.Flex = &fluidui.FlexStyle{Position: fluidui.Absolute, Top: fluidui.Px(4), Right: fluidui.Px(4), Width: fluidui.Px(24), Height: fluidui.Px(24)}
	id := control.ID
	copyText.OnEvent = func(event fluidui.Event) {
		view := b.options.UI
		if event.Type != fluidui.Click || view == nil || view.Clipboard == nil {
			return
		}
		if live, ok := view.Lookup(id); ok {
			_ = view.Clipboard.WriteText(live.Text)
		}
	}
	return control
}

// badgeLook maps a badge's variant. A badge's vocabulary is status, so neutral is
// the quiet look and accent the primary one; success and warning are tones.
func badgeLook(value string) (fluidui.Variant, fluidui.Tone) {
	switch value {
	case "neutral":
		return fluidui.Secondary, fluidui.ToneNone
	case "accent":
		return fluidui.Default, fluidui.ToneNone
	case "success":
		return fluidui.Default, fluidui.ToneSuccess
	case "warning":
		return fluidui.Default, fluidui.ToneWarning
	}
	return variant(value), fluidui.ToneNone
}

func (b *widgetCompiler) input(n *Node, w *fluidui.Widget, p Props) {
	control := b.labeledControl(n, w, p, inputKind(n.Type))
	b.configureInput(n, control, p)
	b.field(n, w, control, p)
}

func inputKind(typeName string) fluidui.Kind {
	var kind fluidui.Kind
	switch typeName {
	case "button", "iconbutton":
		kind = fluidui.ButtonKind
	case "input", "search":
		kind = fluidui.InputKind
	case "textarea":
		kind = fluidui.TextareaKind
	case "checkbox":
		kind = fluidui.CheckboxKind
	case "switch":
		kind = fluidui.SwitchKind
	case "slider":
		kind = fluidui.SliderKind
	case "date":
		kind = fluidui.DatePickerKind
	default:
		return ""
	}
	return kind
}

func (b *widgetCompiler) labeledControl(n *Node, w *fluidui.Widget, p Props, kind fluidui.Kind) *fluidui.Widget {
	control := w
	label, help := fieldLabel(p), p.str("helpText")
	check := kind == fluidui.CheckboxKind || kind == fluidui.SwitchKind
	readout := n.Type == "slider" && p.flag("showValue")
	if (label != "" && n.Type != "button") || help != "" || readout || validated(n, p) {
		if check {
			w.Flex.Direction = fluidui.Row
			w.Flex.AlignItems = fluidui.AlignCenter
		}
		captionParent := w
		if readout {
			captionParent = b.valueHead(w, label != "")
		}
		var caption *fluidui.Widget
		if !check && label != "" {
			caption = b.part(captionParent, "label", fluidui.LabelKind, label, 22)
		}
		control = b.part(w, "control", kind, "", 36)
		if check {
			caption = b.part(w, "label", fluidui.LabelKind, label, 22)
		}
		// In design mode a click on a label selects the node instead.
		if caption != nil && !b.design {
			fluidui.Element{Widget: caption}.For(control.ID)
		}
		if help != "" {
			b.part(w, "help", fluidui.TextKind, help, 20)
		}
	}
	control.Disabled = w.Disabled
	control.Tooltip = w.Tooltip
	control.Flex.Height = fluidui.Px(skinSize(b.metrics().ControlHeight, 36))
	return control
}

// valueHead adds the row above a control that shows its label and its value.
func (b *widgetCompiler) valueHead(w *fluidui.Widget, labelled bool) *fluidui.Widget {
	head := b.part(w, "head", fluidui.FlexKind, "", 22)
	head.Flex.Direction = fluidui.Row
	head.Flex.AlignItems = fluidui.AlignCenter
	head.Flex.Justify = fluidui.JustifyEnd
	if labelled {
		head.Flex.Justify = fluidui.SpaceBetween
	}
	return head
}

// valueReadout shows a control's value, read as it paints so it follows the user
// and bindings. widest sizes it, so the row does not move as the value changes.
func (b *widgetCompiler) valueReadout(head *fluidui.Widget, control, widest string, format func(float64) string) {
	const size = 13.
	readout := b.part(head, "value", fluidui.CustomKind, widest, 22)
	readout.Size = size
	view := b.options.UI
	readout.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) {
		if view == nil {
			return
		}
		if live, ok := view.Lookup(control); ok {
			text := format(live.Value)
			width, _ := r.Measure(text, size, 400)
			r.Text(fluidui.Rect{X: bounds.X + bounds.W - width, Y: bounds.Y, W: width, H: bounds.H}, text, size, 400, r.Theme.MutedForeground, false)
		}
	}
}

// sliderFormat writes a value with as many decimals as the step has.
func sliderFormat(step float64) func(float64) string {
	decimals := 0
	if text := strconv.FormatFloat(step, 'f', -1, 64); strings.Contains(text, ".") {
		decimals = len(text) - strings.Index(text, ".") - 1
	}
	return func(value float64) string { return strconv.FormatFloat(value, 'f', decimals, 64) }
}

// IsPassword reports whether a node is an input that masks what is typed.
func IsPassword(n *Node) bool {
	return n.Type == "input" && fmt.Sprint(n.Props["inputType"]) == "password"
}

func (b *widgetCompiler) configureInput(n *Node, control *fluidui.Widget, p Props) {
	text := fluidui.InputProps{Value: p.str("value"), Placeholder: p.str("placeholder")}
	switch n.Type {
	case "button", "iconbutton":
		label := p.str("label")
		if n.Type == "iconbutton" {
			label = ""
		}
		b.adopt(control, fluidui.NewButton(label, fluidui.ButtonProps{Variant: variant(p.str("variant")), Icons: fluidui.IconSlots{Leading: renderIcon(p.str("icon"))}}).ID(control.ID))
		control.Flex.Height = fluidui.Px(controlSize(p.str("size"), b.metrics().ButtonHeight))
		if !p.flag("fullWidth") {
			control.Flex.AlignSelf = fluidui.AlignStart
		}
		if n.Type == "iconbutton" {
			control.Tooltip = p.str("title")
			control.Flex.Width = control.Flex.Height
		}
	case "input", "search":
		b.adopt(control, fluidui.NewInput(text).ID(control.ID))
	case "checkbox":
		b.adopt(control, fluidui.NewCheckbox(fluidui.CheckboxProps{Checked: p.flag("checked")}).ID(control.ID))
		size := skinSize(b.metrics().CheckboxSize, 16)
		control.Flex.Width, control.Flex.Height = fluidui.Px(size), fluidui.Px(size)
	case "switch":
		b.adopt(control, fluidui.NewSwitch(fluidui.SwitchProps{Checked: p.flag("checked")}).ID(control.ID))
		control.Flex.Width = fluidui.Px(skinSize(b.metrics().SwitchWidth, 32))
		control.Flex.Height = fluidui.Px(skinSize(b.metrics().SwitchHeight, 19))
	case "textarea":
		b.adopt(control, fluidui.NewTextarea(text).ID(control.ID))
		height := skinSize(b.metrics().TextareaHeight, 98)
		if rows := p.num("rows", 0); rows > 0 {
			height = max(64, rows*20+18)
		}
		control.Flex.Height = fluidui.Px(height)
	case "slider":
		lowest, highest, step := p.num("min", 0), p.num("max", 100), p.num("step", 1)
		if highest <= lowest {
			highest = lowest + 1
			b.issueOn(n, "max", "Slider maximum must exceed its minimum")
		}
		if step <= 0 {
			step = 1
			b.issueOn(n, "step", "Slider step must be positive")
		}
		b.adopt(control, fluidui.NewSlider(fluidui.SliderProps{Value: p.num("value", 50), Min: lowest, Max: highest, Step: step}).ID(control.ID))
		control.Flex.Height = fluidui.Px(skinSize(b.metrics().SliderHeight, 20))
		if p.flag("showValue") {
			format := sliderFormat(control.Step)
			widest := format(control.Max)
			if low := format(control.Min); len(low) > len(widest) {
				widest = low
			}
			for _, candidate := range b.widgets {
				if candidate.ID == WidgetID(n.ID)+"::head" {
					b.valueReadout(candidate, control.ID, widest, format)
				}
			}
		}
	case "date":
		date, err := time.Parse("2006-01-02", p.str("value"))
		if err != nil && p.str("value") != "" && p.str("mode") == "date" {
			b.issueOn(n, "value", fmt.Sprintf("%q is not a date; use YYYY-MM-DD", p.str("value")))
		}
		if p.str("mode") != "" && p.str("mode") != "date" {
			text.Placeholder = "HH:MM"
			b.adopt(control, fluidui.NewInput(text).ID(control.ID))
			break
		}
		// Picking the day the field holds again keeps it, so Enter on today confirms a
		// field that starts on today rather than emptying it, as a toggle would.
		// Backspace or Delete empties it. A required field is not a calendar that must
		// hold a day: it starts empty on a new record, and its form says it is
		// required when it is sent, as it does of any field.
		options := fluidui.DatePickerOptions{Calendar: fluidui.CalendarOptions{KeepOnReselect: true}}
		if !date.IsZero() {
			options.Calendar.Selected = []time.Time{date}
		}
		options.Calendar.MinDate, options.Calendar.MaxDate = b.dateProp(n, p, "min"), b.dateProp(n, p, "max")
		b.adopt(control, fluidui.NewDatePicker(fluidui.DatePickerProps{Options: options, Placeholder: text.Placeholder}).ID(control.ID))
		control.Text = text.Value
	}
	control.ReadOnly = p.flag("readonly")
	if p.flag("monospace") {
		control.FontFamily = fluidui.MonospaceFont
	}
	control.Password = IsPassword(n)
}

func (b *widgetCompiler) selectControl(n *Node, w *fluidui.Widget, p Props) {
	if label := p.str("label"); n.Type == "select" && label != "" {
		caption := b.part(w, "label", fluidui.LabelKind, label, 22)
		control := b.part(w, "control", fluidui.SelectKind, "", 36)
		control.Disabled, control.Tooltip = w.Disabled, w.Tooltip
		// In design mode a click on a label selects the node instead.
		if !b.design {
			fluidui.Element{Widget: caption}.For(control.ID)
		}
		// A select of a record's field, such as the customer a booking is for, shows
		// what a save refuses of it by it, as a field does: Customer is required.
		defer b.field(n, w, control, p)
		w = control
	}
	if n.Type == "dropdown" {
		b.adopt(w, fluidui.NewDropdownMenu(p.str("label"), fluidui.DropdownMenuProps{Options: selectOptions(n.Type, p.list("items")), Variant: variant(p.str("variant"))}).ID(w.ID))
		w.Flex.Height = fluidui.Px(controlSize(p.str("size"), b.metrics().ButtonHeight))
		w.Flex.AlignSelf = fluidui.AlignStart
		w.Icons.Leading = renderIcon(p.str("icon"))
		w.Icons.Trailing = lucide.ChevronDown
	} else {
		b.adopt(w, fluidui.NewSelect(fluidui.SelectProps{Value: p.str("value"), Placeholder: p.str("placeholder"), Options: selectOptions(n.Type, b.boundList(n, "items", p.list("options")))}).ID(w.ID))
		w.Flex.Height = fluidui.Px(skinSize(b.metrics().ControlHeight, 36))
	}
	w.Choice = p.str("value")
	w.Placeholder = p.str("placeholder")
	if w.Choice == "" {
		w.Choice = firstChoice(w)
	}
}

// boundList is what a node shows for a list property bound to one of BoundLists, or
// else what its file says.
func (b *widgetCompiler) boundList(n *Node, property string, list []string) []string {
	if bindings, _ := n.Bindings(); b.options.BoundLists[bindings[property].Source] != nil {
		return b.options.BoundLists[bindings[property].Source]
	}
	return list
}

func selectOptions(typeName string, list []string) []fluidui.SelectOption {
	options := make([]fluidui.SelectOption, 0, len(list))
	for i, item := range list {
		value, label := OptionParts(item)
		option := fluidui.SelectOption{Value: value, Label: label}
		if item == "-" && typeName == "dropdown" {
			option.Kind = fluidui.MenuSeparator
			option.Value = ""
		}
		if value == "" {
			option.Value = strconv.Itoa(i)
		}
		options = append(options, option)
	}
	return options
}

// firstChoice is what a select shows with no value: its placeholder if it has
// one, otherwise its first option.
func firstChoice(w *fluidui.Widget) string {
	if w.Placeholder == "" && len(w.Options) > 0 {
		return w.Options[0].Value
	}
	return ""
}

func (b *widgetCompiler) choiceGroup(n *Node, w *fluidui.Widget, p Props) {
	w.Flex.Direction = fluidui.Column
	// A caption sits above the options, which then need a parent of their own.
	// Their IDs stay beneath the node, so SetChoice finds them either way.
	host := w
	if n.Type == "radio-group" {
		// A screen reader hears the group as one, as fluidui.NewRadioGroup's is, and by
		// its caption: "Plan, radio group" before "Free, radio button".
		w.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityRadioGroup}
	}
	if label := p.str("label"); label != "" {
		caption := b.part(w, "caption", fluidui.LabelKind, label, 22)
		if w.Accessibility != nil {
			w.Accessibility.LabelledBy = []string{caption.ID}
		}
		host = b.part(w, "options", fluidui.FlexKind, "", 0)
		host.Flex.Height = fluidui.Length{}
		host.Flex.Direction = fluidui.Column
		host.Flex.Gap = w.Flex.Gap
	}
	if n.Type == "toggle-group" || p.str("direction") == "horizontal" {
		host.Flex.Direction = fluidui.Row
		host.Flex.Wrap = fluidui.Wrap
	}
	toggleHeight := map[string]float64{"sm": 28, "lg": 40}[p.str("size")]
	if toggleHeight == 0 {
		toggleHeight = 32
	}
	choices := p.list("options")
	if n.Type == "toggle-group" {
		choices = b.boundList(n, "items", choices) // the canvas shows the records it can pick
	}
	for i, item := range choices {
		value, label := OptionParts(item)
		kind := fluidui.RadioKind
		if n.Type == "toggle-group" {
			kind = fluidui.ToggleGroupKind
		}
		row := w
		if kind == fluidui.RadioKind {
			row = b.part(w, fmt.Sprintf("row%d", i), fluidui.FlexKind, "", 24)
			row.Parent = host.ID
			row.Flex.Direction = fluidui.Row
			row.Flex.Gap = 8
			row.Flex.AlignItems = fluidui.AlignCenter
		}
		choice := b.part(row, fmt.Sprintf("option%d", i), kind, label, toggleHeight)
		if kind != fluidui.RadioKind {
			choice.Parent = host.ID
		}
		choice.Group = w.ID
		choice.Choice = value
		choice.Checked = value == p.str("value") || (p.str("value") == "" && i == 0 && kind == fluidui.RadioKind)
		choice.Disabled = w.Disabled
		if kind == fluidui.RadioKind {
			choice.Flex.Height = fluidui.Px(16)
			choice.Flex.Width = fluidui.Px(16)
			caption := b.part(row, "label", fluidui.LabelKind, label, 22)
			if !b.design {
				fluidui.Element{Widget: caption}.For(choice.ID)
			}
		} else {
			choice.Variant = variant(p.str("variant"))
			choice.Multiple = p.flag("multiple")
			if choice.Multiple {
				choice.Checked = stringInList(value, strings.Split(p.str("value"), ","))
			}
		}
	}
}

func (b *widgetCompiler) breadcrumb(w *fluidui.Widget, p Props) {
	w.Flex.Direction = fluidui.Row
	w.Flex.AlignItems = fluidui.AlignCenter
	items := p.list("items")
	for i, label := range items {
		item := b.part(w, fmt.Sprintf("item%d", i), fluidui.BreadcrumbKind, label, 24)
		item.Choice = label
		item.Checked = i == len(items)-1
		if i < len(items)-1 {
			separator := "›"
			if p.str("separator") == "slash" {
				separator = "/"
			}
			b.part(w, fmt.Sprintf("separator%d", i), fluidui.TextKind, separator, 24)
		}
	}
}

func (b *widgetCompiler) pagination(w *fluidui.Widget, p Props) {
	w.Flex.Direction = fluidui.Row
	w.Flex.AlignItems = fluidui.AlignCenter
	w.Flex.Gap = 4
	pages := max(1, int(p.num("pages", 10)))
	current := max(1, min(pages, int(p.num("page", 1))))
	id := w.ID
	for slot, page := range pageWindow(pages, current) {
		item := b.part(w, fmt.Sprintf("page%d", slot), fluidui.PaginationKind, strconv.Itoa(page), 36)
		item.Flex.Width = fluidui.Px(36)
		item.Group = w.ID + "::pages"
		item.Choice = strconv.Itoa(page)
		item.Checked = page == current
		// The window moves with the selection, so every page can be reached.
		item.OnEvent = func(e fluidui.Event) {
			if picked, ok := e.Value.(string); ok && e.Type == fluidui.Change && b.options.UI != nil {
				if number, err := strconv.Atoi(picked); err == nil {
					showPage(b.options.UI, id, pages, number)
				}
			}
		}
	}
}

func (b *widgetCompiler) icon(_ *Node, w *fluidui.Widget, p Props) {
	ink := fluidui.IconOptions{}
	if value := p.str("color"); value != "" {
		if _, ok := parseColor(value, fluidui.Theme{}); ok {
			ink.Color = paintColor(value) // a theme token is read as the icon draws
		}
	}
	b.adopt(w, fluidui.NewIcon(renderIcon(p.str("name")), ink).ID(w.ID))
	size := p.num("size", 20)
	w.Flex.Width = fluidui.Px(size)
	w.Flex.Height = fluidui.Px(size)
	w.Flex.AlignSelf = fluidui.AlignStart
}

func (b *widgetCompiler) avatar(n *Node, w *fluidui.Widget, p Props) {
	look := fluidui.AvatarProps{Fallback: initials(p.str("name")), Fit: fluidui.ImageCover}
	if b.loadsLater(n) {
		look.Source = p.str("src")
	} else {
		look.Image = b.imageAsset(n, "src", p.str("src"))
	}
	b.adopt(w, fluidui.NewAvatar(look).ID(w.ID))
	w.Flex.Width = fluidui.Px(p.num("size", 40))
	w.Flex.Height = w.Flex.Width
	w.Flex.AlignSelf = fluidui.AlignStart
}

func (b *widgetCompiler) spinner(_ *Node, w *fluidui.Widget, p Props) {
	b.adopt(w, fluidui.NewSpinner().ID(w.ID))
	w.Flex.Width = fluidui.Px(p.num("size", 24))
	w.Flex.Height = w.Flex.Width
	w.Flex.AlignSelf = fluidui.AlignStart
}

func (b *widgetCompiler) spacer(_ *Node, w *fluidui.Widget, p Props) {
	w.Flex.Gap = 0
	if p.flag("grow") {
		w.Flex.Grow = 1
		w.Flex.NoShrink = false
		return
	}
	size := cssPixels(p.str("size"), 24)
	w.Flex.Width = fluidui.Px(size)
	w.Flex.Height = fluidui.Px(size)
}

func (b *widgetCompiler) progress(w *fluidui.Widget, p Props) {
	label, indeterminate := p.str("label"), p.flag("indeterminate")
	readout := p.flag("showValue") && !indeterminate
	control := w
	if label != "" || readout {
		head := b.valueHead(w, label != "")
		if label != "" {
			b.part(head, "label", fluidui.LabelKind, label, 22)
		}
		control = b.part(w, "control", fluidui.ProgressKind, "", 8)
		if readout {
			b.valueReadout(head, control.ID, "100%", func(value float64) string { return fmt.Sprintf("%.0f%%", value*100) })
		}
	}
	b.adopt(control, fluidui.NewProgress(p.num("value", 40)/max(1, p.num("max", 100))).ID(control.ID))
	control.Flex.Height = fluidui.Px(8)
	if indeterminate {
		control.Indeterminate = true
		view := b.options.UI
		control.PaintControl = func(r *fluidui.Renderer, live *fluidui.Widget, _ fluidui.ControlState) bool {
			phase := .5 // Reduced motion, and a design, hold the band still.
			if view != nil && !view.ReducedMotion && !b.design {
				phase = view.AnimationTime
			}
			r.IndeterminateProgress(live.Bounds, phase)
			return true
		}
	}
}

func (b *widgetCompiler) divider(n *Node, w *fluidui.Widget, p Props) {
	if p.str("orientation") == "vertical" {
		b.adopt(w, fluidui.NewSeparator().ID(w.ID))
		w.Flex.Width = fluidui.Px(1)
		w.Flex.Height = fluidui.Px(24)
		if p.str("label") != "" {
			b.issueOn(n, "label", "A vertical divider has no room for a label")
		}
		return
	}
	label := p.str("label")
	if label == "" {
		b.adopt(w, fluidui.NewSeparator().ID(w.ID))
		w.Flex.Height = fluidui.Px(1)
		return
	}
	const size = 12.
	w.Flex.Direction = fluidui.Row
	w.Flex.AlignItems = fluidui.AlignCenter
	line := func(suffix string) {
		part := b.part(w, suffix, fluidui.SeparatorKind, "", 1)
		part.Flex.Grow = 1
		part.Flex.Basis = fluidui.Px(0)
		part.Flex.NoShrink = false
	}
	line("before")
	text := b.part(w, "label", fluidui.CustomKind, label, fluidui.TextLineHeight(size))
	text.Size = size
	text.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) {
		r.Text(bounds, label, size, 400, r.Theme.MutedForeground, true)
	}
	line("after")
}

func (b *widgetCompiler) alert(w *fluidui.Widget, p Props) {
	control := w
	if p.flag("dismissible") {
		control = b.part(w, "alert", fluidui.AlertKind, "", 0)
		control.Flex.Height = fluidui.Length{}
		dismiss := b.part(w, "dismiss", fluidui.ButtonKind, "", 24)
		dismiss.Variant = fluidui.Ghost
		dismiss.Icons.Leading = lucide.X
		dismiss.Tooltip = "Dismiss"
		dismiss.Flex = &fluidui.FlexStyle{Position: fluidui.Absolute, Top: fluidui.Px(8), Right: fluidui.Px(8), Width: fluidui.Px(24), Height: fluidui.Px(24)}
		id := w.ID
		dismiss.OnEvent = func(event fluidui.Event) {
			if event.Type != fluidui.Click || b.options.UI == nil {
				return
			}
			if root, ok := b.options.UI.Lookup(id); ok {
				root.Hidden = true
			}
		}
	}
	b.adopt(control, fluidui.NewAlert(p.str("title"), fluidui.AlertProps{Description: p.str("message")}).ID(control.ID))
	control.Icons.Leading = lucide.Info
	switch p.str("variant") {
	case "danger":
		control.Variant = fluidui.Destructive
		control.Icons.Leading = lucide.CircleAlert
	case "success":
		control.Tone = fluidui.ToneSuccess
		control.Icons.Leading = lucide.CircleCheck
	case "warning":
		control.Tone = fluidui.ToneWarning
		control.Icons.Leading = lucide.TriangleAlert
	case "info":
		control.Tone = fluidui.ToneInfo
	}
	control.MeasureAlert()
}

func (b *widgetCompiler) image(n *Node, w *fluidui.Widget, p Props) {
	look := fluidui.ImageProps{Fit: fluidui.ImageFit(p.str("fit"))}
	if look.Fit == "" {
		look.Fit = fluidui.ImageCover
	}
	if p.flag("rounded") {
		look.Radius = 8
	}
	label := p.str("alt")
	if label == "" {
		label = "Image"
	}
	if b.loadsLater(n) {
		// The picture changes, so the image is the placeholder's size whatever it
		// shows, unless the style says otherwise: a new picture moves nothing.
		look.Source = p.str("src")
		b.adopt(w, fluidui.NewImage(look).ID(w.ID))
		w.Text = label
		w.Flex.Height = fluidui.Px(160)
		return
	}
	if look.Image = b.imageAsset(n, "src", p.str("src")); look.Image != nil {
		b.adopt(w, fluidui.NewImage(look).ID(w.ID))
		return
	}
	// The same placeholder as fluidui.Image's without its picture: the label only where it fits.
	b.adopt(w, fluidui.NewCustom(func(r *fluidui.Renderer, bounds fluidui.Rect) {
		r.Fill(bounds, min(8, bounds.W/2, bounds.H/2), r.Theme.Muted)
		icon := min(32, bounds.W*.5, bounds.H*.5)
		withLabel := bounds.H >= 80 && bounds.W >= 64
		top := bounds.Y + (bounds.H-icon)/2
		if withLabel {
			top = bounds.Y + (bounds.H-56)/2
		}
		_ = r.DrawIcon(fluidui.Rect{X: bounds.X + (bounds.W-icon)/2, Y: top, W: icon, H: icon}, lucide.Image, fluidui.IconOptions{Color: r.Theme.MutedForeground})
		if withLabel {
			r.Text(fluidui.Rect{X: bounds.X, Y: bounds.Y + bounds.H/2 + 12, W: bounds.W, H: 20}, label, 12, 400, r.Theme.MutedForeground, true)
		}
	}).ID(w.ID))
	w.Flex.Height = fluidui.Px(160)
}

// loadsLater reports a picture that changes as the application runs: one bound to a
// property, or in a row, which names a row's field. It is loaded off the UI thread by
// the UI's image loader, which a view sets to its own resolver, and the picture shown
// stays until the next has loaded. Anywhere else, as on the canvas, it loads now.
func (b *widgetCompiler) loadsLater(n *Node) bool {
	if b.design || b.options.SampleRows {
		return false
	}
	bindings, _ := n.Bindings()
	_, bound := bindings["src"]
	return bound || b.inRow
}

// imageAsset loads what property names, and reports on that property if it cannot.
func (b *widgetCompiler) imageAsset(n *Node, property, source string) *fluidui.Bitmap {
	if source == "" {
		return nil
	}
	if b.rowPictures[n] {
		if b.options.ResolveImage == nil {
			return nil
		}
		bitmap, _ := b.options.ResolveImage(source)
		return bitmap
	}
	if b.options.ResolveImage == nil {
		b.issueOn(n, property, "Image source requires a project asset resolver: "+source)
		return nil
	}
	bitmap, err := b.options.ResolveImage(source)
	if err != nil || bitmap == nil {
		b.issueOn(n, property, fmt.Sprintf("Image could not be loaded: %s (%v)", source, err))
		return nil
	}
	return bitmap
}

func (b *widgetCompiler) skeleton(w *fluidui.Widget, p Props) {
	if p.str("shape") != "text" {
		b.adopt(w, fluidui.NewSkeleton().ID(w.ID))
		size := 96.
		if p.str("shape") == "circle" {
			size = 40
			w.Flex.Width = fluidui.Px(size)
		}
		w.Flex.Height = fluidui.Px(cssPixels(p.str("size"), size))
		return
	}
	w.Flex.Gap = 8
	lines := max(1, min(12, int(p.num("lines", 3))))
	for i := 0; i < lines; i++ {
		line := b.part(w, fmt.Sprintf("line%d", i), fluidui.SkeletonKind, "", cssPixels(p.str("size"), 14))
		if i == lines-1 {
			line.Flex.Width = fluidui.Percent(65)
		}
	}
}

// applyDatabaseView filters, sorts, and limits a bound table snapshot using
// the existing Table/List data-source properties.
func applyDatabaseView(p Props, data DatabaseRows) DatabaseRows {
	if filter := strings.TrimSpace(p.str("filterBy")); filter != "" {
		_, index := data.ColumnIndex(filter)
		if index >= 0 {
			op, value := p.str("filterOp"), p.str("filterValue")
			filtered := make([][]string, 0, len(data.Rows))
			filteredIDs := make([]int64, 0, len(data.Rows))
			for rowIndex, row := range data.Rows {
				cell := data.Cell(row, index)
				match := false
				switch op {
				case "", "equals":
					match = strings.EqualFold(cell, value)
				case "notEquals":
					match = !strings.EqualFold(cell, value)
				case "contains":
					match = strings.Contains(strings.ToLower(cell), strings.ToLower(value))
				case "greater", "less", "atLeast", "atMost":
					left, right, _ := databaseCompareValues(cell, value)
					switch op {
					case "greater":
						match = left > right
					case "less":
						match = left < right
					case "atLeast":
						match = left >= right
					case "atMost":
						match = left <= right
					}
				case "empty":
					match = strings.TrimSpace(cell) == ""
				case "filled":
					match = strings.TrimSpace(cell) != ""
				}
				if match {
					filtered = append(filtered, row)
					if rowIndex < len(data.IDs) {
						filteredIDs = append(filteredIDs, data.IDs[rowIndex])
					}
				}
			}
			data.Rows = filtered
			if len(data.IDs) > 0 {
				data.IDs = filteredIDs
			}
		}
	}
	if sortBy := strings.TrimSpace(p.str("sortBy")); sortBy != "" {
		_, index := data.ColumnIndex(sortBy)
		if index >= 0 {
			indices := make([]int, len(data.Rows))
			for i := range indices {
				indices[i] = i
			}
			sort.SliceStable(indices, func(i, j int) bool {
				left, right, numeric := databaseCompareValues(data.Cell(data.Rows[indices[i]], index), data.Cell(data.Rows[indices[j]], index))
				if numeric && left == right {
					return false
				}
				if p.flag("sortDesc") {
					return left > right
				}
				return left < right
			})
			rows := make([][]string, len(indices))
			ids := make([]int64, 0, len(data.IDs))
			for i, index := range indices {
				rows[i] = data.Rows[index]
				if index < len(data.IDs) {
					ids = append(ids, data.IDs[index])
				}
			}
			data.Rows = rows
			if len(data.IDs) > 0 {
				data.IDs = ids
			}
		}
	}
	if limit := int(p.num("rowLimit", 0)); limit > 0 && len(data.Rows) > limit {
		data.Rows = data.Rows[:limit]
		if len(data.IDs) > limit {
			data.IDs = data.IDs[:limit]
		}
	}
	return data
}

func databaseCompareValues(left, right string) (float64, float64, bool) {
	leftNumber, leftErr := strconv.ParseFloat(strings.TrimSpace(left), 64)
	rightNumber, rightErr := strconv.ParseFloat(strings.TrimSpace(right), 64)
	if leftErr == nil && rightErr == nil {
		return leftNumber, rightNumber, true
	}
	return float64(strings.Compare(strings.ToLower(left), strings.ToLower(right))), 0, false
}

func (b *widgetCompiler) table(n *Node, w *fluidui.Widget, p Props) {
	w.Flex.Gap = 0
	w.Variant = fluidui.Outline
	if bindings, _ := n.Bindings(); bindings["rows"].Source != "" {
		b.boundTable(n, w, p, bindings["rows"].Source)
		return
	}
	columns := p.list("columns")
	rows := [][]string{columns}
	var rowIDs []int64
	if source := strings.TrimSpace(p.str("source")); source != "" {
		data, ok := b.options.DatabaseRows[source]
		if ok {
			data = applyDatabaseView(p, data)
			rowIDs = data.IDs
			headings := p.list("columns")
			if len(headings) == 0 {
				headings = data.Columns
			}
			columns = make([]string, len(headings))
			indexes := make([]int, len(headings))
			for i, heading := range headings {
				columns[i], indexes[i] = data.ColumnIndex(heading)
			}
			rows = [][]string{columns}
			for _, row := range data.Rows {
				cells := make([]string, len(indexes))
				for i, index := range indexes {
					cells[i] = data.Cell(row, index)
				}
				rows = append(rows, cells)
			}
		} else if b.design && b.options.DatabaseSchema != nil {
			if table, exists := b.options.DatabaseSchema.Table(source); exists {
				columns = make([]string, len(table.Columns))
				for i, column := range table.Columns {
					columns[i] = column.Name
				}
				placeholder := make([]string, len(columns))
				for i := range placeholder {
					placeholder[i] = "—"
				}
				rows = append(rows, placeholder)
			}
		}
	} else {
		if len(columns) == 0 {
			columns = []string{"Value"}
		}
		rows = [][]string{columns}
		if values, ok := p["rows"].([]any); ok {
			for _, value := range values {
				row := RenderList(value)
				rows = append(rows, row)
			}
		}
	}
	if len(columns) == 0 {
		columns = []string{"Value"}
	}
	rowHeight := 40.
	if p.flag("compact") {
		rowHeight = 32
	}
	lined := TableColumnsOf(b.options, n)
	for i, cells := range rows {
		row := b.part(w, fmt.Sprintf("row%d", i), fluidui.FlexKind, "", rowHeight)
		tableRowStyle(row, rowHeight < 40)
		if p.flag("striped") && i > 0 && i%2 == 0 {
			// Painted, not a surface, so it follows the theme when that changes.
			stripe := b.part(row, "stripe", fluidui.CustomKind, "", 0)
			stripe.Flex = &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(0), Right: fluidui.Px(0), Top: fluidui.Px(0), Bottom: fluidui.Px(0)}
			stripe.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) { r.Fill(bounds, 0, r.Theme.Secondary) }
		}
		for col := range columns {
			label := ""
			if col < len(cells) {
				label = cells[col]
			}
			cell := b.part(row, fmt.Sprintf("cell%d", col), fluidui.TextKind, label, 0)
			tableCellStyle(cell, i == 0)
			fluidui.Element{Widget: cell}.Column(lined, col) // table_rows.go
		}
		if i < len(rows)-1 {
			b.part(w, fmt.Sprintf("divider%d", i), fluidui.SeparatorKind, "", 1)
		}
		if i > 0 && (i-1 < len(rowIDs) || b.design) {
			id, table := int64(0), strings.TrimSpace(p.str("source"))
			if i-1 < len(rowIDs) {
				id = rowIDs[i-1]
			}
			if p.flag("rowEdit") {
				button := b.part(row, "edit", fluidui.ButtonKind, "Edit", 30)
				button.Variant = fluidui.Outline
				button.OnEvent = func(event fluidui.Event) {
					if event.Type == fluidui.Click {
						b.editDatabaseRow(table, id)
					}
				}
			}
			if p.flag("rowDelete") {
				button := b.part(row, "delete", fluidui.ButtonKind, "Delete", 30)
				button.Variant = fluidui.Destructive
				button.OnEvent = func(event fluidui.Event) {
					if event.Type == fluidui.Click && b.options.DatabaseActions != nil && b.options.DatabaseActions.ConfirmDelete != nil {
						b.options.DatabaseActions.ConfirmDelete(table, id)
					}
				}
			}
		}
	}
	if text := p.str("emptyText"); len(rows) == 1 && text != "" {
		b.part(w, "divider-empty", fluidui.SeparatorKind, "", 1)
		empty := b.part(w, "empty", fluidui.TextKind, text, rowHeight)
		empty.Flex.Margin = fluidui.Edges{Left: 12}
	}
}

func (b *widgetCompiler) databaseForm(n *Node, w *fluidui.Widget, p Props) {
	tableKey := strings.TrimSpace(p.str("source"))
	var table *DatabaseTable
	if b.options.DatabaseSchema != nil {
		table, _ = b.options.DatabaseSchema.Table(tableKey)
	}
	if table == nil {
		b.issueOn(n, "source", "Database form requires a declared table in its source property")
		b.part(w, "source-error", fluidui.AlertKind, "Choose a database table", 48)
		return
	}
	w.Flex.Gap = cssPixels(p.str("gap"), 12)
	state := &databaseFormState{table: tableKey, fields: make(map[string]*fluidui.Widget), titleText: strings.TrimSpace(p.str("title"))}
	if state.titleText != "" {
		state.title = b.part(w, "title", fluidui.TextKind, state.titleText, 28)
		state.title.Weight = 600
	}
	if len(b.databaseForms.forms[tableKey]) == 0 {
		b.databaseForms.forms[tableKey] = append(b.databaseForms.forms[tableKey], state)
	}
	for _, column := range table.Columns {
		label := column.Name
		if column.Required {
			label += " *"
		}
		labelWidget := b.part(w, "label:"+column.Name, fluidui.TextKind, label, 20)
		labelWidget.Weight = 500
		field := b.part(w, "field:"+column.Name, fluidui.InputKind, "", 36)
		field.Placeholder = column.Name
		field.Tooltip = column.Name + " · " + NormalizeDatabaseType(column.Type)
		if column.Unique {
			field.Tooltip += " · unique"
		}
		switch NormalizeDatabaseType(column.Type) {
		case "boolean":
			field.Kind = fluidui.SelectKind
			field.Placeholder = "Choose yes or no"
			field.Options = []fluidui.SelectOption{{Value: "true", Label: "Yes"}, {Value: "false", Label: "No"}}
		case "integer":
			field.Placeholder = "Whole number"
		case "real":
			field.Placeholder = "Number"
		case "date":
			field.Placeholder = "YYYY-MM-DD"
		case "datetime":
			field.Placeholder = "YYYY-MM-DD HH:MM:SS or RFC3339"
		case "json", "blob":
			field.Kind = fluidui.TextareaKind
			field.Flex.Height = fluidui.Px(72)
		}
		state.fields[column.Name] = field
	}
	state.status = b.part(w, "status", fluidui.TextKind, "", 24)
	state.create = b.part(w, "create", fluidui.ButtonKind, FirstNonEmpty(p.str("submitLabel"), "Create"), 40)
	state.create.Variant = fluidui.Default
	state.update = b.part(w, "update", fluidui.ButtonKind, "Save changes", 40)
	state.update.Variant, state.update.Hidden = fluidui.Default, true
	state.cancel = b.part(w, "cancel", fluidui.ButtonKind, "Cancel edit", 36)
	state.cancel.Variant, state.cancel.Hidden = fluidui.Ghost, true
	state.create.OnEvent = func(event fluidui.Event) {
		if event.Type == fluidui.Click {
			b.submitDatabaseForm(state, "create")
		}
	}
	state.update.OnEvent = func(event fluidui.Event) {
		if event.Type == fluidui.Click {
			b.submitDatabaseForm(state, "update")
		}
	}
	state.cancel.OnEvent = func(event fluidui.Event) {
		if event.Type == fluidui.Click {
			b.clearDatabaseForm(state)
		}
	}
}

func (b *widgetCompiler) submitDatabaseForm(state *databaseFormState, action string) {
	if b.options.DatabaseActions == nil || b.options.DatabaseActions.Perform == nil {
		state.status.Text = "Database actions are unavailable in this preview"
		return
	}
	values := make(map[string]string, len(state.fields))
	for name, field := range state.fields {
		if field.Kind == fluidui.SelectKind {
			values[name] = field.Choice
		} else {
			values[name] = field.Text
		}
	}
	if err := b.options.DatabaseActions.Perform(state.table, action, state.id, values); err != nil {
		state.status.Text = err.Error()
		return
	}
	b.clearDatabaseForm(state)
	if b.options.DatabaseActions != nil && b.options.DatabaseActions.Refresh != nil {
		b.options.DatabaseActions.Refresh()
	}
}

func (b *widgetCompiler) editDatabaseRow(table string, id int64) {
	if b.options.DatabaseActions == nil || b.options.DatabaseActions.Read == nil {
		return
	}
	var state *databaseFormState
	for _, candidate := range b.databaseForms.forms[table] {
		state = candidate
		break
	}
	if state == nil {
		return
	}
	values, err := b.options.DatabaseActions.Read(table, id)
	if err != nil {
		state.status.Text = err.Error()
		return
	}
	state.id = id
	if state.title != nil {
		state.title.Text = "Edit record"
	}
	state.status.Text = "Editing record"
	state.create.Hidden, state.update.Hidden, state.cancel.Hidden = true, false, false
	for name, field := range state.fields {
		value := values[name]
		if value == nil {
			field.Text, field.Choice = "", ""
			continue
		}
		text := fmt.Sprint(value)
		switch typed := value.(type) {
		case bool:
			text = strconv.FormatBool(typed)
		case []byte:
			text = string(typed)
		}
		if field.Kind == fluidui.SelectKind {
			if text == "1" {
				text = "true"
			}
			if text == "0" {
				text = "false"
			}
		}
		field.Text, field.Choice = text, text
	}
}

func (b *widgetCompiler) clearDatabaseForm(state *databaseFormState) {
	state.id = 0
	if state.title != nil {
		state.title.Text = state.titleText
	}
	state.status.Text = ""
	state.create.Hidden, state.update.Hidden, state.cancel.Hidden = false, true, true
	for _, field := range state.fields {
		field.Text, field.Choice, field.Invalid = "", "", false
	}
}

func (b *widgetCompiler) clock(_ *Node, w *fluidui.Widget, p Props) {
	format := "15:04"
	if p.str("format") == "12h" {
		format = "3:04"
	}
	if p.flag("showSeconds") {
		format += ":05"
	}
	if p.str("format") == "12h" {
		format += " PM"
	}
	if p.flag("showDate") {
		format = "Mon 2 Jan · " + format
	}
	b.adopt(w, fluidui.NewCustom(func(r *fluidui.Renderer, bounds fluidui.Rect) {
		r.Text(bounds, time.Now().Format(format), textSize(p.str("size")), 400, r.Theme.Foreground, false)
	}).ID(w.ID))
	w.Flex.Height = fluidui.Px(fluidui.TextLineHeight(textSize(p.str("size"))))
	// Sized for its widest reading, so the time never shifts or clips its row.
	w.Size = textSize(p.str("size"))
	w.Text = time.Date(2000, 12, 30, 20, 58, 58, 0, time.UTC).Format(format)
}

func (b *widgetCompiler) systemInfo(_ *Node, w *fluidui.Widget, p Props) {
	platform := b.options.TargetPlatform
	if platform == "" {
		platform = runtime.GOOS
	}
	if platform == "darwin" {
		platform = "macos"
	}
	values := map[string]string{"os": platform, "arch": runtime.GOARCH, "version": runtime.Version(), "theme": "System", "debug": "Preview"}
	maps.Copy(values, b.options.SystemInfo)
	if p.str("layout") == "inline" {
		w.Flex.Direction = fluidui.Row
		w.Flex.Wrap = fluidui.Wrap
		w.Flex.Gap = 16
	}
	for i, field := range p.list("fields") {
		row := b.part(w, fmt.Sprintf("field%d", i), fluidui.TextKind, field+" · "+values[field], 24)
		if field == "theme" && !b.design {
			row.Kind = fluidui.CustomKind
			row.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) {
				name := "Light"
				if r.Theme.Dark {
					name = "Dark"
				}
				r.Text(bounds, field+" · "+name, 14, 400, r.Theme.Foreground, false)
			}
		}
	}
}

// logBox is a read-only fluidui.NewTextarea.
func (b *widgetCompiler) logBox(n *Node, w *fluidui.Widget, p Props) {
	empty := p.str("placeholder")
	if n.Type == "event-log" {
		empty = p.str("emptyText")
	}
	b.adopt(w, fluidui.NewTextarea(fluidui.TextareaProps{Placeholder: empty}).ID(w.ID))
	w.ReadOnly = true
	w.Flex.Height = fluidui.Px(p.num("minHeight", 80))
	if p.flag("monospace") {
		w.FontFamily = fluidui.MonospaceFont
	}
}

func (b *widgetCompiler) dropzone(_ *Node, w *fluidui.Widget, p Props) {
	b.adopt(w, fluidui.NewEmpty(p.str("label"), fluidui.EmptyProps{Description: p.str("hint")}).ID(w.ID))
	w.Icons.Leading = renderIcon(p.str("icon"))
	w.Flex.Height = fluidui.Px(160)
}

func (b *widgetCompiler) windowControls(_ *Node, w *fluidui.Widget, p Props) {
	w.Flex.Direction = fluidui.Row
	w.Flex.Gap = 6
	w.Flex.AlignItems = fluidui.AlignCenter
	for _, control := range []struct {
		flag, name string
		glyph      lucide.Icon
	}{{"showMinimise", "Minimise", lucide.Minus}, {"showMaximise", "Maximise", lucide.Maximize}, {"showClose", "Close", lucide.X}} {
		if !p.flag(control.flag) {
			continue
		}
		button := b.part(w, control.flag, fluidui.ButtonKind, "", 24)
		b.adopt(button, fluidui.NewButton("", fluidui.ButtonProps{Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: control.glyph}}).ID(button.ID))
		button.Flex.Width = fluidui.Px(24)
		button.Tooltip = control.name
	}
}

func (b *widgetCompiler) themeToggle(w *fluidui.Widget, p Props) {
	dark := b.theme().Dark
	// What the view shows: the running view marks System once it knows it follows it.
	choice := "light"
	if dark {
		choice = "dark"
	}
	w.Tooltip = "Appearance"
	switch p.str("variant") {
	case "switch":
		w.Kind = fluidui.SwitchKind
		w.Checked = dark
		w.Flex.Width = fluidui.Px(skinSize(b.metrics().SwitchWidth, 32))
		w.Flex.Height = fluidui.Px(skinSize(b.metrics().SwitchHeight, 19))
	case "segmented":
		w.Flex.Direction = fluidui.Row
		w.Flex.Gap = 2
		w.Flex.AlignSelf = fluidui.AlignStart
		for _, side := range []struct {
			name  string
			glyph lucide.Icon
		}{{"light", lucide.Sun}, {"dark", lucide.Moon}, {"system", lucide.Monitor}} {
			part := b.part(w, side.name, fluidui.ToggleGroupKind, "", 32)
			part.Flex.Width = fluidui.Px(36)
			part.Group = w.ID + "::group"
			part.Choice = side.name
			part.Checked = side.name == choice
			part.Icons.Leading = side.glyph
			part.Tooltip = strings.ToUpper(side.name[:1]) + side.name[1:]
		}
	default:
		// A menu, as an icon has room to say only one of three.
		w.Kind = fluidui.DropdownKind
		w.Options = themeMenu(choice)
		SetThemeIcon(w, choice)
		w.Variant = fluidui.Outline
		w.Flex.Width = fluidui.Px(36)
		w.Flex.Height = fluidui.Px(36)
	}
}

type Props map[string]any

func (p Props) str(key string) string {
	if p[key] == nil {
		return ""
	}
	return fmt.Sprint(p[key])
}
func (p Props) num(key string, fallback float64) float64 {
	n, err := strconv.ParseFloat(p.str(key), 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return fallback
	}
	return n
}
func (p Props) flag(key string) bool     { value, ok := p[key].(bool); return ok && value }
func (p Props) list(key string) []string { return RenderList(p[key]) }
func RenderList(v any) []string {
	switch value := v.(type) {
	case []string:
		return value
	case []any:
		out := make([]string, len(value))
		for i, item := range value {
			out[i] = fmt.Sprint(item)
		}
		return out
	case string:
		if value != "" {
			return strings.Split(value, "\n")
		}
	}
	return nil
}
func OptionParts(item string) (string, string) {
	parts := strings.SplitN(item, "|", 2)
	if len(parts) == 1 {
		return item, item
	}
	return parts[0], parts[1]
}
func stringInList(value string, list []string) bool {
	for _, item := range list {
		if strings.TrimSpace(item) == value {
			return true
		}
	}
	return false
}
func initials(name string) string {
	var out []rune
	for _, part := range strings.Fields(name) {
		out = append(out, []rune(part)[0])
		if len(out) == 2 {
			break
		}
	}
	return strings.ToUpper(string(out))
}
func variant(value string) fluidui.Variant {
	switch value {
	case "secondary":
		return fluidui.Secondary
	case "outline":
		return fluidui.Outline
	case "ghost":
		return fluidui.Ghost
	case "danger", "destructive":
		return fluidui.Destructive
	case "link":
		return fluidui.Link
	}
	return fluidui.Default
}
func controlSize(value string, standard float64) float64 {
	switch value {
	case "sm":
		return 32
	case "lg":
		return 44
	}
	return skinSize(standard, 36)
}
func textSize(value string) float64 {
	switch value {
	case "xs":
		return 12
	case "sm":
		return 13
	case "lg":
		return 18
	case "xl":
		return 28
	}
	return 14
}
func fontWeight(value string) int {
	switch value {
	case "medium":
		return 500
	case "semibold":
		return 600
	case "bold":
		return 700
	}
	n, err := strconv.Atoi(value)
	if err == nil && n >= 100 && n <= 900 {
		return n
	}
	return 400
}
func renderIcon(name string) lucide.Icon {
	aliases := map[string]string{"home": "house", "edit": "pencil", "rows": "rows-3", "columns": "columns-3", "grid": "grid-2x2", "refresh": "refresh-cw", "toggle": "toggle-left", "sliders": "sliders-horizontal", "loader": "loader-circle", "volume": "volume-2", "stop": "square", "trash-2": "trash", "layout": "panels-top-left"}
	if alias := aliases[name]; alias != "" {
		name = alias
	}
	glyph, ok := lucide.Lookup(name)
	if !ok {
		glyph, _ = lucide.Lookup(lucideRenamed[name]) // icons_renamed.go
	}
	return glyph
}
