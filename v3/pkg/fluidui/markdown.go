package fluidui

import (
	"context"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/internal/fluidui/syntax"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/segmenter"
)

// MarkdownViewOptions configures a read-only Markdown document. The viewer
// scrolls vertically, wraps text to its viewport and paints text and shapes with the same
// GPU drawing as the rest of the component library.
type MarkdownViewOptions struct {
	ID, Parent string
	Text       string
	Bounds     Rect
	Flex       *FlexStyle
	// AutoHeight lays the document out at its natural height for the width it
	// is given, with no scroll area of its own, so that it sits in a
	// MessageScroller or a FlexColumn like a paragraph: a chat reply, say. It
	// measures again when its width or its text changes. Whatever holds it does
	// the scrolling, and a Height or MaxHeight in Flex is ignored. Selection,
	// links, tables and code blocks work as usual.
	AutoHeight bool
	// Images configures inline image sources and their display limits.
	Images MarkdownImageOptions
	// Padding is the space around the document. Nil keeps 16 on every side.
	// A transcript sets it smaller so a reply lines up with the rows around it.
	Padding *Edges
	// OnLink receives a sanitised destination after a click, Enter or Space.
	// The viewer never launches a browser itself. Links with active content
	// schemes (javascript:, data:, vbscript:, file:) are not activated.
	OnLink func(url string)
}

// MarkdownView is a retained native document. SetText reparses the source and
// returns the viewport to the top, like TextView.
type MarkdownView struct {
	ui       *UI
	id       string
	root     *Widget
	content  *Widget
	text     string
	document markdownDocument
	dirty    bool
	layout   *markdownLayout
	previous *markdownLayout // the layout of the width measured before layout's
	onLink   func(string)

	linkWidgets []*Widget
	linkIDs     []string
	pressedLink int
	hoverLink   int

	// Each table gets one focusable, visually inert navigation target. Arrow
	// keys move a selected cell and the accessibility label announces it.
	tableWidgets []*Widget
	tableIDs     []string
	tableStates  []markdownTableState

	images       *markdownImageCache
	imageVersion uint64
	imageOptions MarkdownImageOptions
	// Selection uses rune offsets into layout.text, the flattened plain text
	// of every selectable visual line in document order.
	selAnchor, selCaret  int
	selGoalX             float64
	selHasGoal           bool
	selPressed           bool
	selDragging          bool
	selUnit              textUnitDrag // a double- or triple-click, while it is held
	selPressX, selPressY float64

	accessibilityLabel string
	// autoHeight means the root is a plain column at the document's height,
	// not a scroll area.
	autoHeight bool
	padding    Edges
}

type markdownTableState struct {
	row, col int
	label    string
}

// AddMarkdownView mounts a native Markdown document inside a normal scroll
// area. Text is laid out with the UI's measurer, or a deterministic fallback
// when a headless caller has not supplied one.
func (ui *UI) AddMarkdownView(options MarkdownViewOptions) (*MarkdownView, error) {
	return addMounted[*MarkdownView](ui, idNewMarkdownView(options.ID, options))
}

// NewMarkdownView is a Markdown document inside a normal scroll area, or, with
// Options.AutoHeight, a column as tall as the document. Options.ID is replaced
// by id. Use Into to reach its *MarkdownView.
func NewMarkdownView(options MarkdownViewOptions) Element {
	return idNewMarkdownView(placeholderID(), options)
}

// idNewMarkdownView is NewMarkdownView with the ID it is given.
func idNewMarkdownView(id string, options MarkdownViewOptions) Element {
	if id == "" {
		return failedElement(id, fmt.Errorf("markdown view requires an ID"))
	}
	imageOptions, err := options.Images.normalized()
	if err != nil {
		return failedElement(id, err)
	}
	v := &MarkdownView{
		ui: unmounted, id: id, text: options.Text, onLink: options.OnLink, dirty: true,
		pressedLink: -1, hoverLink: -1, imageOptions: imageOptions,
		images: newMarkdownImageCache(imageOptions), padding: AllEdges(16),
	}
	if options.Padding != nil {
		v.padding = *options.Padding
	}
	v.document = parseMarkdown(options.Text)
	v.resetTableStates()
	v.updateAccessibilityLabel()
	content := v.contentElement()
	// Tables are inserted before links so link overlays stay on top for pointer
	// activation while table widgets provide the keyboard navigation target.
	for i := range v.document.tables {
		content.Children = append(content.Children, Element{Widget: v.newTableWidget(i)})
	}
	for i := range v.document.links {
		content.Children = append(content.Children, Element{Widget: v.newLinkWidget(i)})
	}
	var root Element
	if options.AutoHeight {
		root = idNewFlex(id, FlexStyle{Direction: Column, Width: Percent(100), NoShrink: true}, content)
		v.autoHeight = true
	} else {
		root = idScrollArea(id, content)
	}
	v.root, v.content = root.Widget, content.Widget
	v.root.Parent = options.Parent
	if options.Bounds != (Rect{}) {
		v.root.Bounds = options.Bounds
	}
	if options.Flex != nil {
		style := *options.Flex
		if options.AutoHeight {
			// The document decides the height, and its column holds one child.
			style.Direction, style.Height, style.MaxHeight = Column, Length{}, Length{}
		}
		root = root.WithFlex(style)
		v.root = root.Widget
	}
	return mounted(root, v, func(ui *UI) { v.ui = ui }, func(*UI) error {
		for i := 0; i < len(v.document.tables); i++ {
			w := content.Children[i].Widget
			v.tableWidgets = append(v.tableWidgets, w)
			v.tableIDs = append(v.tableIDs, w.ID)
		}
		for i := range v.document.links {
			w := content.Children[len(v.document.tables)+i].Widget
			v.linkWidgets = append(v.linkWidgets, w)
			v.linkIDs = append(v.linkIDs, w.ID)
		}
		return nil
	})
}

func (v *MarkdownView) Root() *Widget { return v.root }
func (v *MarkdownView) Text() string  { return v.text }

// MarkdownImage reports one image laid out by a MarkdownView. Bounds are in
// content coordinates, before scrolling. Bitmap is nil while loading and after
// a rejected or failed source; Err explains a failure. Applications may poll
// after UI.Update reports a change.
type MarkdownImage struct {
	Source, Alt string
	Bounds      Rect
	Bitmap      *Bitmap
	Err         error
}

// Images returns the images in the current layout. Call Layout after
// WaitForImages to observe completed loads and their final bounds.
func (v *MarkdownView) Images() []MarkdownImage {
	if v.layout == nil {
		return nil
	}
	images := make([]MarkdownImage, len(v.layout.images))
	for i, image := range v.layout.images {
		images[i] = MarkdownImage{
			Source: image.source, Alt: image.alt, Bounds: image.rect,
			Bitmap: image.bitmap, Err: image.err,
		}
	}
	return images
}

