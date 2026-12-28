---
title: "계획 카드"
description: "계획 카드는 에이전트가 작업을 시작하기 전에 제안하는 계획을 Markdown으로 표시합니다. 헤더 메뉴에는 계획과 관련된 작업이 있으며, 하단 버튼을 사용하면 계속 계획하거나 계획을 실행할 수 있습니다."
slug: "experimental/fluidui/reference/components/plan-card"
sourcePath: "experimental/fluidui/reference/components/plan-card.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/plan-card-dark.webp?theme=dark" alt="제목, 번호가 매겨진 세 단계, 헤더의 메뉴 버튼, ‘계속 계획하기’ 및 ‘계획 실행’ 버튼과 그 아래 상태 줄이 있는 계획 카드" width="828" height="362">
<img src="/assets/fluidui/reference/plan-card-light.webp?theme=light" alt="제목, 번호가 매겨진 세 단계, 헤더의 메뉴 버튼, ‘계속 계획하기’ 및 ‘계획 실행’ 버튼과 그 아래 상태 줄이 있는 계획 카드" width="828" height="362">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에나 넣을 수 있습니다.

```go
func planCardExample() fluidui.Element {
	status := fluidui.NewText("Choose what happens to the plan", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPlanCard(fluidui.PlanCardProps{
			Text:    "# Apply config defaults before decoding\n\n1. Move `applyDefaults` ahead of `json.Unmarshal` in `LoadConfig`.\n2. Add a test for an empty path.\n3. Run `go test ./pkg/config/...`.",
			Actions: []fluidui.SelectOption{{Value: "copy", Label: "Copy to clipboard"}},
			Buttons: []fluidui.PlanAction{
				{Value: "keep", Label: "Keep planning"},
				{Value: "implement", Label: "Implement plan", Primary: true},
			},
			OnAction: func(value string) { status.Widget.Text = "Chose: " + value },
		}).ID("plan"),
		status)
}
```

## API

### NewPlanCard

```go
func NewPlanCard(props PlanCardProps) Element
```

NewPlanCard는 Markdown으로 작성된 계획을 담는 카드입니다. 헤더에는 "계획" 배지와 제목이 표시됩니다. 제목은 계획의 첫 번째 제목이며 본문에서는 제외됩니다. 제목이 없으면 "제안된 계획"이 표시됩니다. 20줄 또는 900자를 넘는 긴 계획은 처음에 첫 10줄만 표시하도록 접히며, 내용은 카드 안에서 점차 흐려집니다. 아래의 "계획 펼치기" 버튼을 누르면 전체 계획이 표시되고, "계획 접기" 버튼을 누르면 다시 접힙니다. 본문을 선택하고 복사할 수 있으며 링크와 표는 다른 MarkdownView에서와 동일하게 작동합니다. Into를 사용하여 해당 \*PlanCard에 접근하세요:

	var plan *fluidui.PlanCard
	fluidui.NewPlanCard(fluidui.PlanCardProps{
		Text:    proposal,
		Actions: []fluidui.SelectOption{{Value: "copy", Label: "Copy to clipboard"}},
		Buttons: []fluidui.PlanAction{{Value: "implement", Label: "Implement plan", Primary: true}, {Value: "revise", Label: "Keep planning"}},
		OnAction: func(value string) {
			if value == "copy" {
				_ = view.Clipboard.WriteText(plan.Text())
			}
		},
	}).Into(&plan)

### PlanCardProps

```go
type PlanCardProps struct {
	Text     string
	Actions  []SelectOption
	Buttons  []PlanAction
	Expanded bool
	OnAction func(value string)
}
```

PlanCardProps는 PlanCard를 구성합니다. Text는 에이전트가 작업을 시작하기 전에 제안하는 계획처럼 Markdown으로 작성된 계획입니다. Actions는 계획 복사 등 계획과 관련된 작업을 카드 헤더의 "⋯" 메뉴에 채웁니다. Buttons는 "계획 실행" 및 "계속 계획하기"와 같은 다음 작업을 위해 카드 하단에 배치됩니다. OnAction은 사용자가 선택한 메뉴 항목이나 버튼의 Value를 받습니다. Expanded는 긴 계획을 처음부터 펼친 상태로 표시합니다.

### PlanAction

```go
type PlanAction struct {
	Value, Label string
	Primary      bool
}
```

PlanAction은 "계획 실행"과 같이 PlanCard 하단에 있는 버튼입니다. Value는 OnAction이 받는 값이고 Label은 사용자에게 표시되는 텍스트이며, 둘 다 필수입니다. Primary는 대부분의 사용자가 선택하는 작업을 기본 버튼으로 표시합니다.

### PlanCard

```go
type PlanCard struct {
	// contains filtered or unexported fields
}
```

PlanCard는 에이전트가 제안한 계획을 타임라인에 카드로 표시합니다. 카드에는 제목, Markdown으로 작성된 계획, 사용자가 계획에 대해 수행할 수 있는 작업이 포함됩니다.

#### 메서드

```go
func (p *PlanCard) Expanded() bool
```

Expanded는 전체 계획이 표시되는지 알려줍니다. 짧은 계획은 항상 전체가 표시됩니다.

```go
func (p *PlanCard) Long() bool
```

Long은 계획이 접을 수 있을 만큼 긴지 알려줍니다.

```go
func (p *PlanCard) Root() *Widget
```

Root는 카드를 반환합니다.

```go
func (p *PlanCard) SetExpanded(expanded bool)
```

SetExpanded는 전체 계획을 표시하거나 긴 계획을 처음 몇 줄만 보이도록 접습니다.

```go
func (p *PlanCard) SetText(text string)
```

SetText는 스트리밍되는 계획이 늘어나거나 수정된 계획이 도착할 때 기존 계획을 바꿉니다. 계획이 길어지면 사용자가 이미 펼친 경우를 제외하고 접힙니다.

```go
func (p *PlanCard) Text() string
```

Text는 제목을 포함하여 입력된 계획 전체를 그대로 반환합니다.

```go
func (p *PlanCard) Title() string
```

Title은 계획의 첫 번째 제목을 반환하며, 제목이 없으면 "제안된 계획"을 반환합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPlanCard`을 실행하세요.
