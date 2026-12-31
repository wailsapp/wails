---
title: "버튼"
description: "버튼은 포인터, Enter 또는 Space로 누르면 동작을 실행합니다. 여섯 가지 변형이 있으며, 아이콘을 포함하거나 아이콘만 표시할 수 있습니다."
slug: "experimental/fluidui/reference/components/button"
sourcePath: "experimental/fluidui/reference/components/button.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/button-dark.webp?theme=dark" alt="버튼 일곱 개: Default, Secondary, Outline, Ghost, Destructive, 색상 텍스트로 표시된 Link, 흐리게 표시된 Disabled 버튼. 그다음에는 아이콘이 있는 버튼 행과 버튼을 누른 횟수를 나타내는 문장이 있습니다." width="772" height="270">
<img src="/assets/fluidui/reference/button-light.webp?theme=light" alt="버튼 일곱 개: Default, Secondary, Outline, Ghost, Destructive, 색상 텍스트로 표시된 Link, 흐리게 표시된 Disabled 버튼. 그다음에는 아이콘이 있는 버튼 행과 버튼을 누른 횟수를 나타내는 문장이 있습니다." width="772" height="270">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 이를 받는 창 트리의 어느 위치에든 배치할 수 있습니다.

```go
func buttonExample() fluidui.Element {
	presses := 0
	status := fluidui.NewText("Press any button", fluidui.TextProps{})
	press := func() {
		presses++
		status.Widget.Text = fmt.Sprintf("Pressed %d times", presses)
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("Default", fluidui.ButtonProps{OnClick: press}),
			fluidui.NewButton("Secondary", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: press}),
			fluidui.NewButton("Outline", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: press}),
			fluidui.NewButton("Ghost", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: press}),
			fluidui.NewButton("Destructive", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: press}),
			fluidui.NewButton("Link", fluidui.ButtonProps{Variant: fluidui.Link, OnClick: press}),
			fluidui.NewButton("Disabled", fluidui.ButtonProps{Disabled: true})),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("Download", fluidui.ButtonProps{Icons: fluidui.IconSlots{Leading: lucide.Download}, OnClick: press}),
			fluidui.NewButton("Next", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Trailing: lucide.ChevronRight}, OnClick: press}),
			// An icon-only button keeps its text as its tooltip and accessible name.
			fluidui.NewButton("Add", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, IconOnly: true, OnClick: press})),
		status)
}
```

## API

### NewButton

```go
func NewButton(text string, props ButtonProps) Element
```

NewButton은 text라는 레이블이 붙은 버튼으로, 포인터, Enter 또는 Space로 누르면 props.OnClick을 실행합니다. IconOnly를 사용하면 text가 툴팁이자 스크린 리더가 읽어 주는 이름이 됩니다.

### ButtonProps

```go
type ButtonProps struct {
	Variant  Variant
	Disabled bool
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square button. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly             bool
	Trigger, CloseTarget string
	OnClick              func()
}
```

ButtonProps는 동작을 구성합니다. Trigger는 오버레이를 열거나 접을 수 있는 요소의 상태를 전환하고, CloseTarget은 오버레이를 닫습니다. OnClick은 활성화된 후 실행됩니다.

### Variant

```go
type Variant string
```

Variant는 컨트롤의 모양을 선택합니다. 0 값은 Default와 같습니다.

```go
const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)
```

### IconSlots

```go
type IconSlots struct {
	Leading, Trailing lucide.Icon
	Options           IconOptions
	// contains filtered or unexported fields
}
```

IconSlots는 컴포넌트 텍스트의 앞뒤에 Lucide 아이콘을 배치합니다. 컴포넌트에 아이콘을 넣을 때 권장되는 방법입니다. 아이콘은 코드 컴파일 시 검사되는 lucide.Icon 형식의 값입니다. Element.Icon(name)은 문자열 이름을 사용해 같은 작업을 수행하며, NewIcon은 독립적으로 표시되는 아이콘을 만듭니다. 크기, 간격, 상태 색상, 비활성화 시 불투명도는 컴포넌트가 관리합니다. 아이콘만 표시하는 컨트롤을 만들려면 ButtonProps 또는 ToggleProps에 IconOnly를 설정하세요. Options는 레이블의 모양이 아니라 아이콘의 색상이나 획을 재정의합니다. 형식이 지정된 아이콘은 Renderer.DrawIcon과 마찬가지로 GPU IconBackend가 필요합니다.

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewButton`을 실행하세요.
