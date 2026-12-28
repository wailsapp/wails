---
title: "虛擬清單"
description: "虛擬清單可捲動瀏覽非常長的資料列清單。資料由您保留，並逐列繪製；只有畫面上的資料列會被繪製，因此十萬列的成本不會高於十幾列。"
slug: "experimental/fluidui/reference/components/virtual-list"
sourcePath: "experimental/fluidui/reference/components/virtual-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/virtual-list-dark.webp?theme=dark" alt="以等寬字型顯示的可捲動編號記錄行清單，下方有一行文字指出目前是哪一行" width="826" height="427">
<img src="/assets/fluidui/reference/virtual-list-light.webp?theme=light" alt="以等寬字型顯示的可捲動編號記錄行清單，下方有一行文字指出目前是哪一行" width="826" height="427">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回`Element`，您可以將其放在視窗樹接受此類項目的任何位置。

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

NewVirtualList 只繪製長清單中可見的資料列。Options.ID 會由 id 取代。使用 Into 取得其\*VirtualList。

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

VirtualListOptions 用於設定只繪製可見資料列的清單。資料列以索引定址；應用程式保留資料，繪製器一次繪製一列，因此十萬列清單的成本不會高於其檢視區。

### VirtualRowState

```go
type VirtualRowState struct {
	Selected, Hovered, Focused bool
}
```

VirtualRowState 是提供給資料列繪製器、用來描述其資料列的資訊。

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

VirtualList 是可使用鍵盤瀏覽、按需繪製統一高度資料列的單選清單。所有方法都必須在 UI goroutine 上執行。

#### 方法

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

Reveal 會捲動資料列，使其進入檢視區。

```go
func (l *VirtualList) Root() *Widget
```

```go
func (l *VirtualList) RowAt(x, y float64) int
```

RowAt 會傳回視窗座標中指定點下方的資料列；若沒有資料列，則傳回 -1。

```go
func (l *VirtualList) RowBounds(index int) Rect
```

RowBounds 會傳回資料列在檢視區中的矩形範圍（資料列位於檢視區外時為空矩形）。

```go
func (l *VirtualList) Select(index int)
```

Select 會選取並顯示資料列（-1 會清除選取），且不會叫用 OnSelect。

```go
func (l *VirtualList) Selected() int
```

```go
func (l *VirtualList) SetCount(count int)
```

SetCount 會變更資料列數量；若選取的資料列仍然存在，則保留選取狀態。它不會叫用回呼。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVirtualList`。
