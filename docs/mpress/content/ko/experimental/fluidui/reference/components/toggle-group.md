---
title: "토글 그룹"
description: "토글 그룹은 서로 연관된 토글을 한 줄로 배치한 것입니다. 기본적으로 라디오 버튼처럼 한 번에 하나만 켤 수 있으며, Multiple을 사용하면 개수에 제한 없이 켤 수 있습니다."
slug: "experimental/fluidui/reference/components/toggle-group"
sourcePath: "experimental/fluidui/reference/components/toggle-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toggle-group-dark.webp?theme=dark" alt="아이콘이 있는 윤곽선형 토글 세 개(눌려 있고 색조가 적용된 왼쪽, 가운데, 오른쪽)가 연결된 행과 그 아래의 &#39;정렬: 왼쪽&#39; 문구, 그리고 굵게, 기울임꼴, 밑줄로 구성되며 굵게와 기울임꼴이 눌린 두 번째 행" width="439" height="217">
<img src="/assets/fluidui/reference/toggle-group-light.webp?theme=light" alt="아이콘이 있는 윤곽선형 토글 세 개(눌려 있고 색조가 적용된 왼쪽, 가운데, 오른쪽)가 연결된 행과 그 아래의 &#39;정렬: 왼쪽&#39; 문구, 그리고 굵게, 기울임꼴, 밑줄로 구성되며 굵게와 기울임꼴이 눌린 두 번째 행" width="439" height="217">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 어느 위치에나 넣을 수 있습니다.

```go
func toggleGroupExample() fluidui.Element {
	status := fluidui.NewText("Alignment: left", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		// A single-choice group behaves like a set of radio buttons.
		fluidui.NewToggleGroup(fluidui.ToggleGroupProps{
			Variant: fluidui.Outline,
			Values:  []string{"left"},
			Options: []fluidui.Choice{
				{Value: "left", Text: "Left", Icons: fluidui.IconSlots{Leading: lucide.TextAlignStart}},
				{Value: "center", Text: "Centre", Icons: fluidui.IconSlots{Leading: lucide.TextAlignCenter}},
				{Value: "right", Text: "Right", Icons: fluidui.IconSlots{Leading: lucide.TextAlignEnd}},
			},
			OnChange: func(values []string) {
				if len(values) > 0 {
					status.Widget.Text = "Alignment: " + values[0]
				}
			},
		}),
		status,
		// Multiple lets several be on at once.
		fluidui.NewToggleGroup(fluidui.ToggleGroupProps{
			Variant:  fluidui.Outline,
			Multiple: true,
			Values:   []string{"bold", "italic"},
			Options: []fluidui.Choice{
				{Value: "bold", Text: "Bold"},
				{Value: "italic", Text: "Italic"},
				{Value: "underline", Text: "Underline"},
			},
		}))
}
```

## API

### NewToggleGroup

```go
func NewToggleGroup(props ToggleGroupProps) Element
```

### ToggleGroupProps

```go
type ToggleGroupProps struct {
	Options            []Choice
	Values             []string
	Multiple, Disabled bool
	Variant            Variant
	// Spaced separates the segments with a gap, each fully rounded. By default
	// segments are attached and only the outer ends of the group are rounded.
	Spaced   bool
	OnChange func([]string)
}
```

### Choice

```go
type Choice struct {
	Value, Text string
	Disabled    bool
	// Icons place Lucide icons beside the label where the component draws them
	// (toggle groups); other components ignore it.
	Icons IconSlots
}
```

Choice는 상태가 유지되는 선택 그룹의 값 하나를 설명합니다.

### Variant

```go
type Variant string
```

Variant는 컨트롤의 모양을 선택합니다. 제로 값은 Default와 같습니다.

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

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용해 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToggleGroup`을 실행하세요.
