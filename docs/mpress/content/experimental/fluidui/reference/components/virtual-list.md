---
title: "Virtual list"
description: "A virtual list scrolls through a very long list of rows. You keep the data and paint one row at a time, and only the rows on screen are painted, so a hundred thousand rows cost no more than a dozen."
slug: "experimental/fluidui/reference/components/virtual-list"
sourcePath: "experimental/fluidui/reference/components/virtual-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/virtual-list-dark.webp?theme=dark" alt="A scrolling list of numbered log lines in a monospaced face with a line below saying which one" width="826" height="427">
<img src="/assets/fluidui/reference/virtual-list-light.webp?theme=light" alt="A scrolling list of numbered log lines in a monospaced face with a line below saying which one" width="826" height="427">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func virtualListExample() fluidui.Element {
	status := fluidui.NewText("list-status", "Choose a line", fluidui.TextProps{})
	const count = 100000
	return fluidui.NewFlex("list-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewVirtualList("log", fluidui.VirtualListOptions{
			Count:      count,
			RowHeight:  24,
			FontFamily: fluidui.MonospaceFont,
			Flex:       &fluidui.FlexStyle{Height: fluidui.Px(240)},
			// Paint draws one row. Only the rows on screen are ever painted.
			Paint: func(r *fluidui.Renderer, index int, b fluidui.Rect, s fluidui.VirtualRowState) {
				if s.Selected {
					r.Fill(b, 4, r.Theme.Accent)
				} else if s.Hovered {
					r.Fill(b, 4, r.Theme.Secondary)
				}
				line := fluidui.Rect{X: b.X + 10, Y: b.Y, W: b.W - 20, H: b.H}
				r.Text(line, fmt.Sprintf("%06d  request handled in %d ms", index+1, 3+index%40), 13, 400, r.Theme.Foreground, false)
			},
			OnSelect: func(index int) { status.Widget.Text = fmt.Sprintf("Line %d of %d", index+1, count) },
		}),
		status)
}
```

## API

### NewVirtualList

```go
func NewVirtualList(id string, o VirtualListOptions) Element
```

NewVirtualList paints only the visible rows of a long list. Options.ID is replaced by id. Use Into to reach its \*VirtualList.

### VirtualListOptions

```go
type VirtualListOptions struct {
	ID, Parent string
	// AccessibleLabel names each painted row without inspecting pixels.
	AccessibleLabel func(index int) string
	Bounds          Rect
	Flex            *FlexStyle
	RowHeight       float64 // defaults to 22 logical pixels, following text scale
	FixedRowHeight  bool    // keep row height independent of accessibility text scale
	Count           int
	// Paint draws row index into b. It must only paint: no UI mutation.
	Paint func(r *Renderer, index int, b Rect, s VirtualRowState)
	// Background paints the viewport behind the rows (optional).
	Background func(r *Renderer, b Rect)
	// OnSelect reports a row the user selected by pointer or keyboard,
	// OnActivate a row the user pressed Enter on or double-clicked, OnHover
	// the row under the pointer (-1 when it leaves the rows).
	OnSelect, OnActivate, OnHover func(index int)
	// OnPress sees a primary press on a row before selection, with the pointer
	// in window coordinates; return true to consume it (no selection, no
	// activation): a checkbox or a swatch inside the row.
	OnPress func(index int, x, y float64) bool
	// OnKey sees keys for the focused row before the list's own navigation;
	// return true to consume the key.
	OnKey func(index int, key Key, mods Modifiers) bool
	// FontFamily scopes the row painter's text (MonospaceFont for code).
	FontFamily FontFamily
}
```

VirtualListOptions configure a list that paints only its visible rows. The rows are addressed by index; the application keeps the data and the painter draws one row at a time, so a list of a hundred thousand rows costs no more than its viewport.

### VirtualRowState

```go
type VirtualRowState struct {
	Selected, Hovered, Focused bool
}
```

VirtualRowState is what a row painter is told about its row.

### UI.AddVirtualList

```go
func (ui *UI) AddVirtualList(o VirtualListOptions) (*VirtualList, error)
```

### VirtualList

```go
type VirtualList struct {
	// contains filtered or unexported fields
}
```

VirtualList is a single-select, keyboard-navigable list of uniform rows painted on demand. All methods belong on the UI goroutine.

#### Methods

```go
func (l *VirtualList) Count() int
```

```go
func (l *VirtualList) Focused() int
```

```go
func (l *VirtualList) Hovered() int
```

```go
func (l *VirtualList) Reveal(index int)
```

Reveal scrolls a row into the viewport.

```go
func (l *VirtualList) Root() *Widget
```

```go
func (l *VirtualList) RowAt(x, y float64) int
```

RowAt is the row under a point in window coordinates, -1 for none.

```go
func (l *VirtualList) RowBounds(index int) Rect
```

RowBounds is the viewport rectangle of a row (empty for a row outside it).

```go
func (l *VirtualList) Select(index int)
```

Select selects and reveals a row (-1 clears) without invoking OnSelect.

```go
func (l *VirtualList) Selected() int
```

```go
func (l *VirtualList) SetCount(count int)
```

SetCount changes the number of rows, keeping the selection when it still exists. It does not invoke callbacks.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVirtualList`, with any name above.
