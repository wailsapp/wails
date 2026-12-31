package fluidui

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"time"
)

const (
	pixelGridMaxSide  = 4096
	pixelGridMaxCells = 1 << 20
)

// PixelGridCell is one addressable cell in a PixelGrid. Color is the cell fill;
// a zero alpha leaves the grid background visible. Text is painted centred and
// is also reported for inspection, which lets the same grid show pixel art and
// small data values.
type PixelGridCell struct {
	Color color.NRGBA
	Text  string
}

// PixelGridPoint addresses a cell with zero-based row and column indexes.
type PixelGridPoint struct{ Row, Col int }

// PixelGridRegion is an inclusive rectangular selection. A collapsed selection
// has equal Min and Max coordinates.
type PixelGridRegion struct{ MinRow, MinCol, MaxRow, MaxCol int }

// Contains reports whether the point is inside the region.
func (r PixelGridRegion) Contains(p PixelGridPoint) bool {
	return p.Row >= r.MinRow && p.Row <= r.MaxRow && p.Col >= r.MinCol && p.Col <= r.MaxCol
}

// CellCount returns the number of cells covered by the region.
func (r PixelGridRegion) CellCount() int {
	if r.MaxRow < r.MinRow || r.MaxCol < r.MinCol {
		return 0
	}
	return (r.MaxRow - r.MinRow + 1) * (r.MaxCol - r.MinCol + 1)
}

// PixelGridSelection is the cursor and selection reported to callbacks. The
// cursor is always inside the region.
type PixelGridSelection struct {
	Cursor PixelGridPoint
	Region PixelGridRegion
}

// PixelGridEditKind identifies an application-controlled edit request.
type PixelGridEditKind string

const (
	// PixelGridText replaces the text of the cursor cell.
	PixelGridText PixelGridEditKind = "text"
	// PixelGridClear clears a selected cell.
	PixelGridClear PixelGridEditKind = "clear"
	// PixelGridPaint fills a selected cell with the grid's ink.
	PixelGridPaint PixelGridEditKind = "paint"
)

// PixelGridEdit carries one proposed cell change. Cell is the result of applying
// the edit to the current cell; an application may return it unchanged to reject
// the edit or return a different cell to constrain it (for example a palette).
type PixelGridEdit struct {
	Kind      PixelGridEditKind
	Row, Col  int
	Cell      PixelGridCell
	Text      string // committed text for PixelGridText
	Ink       color.NRGBA
	Selection PixelGridRegion
}

// PixelGridOptions configures a two-dimensional, zoomable cell grid.
//
// The grid is painted from top-left when its content exceeds the widget and is
// centred when it fits. Cell positions and sizes are snapped to the renderer's
// device pixel grid, so boundaries stay crisp at every zoom level and display
// density instead of accumulating fractional seams. Cells is row-major and may
// be shorter than Rows*Cols; the remaining cells are empty.
type PixelGridOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle

	Rows, Cols int
	// CellSize (16) is the cell pitch in logical pixels at zoom 1.
	CellSize float64
	// Gap is the boundary width in logical pixels (1). Set HideGrid to omit
	// boundaries entirely. Gaps wider than one third of a cell are clamped.
	Gap      float64
	HideGrid bool

	// Zoom defaults to 1 and is constrained to MinZoom (0.5) and MaxZoom (8).
	Zoom               float64
	MinZoom, MaxZoom   float64
	Cells              []PixelGridCell
	Cursor             *PixelGridPoint
	Selection          *PixelGridRegion
	Ink                color.NRGBA
	Label, Description string

	// OnSelect reports a user-driven cursor or selection change. OnActivate
	// reports Enter or a double-click on a cell. OnInspect reports the cell
	// under the pointer; ok is false when the pointer leaves the grid.
	OnSelect   func(PixelGridSelection)
	OnActivate func(PixelGridSelection)
	OnInspect  func(PixelGridPoint, PixelGridCell, bool)
	// OnEdit is called before a text, delete or paint edit is applied. Return
	// the cell to store and true to accept, or false to reject the edit. A nil
	// callback makes the grid read-only.
	OnEdit func(PixelGridEdit) (PixelGridCell, bool)
	// OnZoom reports an accepted zoom change (keyboard, SetZoom or ZoomBy).
	OnZoom func(float64)
}

