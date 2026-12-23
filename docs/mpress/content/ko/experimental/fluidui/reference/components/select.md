---
title: "선택"
description: "선택 컨트롤은 선택된 옵션을 버튼에 표시하고 팝업에 옵션 목록을 표시합니다. 그룹, 아이콘 및 키보드 검색을 지원합니다."
slug: "experimental/fluidui/reference/components/select"
sourcePath: "experimental/fluidui/reference/components/select.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/select-dark.webp?theme=dark" alt="Banana가 선택된 선택 컨트롤 아래에 팝업이 열려 있고 Apple, Banana(체크됨), Cherry 및 Grape가 나열된 모습" width="436" height="312">
<img src="/assets/fluidui/reference/select-light.webp?theme=light" alt="Banana가 선택된 선택 컨트롤 아래에 팝업이 열려 있고 Apple, Banana(체크됨), Cherry 및 Grape가 나열된 모습" width="436" height="312">
</figure>

## 예제

위 그림을 그리는 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에든 넣을 수 있습니다.

```go
func selectExample() fluidui.Element {
	status := fluidui.NewText("Pick a fruit", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(260)},
		fluidui.NewSelect(fluidui.SelectProps{
			Placeholder: "Select a fruit",
			Value:       "banana",
			Options: []fluidui.SelectOption{
				{Value: "apple", Label: "Apple"},
				{Value: "banana", Label: "Banana"},
				{Value: "cherry", Label: "Cherry"},
				{Value: "grape", Label: "Grape"},
			},
			OnChange: func(fruit string) { status.Widget.Text = "You picked " + fruit },
		}).ID("fruit"),
		status)
}
```

## API

### NewSelect

```go
func NewSelect(props SelectProps) Element
```

### SelectProps

```go
type SelectProps struct {
	Value, Placeholder string
	Options            []SelectOption
	Disabled, Invalid  bool
	// PopupAnimation overrides the entrance of this select's menu.
	PopupAnimation PopupAnimation
	OnChange       func(string)
}
```

### SelectOption

```go
type SelectOption struct {
	Value, Label string
	// Icons occupies the label row; selection marks, shortcuts and submenu arrows retain their own slots.
	Icons    IconSlots
	Disabled bool
	Kind     MenuItemKind
	Checked  bool
	Group    string
	Variant  Variant
	// Children turn an action into a submenu trigger. Values are unique across
	// the whole menu tree so Click and Change identify a single item.
	Children     []SelectOption
	SubmenuWidth float64
	Shortcut     string
	Inset        bool
}
```

SelectOption은 Go에 전달되는 값과 화면에 표시되는 레이블을 분리합니다.

### UI.OpenSelect

```go
func (ui *UI) OpenSelect(id string) error
```

OpenSelect는 활성화된 선택 컨트롤의 목록을 엽니다. PopupBounds를 사용하면 트리거 아래에 배치되는 기본 위치를 재정의할 수 있으며, 옵션은 높이가 32px인 행으로 표시됩니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSelect`을 실행하세요.