// WaitForImages blocks until every pending image load finishes or ctx ends.
// Call it from an application goroutine; image decoding never runs on the UI
// goroutine, so the view can keep painting its placeholders meanwhile.
func (v *MarkdownView) WaitForImages(ctx context.Context) error {
	return v.images.wait(ctx)
}

func (v *MarkdownView) imagesPending(*UI, *Widget) bool {
	if v.images == nil {
		return false
	}
	v.images.mu.Lock()
	defer v.images.mu.Unlock()
	return v.images.pending > 0 || v.images.version != v.imageVersion
}

// stepImages notices background decode completions and requests a relayout.
func (v *MarkdownView) stepImages(*UI, *Widget) bool {
	if v.images == nil {
		return false
	}
	version := v.images.currentVersion()
	if version == v.imageVersion {
		return false
	}
	v.imageVersion = version
	v.dirty = true
	return true
}

// SetText replaces the source and returns the viewer to the top. An AutoHeight
// view takes the new document's height at the next layout.
func (v *MarkdownView) SetText(text string) error {
	if v.ui.byID[v.root.ID] != v.root {
		return fmt.Errorf("markdown view is no longer registered")
	}
	for _, id := range v.tableIDs {
		_ = v.ui.Remove(id)
	}
	for _, id := range v.linkIDs {
		_ = v.ui.Remove(id)
	}
	v.tableWidgets, v.tableIDs = nil, nil
	v.linkWidgets, v.linkIDs = nil, nil
	v.text = text
	v.document = parseMarkdown(text)
	v.resetTableStates()
	v.dirty, v.layout = true, nil
	v.pressedLink, v.hoverLink = -1, -1
	v.resetSelection()
	v.updateAccessibilityLabel()
	for i := range v.document.tables {
		w := v.newTableWidget(i)
		w.Parent = v.content.ID
		if err := v.ui.Add(w); err != nil {
			return err
		}
		v.tableWidgets = append(v.tableWidgets, w)
		v.tableIDs = append(v.tableIDs, w.ID)
	}
	for i := range v.document.links {
		w := v.newLinkWidget(i)
		w.Parent = v.content.ID
		if err := v.ui.Add(w); err != nil {
			return err
		}
		v.linkWidgets = append(v.linkWidgets, w)
		v.linkIDs = append(v.linkIDs, w.ID)
	}
	if v.autoHeight {
		return nil
	}
	return v.ui.ScrollTo(v.root.ID, 0, 0)
}

func (v *MarkdownView) updateAccessibilityLabel() {
	v.accessibilityLabel = v.document.plainText()
	if v.content != nil {
		v.content.Accessibility.Label = &v.accessibilityLabel
	}
}

func (v *MarkdownView) contentElement() Element {
	label := v.accessibilityLabel
	w := &Widget{
		ID: v.id + "::content", Kind: FlexKind,
		Flex: &FlexStyle{Width: Percent(100), NoShrink: true},
		Accessibility: &AccessibilityOptions{
			Role: AccessibilityText, Label: &label,
		},
	}
	w.component = &componentHooks{measure: v.measure, paint: v.paint, pointer: v.componentPointer, step: v.stepImages, stepPending: v.imagesPending, key: v.key}
	w.OnPointer = v.pointer
	w.EditCommands = v.editCommands
	return Element{Widget: w}
}

func (v *MarkdownView) resetTableStates() {
	v.tableStates = make([]markdownTableState, len(v.document.tables))
	for i := range v.tableStates {
		v.tableStates[i].label = v.describeTableCell(i)
	}
}

func (v *MarkdownView) newTableWidget(index int) *Widget {
	label := &v.tableStates[index].label
	w := &Widget{
		ID: v.id + "::table:" + strconv.Itoa(index), Kind: ButtonKind,
		Hidden: true,
		Flex:   &FlexStyle{Position: Absolute, NoShrink: true},
		Accessibility: &AccessibilityOptions{
			Role: AccessibilityTable, Label: label,
			Description: "Read-only table. Use the arrow keys to move between cells.",
			Children:    &markdownTableAccessibility{v, index},
		},
		PaintControl: func(*Renderer, *Widget, ControlState) bool { return true },
	}
	w.OnKey = func(key Key, modifiers Modifiers) bool { return v.tableKey(index, key, modifiers) }
	w.OnPointer = func(event PointerEvent) bool {
		if event.Phase == PointerPress {
			v.selectTableAt(index, event.X, event.Y)
		}
		return false
	}
	return w
}

func (v *MarkdownView) tableKey(index int, key Key, _ Modifiers) bool {
	if index < 0 || index >= len(v.document.tables) {
		return false
	}
	table := v.document.tables[index].table
	if table == nil || len(table.header) == 0 {
		return false
	}
	rows, columns := len(table.rows)+1, len(table.header)
	state := &v.tableStates[index]
	row, column := state.row, state.col
	switch key {
	case KeyLeft:
		column = max(0, column-1)
	case KeyRight:
		column = min(columns-1, column+1)
	case KeyUp:
		row = max(0, row-1)
	case KeyDown:
		row = min(rows-1, row+1)
	case KeyHome:
		column = 0
	case KeyEnd:
		column = columns - 1
	case KeyPageUp:
		row = 0
	case KeyPageDown:
		row = rows - 1
	case KeyEnter, KeySpace:
		// Keep button activation from emitting a click for a read-only table.
		return true
	default:
		return false
	}
	if row == state.row && column == state.col {
		return true
	}
	state.row, state.col = row, column
	state.label = v.describeTableCell(index)
	return true
}

func (v *MarkdownView) describeTableCell(index int) string {
	if index < 0 || index >= len(v.document.tables) {
		return ""
	}
	table := v.document.tables[index].table
	if table == nil || len(table.header) == 0 {
		return ""
	}
	state := v.tableStates[index]
	rows, columns := len(table.rows)+1, len(table.header)
	row := min(max(state.row, 0), rows-1)
	column := min(max(state.col, 0), columns-1)
	kind, text := "cell", ""
	if row == 0 {
		kind = "column header"
		text = markdownTableCellText(table.header[column])
	} else if row-1 < len(table.rows) && column < len(table.rows[row-1]) {
		text = markdownTableCellText(table.rows[row-1][column])
	}
	if text == "" {
		text = "empty"
	}
	return fmt.Sprintf("Table %d, row %d of %d, column %d of %d, %s: %s", index+1, row+1, rows, column+1, columns, kind, text)
}

