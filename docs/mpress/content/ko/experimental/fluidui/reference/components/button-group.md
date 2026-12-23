---
title: "버튼 그룹"
description: "버튼 그룹은 서로 관련된 버튼을 하나의 분할 컨트롤로 결합하며, 버튼 사이에 선택적으로 구분선과 텍스트 레이블을 넣을 수 있습니다."
slug: "experimental/fluidui/reference/components/button-group"
sourcePath: "experimental/fluidui/reference/components/button-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/button-group-dark.webp?theme=dark" alt="얇은 구분선으로 나뉜 List, Grid, Board 보조 버튼 3개가 결합된 행, Zoom 레이블과 아이콘 전용 버튼 2개가 포함된 두 번째 결합 그룹, 그리고 Choose a layout이라는 문구가 있는 줄" width="322" height="214">
<img src="/assets/fluidui/reference/button-group-light.webp?theme=light" alt="얇은 구분선으로 나뉜 List, Grid, Board 보조 버튼 3개가 결합된 행, Zoom 레이블과 아이콘 전용 버튼 2개가 포함된 두 번째 결합 그룹, 그리고 Choose a layout이라는 문구가 있는 줄" width="322" height="214">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창의 트리에서 이를 받는 곳이라면 어디에나 넣을 수 있습니다.

```go
func buttonGroupExample() fluidui.Element {
	status := fluidui.NewText("Choose a layout", fluidui.TextProps{})
	pick := func(name string) func() { return func() { status.Widget.Text = name + " layout" } }
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		fluidui.NewButtonGroup(fluidui.ButtonGroupOptions{},
			fluidui.NewButton("List", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("List")}),
			fluidui.NewButtonGroupSeparator(fluidui.ButtonGroupSeparatorOptions{}),
			fluidui.NewButton("Grid", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("Grid")}).ID("grid"),
			fluidui.NewButtonGroupSeparator(fluidui.ButtonGroupSeparatorOptions{}),
			fluidui.NewButton("Board", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("Board")})),
		// A group can also hold plain text, and stack its buttons.
		fluidui.NewButtonGroup(fluidui.ButtonGroupOptions{},
			fluidui.NewButtonGroupText("Zoom"),
			fluidui.NewButton("Zoom out", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Minus}, IconOnly: true}),
			fluidui.NewButton("Zoom in", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, IconOnly: true})).ID("zoom"),
		status)
}
```

## API

### NewButtonGroup

```go
func NewButtonGroup(options ButtonGroupOptions, children ...Element) Element
```

NewButtonGroup은 서로 관련된 버튼을 하나의 컨트롤로 결합합니다. 자식은 테두리를 공유하며, 그룹의 바깥쪽 모서리만 둥글게 표시됩니다. 각 버튼은 자체 이벤트를 가지는 독립적인 Tab 정지 지점으로 유지됩니다. 자식으로 버튼, 토글, NewButtonGroupText 레이블, NewButtonGroupSeparator 구분선을 사용할 수 있으며, 중첩된 그룹은 자체 결합 상태를 유지합니다. Vertical은 자식을 세로로 쌓습니다.

### ButtonGroupOptions

```go
type ButtonGroupOptions struct {
	Vertical bool
}
```

ButtonGroupOptions는 직계 자식의 모서리와 테두리를 결합합니다. 중첩된 그룹은 8픽셀 간격으로 분리되며, 그 안에서 결합된 자식 상태를 유지합니다. 버튼은 일반적인 클릭 및 키보드 이벤트가 적용되는 독립적인 Tab 정지 지점으로 유지됩니다.

### NewButtonGroupSeparator

```go
func NewButtonGroupSeparator(options ButtonGroupSeparatorOptions) Element
```

NewButtonGroupSeparator는 자체 테두리가 없어 서로 구분되지 않는 변형의 버튼을 위해 그룹 내 버튼 사이에 넣는 얇은 구분선입니다.

### ButtonGroupSeparatorOptions

```go
type ButtonGroupSeparatorOptions struct {
	Horizontal bool
}
```

ButtonGroupSeparatorOptions는 그룹의 방향과 관계없이 기본적으로 세로 구분선을 사용합니다. 세로 그룹에 구분선을 넣으려면 Horizontal을 설정합니다.

### NewButtonGroupText

```go
func NewButtonGroupText(text string) Element
```

NewButtonGroupText는 단위나 옆에 있는 버튼의 캡션처럼 버튼 그룹 안에 표시하는 레이블입니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewButtonGroup`을 실행합니다.
