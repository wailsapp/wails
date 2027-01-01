---
title: "인스펙터 목록"
description: "인스펙터 목록은 브라우저 개발자 도구와 같은 형식으로 이름이 지정된 값을 표시합니다. 각 행에는 값을 끄는 체크박스, 색상 견본, 취소선이 표시된 값, 오른쪽의 소스를 포함할 수 있습니다."
slug: "experimental/fluidui/reference/components/inspector-list"
sourcePath: "experimental/fluidui/reference/components/inspector-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/inspector-list-dark.webp?theme=dark" alt="button.primary의 CSS 선언 목록. 각 선언에는 체크박스, 이름, 값, 소스 줄이 있으며, 한 색상에는 파란색 견본이 표시되고 한 선언에는 취소선이 그어져 있음" width="794" height="211">
<img src="/assets/fluidui/reference/inspector-list-light.webp?theme=light" alt="button.primary의 CSS 선언 목록. 각 선언에는 체크박스, 이름, 값, 소스 줄이 있으며, 한 색상에는 파란색 견본이 표시되고 한 선언에는 취소선이 그어져 있음" width="794" height="211">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이면 어디든 넣을 수 있습니다.

```go
func inspectorListExample() fluidui.Element {
	ink := fluidui.RGB(0x2563eb)
	return fluidui.NewInspectorList(fluidui.InspectorListOptions{
		NameWidth: 120,
		Flex:      &fluidui.FlexStyle{Height: fluidui.Px(140)},
		Rows: []fluidui.InspectorRow{
			{ID: "selector", Kind: fluidui.InspectorValue, Plain: true, Name: "button.primary {"},
			{ID: "display", Name: "display", Value: "flex", Checkable: true, Checked: true, Trailing: "app.css:12"},
			{ID: "padding", Name: "padding", Value: "8px 16px", Checkable: true, Checked: true, Trailing: "app.css:13"},
			{ID: "color", Name: "color", Value: "#2563eb", Swatch: &ink, Checkable: true, Checked: true, Trailing: "app.css:14"},
			{ID: "border", Name: "border", Value: "1px solid", Checkable: true, Strike: true, Trailing: "app.css:15"},
			{ID: "end", Plain: true, Name: "}"},
		},
	})
}
```

## API

### NewInspectorList

```go
func NewInspectorList(o InspectorListOptions) Element
```

NewInspectorList는 인스펙터가 선택된 항목의 속성을 표시하듯 이름과 값의 목록을 표시하며, 행을 끄거나 펼치거나 색상을 지정하거나 행에 작업을 수행할 수 있습니다. Options.ID는 id로 대체됩니다. Into를 사용하여 해당 \*InspectorList에 접근합니다.

### InspectorListOptions

```go
type InspectorListOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Rows       []InspectorRow
	// RowHeight (20) and FontSize (12) in logical pixels.
	RowHeight, FontSize float64
	// FontFamily defaults to monospace for inspector compatibility.
	FontFamily FontFamily
	// NameWidth aligns values in a column when nonzero.
	NameWidth                     float64
	OnSelect, OnActivate, OnHover func(id string)
	// OnToggle reports a press on a row's checkbox, with the state it asks for;
	// OnSwatch a press on its colour swatch, with the swatch's rectangle.
	OnToggle func(id string, checked bool)
	OnSwatch func(id string, swatch Rect)
	// OnExpand reports a press on an expandable row's disclosure triangle.
	OnExpand func(id string)
	// OnAction reports a press on a row's Action button.
	OnAction func(id string)
	// OnKey sees keys for the selected row before the list's own navigation;
	// return true to consume one (Left and Right to close and open a row).
	OnKey func(id string, key Key, mods Modifiers) bool
}
```

### InspectorRow

```go
type InspectorRow struct {
	ID         string
	Kind       InspectorRowKind
	Name       string
	Value      string
	ValueSpans []TextSpan
	// Trailing is painted right-aligned and muted (a source, a count).
	Trailing string
	// Strike crosses the declaration out; Muted dims it; Important marks it.
	Strike, Muted, Important bool
	// Swatch paints a colour square before the value.
	Swatch *color.NRGBA
	// Checkable rows show a checkbox in the gutter on hover and selection, and
	// always when unchecked: a declaration that can be switched off.
	Checkable, Checked bool
	// Plain draws Name without the colon after it: a row that is not a property.
	Plain bool
	// FontFamily overrides the list's face for this row.
	FontFamily FontFamily
	// Color, when set, colours the row's text instead of the property colours.
	Color  *color.NRGBA
	Indent int
	// Action is a small button at the right end of the row (OnAction receives its press).
	Action string
	// Syntax colours Value as a JavaScript value would be: strings, numbers,
	// keywords, element tags and property names each in their own colour.
	Syntax bool
	// MutedName draws Name in the muted ink (an array index, a prototype).
	MutedName bool
	// Expandable rows show a disclosure triangle (Expanded: open).
	Expandable, Expanded bool
}
```

InspectorRow는 속성 목록의 한 행입니다.

### InspectorRowKind

```go
type InspectorRowKind uint8
```

InspectorRowKind는 속성 목록 행의 종류입니다.

```go
const (
	InspectorValue  InspectorRowKind = iota // Name: Value
	InspectorHeader                         // a section title, with an optional muted Value and Trailing text
	InspectorNote                           // one muted line (Name)
	InspectorSpacer                         // an empty row
)
```

### UI.AddInspectorList

```go
func (ui *UI) AddInspectorList(o InspectorListOptions) (*InspectorList, error)
```

AddInspectorList는 NewInspectorList와 AddTree처럼 UI에 인스펙터 목록을 추가합니다.

### InspectorList

```go
type InspectorList struct {
	// contains filtered or unexported fields
}
```

InspectorList는 섹션 헤더, 펼치기/접기, 취소선, 색상 견본을 지원하는 이름/값 행의 가상화 목록으로, 스타일 또는 계산된 값 창과 같은 형태입니다. 모든 메서드는 UI 고루틴에서 호출해야 합니다.

#### 메서드

```go
func (p *InspectorList) Hovered() string
```

```go
func (p *InspectorList) Reveal(id string)
```

Reveal은 행이 보이도록 스크롤합니다.

```go
func (p *InspectorList) Root() *Widget
```

```go
func (p *InspectorList) RowBounds(id string) Rect
```

RowBounds는 뷰포트에서 행이 차지하는 사각형입니다(표시되지 않을 때는 비어 있음).

```go
func (p *InspectorList) Rows() []InspectorRow
```

```go
func (p *InspectorList) Select(id string)
```

Select는 OnSelect를 호출하지 않고 ID로 행을 선택한 후, 해당 행이 보이도록 스크롤합니다.

```go
func (p *InspectorList) Selected() string
```

```go
func (p *InspectorList) SetRows(rows []InspectorRow)
```

SetRows는 행을 교체하며 ID를 기준으로 선택 상태를 유지합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 지정하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInspectorList`을 실행합니다.