func markdownTableCellText(cell markdownTableCell) string {
	var text strings.Builder
	for _, span := range cell.spans {
		text.WriteString(span.text)
	}
	return strings.Join(strings.Fields(text.String()), " ")
}

func (v *MarkdownView) selectTableAt(index int, x, y float64) {
	if index < 0 || index >= len(v.tableStates) || v.layout == nil || index >= len(v.layout.tables) {
		return
	}
	table := v.layout.tables[index]
	x += table.x
	y += table.y
	for row := range table.rowY {
		if y < table.rowY[row] || y >= table.rowY[row]+table.rowH[row] {
			continue
		}
		for column := range table.columnX {
			if x >= table.columnX[column] && x < table.columnX[column]+table.columnW[column] {
				v.tableStates[index].row = row
				v.tableStates[index].col = column
				v.tableStates[index].label = v.describeTableCell(index)
				return
			}
		}
	}
}

func (v *MarkdownView) newLinkWidget(index int) *Widget {
	label := v.document.links[index].label
	w := &Widget{
		ID: v.id + "::link:" + strconv.Itoa(index), Kind: ButtonKind, Text: label,
		Hidden: true,
		Flex:   &FlexStyle{Position: Absolute, NoShrink: true},
		Accessibility: &AccessibilityOptions{
			Role: AccessibilityLink, Label: &label,
		},
		PaintControl: func(*Renderer, *Widget, ControlState) bool { return true },
	}
	w.OnEvent = func(event Event) {
		if event.Type == Click {
			v.activate(index)
		}
	}
	return w
}

func (v *MarkdownView) activate(index int) {
	if index < 0 || index >= len(v.document.links) || v.onLink == nil {
		return
	}
	v.onLink(v.document.links[index].url)
}

func (v *MarkdownView) measure(ui *UI, _ *Widget, width, _ float64) (float64, float64) {
	if !finite(width) || width <= 0 {
		width = 640
	}
	context := v.measureContext(ui)
	fits := func(l *markdownLayout) bool {
		return l != nil && math.Abs(l.width-width) <= .5 && l.context == context
	}
	if v.dirty {
		v.layout, v.previous = nil, nil
	}
	if !fits(v.layout) {
		// A MaxWidth makes each pass measure at the full and at the limited
		// width. Keeping both layouts saves building them again every time.
		if fits(v.previous) {
			v.layout, v.previous = v.previous, v.layout
		} else {
			v.layout, v.previous = v.buildLayout(ui, width), v.layout
		}
		v.dirty = false
		v.clampSelection()
	}
	v.applyLinkLayout()
	return width, max(1, v.layout.height)
}

func (v *MarkdownView) applyLinkLayout() {
	for i, w := range v.linkWidgets {
		if w.Flex == nil {
			w.Flex = &FlexStyle{Position: Absolute, NoShrink: true}
		}
		var rect Rect
		if v.layout != nil && i < len(v.layout.links) && len(v.layout.links[i].rects) > 0 {
			rect = v.layout.links[i].rects[0]
		}
		if rect.W <= 0 || rect.H <= 0 {
			w.Hidden = true
			continue
		}
		w.Hidden = false
		w.Flex.Left, w.Flex.Top = Px(rect.X), Px(rect.Y)
		w.Flex.Width, w.Flex.Height = Px(rect.W), Px(rect.H)
	}
	for i, w := range v.tableWidgets {
		if w.Flex == nil {
			w.Flex = &FlexStyle{Position: Absolute, NoShrink: true}
		}
		var rect Rect
		if v.layout != nil && i < len(v.layout.tables) {
			table := v.layout.tables[i]
			rect = Rect{table.x, table.y, table.w, table.h}
		}
		if rect.W <= 0 || rect.H <= 0 {
			w.Hidden = true
			continue
		}
		w.Hidden = false
		w.Flex.Left, w.Flex.Top = Px(rect.X), Px(rect.Y)
		w.Flex.Width, w.Flex.Height = Px(rect.W), Px(rect.H)
	}
}

func (v *MarkdownView) componentPointer(ui *UI, w *Widget, phase pointerPhase, x, y float64) bool {
	localX, localY := ui.inputPoint(w, x, y)
	bounds := ui.worldBounds(w)
	lx, ly := localX-bounds.X, localY-bounds.Y
	switch phase {
	case pointerDown:
		target := ui.hit(x, y)
		if target == nil || !ui.descendant(target, w.ID) || !(Rect{W: bounds.W, H: bounds.H}.Contains(lx, ly)) {
			return false
		}
		position := v.selectionAt(lx, ly)
		v.selAnchor, v.selCaret = position, position
		v.selHasGoal = false
		v.selPressed, v.selDragging = true, false
		v.selPressX, v.selPressY = lx, ly
		v.selUnit = textUnitDrag{}
		// A link acts on each click, so clicks on one select nothing more.
		if clicks := ui.textClickCount(v.content, x, y); clicks >= 2 && v.linkAt(lx, ly) < 0 && v.onSelectLine(ly) {
			v.selUnit = textUnitDrag{id: v.content.ID, paragraph: clicks > 2}
			v.selUnit.start, v.selUnit.end = v.unitAt(lx, ly, v.selUnit.paragraph)
			v.selAnchor, v.selCaret = v.selUnit.start, v.selUnit.end
		}
		return false
	case pointerMove:
		v.hoverLink = v.linkAt(lx, ly)
		if !v.selPressed {
			return false
		}
		if !v.selDragging {
			dx, dy := lx-v.selPressX, ly-v.selPressY
			if dx*dx+dy*dy < 16 {
				return false
			}
			v.selDragging = true
			v.pressedLink = -1
			v.hoverLink = -1
		}
		v.dragSelectionTo(lx, ly)
		v.selHasGoal = false
		return true
	case pointerUp:
		if v.selDragging {
			v.dragSelectionTo(lx, ly)
			v.selPressed, v.selDragging = false, false
			v.selHasGoal = false
			return true
		}
		v.selPressed, v.selDragging = false, false
	}
	return false
}

func (v *MarkdownView) pointer(event PointerEvent) bool {
	switch event.Phase {
	case PointerPress:
		index, primary := v.linkAtDetailed(event.X, event.Y)
		if index < 0 || primary {
			v.pressedLink = -1
			return false
		}
		v.pressedLink = index
		return true
	case PointerRelease:
		index, _ := v.linkAtDetailed(event.X, event.Y)
		pressed := v.pressedLink
		v.pressedLink = -1
		if pressed >= 0 && index == pressed {
			v.activate(pressed)
			return true
		}
	case PointerCancel:
		v.pressedLink = -1
		v.selPressed, v.selDragging = false, false
	}
	return false
}