// PixelGrid is a retained, application-controlled cell grid. It owns the cell
// buffer and selection, paints with the theme, and routes edits through OnEdit
// so the application decides which changes take effect. All methods belong on
// the application's update goroutine.
//
// Keyboard: arrows move the cursor, Shift+arrows extend the selection,
// Home/End move to a row edge (Ctrl/Cmd+Home/End move to a grid corner),
// Page Up/Down move by a viewport, and Escape collapses the selection. Enter
// activates, Space paints the selection with the current ink, Delete/Backspace
// clears it, and Ctrl/Cmd+A selects all. Numpad +/− zoom and Numpad 0 resets
// the zoom to 1. Typing text is delivered as a PixelGridText edit.
type PixelGrid struct {
	ui   *UI
	root *Widget

	rows, cols int
	cells      []PixelGridCell
	cellSize   float64
	gap        float64
	hideGrid   bool
	zoom       float64
	minZoom    float64
	maxZoom    float64
	ink        color.NRGBA
	theme      Theme
	scale      float64

	cursor, anchor PixelGridPoint
	selection      PixelGridRegion

	hovered      PixelGridPoint
	hoveredValid bool
	dragging     bool
	press        PixelGridPoint
	lastRelease  time.Time
	lastPoint    PixelGridPoint
	lastValid    bool
	doubleClick  bool

	label      string
	onSelect   func(PixelGridSelection)
	onActivate func(PixelGridSelection)
	onInspect  func(PixelGridPoint, PixelGridCell, bool)
	onEdit     func(PixelGridEdit) (PixelGridCell, bool)
	onZoom     func(float64)
}

// AddPixelGrid adds a pixel-cell grid to the UI. PixelGridOptions.Rows and Cols
// must be positive; invalid options leave the UI unchanged.
func (ui *UI) AddPixelGrid(o PixelGridOptions) (*PixelGrid, error) {
	if ui == nil {
		return nil, fmt.Errorf("cannot add a pixel grid to a nil UI")
	}
	return addMounted[*PixelGrid](ui, idNewPixelGrid(o.ID, o))
}

// NewPixelGrid is a grid of paintable cells. Rows and Cols must be positive.
// Options.ID is replaced by id. Use Into to reach its *PixelGrid.
func NewPixelGrid(o PixelGridOptions) Element {
	return idNewPixelGrid(placeholderID(), o)
}

// idNewPixelGrid is NewPixelGrid with the ID it is given.
func idNewPixelGrid(id string, o PixelGridOptions) Element {
	o.ID = id
	o = normalizePixelGridOptions(o)
	if err := validatePixelGridOptions(o); err != nil {
		return failedElement(id, err)
	}
	g := &PixelGrid{
		ui: unmounted, rows: o.Rows, cols: o.Cols,
		cellSize: o.CellSize, gap: o.Gap, hideGrid: o.HideGrid,
		zoom: o.Zoom, minZoom: o.MinZoom, maxZoom: o.MaxZoom,
		ink: o.Ink, label: o.Label,
		onSelect: o.OnSelect, onActivate: o.OnActivate, onInspect: o.OnInspect,
		onEdit: o.OnEdit, onZoom: o.OnZoom,
	}
	g.cells = make([]PixelGridCell, g.rows*g.cols)
	copy(g.cells, o.Cells)
	g.cursor = PixelGridPoint{}
	if o.Cursor != nil {
		g.cursor = *o.Cursor
	}
	g.anchor = g.cursor
	g.selection = PixelGridRegion{g.cursor.Row, g.cursor.Col, g.cursor.Row, g.cursor.Col}
	if o.Selection != nil {
		g.selection = *o.Selection
		g.anchor = PixelGridPoint{g.selection.MinRow, g.selection.MinCol}
		g.cursor = PixelGridPoint{g.selection.MaxRow, g.selection.MaxCol}
		g.selection = g.selection.normalized()
	}
	g.root = &Widget{ID: o.ID, Parent: o.Parent, Kind: CustomKind,
		Accessibility: &AccessibilityOptions{Role: AccessibilityGroup, Description: o.Description}}
	g.root.Bounds = o.Bounds
	if o.Flex != nil {
		g.root.Flex = o.Flex
	}
	g.root.OnKey = g.key
	g.root.OnPointer = g.pointerEvent
	g.root.component = &componentHooks{
		paint:   g.paint,
		pointer: g.hoverPointer,
		text:    g.textInput,
	}
	g.refreshAccessibleName()
	return mounted(Element{Widget: g.root}, g, func(ui *UI) { g.ui = ui }, nil)
}

