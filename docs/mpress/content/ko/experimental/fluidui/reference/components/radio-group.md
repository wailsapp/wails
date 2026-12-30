---
title: "라디오 그룹"
description: "라디오 그룹은 여러 옵션 중 정확히 하나를 선택할 수 있게 합니다. 화살표 키로 옵션 사이를 이동할 수 있으며, 개별 옵션을 비활성화할 수 있습니다."
slug: "experimental/fluidui/reference/components/radio-group"
sourcePath: "experimental/fluidui/reference/components/radio-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/radio-group-dark.webp?theme=dark" alt="라디오 옵션 4개인 Starter(선택됨), Pro, Team, 흐리게 표시된 Enterprise와 그 아래의 Plan: Starter 문구" width="178" height="262">
<img src="/assets/fluidui/reference/radio-group-light.webp?theme=light" alt="라디오 옵션 4개인 Starter(선택됨), Pro, Team, 흐리게 표시된 Enterprise와 그 아래의 Plan: Starter 문구" width="178" height="262">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디든 배치할 수 있습니다.

```go
func radioGroupExample() fluidui.Element {
	status := fluidui.NewText("Plan: Starter", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewRadioGroup(fluidui.RadioGroupProps{
			Value: "starter",
			Options: []fluidui.Choice{
				{Value: "starter", Text: "Starter"},
				{Value: "pro", Text: "Pro"},
				{Value: "team", Text: "Team"},
				{Value: "enterprise", Text: "Enterprise", Disabled: true},
			},
			OnChange: func(plan string) { status.Widget.Text = "Plan: " + plan },
		}).ID("plan"),
		status)
}
```

## API

### NewRadioGroup

```go
func NewRadioGroup(props RadioGroupProps) Element
```

NewRadioGroup은 모든 옵션에 라디오 컨트롤과 읽기 쉬운 레이블을 제공합니다. 그룹 상태와 키보드 탐색에는 기존 라디오 상호작용 모델을 사용합니다.

### RadioGroupProps

```go
type RadioGroupProps struct {
	Options  []Choice
	Value    string
	Disabled bool
	OnChange func(string)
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

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용해 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewRadioGroup`을 실행하세요.
