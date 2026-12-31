---
title: "仮想リスト"
description: "仮想リストでは、非常に長い行リストをスクロールできます。データはアプリケーション側で保持し、一度に1行ずつ描画します。画面上の行だけが描画されるため、10万行でも十数行を表示する場合と同程度のコストで済みます。"
slug: "experimental/fluidui/reference/components/virtual-list"
sourcePath: "experimental/fluidui/reference/components/virtual-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/virtual-list-dark.webp?theme=dark" alt="等幅フォントで表示された番号付きログ行のスクロールリスト。下にはどの行かを示す1行がある" width="826" height="427">
<img src="/assets/fluidui/reference/virtual-list-light.webp?theme=light" alt="等幅フォントで表示された番号付きログ行のスクロールリスト。下にはどの行かを示す1行がある" width="826" height="427">
</figure>

## 例

上の画像を描画したコードです。`Element`を返すため、ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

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

NewVirtualList は、長いリストの表示されている行だけを描画します。Options.ID は id に置き換えられます。Into を使用すると、その \*VirtualList にアクセスできます。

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

VirtualListOptions は、表示されている行だけを描画するリストを構成します。行はインデックスで指定します。データはアプリケーション側で保持し、ペインターが一度に1行ずつ描画するため、10万行のリストでもビューポート分のコストしかかかりません。

### VirtualRowState

```go
type VirtualRowState struct {
	Selected, Hovered, Focused bool
}
```

VirtualRowState は、行ペインターに渡される対象行の情報です。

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

VirtualList は、必要に応じて描画される均一な行から成る、単一選択式でキーボード操作可能なリストです。すべてのメソッドは UI goroutine で呼び出す必要があります。

#### メソッド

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

Reveal は、行がビューポート内に表示されるようにスクロールします。

```go
func (l *VirtualList) Root() *Widget
```

```go
func (l *VirtualList) RowAt(x, y float64) int
```

RowAt は、ウィンドウ座標で指定した点の下にある行を返します。該当する行がない場合は -1 を返します。

```go
func (l *VirtualList) RowBounds(index int) Rect
```

RowBounds は、行のビューポート内での矩形を返します（ビューポート外の行の場合は空です）。

```go
func (l *VirtualList) Select(index int)
```

Select は、OnSelect を呼び出さずに行を選択して表示します（-1 を指定すると選択を解除します）。

```go
func (l *VirtualList) Selected() int
```

```go
func (l *VirtualList) SetCount(count int)
```

SetCount は行数を変更し、選択中の行が引き続き存在する場合は選択を維持します。コールバックは呼び出しません。

ターミナルでこの API を参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVirtualList` を実行します。