func normalizePixelGridOptions(o PixelGridOptions) PixelGridOptions {
	if o.CellSize == 0 {
		o.CellSize = 16
	}
	if o.Gap == 0 {
		o.Gap = 1
	}
	if o.Zoom == 0 {
		o.Zoom = 1
	}
	if o.MinZoom == 0 {
		o.MinZoom = .5
	}
	if o.MaxZoom == 0 {
		o.MaxZoom = 8
	}
	return o
}

func validatePixelGridOptions(o PixelGridOptions) error {
	if o.ID == "" {
		return fmt.Errorf("pixel grid needs an ID")
	}
	if o.Rows <= 0 || o.Cols <= 0 || o.Rows > pixelGridMaxSide || o.Cols > pixelGridMaxSide || o.Rows*o.Cols > pixelGridMaxCells {
		return fmt.Errorf("pixel grid requires 1–%d rows and columns with at most %d cells", pixelGridMaxSide, pixelGridMaxCells)
	}
	if !finite(o.CellSize) || o.CellSize < 2 || o.CellSize > 512 {
		return fmt.Errorf("pixel grid CellSize must be between 2 and 512")
	}
	if !finite(o.Gap) || o.Gap < 0 || o.Gap > 64 {
		return fmt.Errorf("pixel grid Gap must be between 0 and 64")
	}
	if !finite(o.MinZoom) || !finite(o.MaxZoom) || o.MinZoom <= 0 || o.MaxZoom < o.MinZoom {
		return fmt.Errorf("pixel grid zoom range is invalid")
	}
	if !finite(o.Zoom) || o.Zoom < o.MinZoom || o.Zoom > o.MaxZoom {
		return fmt.Errorf("pixel grid Zoom must be within MinZoom and MaxZoom")
	}
	if len(o.Cells) > o.Rows*o.Cols {
		return fmt.Errorf("pixel grid has %d cells for a %d×%d grid", len(o.Cells), o.Rows, o.Cols)
	}
	if o.Cursor != nil && !pixelGridPointIn(*o.Cursor, o.Rows, o.Cols) {
		return fmt.Errorf("pixel grid Cursor is outside the grid")
	}
	if o.Selection != nil {
		r := *o.Selection
		if r.MaxRow < r.MinRow || r.MaxCol < r.MinCol || !pixelGridPointIn(PixelGridPoint{r.MinRow, r.MinCol}, o.Rows, o.Cols) || !pixelGridPointIn(PixelGridPoint{r.MaxRow, r.MaxCol}, o.Rows, o.Cols) {
			return fmt.Errorf("pixel grid Selection is outside the grid")
		}
	}
	return nil
}

func pixelGridPointIn(p PixelGridPoint, rows, cols int) bool {
	return p.Row >= 0 && p.Row < rows && p.Col >= 0 && p.Col < cols
}

func (r PixelGridRegion) normalized() PixelGridRegion {
	if r.MaxRow < r.MinRow {
		r.MinRow, r.MaxRow = r.MaxRow, r.MinRow
	}
	if r.MaxCol < r.MinCol {
		r.MinCol, r.MaxCol = r.MaxCol, r.MinCol
	}
	return r
}

// Root returns the grid's retained widget.
func (g *PixelGrid) Root() *Widget { return g.root }

// Rows and Cols return the grid dimensions.
func (g *PixelGrid) Rows() int { return g.rows }
func (g *PixelGrid) Cols() int { return g.cols }

// Zoom returns the requested zoom factor. Pitch is snapped to the renderer's
// device pixel grid, so the drawn cell size can differ by less than one pixel.
func (g *PixelGrid) Zoom() float64 { return g.zoom }

