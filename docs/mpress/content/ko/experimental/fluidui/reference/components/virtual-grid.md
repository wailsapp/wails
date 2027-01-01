---
title: "가상 그리드"
description: "가상 그리드는 동일한 크기의 카드를 들어갈 수 있는 만큼 여러 열에 표시하고, 창 크기가 조정되면 카드를 다시 배치합니다. 가상 목록과 마찬가지로 화면에 보이는 카드만 그리므로 카드가 수천 개 있어도 빠르게 동작합니다."
slug: "experimental/fluidui/reference/components/virtual-grid"
sourcePath: "experimental/fluidui/reference/components/virtual-grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/virtual-grid-dark.webp?theme=dark" alt="각각 색상이 있는 미리 보기와 파일 이름이 포함된 사진 카드 그리드. 카드 하나가 선택되어 있고 아래 줄에 선택된 항목이 표시됨" width="827" height="516">
<img src="/assets/fluidui/reference/virtual-grid-light.webp?theme=light" alt="각각 색상이 있는 미리 보기와 파일 이름이 포함된 사진 카드 그리드. 카드 하나가 선택되어 있고 아래 줄에 선택된 항목이 표시됨" width="827" height="516">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에나 배치할 수 있습니다.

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

NewVirtualGrid는 보이는 카드만 그리는 반응형 그리드입니다. Options.ID는 id로 대체됩니다. 해당 \*VirtualGrid에 접근하려면 Into를 사용하세요.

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

VirtualGridOptions는 뷰포트 안의 행만 그리는 반응형 그리드를 구성합니다. 카드의 크기는 모두 같고, 뷰포트 크기가 조정되면 여러 열로 다시 배치되며, 안정적인 항목 ID로 식별됩니다. 애플리케이션이 데이터를 보관하고 한 번에 카드 하나를 그리므로 카드가 십만 개 있어도 뷰포트에 표시되는 만큼의 비용만 듭니다.

### GridItem

```go
type GridItem struct {
	ID   string
	Data any
}
```

GridItem은 VirtualGrid의 카드 하나입니다. ID는 고유하고 비어 있지 않아야 합니다. ID는 업데이트 전반에 걸쳐 항목을 안정적으로 식별하므로 컬렉션을 교체하거나 순서를 변경해도 선택 항목과 포커스가 같은 카드에 유지됩니다. Data의 내용은 그리드에서 해석하지 않으며, 애플리케이션의 Paint 콜백에서 이를 사용해 카드를 렌더링할 수 있습니다.

### GridItemState

```go
type GridItemState struct {
	Selected, Hovered, Focused bool
}
```

GridItemState는 카드 페인터에 해당 카드의 상태를 알려 주는 값입니다.

### UI.AddVirtualGrid

```go
func (ui *UI) AddVirtualGrid(o VirtualGridOptions) (*VirtualGrid, error)
```

AddVirtualGrid는 반응형 가상화 카드 그리드를 추가합니다.

### VirtualGrid

```go
type VirtualGrid struct {
	// contains filtered or unexported fields
}
```

VirtualGrid는 필요할 때 그리는 동일한 형태의 카드로 구성된 단일 선택 그리드이며, 키보드로 탐색할 수 있습니다. 뷰포트에 맞춰 열이 재배치됩니다. 모든 메서드는 UI 고루틴에서 호출해야 합니다.

키보드: 화살표 키로 그리드 안을 이동합니다(왼쪽/오른쪽은 카드 하나씩, 위쪽/아래쪽은 행 하나씩 이동). Home/End는 첫 번째/마지막 카드로 이동하고, Page Up/Down은 뷰포트에 표시되는 행만큼 이동하며, Enter는 활성화하고 Space는 선택합니다.

#### 메서드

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

IDAt은 창 좌표의 한 지점 아래에 있는 카드입니다(카드가 없으면 "").

```go
func (g *VirtualGrid) ItemBounds(id string) Rect
```

ItemBounds는 카드의 뷰포트 사각형입니다(카드가 뷰포트 밖에 있으면 빈 사각형).

```go
func (g *VirtualGrid) Reveal(id string)
```

Reveal은 카드를 스크롤하여 뷰포트 안으로 가져옵니다.

```go
func (g *VirtualGrid) Root() *Widget
```

```go
func (g *VirtualGrid) Select(id string)
```

Select는 ID로 카드를 선택하고 뷰포트에 표시합니다. ""을 지정하면 선택이 해제됩니다. OnSelect는 호출하지 않습니다.

```go
func (g *VirtualGrid) Selected() string
```

```go
func (g *VirtualGrid) SetItems(items []GridItem) error
```

SetItems는 컬렉션을 교체하며, 선택 항목, 포커스 및 호버 항목의 ID가 여전히 존재하면 해당 상태를 유지합니다. 콜백은 호출하지 않습니다. 유효하지 않거나 중복된 ID가 있으면 그리드를 변경하지 않고 오류를 반환합니다.

터미널에서 이 API를 확인하려면 위의 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVirtualGrid`을 실행하세요.