func (v *MarkdownView) linkAt(x, y float64) int {
	if v.layout == nil {
		return -1
	}
	for i := range v.layout.links {
		for _, rect := range v.layout.links[i].rects {
			if rect.Contains(x, y) {
				return i
			}
		}
	}
	return -1
}

func (v *MarkdownView) linkAtDetailed(x, y float64) (int, bool) {
	if v.layout == nil {
		return -1, false
	}
	for i := range v.layout.links {
		for j, rect := range v.layout.links[i].rects {
			if rect.Contains(x, y) {
				return i, j == 0
			}
		}
	}
	return -1, false
}

func (v *MarkdownView) focusedLink() int {
	for i, w := range v.linkWidgets {
		if v.ui.focused == w.ID {
			return i
		}
	}
	return -1
}

// ---- layout ----

type markdownBoxKind uint8

const (
	markdownBoxCode markdownBoxKind = iota
	markdownBoxInlineCode
	markdownBoxQuote
	markdownBoxRule
	markdownBoxTableHeader
	markdownBoxTableBorder
	markdownBoxTaskOpen // a task list item's box, read-only
	markdownBoxTaskDone
)

type markdownBox struct {
	rect   Rect
	radius float64
	kind   markdownBoxKind
}

type markdownRun struct {
	x, w      float64
	text      string
	size      float64
	weight    int
	family    FontFamily
	italic    bool
	strike    bool
	code      bool
	html      bool
	muted     bool
	linkIndex int
	// clip bounds table cell content in layout coordinates. W <= 0 means the
	// run paints without an additional cell clip.
	clip Rect
}

type markdownLine struct {
	y, h float64
	runs []markdownRun
}

type markdownLink struct {
	url, label string
	rects      []Rect
}

type markdownCodeLine struct {
	y      float64
	text   string
	offset int
}

type markdownCodeBlock struct {
	x, w   float64
	lines  []markdownCodeLine
	syntax *Widget
}

type markdownImage struct {
	source, alt string
	rect        Rect
	bitmap      *Bitmap
	err         error
}

// markdownMeasureContext is what a layout depends on besides the document and
// the width. A layout is only kept while it stays the same.
type markdownMeasureContext struct {
	textScale float64
	images    uint64
	measure   reflect.Value
}

func (v *MarkdownView) measureContext(ui *UI) markdownMeasureContext {
	c := markdownMeasureContext{textScale: ui.TextScale(), measure: reflect.ValueOf(ui.MeasureWidget)}
	if v.images != nil {
		c.images = v.images.currentVersion()
	}
	return c
}

type markdownLayout struct {
	context       markdownMeasureContext
	width, height float64
	boxes         []markdownBox
	lines         []markdownLine
	code          []markdownCodeBlock
	links         []markdownLink
	tables        []markdownTableLayout
	images        []markdownImage
	selectLines   []markdownSelectLine
	text          string
}

type markdownLineBreak uint8

const (
	markdownBreakJoin markdownLineBreak = iota
	markdownBreakHard
	markdownBreakBlock
)

type markdownSelectLine struct {
	y, h       float64
	text       string
	boundaries []float64
	start      int
	breakKind  markdownLineBreak
	srcStart   int
	srcEnd     int
	srcOK      bool
}

// markdownTableLayout is the geometry of one rendered pipe table.
type markdownTableLayout struct {
	x, y, w, h       float64
	columnX, columnW []float64
	rowY, rowH       []float64
}

func (t markdownTableLayout) cellRect(row, column int) Rect {
	if row < 0 || row >= len(t.rowY) || column < 0 || column >= len(t.columnX) {
		return Rect{}
	}
	return Rect{t.columnX[column], t.rowY[row], t.columnW[column], t.rowH[row]}
}

type markdownLayoutContext struct {
	measure   func(string, float64, int, FontFamily) float64
	layout    *markdownLayout
	view      *MarkdownView
	muted     bool
	listDepth int
	srcStart  int
	srcEnd    int
	srcOK     bool
}

func (v *MarkdownView) buildLayout(ui *UI, width float64) *markdownLayout {
	layout := &markdownLayout{width: width, context: v.measureContext(ui), links: make([]markdownLink, len(v.document.links))}
	for i, link := range v.document.links {
		layout.links[i] = markdownLink{url: link.url, label: link.label}
	}
	context := &markdownLayoutContext{layout: layout, measure: markdownMeasurement(ui), view: v}
	p := v.padding
	y := context.blocks(v.document.blocks, p.Left, p.Top, max(1, width-p.Left-p.Right))
	layout.height = y + p.Bottom
	layout.finalizeSelectionText()
	return layout
}

// finalizeSelectionText assigns flat rune offsets to visual lines. Soft wraps
// join without a separator; hard breaks use one newline; block boundaries use
// a blank line so copied paragraphs remain distinguishable.
func (l *markdownLayout) finalizeSelectionText() {
	var b strings.Builder
	offset := 0
	for i := range l.selectLines {
		line := &l.selectLines[i]
		if i > 0 {
			switch line.breakKind {
			case markdownBreakHard:
				b.WriteByte('\n')
				offset++
			case markdownBreakBlock:
				b.WriteString("\n\n")
				offset += 2
			}
		}
		line.start = offset
		b.WriteString(line.text)
		offset += utf8.RuneCountInString(line.text)
	}
	l.text = b.String()
}

func markdownMeasurement(ui *UI) func(string, float64, int, FontFamily) float64 {
	return documentMeasurement(ui, 1)
}

func (c *markdownLayoutContext) blocks(blocks []markdownBlock, x, y, width float64) float64 {
	for i, block := range blocks {
		if i > 0 {
			y += markdownBlockSpacing(block.kind)
		}
		srcStart, srcEnd, srcOK := c.srcStart, c.srcEnd, c.srcOK
		if block.srcAvailable {
			srcStart, srcEnd, srcOK = block.srcStart, block.srcEnd, true
		}
		c.srcStart, c.srcEnd, c.srcOK = srcStart, srcEnd, srcOK
		y = c.block(block, x, y, width)
		c.srcStart, c.srcEnd, c.srcOK = srcStart, srcEnd, srcOK
	}
	return y
}

// markdownBodySize and markdownBodyLine are the size and line height of body
// text in a MarkdownView. Chat bubbles use them too, so a person's message and
// a rendered reply read at the same size.
const markdownBodySize, markdownBodyLine = 14.0, 22.0

func markdownBlockSpacing(kind markdownBlockKind) float64 {
	switch kind {
	case markdownHeading:
		return 16
	case markdownCode:
		return 12
	case markdownQuote, markdownList:
		return 12
	case markdownTable:
		return 14
	case markdownThematicBreak:
		return 16
	default:
		return 10
	}
}

