---
title: "토글"
description: "토글은 다시 누를 때까지 눌린 상태를 유지하는 버튼입니다. 굵은 텍스트처럼 켜기 또는 끄기 선택에 적합하며, 변경될 때마다 이를 알립니다."
slug: "experimental/fluidui/reference/components/toggle"
sourcePath: "experimental/fluidui/reference/components/toggle.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toggle-dark.webp?theme=dark" alt="한 줄에 나란히 배치된 윤곽선 토글 버튼 3개(Bold, 눌린 상태의 Italic, 아이콘만 있는 Underline)와 그 아래의 Bold가 꺼져 있다는 문구" width="368" height="137">
<img src="/assets/fluidui/reference/toggle-light.webp?theme=light" alt="한 줄에 나란히 배치된 윤곽선 토글 버튼 3개(Bold, 눌린 상태의 Italic, 아이콘만 있는 Underline)와 그 아래의 Bold가 꺼져 있다는 문구" width="368" height="137">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에나 넣을 수 있습니다.

```go
func toggleExample() fluidui.Element {
	status := fluidui.NewText("Bold is off", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
			fluidui.NewToggle("Bold", fluidui.ToggleProps{
				Variant: fluidui.Outline,
				Icons:   fluidui.IconSlots{Leading: lucide.Bold},
				OnChange: func(on bool) {
					if on {
						status.Widget.Text = "Bold is on"
					} else {
						status.Widget.Text = "Bold is off"
					}
				},
			}),
			fluidui.NewToggle("Italic", fluidui.ToggleProps{Variant: fluidui.Outline, Pressed: true, Icons: fluidui.IconSlots{Leading: lucide.Italic}}),
			fluidui.NewToggle("Underline", fluidui.ToggleProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Underline}, IconOnly: true})),
		status)
}
```

## API

### NewToggle

```go
func NewToggle(text string, props ToggleProps) Element
```

### ToggleProps

```go
type ToggleProps struct {
	Pressed, Disabled bool
	Variant           Variant
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square toggle. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly bool
	OnChange func(bool)
}
```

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

IconSlots는 컴포넌트 텍스트 앞뒤에 Lucide 아이콘을 배치합니다. 컴포넌트에 아이콘을 넣을 때 권장되는 방식입니다. 아이콘은 코드를 컴파일할 때 검사되는 형식화된 lucide.Icon 값입니다. Element.Icon(name)은 문자열 이름을 사용해 같은 작업을 수행하며, NewIcon은 독립적으로 표시되는 아이콘을 만듭니다. 크기, 간격, 상태 색상, 비활성화 상태의 불투명도는 컴포넌트가 관리합니다. 아이콘만 표시하는 컨트롤을 만들려면 ButtonProps 또는 ToggleProps에서 IconOnly를 설정하세요. Options는 레이블의 모양이 아니라 아이콘의 색상이나 획을 재정의합니다. 형식화된 아이콘에는 Renderer.DrawIcon과 마찬가지로 GPU IconBackend가 필요합니다.

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용해 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToggle`을 실행하세요.
