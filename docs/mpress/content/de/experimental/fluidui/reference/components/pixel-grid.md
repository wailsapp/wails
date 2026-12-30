---
title: "Pixelraster"
description: "Ein Pixelraster ist ein zoombares Raster aus farbigen Zellen für Pixelgrafiken, Sprite-Editoren und kleine Wertetabellen. Die Zellen bleiben bei jeder Zoomstufe scharf, und die Anwendung kann Änderungen zulassen oder ablehnen."
slug: "experimental/fluidui/reference/components/pixel-grid"
sourcePath: "experimental/fluidui/reference/components/pixel-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pixel-grid-dark.webp?theme=dark" alt="Ein Zellenraster, in dem rote Zellen ein Herz bilden, mit einer Zeile darunter, die angibt, über welcher Zeile und Spalte sich der Zeiger befindet" width="828" height="415">
<img src="/assets/fluidui/reference/pixel-grid-light.webp?theme=light" alt="Ein Zellenraster, in dem rote Zellen ein Herz bilden, mit einer Zeile darunter, die angibt, über welcher Zeile und Spalte sich der Zeiger befindet" width="828" height="415">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung gezeichnet hat. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func pixelGridExample() fluidui.Element {
	status := fluidui.NewText("Hover or choose a cell", fluidui.TextProps{})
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
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPixelGrid(fluidui.PixelGridOptions{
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
func NewPixelGrid(o PixelGridOptions) Element
```

NewPixelGrid ist ein Raster aus bemalbaren Zellen. Rows und Cols müssen positiv sein. Options.ID wird durch id ersetzt. Verwenden Sie Into, um auf das zugehörige \*PixelGrid zuzugreifen.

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

PixelGridOptions konfiguriert ein zweidimensionales, zoombares Zellenraster.

Wenn der Inhalt größer als das Widget ist, wird das Raster von links oben aus gezeichnet; passt er hinein, wird es zentriert. Positionen und Größen der Zellen werden am Geräteraster des Renderers ausgerichtet. Dadurch bleiben die Begrenzungen bei jeder Zoomstufe und Anzeigedichte scharf, statt durch Bruchteile verursachte Fugen anzusammeln. Cells ist zeilenweise angeordnet und darf kürzer als Rows\*Cols sein; die übrigen Zellen sind leer.

### PixelGridCell

```go
type PixelGridCell struct {
	Color color.NRGBA
	Text  string
}
```

PixelGridCell ist eine einzelne adressierbare Zelle in einem PixelGrid. Color ist die Füllfarbe der Zelle; bei einem Alphawert von null bleibt der Rasterhintergrund sichtbar. Text wird zentriert gezeichnet und außerdem zur Inspektion gemeldet, sodass dasselbe Raster sowohl Pixelgrafiken als auch kleine Datenwerte darstellen kann.

### PixelGridPoint

```go
type PixelGridPoint struct{ Row, Col int }
```

PixelGridPoint adressiert eine Zelle mit nullbasierten Zeilen- und Spaltenindizes.

### PixelGridSelection

```go
type PixelGridSelection struct {
	Cursor PixelGridPoint
	Region PixelGridRegion
}
```

PixelGridSelection enthält den Cursor und die Auswahl, die an Callbacks gemeldet werden. Der Cursor befindet sich immer innerhalb des Bereichs.

### UI.AddPixelGrid

```go
func (ui *UI) AddPixelGrid(o PixelGridOptions) (*PixelGrid, error)
```

AddPixelGrid fügt der Benutzeroberfläche ein Pixelzellenraster hinzu. PixelGridOptions.Rows und Cols müssen positiv sein; bei ungültigen Optionen bleibt die Benutzeroberfläche unverändert.

### PixelGrid

```go
type PixelGrid struct {
	// contains filtered or unexported fields
}
```

PixelGrid ist ein beibehaltenes, von der Anwendung gesteuertes Zellenraster. Es verwaltet den Zellenpuffer und die Auswahl, zeichnet mit dem Theme und leitet Änderungen über OnEdit weiter, sodass die Anwendung entscheidet, welche Änderungen wirksam werden. Alle Methoden müssen in der Aktualisierungs-Goroutine der Anwendung ausgeführt werden.

Tastatur: Die Pfeiltasten bewegen den Cursor, Umschalt+Pfeiltasten erweitern die Auswahl, Pos1/Ende bewegen ihn an einen Zeilenrand (Strg/Befehl+Pos1/Ende an eine Rasterecke), Bild auf/ab bewegt ihn um einen Ansichtsbereich und Escape reduziert die Auswahl auf den Cursor. Eingabe aktiviert, die Leertaste bemalt die Auswahl mit der aktuellen Malfarbe, Entf/Rücktaste löscht sie und Strg/Befehl+A wählt alles aus. Ziffernblock +/− steuert den Zoom, und Ziffernblock 0 setzt ihn auf 1 zurück. Eingegebener Text wird als PixelGridText-Änderung übermittelt.

#### Methoden

```go
func (g *PixelGrid) Cell(row, col int) (PixelGridCell, bool)
```

Cell gibt eine Kopie einer Zelle zurück.

```go
func (g *PixelGrid) CellAt(x, y float64) (PixelGridPoint, PixelGridCell, bool)
```

CellAt ordnet einen Fensterpunkt seiner Zelle und deren Wert zu.

```go
func (g *PixelGrid) CellBounds(p PixelGridPoint) Rect
```

CellBounds gibt das Fensterrechteck einer Zelle zurück. Für einen Punkt außerhalb des Rasters gibt die Methode ein Nullrechteck zurück.

```go
func (g *PixelGrid) Cells() []PixelGridCell
```

Cells gibt eine Kopie des zeilenweise angeordneten Zellenpuffers zurück.

```go
func (g *PixelGrid) Cols() int
```

```go
func (g *PixelGrid) Cursor() PixelGridPoint
```

Cursor gibt die aktuelle Cursorzelle zurück.

```go
func (g *PixelGrid) Ink() color.NRGBA
```

Ink gibt die konfigurierte Malfarbe zurück. Ein Alphawert von null bezeichnet die Primärfarbe des Themes.

```go
func (g *PixelGrid) PointAt(x, y float64) (PixelGridPoint, bool)
```

PointAt ordnet einen Fensterpunkt einer Zelle zu. Punkte im Rand um ein zentriertes Raster oder außerhalb des Widgets bezeichnen keine Zelle.

```go
func (g *PixelGrid) Root() *Widget
```

Root gibt das beibehaltene Widget des Rasters zurück.

```go
func (g *PixelGrid) Rows() int
```

Rows und Cols geben die Abmessungen des Rasters zurück.

```go
func (g *PixelGrid) SelectAll()
```

SelectAll wählt jede Zelle aus. Die Methode ruft OnSelect nicht auf.

```go
func (g *PixelGrid) Selection() PixelGridRegion
```

Selection gibt den aktuellen inklusiven Auswahlbereich zurück.

```go
func (g *PixelGrid) SetCell(row, col int, cell PixelGridCell) error
```

SetCell ersetzt eine Zelle. Die Methode ruft OnEdit nicht auf.

```go
func (g *PixelGrid) SetCells(cells []PixelGridCell) error
```

SetCells ersetzt den zeilenweise angeordneten Puffer. Ein kürzerer Slice löscht die übrigen Zellen; mehr Zellen als Rows\*Cols führen zu einem Fehler. Die Methode ruft OnEdit nicht auf.

```go
func (g *PixelGrid) SetCursor(p PixelGridPoint) error
```

SetCursor bewegt den Cursor und reduziert die Auswahl auf ihn. Die Methode ruft OnSelect nicht auf.

```go
func (g *PixelGrid) SetInk(c color.NRGBA)
```

SetInk ändert die Farbe, die von der Leertaste und Maländerungen der Anwendung verwendet wird. Ein Alphawert von null wählt die Primärfarbe des Themes aus.

```go
func (g *PixelGrid) SetSelection(region PixelGridRegion) error
```

SetSelection wendet einen inklusiven Bereich an und setzt den Cursor auf dessen Zelle unten rechts. Die Methode ruft OnSelect nicht auf.

```go
func (g *PixelGrid) SetZoom(zoom float64) error
```

SetZoom ändert den Zoomfaktor. Außerhalb von MinZoom/MaxZoom gibt die Methode einen Fehler zurück; akzeptierte Änderungen meldet sie über OnZoom.

```go
func (g *PixelGrid) Zoom() float64
```

Zoom gibt den angeforderten Zoomfaktor zurück. Pitch wird am Geräteraster des Renderers ausgerichtet, sodass die gezeichnete Zellengröße um weniger als ein Pixel abweichen kann.

```go
func (g *PixelGrid) ZoomBy(factor float64) error
```

ZoomBy multipliziert den aktuellen Zoom mit factor, begrenzt ihn auf den konfigurierten Bereich und meldet den akzeptierten Wert über OnZoom.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPixelGrid` mit einem der oben genannten Namen aus.