func (c *markdownLayoutContext) block(block markdownBlock, x, y, width float64) float64 {
	switch block.kind {
	case markdownParagraph:
		return c.inline(block.spans, x, y, width, markdownBodySize, markdownBodyLine, 400)
	case markdownHeading:
		size, line, weight := markdownHeadingMetrics(block.level)
		return c.inline(block.spans, x, y, width, size, line, weight)
	case markdownCode:
		return c.codeBlock(block, x, y, width)
	case markdownQuote:
		start := y
		sub := *c
		sub.muted = true
		y = sub.blocks(block.children, x+14, y, max(1, width-14))
		if y > start {
			c.layout.boxes = append(c.layout.boxes, markdownBox{rect: Rect{x, start, 3, y - start}, kind: markdownBoxQuote})
		}
		return y
	case markdownList:
		return c.list(block, x, y, width)
	case markdownTable:
		return c.table(block, x, y, width)
	case markdownThematicBreak:
		c.layout.boxes = append(c.layout.boxes, markdownBox{rect: Rect{x, y + 7, width, 1}, kind: markdownBoxRule})
		return y + 16
	case markdownHTML:
		return c.inline(block.spans, x, y, width, 13, 20, 400)
	}
	return y
}

func markdownHeadingMetrics(level int) (size, line float64, weight int) {
	switch level {
	case 1:
		return 30, 38, 700
	case 2:
		return 25, 33, 650
	case 3:
		return 21, 28, 600
	case 4:
		return 18, 25, 600
	case 5:
		return 16, 23, 600
	default:
		return 14, 21, 600
	}
}

type markdownToken struct {
	text  string
	span  markdownInline
	space bool
	br    bool
	image bool
	// joined marks a word that no line may break before. continues marks one
	// split off the word before it, which shares its run on the same line.
	joined    bool
	continues bool
}

// markdownBreakable splits words where the Unicode line breaking algorithm
// (UAX #14) lets a line end, and joins those it does not, such as a comma after
// a bold word. A line may always end at a space, so only what lies between two
// spaces is examined.
func markdownBreakable(tokens []markdownToken) []markdownToken {
	word := func(i int) bool { return !tokens[i].space && !tokens[i].br && !tokens[i].image }
	// Most text has nothing to split or join, and keeps the tokens it has.
	plain := 0
	for plain < len(tokens) && (!word(plain) || markdownUnbreakable(tokens[plain].text) && (plain == 0 || !word(plain-1))) {
		plain++
	}
	if plain == len(tokens) {
		return tokens
	}
	// The word before the first one of interest may have to be joined to it.
	if plain > 0 && word(plain-1) {
		plain--
	}
	out := append(make([]markdownToken, 0, len(tokens)+len(tokens)/4), tokens[:plain]...)
	var segments segmenter.Segmenter
	for first := plain; first < len(tokens); {
		last := first + 1
		if word(first) {
			for last < len(tokens) && word(last) {
				last++
			}
		}
		if !word(first) || last == first+1 && markdownUnbreakable(tokens[first].text) {
			out = append(out, tokens[first])
			first = last
			continue
		}
		var text []rune
		for _, token := range tokens[first:last] {
			text = append(text, []rune(token.text)...)
		}
		breaks := make([]bool, len(text)+1)
		segments.Init(text)
		for it := segments.LineIterator(); it.Next(); {
			line := it.Line()
			breaks[line.Offset+len(line.Text)] = true
		}
		at := 0
		for index := first; index < last; index++ {
			token := tokens[index]
			length := utf8.RuneCountInString(token.text)
			token.joined = index > first && !breaks[at]
			start := 0
			for end := 1; end <= length; end++ {
				if end < length && !breaks[at+end] {
					continue
				}
				piece := token
				if start > 0 || end < length {
					piece.text = string(text[at+start : at+end])
				}
				if start > 0 {
					piece.joined, piece.continues = false, true
				}
				out = append(out, piece)
				start = end
			}
			at += length
		}
		first = last
	}
	return out
}

// markdownUnbreakable recognises an ordinary word, which has nowhere to break,
// without running the line breaking algorithm: ASCII letters, digits and
// apostrophes, then any punctuation.
func markdownUnbreakable(word string) bool {
	word = strings.TrimRight(word, `.,;:!?")]`)
	for i := 0; i < len(word); i++ {
		c := word[i]
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '\'' {
			return false
		}
	}
	return true
}

func markdownTokens(spans []markdownInline) []markdownToken {
	var tokens []markdownToken
	for _, span := range spans {
		if span.image {
			tokens = append(tokens, markdownToken{span: span, image: true})
			continue
		}
		text := span.text
		for len(text) > 0 {
			if text[0] == '\n' {
				tokens = append(tokens, markdownToken{span: span, br: true})
				text = text[1:]
				continue
			}
			start := 0
			for start < len(text) && (text[start] == ' ' || text[start] == '\t') {
				start++
			}
			if start > 0 {
				space := " "
				if span.code {
					space = text[:start]
				}
				tokens = append(tokens, markdownToken{span: span, space: true, text: space})
				text = text[start:]
				continue
			}
			end := 0
			for end < len(text) && text[end] != ' ' && text[end] != '\t' && text[end] != '\n' {
				end++
			}
			if end == 0 {
				break
			}
			tokens = append(tokens, markdownToken{span: span, text: text[:end]})
			text = text[end:]
		}
	}
	return tokens
}

func markdownRunMetrics(span markdownInline, size float64, weight int) (float64, int, FontFamily) {
	family := SansFont
	runSize := size
	runWeight := weight
	if span.code || span.html {
		family = MonospaceFont
		runSize = max(11, size*.88)
	}
	if span.bold {
		runWeight = max(runWeight, 700)
	} else if span.code && runWeight < 500 {
		runWeight = 400
	}
	return runSize, runWeight, family
}

// imageBox requests the bitmap (without waiting for it) and returns the box to
// reserve. Loaded images keep their intrinsic aspect ratio and shrink to the
// configured limits and the available line width. Pending and failed loads
// reserve a placeholder; paint shows alt text inside it.
func (c *markdownLayoutContext) imageBox(span markdownInline, width float64) (markdownImage, float64, float64) {
	image := markdownImage{source: span.imageSource, alt: span.text}
	options := c.view.imageOptions
	status, bitmap, err := c.view.images.state(span.imageSource)
	if status == markdownImageReady && bitmap != nil {
		intrinsicWidth, intrinsicHeight := bitmap.Size()
		if intrinsicWidth > 0 && intrinsicHeight > 0 {
			scale := math.Min(1, math.Min(options.MaxWidth/float64(intrinsicWidth), options.MaxHeight/float64(intrinsicHeight)))
			if width > 0 {
				scale = math.Min(scale, width/float64(intrinsicWidth))
			}
			image.bitmap = bitmap
			return image, float64(intrinsicWidth) * scale, float64(intrinsicHeight) * scale
		}
	}
	image.err = err
	if status == markdownImageReady {
		image.err = fmt.Errorf("image has no pixels")
	}
	placeholderWidth := math.Min(width, math.Min(options.MaxWidth, 240))
	if placeholderWidth <= 0 {
		placeholderWidth = math.Min(options.MaxWidth, 240)
	}
	placeholderHeight := math.Min(options.MaxHeight, placeholderWidth*9/16)
	if placeholderHeight <= 0 {
		placeholderHeight = math.Min(options.MaxHeight, 32)
	}
	return image, placeholderWidth, placeholderHeight
}