// SetZoom changes the zoom factor. It returns an error outside MinZoom/MaxZoom
// and reports accepted changes through OnZoom.
func (g *PixelGrid) SetZoom(zoom float64) error {
	if !finite(zoom) || zoom < g.minZoom || zoom > g.maxZoom {
		return fmt.Errorf("pixel grid zoom must be between %g and %g", g.minZoom, g.maxZoom)
	}
	if zoom == g.zoom {
		return nil
	}
	g.zoom = zoom
	if g.onZoom != nil {
		g.onZoom(zoom)
	}
	return nil
}

// ZoomBy multiplies the current zoom by factor, clamped to the configured
// range, and reports the accepted value through OnZoom.
func (g *PixelGrid) ZoomBy(factor float64) error {
	if !finite(factor) || factor <= 0 {
		return fmt.Errorf("pixel grid zoom factor must be positive and finite")
	}
	return g.SetZoom(clamp(g.zoom*factor, g.minZoom, g.maxZoom))
}

// SetInk changes the colour used by Space and application paint edits. A zero
// alpha selects the theme primary colour.
func (g *PixelGrid) SetInk(c color.NRGBA) { g.ink = c }

// Ink returns the configured paint colour. A zero alpha means the theme primary.
func (g *PixelGrid) Ink() color.NRGBA { return g.ink }

// Cursor returns the current cursor cell.
func (g *PixelGrid) Cursor() PixelGridPoint { return g.cursor }

// Selection returns the current inclusive selection region.
func (g *PixelGrid) Selection() PixelGridRegion { return g.selection }

// SetCursor moves the cursor and collapses the selection. It does not call OnSelect.
func (g *PixelGrid) SetCursor(p PixelGridPoint) error {
	if !pixelGridPointIn(p, g.rows, g.cols) {
		return fmt.Errorf("pixel grid point is outside the grid")
	}
	g.cursor, g.anchor = p, p
	g.selection = PixelGridRegion{p.Row, p.Col, p.Row, p.Col}
	g.refreshAccessibleName()
	return nil
}

// SetSelection applies an inclusive region and puts the cursor on its bottom-right
// cell. It does not call OnSelect.
func (g *PixelGrid) SetSelection(region PixelGridRegion) error {
	region = region.normalized()
	if region.CellCount() == 0 || !pixelGridPointIn(PixelGridPoint{region.MinRow, region.MinCol}, g.rows, g.cols) || !pixelGridPointIn(PixelGridPoint{region.MaxRow, region.MaxCol}, g.rows, g.cols) {
		return fmt.Errorf("pixel grid selection is outside the grid")
	}
	g.selection = region
	g.anchor = PixelGridPoint{region.MinRow, region.MinCol}
	g.cursor = PixelGridPoint{region.MaxRow, region.MaxCol}
	g.refreshAccessibleName()
	return nil
}

// SelectAll selects every cell. It does not call OnSelect.
func (g *PixelGrid) SelectAll() {
	g.anchor = PixelGridPoint{}
	g.cursor = PixelGridPoint{g.rows - 1, g.cols - 1}
	g.selection = PixelGridRegion{0, 0, g.rows - 1, g.cols - 1}
	g.refreshAccessibleName()
}

// Cell returns a copy of one cell.
func (g *PixelGrid) Cell(row, col int) (PixelGridCell, bool) {
	p := PixelGridPoint{row, col}
	if !pixelGridPointIn(p, g.rows, g.cols) {
		return PixelGridCell{}, false
	}
	return g.cells[row*g.cols+col], true
}

// Cells returns a copy of the row-major cell buffer.
func (g *PixelGrid) Cells() []PixelGridCell {
	return append([]PixelGridCell(nil), g.cells...)
}

// SetCell replaces one cell. It does not invoke OnEdit.
func (g *PixelGrid) SetCell(row, col int, cell PixelGridCell) error {
	if !pixelGridPointIn(PixelGridPoint{row, col}, g.rows, g.cols) {
		return fmt.Errorf("pixel grid cell is outside the grid")
	}
	g.cells[row*g.cols+col] = cell
	return nil
}

// SetCells replaces the row-major buffer. A shorter slice clears the remaining
// cells; more cells than Rows*Cols is an error. It does not invoke OnEdit.
func (g *PixelGrid) SetCells(cells []PixelGridCell) error {
	if len(cells) > len(g.cells) {
		return fmt.Errorf("pixel grid accepts at most %d cells", len(g.cells))
	}
	clear(g.cells)
	copy(g.cells, cells)
	return nil
}

