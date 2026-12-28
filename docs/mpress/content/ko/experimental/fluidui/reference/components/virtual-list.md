---
title: "가상 목록"
description: "가상 목록은 매우 긴 행 목록을 스크롤합니다. 애플리케이션이 데이터를 유지하고 한 번에 한 행씩 그리며, 화면에 표시되는 행만 그리므로 행이 십만 개여도 비용은 십여 개일 때와 다르지 않습니다."
slug: "experimental/fluidui/reference/components/virtual-list"
sourcePath: "experimental/fluidui/reference/components/virtual-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/virtual-list-dark.webp?theme=dark" alt="고정폭 글꼴로 표시된 번호가 매겨진 로그 행의 스크롤 목록과, 그 아래에서 어느 항목인지 알려 주는 줄" width="826" height="427">
<img src="/assets/fluidui/reference/virtual-list-light.webp?theme=light" alt="고정폭 글꼴로 표시된 번호가 매겨진 로그 행의 스크롤 목록과, 그 아래에서 어느 항목인지 알려 주는 줄" width="826" height="427">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에든 넣을 수 있습니다.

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

NewVirtualList는 긴 목록에서 보이는 행만 그립니다. Options.ID는 id로 대체됩니다. Into를 사용하여 해당 \*VirtualList에 접근하세요.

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

VirtualListOptions는 보이는 행만 그리는 목록을 구성합니다. 행은 인덱스로 지정합니다. 애플리케이션이 데이터를 유지하고 페인터가 한 번에 한 행씩 그리므로, 행이 십만 개인 목록도 뷰포트 크기만큼의 비용만 듭니다.

### VirtualRowState

```go
type VirtualRowState struct {
	Selected, Hovered, Focused bool
}
```

VirtualRowState는 행 페인터에 해당 행에 관해 전달되는 정보입니다.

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

VirtualList는 필요할 때 균일한 행을 그리는 단일 선택 방식의 키보드 탐색 가능 목록입니다. 모든 메서드는 UI 고루틴에서 호출해야 합니다.

#### 메서드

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

Reveal은 행이 뷰포트에 표시되도록 스크롤합니다.

```go
func (l *VirtualList) Root() *Widget
```

```go
func (l *VirtualList) RowAt(x, y float64) int
```

RowAt은 창 좌표계의 한 지점 아래에 있는 행을 반환하며, 행이 없으면 -1을 반환합니다.

```go
func (l *VirtualList) RowBounds(index int) Rect
```

RowBounds는 행의 뷰포트 사각형을 반환합니다. 행이 뷰포트 밖에 있으면 빈 사각형을 반환합니다.

```go
func (l *VirtualList) Select(index int)
```

Select는 OnSelect를 호출하지 않고 행을 선택하여 표시합니다(-1을 지정하면 선택을 해제합니다).

```go
func (l *VirtualList) Selected() int
```

```go
func (l *VirtualList) SetCount(count int)
```

SetCount는 행 수를 변경하며, 기존 선택 항목이 여전히 존재하면 선택을 유지합니다. 콜백은 호출하지 않습니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewVirtualList`을 실행하세요.