func (c *markdownLayoutContext) inline(spans []markdownInline, x, y, width, size, lineHeight float64, weight int) float64 {
	tokens := markdownBreakable(markdownTokens(spans))
	if len(tokens) == 0 {
		return y
	}
	cursor := x
	lineY := y
	var runs []markdownRun
	var extended []int // runs made of more than one word
	hasContent := false
	nextBreak := markdownBreakBlock
	flush := func() {
		shift := 0.0
		for i, next := 0, 0; next < len(extended); i++ {
			runs[i].x += shift
			if i == extended[next] {
				whole := c.measure(runs[i].text, runs[i].size, runs[i].weight, runs[i].family)
				shift += whole - runs[i].w
				runs[i].w = whole
				next++
			}
			if next == len(extended) {
				for j := i + 1; j < len(runs); j++ {
					runs[j].x += shift
				}
			}
		}
		extended = extended[:0]
		if len(runs) > 0 {
			c.layout.lines = append(c.layout.lines, markdownLine{y: lineY, h: lineHeight, runs: runs})
			c.layout.selectLines = append(c.layout.selectLines, markdownSelectLineForRuns(
				runs, lineY, lineHeight, nextBreak, c.measure, c.srcStart, c.srcEnd, c.srcOK))
			for _, run := range runs {
				if run.linkIndex >= 0 && run.linkIndex < len(c.layout.links) {
					c.layout.links[run.linkIndex].rects = append(c.layout.links[run.linkIndex].rects, Rect{run.x, lineY, run.w, lineHeight})
				}
				if run.code {
					c.layout.boxes = append(c.layout.boxes, markdownBox{rect: Rect{run.x, lineY + 1, run.w, lineHeight - 2}, radius: 3, kind: markdownBoxInlineCode})
				}
			}
		}
		runs = nil
		lineY += lineHeight
		cursor = x
		hasContent = false
		nextBreak = markdownBreakHard
	}
	measureToken := func(token markdownToken) float64 {
		runSize, runWeight, family := markdownRunMetrics(token.span, size, weight)
		return c.measure(token.text, runSize, runWeight, family)
	}
	// A word split off the one before it extends that run. Line breaking adds
	// up the parts; flush measures the whole run once.
	add := func(token markdownToken, runWidth float64) {
		if token.continues && hasContent {
			last := len(runs) - 1
			runs[last].text += token.text
			runs[last].w += runWidth
			cursor += runWidth
			if len(extended) == 0 || extended[len(extended)-1] != last {
				extended = append(extended, last)
			}
			return
		}
		runSize, runWeight, family := markdownRunMetrics(token.span, size, weight)
		span := token.span
		run := markdownRun{
			x: cursor, w: runWidth, text: token.text, size: runSize, weight: runWeight,
			family: family, italic: span.italic, strike: span.strike, code: span.code,
			html: span.html, muted: c.muted, linkIndex: span.linkIndex,
		}
		runs = append(runs, run)
		cursor += runWidth
		hasContent = true
	}
	for index := 0; index < len(tokens); index++ {
		token := tokens[index]
		if token.image {
			if hasContent {
				flush()
			}
			image, imageWidth, imageHeight := c.imageBox(token.span, width)
			if imageWidth <= 0 || imageHeight <= 0 {
				continue
			}
			image.rect = Rect{X: x, Y: lineY, W: imageWidth, H: imageHeight}
			c.layout.images = append(c.layout.images, image)
			lineY += imageHeight + 6
			cursor = x
			continue
		}
		if token.br {
			flush()
			continue
		}
		if token.space {
			if hasContent {
				// Spaces are runs so copied plain text and selection geometry
				// include the gaps between words.
				add(token, measureToken(token))
			}
			continue
		}
		// The words up to the next break opportunity move as one.
		end := index + 1
		for end < len(tokens) && tokens[end].joined {
			end++
		}
		word := tokens[index:end]
		index = end - 1
		firstWidth := measureToken(word[0])
		total := firstWidth
		for _, part := range word[1:] {
			total += measureToken(part)
		}
		if hasContent && cursor+total > x+width {
			flush()
			nextBreak = markdownBreakJoin
		}
		if total > width && width > 0 {
			// Break an oversized word at grapheme boundaries so it never paints
			// outside the viewport.
			for _, part := range word {
				boundaries := segmentText(part.text)
				for i := 1; i < len(boundaries.stops); i++ {
					piece := part
					piece.text = string(boundaries.runes[boundaries.stops[i-1]:boundaries.stops[i]])
					piece.continues = part.continues || i > 1
					pieceWidth := measureToken(piece)
					if hasContent && cursor+pieceWidth > x+width {
						flush()
						nextBreak = markdownBreakJoin
					}
					add(piece, pieceWidth)
				}
			}
			continue
		}
		add(word[0], firstWidth)
		for _, part := range word[1:] {
			add(part, measureToken(part))
		}
	}
	flush()
	return lineY
}

func markdownInlineWidth(spans []markdownInline, size float64, weight int, measure func(string, float64, int, FontFamily) float64) float64 {
	total := 0.0
	// The same parts inline adds up, so a cell given this width does not wrap.
	for _, token := range markdownBreakable(markdownTokens(spans)) {
		if token.br {
			continue
		}
		runSize, runWeight, family := markdownRunMetrics(token.span, size, weight)
		total += measure(token.text, runSize, runWeight, family)
	}
	return total
}

