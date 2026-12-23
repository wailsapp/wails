---
title: "虛擬網格"
description: "虛擬網格會以容得下的欄數顯示大量大小相同的卡片，並在視窗調整大小時重新換行。它和虛擬清單一樣，只繪製螢幕上的卡片，因此即使有數千個項目也能維持快速運作。"
slug: "experimental/fluidui/reference/components/virtual-grid"
sourcePath: "experimental/fluidui/reference/components/virtual-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/virtual-grid-dark.webp?theme=dark" alt="由相片卡片組成的網格，每張卡片都有彩色預覽和檔案名稱，其中一張卡片已選取，下方一行顯示所選的是哪一張" width="827" height="516">
<img src="/assets/fluidui/reference/virtual-grid-light.webp?theme=light" alt="由相片卡片組成的網格，每張卡片都有彩色預覽和檔案名稱，其中一張卡片已選取，下方一行顯示所選的是哪一張" width="827" height="516">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，您可以將它放在視窗樹中任何接受此類項目的位置。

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

NewVirtualGrid 是只繪製可見卡片的響應式網格。Options.ID 會由 id 取代。使用 Into 取得其\*VirtualGrid。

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

VirtualGridOptions 用於設定只繪製其視區內各列的響應式網格。卡片大小相同，會在視區調整大小時重新排列成多欄，並透過穩定的項目 ID 定址。應用程式會保留資料，並一次繪製一張卡片，因此十萬張卡片的集合所需成本不會高於其視區。

### GridItem

```go
type GridItem struct {
	ID   string
	Data any
}
```

GridItem 是 VirtualGrid 中的一張卡片。ID 必須唯一且不得為空：它是項目在更新過程中的穩定識別資訊，因此取代集合或重新排序後，選取狀態與焦點仍會留在同一張卡片上。資料對網格而言是不透明的；應用程式的 Paint 回呼可以使用它來算繪卡片。

### GridItemState

```go
type GridItemState struct {
	Selected, Hovered, Focused bool
}
```

GridItemState 是提供給卡片繪製器的卡片狀態資訊。

### UI.AddVirtualGrid

```go
func (ui *UI) AddVirtualGrid(o VirtualGridOptions) (*VirtualGrid, error)
```

AddVirtualGrid 會新增一個響應式的虛擬化卡片網格。

### VirtualGrid

```go
type VirtualGrid struct {
	// contains filtered or unexported fields
}
```

VirtualGrid 是可使用鍵盤導覽、依需要繪製一致大小卡片的單選網格。各欄會隨視區重新排列。所有方法都必須在 UI goroutine 上執行。

鍵盤操作：方向鍵可在網格中移動（向左鍵/向右鍵移動一張卡片，向上鍵/向下鍵移動一列），Home/End 跳至第一張及最後一張卡片，Page Up/Page Down 以一個視區的列數為單位移動，Enter 會啟用卡片，空白鍵則會選取卡片。

#### 方法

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

IDAt 會傳回視窗座標中某個點下方的卡片（若無卡片則為 ""）。

```go
func (g *VirtualGrid) ItemBounds(id string) Rect
```

ItemBounds 是卡片在視區中的矩形範圍（若卡片位於視區外則為空）。

```go
func (g *VirtualGrid) Reveal(id string)
```

Reveal 會捲動以將卡片移入視區。

```go
func (g *VirtualGrid) Root() *Widget
```

```go
func (g *VirtualGrid) Select(id string)
```

Select 會依 ID 選取卡片並將其移入視區；"" 會清除選取。它不會叫用 OnSelect。

```go
func (g *VirtualGrid) Selected() string
```

```go
func (g *VirtualGrid) SetItems(items []GridItem) error
```

SetItems 會取代集合；若選取、焦點及游標停留項目的 ID 仍然存在，便會保留這些狀態。它不會叫用回呼。ID 無效或重複時，網格會維持不變並傳回錯誤。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVirtualGrid`，並使用上方任一名稱。
