---
title: "Pixel grid"
description: "A pixel grid is a zoomable grid of colored cells, for pixel art, sprite editors and small tables of values. Cells stay crisp at every zoom, and the app can allow or reject edits."
slug: "experimental/fluidui/reference/components/pixel-grid"
sourcePath: "experimental/fluidui/reference/components/pixel-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pixel-grid-dark.webp?theme=dark" alt="A grid of cells in which red cells form a heart, with a line below saying which row and column is under the pointer" width="828" height="415">
<img src="/assets/fluidui/reference/pixel-grid-light.webp?theme=light" alt="A grid of cells in which red cells form a heart, with a line below saying which row and column is under the pointer" width="828" height="415">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func pixelGridExample() fluidui.Element {
	status := fluidui.NewText("pixel-status", "Hover or choose a cell", fluidui.TextProps{})
	// A heart, one character a cell.
	art := []string{
		"..##..##..",
		".########.",
		".########.",
		".########.",
		"..######..",
		"...####...",
		"....##....",
	}
	cells := make([]fluidui.PixelGridCell, 0, len(art)*len(art[0]))
	for _, row := range art {
		for _, c := range row {
			cell := fluidui.PixelGridCell{}
			if c == '#' {
				cell.Color = fluidui.RGB(0xe11d48)
			}
			cells = append(cells, cell)
		}
	}
	return fluidui.NewFlex("pixels-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPixelGrid("sprite", fluidui.PixelGridOptions{
			Rows: len(art), Cols: len(art[0]),
			CellSize: 28,
			Cells:    cells,
			Label:    "Heart sprite",
			Flex:     &fluidui.FlexStyle{Height: fluidui.Px(230)},
			OnInspect: func(p fluidui.PixelGridPoint, _ fluidui.PixelGridCell, ok bool) {
				if ok {
					status.Widget.Text = fmt.Sprintf("Row %d, column %d", p.Row+1, p.Col+1)
				}
			},
		}),
		status)
}
```

## API

### NewPixelGrid

```go
func NewPixelGrid(id string, o PixelGridOptions) Element
```

NewPixelGrid is a grid of paintable cells. Rows and Cols must be positive. Options.ID is replaced by id. Use Into to reach its \*PixelGrid.

### PixelGridOptions

```go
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
```

PixelGridOptions configures a two-dimensional, zoomable cell grid.

The grid is painted from top-left when its content exceeds the widget and is centered when it fits. Cell positions and sizes are snapped to the renderer's device pixel grid, so boundaries stay crisp at every zoom level and display density instead of accumulating fractional seams. Cells is row-major and may be shorter than Rows\*Cols; the remaining cells are empty.

### PixelGridCell

```go
type PixelGridCell struct {
	Color color.NRGBA
	Text  string
}
```

PixelGridCell is one addressable cell in a PixelGrid. Color is the cell fill; a zero alpha leaves the grid background visible. Text is painted centered and is also reported for inspection, which lets the same grid show pixel art and small data values.

### PixelGridPoint

```go
type PixelGridPoint struct{ Row, Col int }
```

PixelGridPoint addresses a cell with zero-based row and column indexes.

### PixelGridSelection

```go
type PixelGridSelection struct {
	Cursor PixelGridPoint
	Region PixelGridRegion
}
```

PixelGridSelection is the cursor and selection reported to callbacks. The cursor is always inside the region.

### UI.AddPixelGrid

```go
func (ui *UI) AddPixelGrid(o PixelGridOptions) (*PixelGrid, error)
```

AddPixelGrid adds a pixel-cell grid to the UI. PixelGridOptions.Rows and Cols must be positive; invalid options leave the UI unchanged.

### PixelGrid

```go
type PixelGrid struct {
	// contains filtered or unexported fields
}
```

PixelGrid is a retained, application-controlled cell grid. It owns the cell buffer and selection, paints with the theme, and routes edits through OnEdit so the application decides which changes take effect. All methods belong on the application's update goroutine.

Keyboard: arrows move the cursor, Shift+arrows extend the selection, Home/End move to a row edge (Ctrl/Cmd+Home/End move to a grid corner), Page Up/Down move by a viewport, and Escape collapses the selection. Enter activates, Space paints the selection with the current ink, Delete/Backspace clears it, and Ctrl/Cmd+A selects all. Numpad +/− zoom and Numpad 0 resets the zoom to 1. Typing text is delivered as a PixelGridText edit.

#### Methods

```go
func (g *PixelGrid) Cell(row, col int) (PixelGridCell, bool)
```

Cell returns a copy of one cell.

```go
func (g *PixelGrid) CellAt(x, y float64) (PixelGridPoint, PixelGridCell, bool)
```

CellAt resolves a window point to its cell and cell value.

```go
func (g *PixelGrid) CellBounds(p PixelGridPoint) Rect
```

CellBounds returns the window rectangle of a cell. It returns a zero rectangle for a point outside the grid.

```go
func (g *PixelGrid) Cells() []PixelGridCell
```

Cells returns a copy of the row-major cell buffer.

```go
func (g *PixelGrid) Cols() int
```

```go
func (g *PixelGrid) Cursor() PixelGridPoint
```

Cursor returns the current cursor cell.

```go
func (g *PixelGrid) Ink() color.NRGBA
```

Ink returns the configured paint colour. A zero alpha means the theme primary.

```go
func (g *PixelGrid) PointAt(x, y float64) (PixelGridPoint, bool)
```

PointAt resolves a window point to a cell. Points in the margin around a centered grid, or outside the widget, do not identify a cell.

```go
func (g *PixelGrid) Root() *Widget
```

Root returns the grid's retained widget.

```go
func (g *PixelGrid) Rows() int
```

Rows and Cols return the grid dimensions.

```go
func (g *PixelGrid) SelectAll()
```

SelectAll selects every cell. It does not call OnSelect.

```go
func (g *PixelGrid) Selection() PixelGridRegion
```

Selection returns the current inclusive selection region.

```go
func (g *PixelGrid) SetCell(row, col int, cell PixelGridCell) error
```

SetCell replaces one cell. It does not invoke OnEdit.

```go
func (g *PixelGrid) SetCells(cells []PixelGridCell) error
```

SetCells replaces the row-major buffer. A shorter slice clears the remaining cells; more cells than Rows\*Cols is an error. It does not invoke OnEdit.

```go
func (g *PixelGrid) SetCursor(p PixelGridPoint) error
```

SetCursor moves the cursor and collapses the selection. It does not call OnSelect.

```go
func (g *PixelGrid) SetInk(c color.NRGBA)
```

SetInk changes the colour used by Space and application paint edits. A zero alpha selects the theme primary colour.

```go
func (g *PixelGrid) SetSelection(region PixelGridRegion) error
```

SetSelection applies an inclusive region and puts the cursor on its bottom-right cell. It does not call OnSelect.

```go
func (g *PixelGrid) SetZoom(zoom float64) error
```

SetZoom changes the zoom factor. It returns an error outside MinZoom/MaxZoom and reports accepted changes through OnZoom.

```go
func (g *PixelGrid) Zoom() float64
```

Zoom returns the requested zoom factor. Pitch is snapped to the renderer's device pixel grid, so the drawn cell size can differ by less than one pixel.

```go
func (g *PixelGrid) ZoomBy(factor float64) error
```

ZoomBy multiplies the current zoom by factor, clamped to the configured range, and reports the accepted value through OnZoom.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPixelGrid`, with any name above.