// table lays out the small pipe-table subset: one header row, body rows, and
// per-column alignment. Columns keep their natural width when they fit and
// shrink proportionally when they do not. Cell text wraps inside its column and
// each run is clipped to that cell so narrow viewports never paint outside it.
func (c *markdownLayoutContext) table(block markdownBlock, x, y, width float64) float64 {
	table := block.table
	if table == nil || len(table.header) == 0 {
		return y
	}
	const cellPadX, cellPadY, textSize, lineHeight = 8.0, 6.0, 14.0, 21.0
	columns := len(table.header)
	columnW := make([]float64, columns)
	for column := 0; column < columns; column++ {
		columnW[column] = cellPadX*2 + markdownInlineWidth(table.header[column].spans, textSize, 600, c.measure)
	}
	for _, row := range table.rows {
		for column := 0; column < columns && column < len(row); column++ {
			columnW[column] = max(columnW[column], cellPadX*2+markdownInlineWidth(row[column].spans, textSize, 400, c.measure))
		}
	}
	for column := range columnW {
		columnW[column] = max(56, columnW[column])
	}
	total := 0.0
	for _, columnWidth := range columnW {
		total += columnWidth
	}
	if total > width && total > 0 {
		scale := width / total
		for column := range columnW {
			columnW[column] = max(1, columnW[column]*scale)
		}
		total = width
	}
	tableLayout := markdownTableLayout{x: x, y: y, w: total, columnW: columnW}
	tableLayout.columnX = make([]float64, columns)
	cursor := x
	for column := 0; column < columns; column++ {
		tableLayout.columnX[column] = cursor
		cursor += columnW[column]
	}

	rows := len(table.rows) + 1
	tableLayout.rowY = make([]float64, rows)
	tableLayout.rowH = make([]float64, rows)
	rowY := y
	for row := 0; row < rows; row++ {
		cells := table.header
		weight := 600
		if row > 0 {
			cells = table.rows[row-1]
			weight = 400
		}
		cellTop := rowY + cellPadY
		rowHeight := lineHeight + cellPadY*2
		for column := 0; column < columns; column++ {
			if column >= len(cells) {
				continue
			}
			contentWidth := columnW[column] - cellPadX*2
			if contentWidth < 1 {
				contentWidth = 1
			}
			offset := 0.0
			if natural := markdownInlineWidth(cells[column].spans, textSize, weight, c.measure); natural < contentWidth {
				switch table.align[column] {
				case markdownTableCenter:
					offset = (contentWidth - natural) / 2
				case markdownTableRight:
					offset = contentWidth - natural
				}
			}
			lineStart := len(c.layout.lines)
			end := c.inline(cells[column].spans, tableLayout.columnX[column]+cellPadX+offset, cellTop, max(1, contentWidth-offset), textSize, lineHeight, weight)
			cellRect := Rect{tableLayout.columnX[column] + cellPadX, cellTop, contentWidth, max(lineHeight, end-cellTop)}
			for lineIndex := lineStart; lineIndex < len(c.layout.lines); lineIndex++ {
				for runIndex := range c.layout.lines[lineIndex].runs {
					c.layout.lines[lineIndex].runs[runIndex].clip = cellRect
				}
			}
			rowHeight = max(rowHeight, end-cellTop+cellPadY*2)
		}
		tableLayout.rowY[row] = rowY
		tableLayout.rowH[row] = rowHeight
		if row == 0 {
			c.layout.boxes = append(c.layout.boxes, markdownBox{rect: Rect{x, rowY, total, rowHeight}, kind: markdownBoxTableHeader})
		}
		c.layout.boxes = append(c.layout.boxes, markdownBox{rect: Rect{x, rowY + rowHeight - 1, total, 1}, kind: markdownBoxTableBorder})
		rowY += rowHeight
	}
	tableLayout.h = rowY - y
	c.layout.tables = append(c.layout.tables, tableLayout)
	return rowY
}

func (c *markdownLayoutContext) list(block markdownBlock, x, y, width float64) float64 {
	markerSpace := 24.0
	if block.ordered {
		digits := len(strconv.Itoa(block.start + len(block.items)))
		markerSpace = float64(digits)*8 + 12
	}
	contentX := x + markerSpace
	for i, item := range block.items {
		if i > 0 {
			y += 4
		}
		if item.task != markdownNoTask {
			// A task's box stands where its bullet would, centred on the
			// first line, as GitHub shows it.
			kind := markdownBoxTaskOpen
			if item.task == markdownTaskDone {
				kind = markdownBoxTaskDone
			}
			c.layout.boxes = append(c.layout.boxes, markdownBox{rect: Rect{x + 1, y + 4.5, 14, 14}, radius: 4, kind: kind})
		} else {
			marker := "•"
			if c.listDepth > 0 {
				marker = "◦"
			}
			if block.ordered {
				marker = strconv.Itoa(block.start+i) + "."
			}
			c.layout.lines = append(c.layout.lines, markdownLine{y: y, h: 23, runs: []markdownRun{{
				x: x, w: markerSpace - 4, text: marker, size: 15, weight: 400, family: SansFont,
				muted: c.muted, linkIndex: -1,
			}}})
		}
		sub := *c
		sub.listDepth = c.listDepth + 1
		start := y
		y = sub.blocks(item.blocks, contentX, y, max(1, width-markerSpace))
		if y == start {
			y += 23
		}
	}
	return y
}

func (c *markdownLayoutContext) codeBlock(block markdownBlock, x, y, width float64) float64 {
	const (
		padding = 10.0
		line    = 19.0
	)
	language := markdownSyntaxLanguage(block.lang)
	lines := make([]string, len(block.code))
	for i, source := range block.code {
		lines[i] = strings.ReplaceAll(source, "\t", "    ")
	}
	text := strings.Join(lines, "\n")
	top := y
	cursor := y + padding
	if block.lang != "" {
		c.layout.lines = append(c.layout.lines, markdownLine{y: cursor, h: 14, runs: []markdownRun{{
			x: x + padding + 2, w: width - padding*2, text: strings.ToUpper(block.lang),
			size: 10, weight: 600, family: MonospaceFont, muted: true, linkIndex: -1,
		}}})
		cursor += 16
	}
	inner := max(1, width-padding*2)
	var codeLines []markdownCodeLine
	offset := 0
	firstSelectLine := true
	for _, source := range lines {
		chunks := wrapMarkdownCode(source, inner, c.measure)
		if len(chunks) == 0 {
			chunks = []markdownCodeChunk{{}}
		}
		for ci, chunk := range chunks {
			codeLines = append(codeLines, markdownCodeLine{y: cursor, text: chunk.text, offset: offset + chunk.start})
			brk := markdownBreakHard
			switch {
			case firstSelectLine:
				brk, firstSelectLine = markdownBreakBlock, false
			case ci > 0:
				brk = markdownBreakJoin
			}
			c.layout.selectLines = append(c.layout.selectLines, markdownSelectLineForCode(
				chunk.text, x+padding, cursor, line, brk, c.measure, c.srcStart, c.srcEnd, c.srcOK))
			cursor += line
		}
		offset += len(source) + 1
	}
	if len(lines) == 0 {
		cursor += line
	}
	cursor += padding
	c.layout.boxes = append(c.layout.boxes, markdownBox{rect: Rect{x, top, width, cursor - top}, radius: 6, kind: markdownBoxCode})
	c.layout.code = append(c.layout.code, markdownCodeBlock{
		x: x + padding, w: inner, lines: codeLines,
		syntax: &Widget{Kind: TextKind, Text: text, Syntax: language, FontFamily: MonospaceFont},
	})
	return cursor
}

