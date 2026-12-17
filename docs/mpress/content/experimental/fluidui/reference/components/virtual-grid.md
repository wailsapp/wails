---
title: "Virtual grid"
description: "A virtual grid shows many equal-sized cards in as many columns as fit, and wraps them again when the window is resized. Like the virtual list it paints only the cards on screen, so a collection of thousands stays quick."
slug: "experimental/fluidui/reference/components/virtual-grid"
sourcePath: "experimental/fluidui/reference/components/virtual-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/virtual-grid-dark.webp?theme=dark" alt="A grid of photo cards, each with a coloured preview and a file name, one card selected and a line below saying which" width="827" height="516">
<img src="/assets/fluidui/reference/virtual-grid-light.webp?theme=light" alt="A grid of photo cards, each with a coloured preview and a file name, one card selected and a line below saying which" width="827" height="516">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func virtualGridExample() fluidui.Element {
	status := fluidui.NewText("grid-status", "Choose a photo", fluidui.TextProps{})
	var photos []fluidui.GridItem
	for i := range 5000 {
		photos = append(photos, fluidui.GridItem{ID: fmt.Sprintf("IMG_%04d", i+1)})
	}
	return fluidui.NewFlex("cards-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewVirtualGrid("photos", fluidui.VirtualGridOptions{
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
func NewVirtualGrid(id string, o VirtualGridOptions) Element
```

NewVirtualGrid is a responsive grid that paints only the visible cards. Options.ID is replaced by id. Use Into to reach its \*VirtualGrid.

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

VirtualGridOptions configure a responsive grid that paints only the rows in its viewport. Cards are equal-sized, wrap into columns as the viewport resizes, and are addressed by stable item ID. The application keeps the data and paints one card at a time, so a collection of a hundred thousand cards costs no more than its viewport.

### GridItem

```go
type GridItem struct {
	ID   string
	Data any
}
```

GridItem is one card in a VirtualGrid. ID must be unique and non-empty: it is the item's stable identity across updates, so replacing or reordering the collection keeps the selection and focus on the same card. Data is opaque to the grid; the application's Paint callback can use it to render the card.

### GridItemState

```go
type GridItemState struct {
	Selected, Hovered, Focused bool
}
```

GridItemState is what a card painter is told about its card.

### UI.AddVirtualGrid

```go
func (ui *UI) AddVirtualGrid(o VirtualGridOptions) (*VirtualGrid, error)
```

AddVirtualGrid adds a responsive, virtualised card grid.

### VirtualGrid

```go
type VirtualGrid struct {
	// contains filtered or unexported fields
}
```

VirtualGrid is a single-select, keyboard-navigable grid of uniform cards painted on demand. Columns reflow with the viewport. All methods belong on the UI goroutine.

Keyboard: the arrow keys move through the grid (Left/Right by one card, Up/Down by one row), Home/End jump to the first and last card, Page Up/Down move by a viewport of rows, Enter activates and Space selects.

#### Methods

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

IDAt is the card under a point in window coordinates ("" for none).

```go
func (g *VirtualGrid) ItemBounds(id string) Rect
```

ItemBounds is the viewport rectangle of a card (empty for a card outside it).

```go
func (g *VirtualGrid) Reveal(id string)
```

Reveal scrolls a card into the viewport.

```go
func (g *VirtualGrid) Root() *Widget
```

```go
func (g *VirtualGrid) Select(id string)
```

Select selects a card by ID and reveals it; "" clears the selection. It does not invoke OnSelect.

```go
func (g *VirtualGrid) Selected() string
```

```go
func (g *VirtualGrid) SetItems(items []GridItem) error
```

SetItems replaces the collection, keeping the selection, focus and hover when their IDs still exist. It does not invoke callbacks. Invalid or duplicate IDs leave the grid unchanged and return an error.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVirtualGrid`, with any name above.