// CellBounds returns the window rectangle of a cell. It returns a zero rectangle
// for a point outside the grid.
func (g *PixelGrid) CellBounds(p PixelGridPoint) Rect {
	if !pixelGridPointIn(p, g.rows, g.cols) || g.ui.byID[g.root.ID] != g.root {
		return Rect{}
	}
	ox, oy := g.origin(g.ui.worldBounds(g.root))
	pitch := g.pitch()
	return Rect{X: ox + float64(p.Col)*pitch, Y: oy + float64(p.Row)*pitch, W: pitch, H: pitch}
}

// CellAt resolves a window point to its cell and cell value.
func (g *PixelGrid) CellAt(x, y float64) (PixelGridPoint, PixelGridCell, bool) {
	p, ok := g.PointAt(x, y)
	if !ok {
		return PixelGridPoint{}, PixelGridCell{}, false
	}
	cell, _ := g.Cell(p.Row, p.Col)
	return p, cell, true
}

// PointAt resolves a window point to a cell. Points in the margin around a
// centred grid, or outside the widget, do not identify a cell.
func (g *PixelGrid) PointAt(x, y float64) (PixelGridPoint, bool) {
	if g.ui.byID[g.root.ID] != g.root {
		return PixelGridPoint{}, false
	}
	b := g.ui.worldBounds(g.root)
	if !b.Contains(x, y) {
		return PixelGridPoint{}, false
	}
	pitch := g.pitch()
	ox, oy := g.origin(b)
	content := Rect{X: ox, Y: oy, W: float64(g.cols) * pitch, H: float64(g.rows) * pitch}
	if !content.Contains(x, y) {
		return PixelGridPoint{}, false
	}
	p := PixelGridPoint{Row: int(math.Floor((y - oy) / pitch)), Col: int(math.Floor((x - ox) / pitch))}
	if !pixelGridPointIn(p, g.rows, g.cols) {
		return PixelGridPoint{}, false
	}
	return p, true
}

// snap aligns a logical coordinate to the renderer's device pixel grid.
func (g *PixelGrid) snap(v float64) float64 {
	scale := g.scale
	if !finite(scale) || scale <= 0 {
		scale = 1
	}
	return math.Round(v*scale) / scale
}

// pitch is the drawn cell pitch. Snapping to device pixels keeps boundaries
// crisp while still allowing fractional zoom values.
func (g *PixelGrid) pitch() float64 {
	return math.Max(g.snap(2), g.snap(g.cellSize*g.zoom))
}

// origin centres content that fits and otherwise aligns it to the top-left.
func (g *PixelGrid) origin(b Rect) (float64, float64) {
	pitch := g.pitch()
	width, height := float64(g.cols)*pitch, float64(g.rows)*pitch
	x, y := g.snap(b.X), g.snap(b.Y)
	if width < b.W {
		x = g.snap(b.X + (b.W-width)/2)
	}
	if height < b.H {
		y = g.snap(b.Y + (b.H-height)/2)
	}
	return x, y
}