type markdownCodeChunk struct {
	text  string
	start int
}

func wrapMarkdownCode(source string, width float64, measure func(string, float64, int, FontFamily) float64) []markdownCodeChunk {
	if source == "" {
		return nil
	}
	boundaries := segmentText(source)
	var chunks []markdownCodeChunk
	byteStart := 0
	for first := 0; first < len(boundaries.stops)-1; {
		start := boundaries.stops[first]
		// A chunk holds at least one grapheme, even one wider than the block.
		last := first + 1
		for last+1 < len(boundaries.stops) && measure(string(boundaries.runes[start:boundaries.stops[last+1]]), 13, 400, MonospaceFont) <= width {
			last++
		}
		text := string(boundaries.runes[start:boundaries.stops[last]])
		chunks = append(chunks, markdownCodeChunk{text: text, start: byteStart})
		byteStart += len(text)
		first = last
	}
	return chunks
}

func markdownSyntaxLanguage(language string) syntax.Language {
	switch strings.ToLower(strings.TrimSpace(language)) {
	case "go", "golang":
		return syntax.Go
	case "json", "jsonl":
		return syntax.JSON
	case "js", "javascript", "mjs", "cjs", "jsx":
		return syntax.JavaScript
	case "ts", "typescript", "tsx":
		return syntax.TypeScript
	case "py", "python":
		return syntax.Python
	case "sh", "shell", "bash", "zsh":
		return syntax.Shell
	case "diff", "patch":
		return syntax.Diff
	}
	return syntax.Plain
}

// ---- paint ----

func (v *MarkdownView) paint(r *Renderer, _ *Widget, bounds Rect) {
	if v.layout == nil {
		return
	}
	focus := v.focusedLink()
	r.clip(bounds, 0, func() {
		for _, box := range v.layout.boxes {
			rect := offsetMarkdownRect(box.rect, bounds)
			switch box.kind {
			case markdownBoxCode, markdownBoxInlineCode:
				r.Fill(rect, box.radius, r.Theme.Muted)
			case markdownBoxQuote:
				r.Fill(rect, 0, r.Theme.Border)
			case markdownBoxRule, markdownBoxTableBorder:
				r.Fill(rect, 0, r.Theme.Border)
			case markdownBoxTableHeader:
				r.Fill(rect, 0, r.Theme.Muted)
			case markdownBoxTaskOpen, markdownBoxTaskDone:
				r.Checkbox(rect, State{Checked: box.kind == markdownBoxTaskDone, Disabled: true})
			}
		}
		for index, table := range v.layout.tables {
			if index >= len(v.tableWidgets) || v.ui.focused != v.tableWidgets[index].ID || index >= len(v.tableStates) {
				continue
			}
			rect := table.cellRect(v.tableStates[index].row, v.tableStates[index].col)
			if rect.W > 0 && rect.H > 0 {
				r.Fill(offsetMarkdownRect(rect, bounds), 3, alpha(r.Theme.Primary, .12))
			}
		}
		v.paintSelection(r, bounds)
		for _, block := range v.layout.code {
			v.paintCode(r, block, bounds)
		}
		for _, image := range v.layout.images {
			v.paintImage(r, image, bounds)
		}
		for _, line := range v.layout.lines {
			for _, run := range line.runs {
				v.paintRun(r, line, run, focus, bounds)
			}
		}
		v.paintCaret(r, bounds)
	})
}

func offsetMarkdownRect(rect, origin Rect) Rect {
	rect.X += origin.X
	rect.Y += origin.Y
	return rect
}

func (v *MarkdownView) paintImage(r *Renderer, image markdownImage, origin Rect) {
	rect := offsetMarkdownRect(image.rect, origin)
	if image.bitmap != nil {
		_ = r.DrawBitmap(rect, image.bitmap, ImageContain, 6)
		return
	}
	r.Fill(rect, 6, r.Theme.Muted)
	label := strings.Join(strings.Fields(image.alt), " ")
	if label == "" {
		label = "Image"
	}
	if image.err != nil {
		label = "Image unavailable: " + label
	}
	r.Text(rect.Inset(8), label, 12, 400, r.Theme.MutedForeground, true)
}

func (v *MarkdownView) paintCode(r *Renderer, block markdownCodeBlock, origin Rect) {
	r.WithFontFamily(MonospaceFont, func() {
		for _, line := range block.lines {
			if line.text == "" {
				continue
			}
			r.widgetSyntaxText(block.syntax, Rect{origin.X + block.x, origin.Y + line.y, block.w, 19}, line.text, line.offset, 13, 400, r.Theme.Foreground)
		}
	})
}

func (v *MarkdownView) paintRun(r *Renderer, line markdownLine, run markdownRun, focus int, origin Rect) {
	x, y := origin.X+run.x, origin.Y+line.y
	paint := func() {
		ink := r.Theme.Foreground
		if run.muted || run.html {
			ink = r.Theme.MutedForeground
		}
		active := false
		if run.linkIndex >= 0 {
			ink = r.Theme.Primary
			active = run.linkIndex == v.hoverLink || run.linkIndex == focus
			if active {
				r.Fill(Rect{x, y + 1, run.w, line.h - 2}, 3, alpha(r.Theme.Primary, .14))
			}
		}
		draw := func() {
			r.Text(Rect{x, y, run.w, line.h}, run.text, run.size, run.weight, ink, false)
		}
		if run.family == MonospaceFont {
			r.WithFontFamily(MonospaceFont, func() {
				if run.italic {
					r.WithItalic(true, draw)
				} else {
					draw()
				}
			})
		} else if run.italic {
			r.WithItalic(true, draw)
		} else {
			draw()
		}
		if run.strike {
			strikeY := math.Round(y + line.h/2)
			r.Fill(Rect{x, strikeY, run.w, 1}, 0, ink)
		}
		if run.linkIndex >= 0 {
			width := 1.0
			color := alpha(r.Theme.Primary, .65)
			if active {
				width, color = 2, r.Theme.Primary
			}
			r.Fill(Rect{x, y + line.h - 4, run.w, width}, 0, color)
		}
	}
	if run.clip.W > 0 && run.clip.H > 0 {
		r.clip(offsetMarkdownRect(run.clip, origin), 0, paint)
		return
	}
	paint()
}
