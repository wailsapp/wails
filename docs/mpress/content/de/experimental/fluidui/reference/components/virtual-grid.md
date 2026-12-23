---
title: "Virtuelles Raster"
description: "Ein virtuelles Raster zeigt viele gleich große Karten in so vielen Spalten an, wie Platz finden, und ordnet sie bei einer Größenänderung des Fensters erneut um. Wie die virtuelle Liste zeichnet es nur die auf dem Bildschirm sichtbaren Karten, sodass auch eine Sammlung mit Tausenden von Karten schnell bleibt."
slug: "experimental/fluidui/reference/components/virtual-grid"
sourcePath: "experimental/fluidui/reference/components/virtual-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/virtual-grid-dark.webp?theme=dark" alt="Ein Raster aus Fotokarten, jeweils mit einer farbigen Vorschau und einem Dateinamen, wobei eine Karte ausgewählt ist und eine Zeile darunter angibt, welche" width="827" height="516">
<img src="/assets/fluidui/reference/virtual-grid-light.webp?theme=light" alt="Ein Raster aus Fotokarten, jeweils mit einer farbigen Vorschau und einem Dateinamen, wobei eine Karte ausgewählt ist und eine Zeile darunter angibt, welche" width="827" height="516">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das überall eingefügt werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func virtualGridExample() fluidui.Element {
	status := fluidui.NewText("Choose a photo", fluidui.TextProps{})
	var photos []fluidui.GridItem
	for i := range 5000 {
		photos = append(photos, fluidui.GridItem{ID: fmt.Sprintf("IMG_%04d", i+1)})
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewVirtualGrid(fluidui.VirtualGridOptions{
			Items:        photos,
			MinItemWidth: 120,
			ItemHeight:   90,
			Gap:          10,
			Label:        "Photos",
			Flex:         &fluidui.FlexStyle{Height: fluidui.Px(300)},
			// Paint draws one card. The grid fits as many columns as the width allows.
			Paint: func(r *fluidui.Renderer, item fluidui.GridItem, index int, b fluidui.Rect, s fluidui.GridItemState) {
				fill := r.Theme.Card
				if s.Selected {
					fill = r.Theme.Accent
				}
				r.Fill(b, 8, fill)
				r.Border(b, 8, 1, r.Theme.Border)
				swatch := fluidui.Rect{X: b.X + 8, Y: b.Y + 8, W: b.W - 16, H: b.H - 38}
				r.Fill(swatch, 4, r.Theme.Chart[index%len(r.Theme.Chart)])
				r.Text(fluidui.Rect{X: b.X + 8, Y: b.Y + b.H - 26, W: b.W - 16, H: 20}, item.ID, 12, 500, r.Theme.Foreground, false)
			},
			OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
		}),
		status)
}
```

## API

### NewVirtualGrid

```go
func NewVirtualGrid(o VirtualGridOptions) Element
```

NewVirtualGrid ist ein responsives Raster, das nur die sichtbaren Karten zeichnet. Options.ID wird durch id ersetzt. Mit Into greifen Sie auf das zugehörige \*VirtualGrid zu.

### VirtualGridOptions

```go
type VirtualGridOptions struct {
	ID, Parent string
	// AccessibleLabel names each painted item; IDs are the fallback.
	AccessibleLabel func(item GridItem, index int) string
	Bounds          Rect
	Flex            *FlexStyle
	// MinItemWidth (180), ItemHeight (140) and Gap (12) are logical pixels.
	// The column count is the most columns of at least MinItemWidth that fit,
	// with the row width shared equally between them.
	MinItemWidth, ItemHeight, Gap float64
	// FixedItemSize keeps intentional image/pixel-card dimensions unchanged.
	FixedItemSize bool
	Items         []GridItem
	// Paint draws one card into b. It must only paint: no UI mutation.
	Paint func(r *Renderer, item GridItem, index int, b Rect, s GridItemState)
	// Background paints the viewport behind the cards (optional).
	Background func(r *Renderer, b Rect)
	// Empty is painted centred when there are no items ("No items").
	Empty string
	// OnSelect reports a card the user selected by pointer or keyboard,
	// OnActivate a card the user pressed Enter on or double-clicked, OnHover
	// the card under the pointer ("" when it leaves the cards).
	OnSelect, OnActivate, OnHover func(id string)
	// OnPress sees a primary press on a card before selection, with the
	// pointer relative to that card; return true to consume it (no selection,
	// no activation): a checkbox or a button inside the card.
	OnPress func(id string, x, y float64) bool
	// OnKey sees keys for the focused card before the grid's own navigation;
	// return true to consume the key.
	OnKey func(id string, key Key, mods Modifiers) bool
	// FontFamily scopes the card painter's text (MonospaceFont for code).
	FontFamily FontFamily
	// Label names the grid for accessibility adapters.
	Label string
}
```

VirtualGridOptions konfiguriert ein responsives Raster, das nur die Zeilen in seinem Viewport zeichnet. Die Karten sind gleich groß, werden bei einer Größenänderung des Viewports auf Spalten umgebrochen und über stabile Element-IDs adressiert. Die Anwendung verwaltet die Daten und zeichnet jeweils nur eine Karte, sodass eine Sammlung mit hunderttausend Karten nicht mehr Ressourcen benötigt als ihr Viewport.

### GridItem

```go
type GridItem struct {
	ID   string
	Data any
}
```

GridItem ist eine Karte in einem VirtualGrid. ID muss eindeutig und darf nicht leer sein: Sie ist die stabile Identität des Elements über Aktualisierungen hinweg, sodass Auswahl und Fokus beim Ersetzen oder Umsortieren der Sammlung auf derselben Karte bleiben. Data ist für das Raster undurchsichtig; der Paint-Callback der Anwendung kann damit die Karte rendern.

### GridItemState

```go
type GridItemState struct {
	Selected, Hovered, Focused bool
}
```

GridItemState enthält die Informationen, die eine Zeichenfunktion über ihre Karte erhält.

### UI.AddVirtualGrid

```go
func (ui *UI) AddVirtualGrid(o VirtualGridOptions) (*VirtualGrid, error)
```

AddVirtualGrid fügt ein responsives, virtualisiertes Kartenraster hinzu.

### VirtualGrid

```go
type VirtualGrid struct {
	// contains filtered or unexported fields
}
```

VirtualGrid ist ein per Tastatur navigierbares Raster aus einheitlichen, bei Bedarf gezeichneten Karten mit Einzelauswahl. Die Spalten werden entsprechend dem Viewport neu angeordnet. Alle Methoden müssen in der UI-Goroutine ausgeführt werden.

Tastatur: Die Pfeiltasten bewegen die Auswahl durch das Raster (Links/Rechts um eine Karte, Auf/Ab um eine Zeile), Pos1/Ende springen zur ersten beziehungsweise letzten Karte, Bild auf/Bild ab bewegen sie um einen Viewport voller Zeilen, die Eingabetaste aktiviert und die Leertaste wählt aus.

#### Methoden

```go
func (g *VirtualGrid) Columns() int
```

```go
func (g *VirtualGrid) Count() int
```

```go
func (g *VirtualGrid) Focused() string
```

```go
func (g *VirtualGrid) Hovered() string
```

```go
func (g *VirtualGrid) IDAt(x, y float64) string
```

IDAt gibt die Karte unter einem Punkt in Fensterkoordinaten zurück ("", wenn dort keine liegt).

```go
func (g *VirtualGrid) ItemBounds(id string) Rect
```

ItemBounds gibt das Viewport-Rechteck einer Karte zurück (leer, wenn die Karte außerhalb des Viewports liegt).

```go
func (g *VirtualGrid) Reveal(id string)
```

Reveal scrollt eine Karte in den Viewport.

```go
func (g *VirtualGrid) Root() *Widget
```

```go
func (g *VirtualGrid) Select(id string)
```

Select wählt eine Karte anhand ihrer ID aus und scrollt sie in den Viewport; "" hebt die Auswahl auf. OnSelect wird dabei nicht aufgerufen.

```go
func (g *VirtualGrid) Selected() string
```

```go
func (g *VirtualGrid) SetItems(items []GridItem) error
```

SetItems ersetzt die Sammlung und behält Auswahl, Fokus und Hover-Zustand bei, sofern die jeweiligen IDs noch vorhanden sind. Callbacks werden dabei nicht aufgerufen. Ungültige oder doppelte IDs lassen das Raster unverändert und geben einen Fehler zurück.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVirtualGrid` mit einem beliebigen der oben genannten Namen aus.