func (g *PixelGrid) paint(r *Renderer, _ *Widget, b Rect) {
	if b.W <= 0 || b.H <= 0 {
		return
	}
	g.theme = r.Theme
	if scale := r.Scale(); finite(scale) && scale > 0 {
		g.scale = scale
	}
	pitch := g.pitch()
	lineWidth := g.snap(g.gap)
	if lineWidth >= pitch/3 {
		// keep at least two-thirds of a cell visible at extreme zoom
		lineWidth = pitch / 3
	}
	ox, oy := g.origin(b)
	content := Rect{X: ox, Y: oy, W: float64(g.cols) * pitch, H: float64(g.rows) * pitch}
	firstCol, lastCol := 0, g.cols-1
	firstRow, lastRow := 0, g.rows-1
	if content.W > b.W {
		lastCol = min(g.cols-1, int(math.Ceil(b.W/pitch))-1)
	}
	if content.H > b.H {
		lastRow = min(g.rows-1, int(math.Ceil(b.H/pitch))-1)
	}
	if lastCol < 0 || lastRow < 0 {
		return
	}

	r.clip(b, 0, func() {
		r.Fill(b, 0, r.Theme.Card)
		for row := firstRow; row <= lastRow; row++ {
			for col := firstCol; col <= lastCol; col++ {
				cell := g.cells[row*g.cols+col]
				rect := Rect{X: ox + float64(col)*pitch, Y: oy + float64(row)*pitch, W: pitch, H: pitch}
				if cell.Color.A != 0 {
					r.Fill(rect, 0, cell.Color)
				}
			}
		}

		region := g.selection
		if region.CellCount() > 1 {
			sr := Rect{
				X: ox + float64(region.MinCol)*pitch,
				Y: oy + float64(region.MinRow)*pitch,
				W: float64(region.MaxCol-region.MinCol+1) * pitch,
				H: float64(region.MaxRow-region.MinRow+1) * pitch,
			}
			r.Fill(sr, 0, alpha(r.Theme.Primary, .18))
		}

		for row := firstRow; row <= lastRow; row++ {
			for col := firstCol; col <= lastCol; col++ {
				cell := g.cells[row*g.cols+col]
				if cell.Text == "" {
					continue
				}
				rect := Rect{X: ox + float64(col)*pitch, Y: oy + float64(row)*pitch, W: pitch, H: pitch}
				size := clamp(pitch*.55, 8, 20)
				ink := pixelGridTextInk(cell, r.Theme)
				r.clip(rect.Inset(1), 0, func() {
					r.Text(rect, cell.Text, size, 500, ink, true)
				})
			}
		}

		if !g.hideGrid && lineWidth > 0 {
			gridInk := alpha(r.Theme.Border, .8)
			for col := 1; col < g.cols; col++ {
				x := g.snap(ox + float64(col)*pitch)
				r.Fill(Rect{X: x, Y: oy, W: lineWidth, H: content.H}, 0, gridInk)
			}
			for row := 1; row < g.rows; row++ {
				y := g.snap(oy + float64(row)*pitch)
				r.Fill(Rect{X: ox, Y: y, W: content.W, H: lineWidth}, 0, gridInk)
			}
			r.Border(content, 0, lineWidth, gridInk)
		}

		cursor := Rect{X: ox + float64(g.cursor.Col)*pitch, Y: oy + float64(g.cursor.Row)*pitch, W: pitch, H: pitch}
		r.Border(cursor.Inset(1), 0, 2, r.Theme.Ring)
	})
}

func pixelGridTextInk(cell PixelGridCell, theme Theme) color.NRGBA {
	if cell.Color.A == 0 {
		return theme.Foreground
	}
	luminance := .2126*float64(cell.Color.R) + .7152*float64(cell.Color.G) + .0722*float64(cell.Color.B)
	if luminance > 140 {
		return rgb(0x0a0a0a)
	}
	return rgb(0xffffff)
}

func (g *PixelGrid) pointerEvent(e PointerEvent) bool {
	switch e.Phase {
	case PointerPress:
		p, ok := g.pointAtLocal(e.X, e.Y)
		if !ok {
			return false
		}
		g.dragging = true
		g.press = p
		g.doubleClick = g.lastValid && time.Since(g.lastRelease) <= 400*time.Millisecond && g.lastPoint == p && !e.Modifiers.Shift
		g.applyCursor(p, e.Modifiers.Shift)
		return true
	case PointerMove:
		if !g.dragging {
			return false
		}
		if p, ok := g.pointAtLocal(e.X, e.Y); ok {
			if p != g.press {
				g.doubleClick = false
			}
			g.applyCursor(p, true)
		}
		return true
	case PointerRelease:
		if !g.dragging {
			return false
		}
		g.dragging = false
		dragged := g.cursor != g.press
		activate := g.doubleClick && !dragged && g.press == g.cursor
		g.doubleClick = false
		if dragged {
			g.lastValid = false
		} else {
			g.lastRelease, g.lastPoint, g.lastValid = time.Now(), g.press, true
		}
		if activate {
			g.activate()
		}
		return true
	case PointerCancel:
		g.dragging = false
		g.doubleClick = false
		return true
	}
	return false
}

func (g *PixelGrid) pointAtLocal(x, y float64) (PixelGridPoint, bool) {
	b := g.ui.worldBounds(g.root)
	return g.pointAtIn(b, b.X+x, b.Y+y)
}

