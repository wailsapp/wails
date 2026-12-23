---
title: "仮想グリッド"
description: "仮想グリッドは、同じサイズの多数のカードを、収まる数だけ列に並べて表示し、ウィンドウのサイズ変更時に再配置します。仮想リストと同様に、画面上にあるカードだけを描画するため、数千件のコレクションでも高速に動作します。"
slug: "experimental/fluidui/reference/components/virtual-grid"
sourcePath: "experimental/fluidui/reference/components/virtual-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/virtual-grid-dark.webp?theme=dark" alt="色付きのプレビューとファイル名が表示された写真カードのグリッド。1枚のカードが選択され、その下の行に選択対象が示されている" width="827" height="516">
<img src="/assets/fluidui/reference/virtual-grid-light.webp?theme=light" alt="色付きのプレビューとファイル名が表示された写真カードのグリッド。1枚のカードが選択され、その下の行に選択対象が示されている" width="827" height="516">
</figure>

## 例

上の画像を描画したコードを次に示します。このコードは `Element` を返すため、ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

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

NewVirtualGrid は、表示されているカードだけを描画するレスポンシブグリッドです。Options.ID は id に置き換えられます。その \*VirtualGrid にアクセスするには Into を使用します。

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

VirtualGridOptions は、ビューポート内の行だけを描画するレスポンシブグリッドを設定します。カードはすべて同じサイズで、ビューポートのサイズ変更に応じて列に折り返され、安定した項目 ID で指定されます。アプリケーションがデータを保持し、カードを1枚ずつ描画するため、10万枚のカードを含むコレクションでも、処理コストはビューポートに表示される分だけです。

### GridItem

```go
type GridItem struct {
	ID   string
	Data any
}
```

GridItem は VirtualGrid 内の1枚のカードです。ID は一意かつ空でない必要があります。ID は更新後も維持される項目の安定した識別子であるため、コレクションを置き換えたり並べ替えたりしても、選択とフォーカスは同じカードに保持されます。Data の内容はグリッドには解釈されません。アプリケーションの Paint コールバックは、これを使用してカードを描画できます。

### GridItemState

```go
type GridItemState struct {
	Selected, Hovered, Focused bool
}
```

GridItemState は、カードの描画処理に渡される、そのカードに関する状態です。

### UI.AddVirtualGrid

```go
func (ui *UI) AddVirtualGrid(o VirtualGridOptions) (*VirtualGrid, error)
```

AddVirtualGrid は、レスポンシブな仮想化カードグリッドを追加します。

### VirtualGrid

```go
type VirtualGrid struct {
	// contains filtered or unexported fields
}
```

VirtualGrid は、必要に応じて描画される同じサイズのカードで構成された、単一選択かつキーボード操作可能なグリッドです。列はビューポートに合わせて再配置されます。すべてのメソッドは UI goroutine 上で呼び出す必要があります。

キーボード操作：矢印キーでグリッド内を移動します（Left/Right でカード1枚分、Up/Down で1行分）。Home/End で最初または最後のカードに移動し、Page Up/Down でビューポートの行数分移動します。Enter でアクティブ化し、Space で選択します。

#### メソッド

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

IDAt は、ウィンドウ座標で指定した点にあるカードを返します（カードがない場合は ""）。

```go
func (g *VirtualGrid) ItemBounds(id string) Rect
```

ItemBounds は、カードのビューポート内での矩形を返します（カードがビューポート外にある場合は空の矩形）。

```go
func (g *VirtualGrid) Reveal(id string)
```

Reveal は、カードがビューポート内に入るようにスクロールします。

```go
func (g *VirtualGrid) Root() *Widget
```

```go
func (g *VirtualGrid) Select(id string)
```

Select は ID でカードを選択して表示範囲内に移動します。"" を指定すると選択を解除します。OnSelect は呼び出しません。

```go
func (g *VirtualGrid) Selected() string
```

```go
func (g *VirtualGrid) SetItems(items []GridItem) error
```

SetItems はコレクションを置き換えます。選択、フォーカス、ホバーの各対象の ID が引き続き存在する場合、それらの状態は維持されます。コールバックは呼び出しません。無効または重複した ID がある場合、グリッドは変更されず、エラーを返します。

ターミナルでこの API を参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVirtualGrid` を実行します。
