---
title: "Virtuelle Liste"
description: "Eine virtuelle Liste ermöglicht das Scrollen durch eine sehr lange Liste von Zeilen. Sie verwalten die Daten und zeichnen jeweils eine Zeile; dabei werden nur die auf dem Bildschirm sichtbaren Zeilen gezeichnet. Daher verursacht eine Liste mit hunderttausend Zeilen nicht mehr Aufwand als eine mit einem Dutzend."
slug: "experimental/fluidui/reference/components/virtual-list"
sourcePath: "experimental/fluidui/reference/components/virtual-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/virtual-list-dark.webp?theme=dark" alt="Eine scrollbare Liste nummerierter Protokollzeilen in einer nichtproportionalen Schrift mit einer Zeile darunter, die angibt, welche" width="826" height="427">
<img src="/assets/fluidui/reference/virtual-list-light.webp?theme=light" alt="Eine scrollbare Liste nummerierter Protokollzeilen in einer nichtproportionalen Schrift mit einer Zeile darunter, die angibt, welche" width="826" height="427">
</figure>

## Beispiel

Dies ist der Code, der die Abbildung oben gezeichnet hat. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func virtualListExample() fluidui.Element {
	status := fluidui.NewText("Choose a line", fluidui.TextProps{})
	const count = 100000
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewVirtualList(fluidui.VirtualListOptions{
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
		}).ID("log"),
		status)
}
```

## API

### NewVirtualList

```go
func NewVirtualList(o VirtualListOptions) Element
```

NewVirtualList zeichnet nur die sichtbaren Zeilen einer langen Liste. Options.ID wird durch id ersetzt. Verwenden Sie Into, um auf die zugehörige \*VirtualList zuzugreifen.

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

VirtualListOptions konfiguriert eine Liste, die nur ihre sichtbaren Zeilen zeichnet. Die Zeilen werden über ihren Index adressiert. Die Anwendung verwaltet die Daten, und die Zeichenfunktion zeichnet jeweils eine Zeile. Daher verursacht eine Liste mit hunderttausend Zeilen nicht mehr Aufwand als ihr Viewport.

### VirtualRowState

```go
type VirtualRowState struct {
	Selected, Hovered, Focused bool
}
```

VirtualRowState enthält die Informationen, die eine Zeichenfunktion über die zu zeichnende Zeile erhält.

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

VirtualList ist eine per Tastatur navigierbare Liste einheitlicher, bei Bedarf gezeichneter Zeilen, in der jeweils nur eine Zeile ausgewählt werden kann. Alle Methoden müssen in der UI-Goroutine ausgeführt werden.

#### Methoden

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

Reveal scrollt eine Zeile in den Viewport.

```go
func (l *VirtualList) Root() *Widget
```

```go
func (l *VirtualList) RowAt(x, y float64) int
```

RowAt gibt die Zeile unter einem Punkt in Fensterkoordinaten zurück oder -1, wenn dort keine Zeile liegt.

```go
func (l *VirtualList) RowBounds(index int) Rect
```

RowBounds gibt das Viewport-Rechteck einer Zeile zurück. Für eine Zeile außerhalb des Viewports ist es leer.

```go
func (l *VirtualList) Select(index int)
```

Select wählt eine Zeile aus und macht sie sichtbar, ohne OnSelect aufzurufen. -1 hebt die Auswahl auf.

```go
func (l *VirtualList) Selected() int
```

```go
func (l *VirtualList) SetCount(count int)
```

SetCount ändert die Anzahl der Zeilen und behält die Auswahl bei, sofern die ausgewählte Zeile weiterhin vorhanden ist. Callbacks werden nicht aufgerufen.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVirtualList` mit einem beliebigen der oben genannten Namen aus.