func (g *PixelGrid) pointAtIn(b Rect, x, y float64) (PixelGridPoint, bool) {
	if !b.Contains(x, y) {
		return PixelGridPoint{}, false
	}
	pitch := g.pitch()
	ox, oy := g.origin(b)
	content := Rect{X: ox, Y: oy, W: float64(g.cols) * pitch, H: float64(g.rows) * pitch}
	if !content.Contains(x, y) {
		return PixelGridPoint{}, false
	}
	p := PixelGridPoint{Row: int(math.Floor((y - oy) / pitch)), Col: int(math.Floor((x - ox) / pitch))}
	if !pixelGridPointIn(p, g.rows, g.cols) {
		return PixelGridPoint{}, false
	}
	return p, true
}

// hoverPointer inspects the hovered cell without consuming the pointer event.
func (g *PixelGrid) hoverPointer(ui *UI, _ *Widget, phase pointerPhase, x, y float64) bool {
	if phase != pointerMove || g.dragging {
		return false
	}
	p, ok := g.PointAt(x, y)
	if ok && ui.hit(x, y) != g.root {
		ok = false
	}
	if !ok {
		if g.hoveredValid {
			g.hoveredValid = false
			if g.onInspect != nil {
				ui.scrollHeard = true
				g.onInspect(PixelGridPoint{}, PixelGridCell{}, false)
			}
		}
		return false
	}
	if g.hoveredValid && g.hovered == p {
		return false
	}
	g.hovered, g.hoveredValid = p, true
	if g.onInspect != nil {
		cell, _ := g.Cell(p.Row, p.Col)
		ui.scrollHeard = true
		g.onInspect(p, cell, true)
	}
	return false
}

func (g *PixelGrid) key(key Key, mods Modifiers) bool {
	switch key {
	case KeyLeft:
		g.move(0, -1, mods.Shift)
		return true
	case KeyRight:
		g.move(0, 1, mods.Shift)
		return true
	case KeyUp:
		g.move(-1, 0, mods.Shift)
		return true
	case KeyDown:
		g.move(1, 0, mods.Shift)
		return true
	case KeyHome:
		if mods.Control || mods.Meta {
			g.moveTo(PixelGridPoint{}, mods.Shift)
		} else {
			g.moveTo(PixelGridPoint{g.cursor.Row, 0}, mods.Shift)
		}
		return true
	case KeyEnd:
		if mods.Control || mods.Meta {
			g.moveTo(PixelGridPoint{g.rows - 1, g.cols - 1}, mods.Shift)
		} else {
			g.moveTo(PixelGridPoint{g.cursor.Row, g.cols - 1}, mods.Shift)
		}
		return true
	case KeyPageUp:
		g.move(-max(1, g.visibleRows()), 0, mods.Shift)
		return true
	case KeyPageDown:
		g.move(max(1, g.visibleRows()), 0, mods.Shift)
		return true
	case KeyEnter:
		g.activate()
		return true
	case KeySpace:
		g.paintSelection()
		return true
	case KeyDelete, KeyBackspace:
		g.clearSelection()
		return true
	case KeyEscape:
		g.moveTo(g.cursor, false)
		return true
	case KeyA:
		if mods.Control || mods.Meta {
			g.SelectAll()
			g.notifySelect()
			return true
		}
	case KeyNumpadAdd, KeyNumpadEqual:
		_ = g.ZoomBy(1.25)
		return true
	case KeyNumpadSubtract:
		_ = g.ZoomBy(.8)
		return true
	case KeyNumpad0:
		_ = g.SetZoom(clamp(1, g.minZoom, g.maxZoom))
		return true
	}
	return false
}

func (g *PixelGrid) visibleRows() int {
	pitch := g.pitch()
	if pitch <= 0 {
		return 1
	}
	b := g.ui.worldBounds(g.root)
	return max(1, int(math.Floor(b.H/pitch)))
}

func (g *PixelGrid) move(rowDelta, colDelta int, extend bool) {
	p := PixelGridPoint{Row: clampInt(g.cursor.Row+rowDelta, 0, g.rows-1), Col: clampInt(g.cursor.Col+colDelta, 0, g.cols-1)}
	g.moveTo(p, extend)
}

func (g *PixelGrid) moveTo(p PixelGridPoint, extend bool) {
	p.Row, p.Col = clampInt(p.Row, 0, g.rows-1), clampInt(p.Col, 0, g.cols-1)
	g.cursor = p
	if !extend {
		g.anchor = p
	}
	g.selection = PixelGridRegion{
		MinRow: min(g.anchor.Row, p.Row), MinCol: min(g.anchor.Col, p.Col),
		MaxRow: max(g.anchor.Row, p.Row), MaxCol: max(g.anchor.Col, p.Col),
	}
	g.refreshAccessibleName()
	g.notifySelect()
}

func (g *PixelGrid) applyCursor(p PixelGridPoint, extend bool) {
	oldCursor, oldRegion := g.cursor, g.selection
	if !extend {
		g.anchor = p
	}
	g.cursor = p
	g.selection = PixelGridRegion{
		MinRow: min(g.anchor.Row, p.Row), MinCol: min(g.anchor.Col, p.Col),
		MaxRow: max(g.anchor.Row, p.Row), MaxCol: max(g.anchor.Col, p.Col),
	}
	g.refreshAccessibleName()
	if oldCursor != g.cursor || oldRegion != g.selection {
		g.notifySelect()
	}
}

func (g *PixelGrid) activate() {
	if g.onActivate != nil {
		g.onActivate(g.snapshot())
	}
}

func (g *PixelGrid) snapshot() PixelGridSelection {
	return PixelGridSelection{Cursor: g.cursor, Region: g.selection}
}

func (g *PixelGrid) notifySelect() {
	if g.onSelect != nil {
		g.onSelect(g.snapshot())
	}
}

func (g *PixelGrid) textInput(_ *UI, _ *Widget, text string, mods Modifiers) {
	if mods.Meta || mods.Control && !mods.Alt {
		return
	}
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r", " "), "\n", " ")
	if text == "" {
		return
	}
	if g.applyEdit(PixelGridText, g.cursor, text) && g.cursor.Col+1 < g.cols {
		g.moveTo(PixelGridPoint{g.cursor.Row, g.cursor.Col + 1}, false)
	}
}

func (g *PixelGrid) clearSelection() {
	g.editRegion(PixelGridClear)
}

func (g *PixelGrid) paintSelection() {
	g.editRegion(PixelGridPaint)
}

func (g *PixelGrid) editRegion(kind PixelGridEditKind) {
	for row := g.selection.MinRow; row <= g.selection.MaxRow; row++ {
		for col := g.selection.MinCol; col <= g.selection.MaxCol; col++ {
			g.applyEdit(kind, PixelGridPoint{row, col}, "")
		}
	}
}

func (g *PixelGrid) applyEdit(kind PixelGridEditKind, p PixelGridPoint, text string) bool {
	if g.onEdit == nil || !pixelGridPointIn(p, g.rows, g.cols) {
		return false
	}
	current := g.cells[p.Row*g.cols+p.Col]
	proposed := current
	switch kind {
	case PixelGridText:
		proposed.Text = text
	case PixelGridClear:
		proposed = PixelGridCell{}
	case PixelGridPaint:
		proposed.Color = g.currentInk()
	}
	next, ok := g.onEdit(PixelGridEdit{
		Kind: kind, Row: p.Row, Col: p.Col, Cell: proposed,
		Text: text, Ink: g.currentInk(), Selection: g.selection,
	})
	if !ok {
		return false
	}
	g.cells[p.Row*g.cols+p.Col] = next
	return true
}

func (g *PixelGrid) currentInk() color.NRGBA {
	if g.ink.A != 0 {
		return g.ink
	}
	if g.theme.Primary.A != 0 {
		return g.theme.Primary
	}
	return rgb(0x3a7bff)
}

func (g *PixelGrid) refreshAccessibleName() {
	base := g.label
	if base == "" {
		base = "Pixel grid"
	}
	if g.selection.CellCount() > 1 {
		g.root.Text = fmt.Sprintf("%s, rows %d to %d, columns %d to %d selected", base,
			g.selection.MinRow+1, g.selection.MaxRow+1, g.selection.MinCol+1, g.selection.MaxCol+1)
		return
	}
	g.root.Text = fmt.Sprintf("%s, row %d, column %d", base, g.cursor.Row+1, g.cursor.Col+1)
}
