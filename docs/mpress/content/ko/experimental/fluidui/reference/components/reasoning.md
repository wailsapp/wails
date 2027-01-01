---
title: "추론"
description: "추론 행은 모델이 답변하기 전에 어떤 생각을 했는지 보여줍니다. 이 행은 접을 수 있으며, 모델이 아직 생각 중일 때는 \"생각 중\"이라고 표시되고 반짝이는 효과가 나타납니다."
slug: "experimental/fluidui/reference/components/reasoning"
sourcePath: "experimental/fluidui/reference/components/reasoning.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/reasoning-dark.webp?theme=dark" alt="두 개의 추론 행: 두 문단의 Markdown이 표시되도록 펼쳐진 &#34;생각&#34; 행과 아직 실행 중인 &#34;생각 중&#34; 행" width="796" height="249">
<img src="/assets/fluidui/reference/reasoning-light.webp?theme=light" alt="두 개의 추론 행: 두 문단의 Markdown이 표시되도록 펼쳐진 &#34;생각&#34; 행과 아직 실행 중인 &#34;생각 중&#34; 행" width="796" height="249">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에든 넣을 수 있습니다.

```go
func reasoningExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewReasoning(fluidui.ReasoningProps{
			Open: true,
			Text: "The user wants the **defaults** applied before the file is read.\n\nThe loader zeroes the struct, so the defaults are lost. I'll apply them first, then decode.",
		}),
		// An active row says "Thinking" and shimmers until you set it inactive.
		fluidui.NewReasoning(fluidui.ReasoningProps{Active: true, Text: "Let me check the tests"}))
}
```

## API

### NewReasoning

```go
func NewReasoning(props ReasoningProps) Element
```

NewReasoning은 에이전트 타임라인에서 모델의 추론을 표시하는 행입니다. 닫혀 있을 때는 한 줄로 표시됩니다. 뇌 아이콘, Active인 동안 반짝이는 효과와 함께 표시되는 "생각 중" 또는 완료 후 표시되는 "생각", 일반적인 흐린 텍스트로 표시되며 공간에 맞게 잘린 추론의 시작 부분, 펼침 아이콘으로 구성됩니다. 포인터, Enter 또는 Space로 열면 레이블 아래에 추론이 흐린 색상의 Markdown으로 표시됩니다. 긴 추론은 제한된 높이를 넘어가면 스크롤되며, Active 상태로 열려 있을 때는 독자가 읽으려고 위로 스크롤한 경우를 제외하고 최신 텍스트가 계속 보이도록 유지됩니다. BindOpen으로 열고 닫을 수 있습니다. Into를 사용하여 해당 \*Reasoning에 접근하세요:

	var thought *fluidui.Reasoning
	fluidui.NewReasoning(fluidui.ReasoningProps{Active: true}).Into(&thought)
	// as deltas stream in
	thought.AppendText(delta)
	// when the model stops thinking
	thought.SetActive(false)

### ReasoningProps

```go
type ReasoningProps struct {
	Text         string
	Active, Open bool
	OnOpenChange func(bool)
}
```

ReasoningProps는 Reasoning 행을 구성합니다. Text는 Markdown 형식의 모델 추론입니다. Active는 모델이 아직 생각 중임을 뜻합니다. 이때 행에는 "생각 중"이라고 표시되고 반짝이는 효과가 나타나며, 더 이상 생각 중이 아니면 "생각"이라고 표시됩니다. Open은 처음부터 열린 상태로 시작하게 합니다. OnOpenChange는 사용자가 행을 열거나 닫을 때 호출됩니다.

### Reasoning

```go
type Reasoning struct {
	// contains filtered or unexported fields
}
```

Reasoning은 에이전트 타임라인에서 모델의 생각을 나타냅니다. 차분한 한 줄로 표시되며, 열면 전체 내용을 볼 수 있습니다.

#### 메서드

```go
func (c *Reasoning) Active() bool
```

Active는 모델이 아직 생각 중인지 알려줍니다.

```go
func (c *Reasoning) AppendText(delta string)
```

AppendText는 모델이 추론을 스트리밍할 때 델타를 추론의 끝에 추가합니다.

```go
func (c *Reasoning) Open() bool
```

Open은 행에 전체 추론이 표시되는지 알려줍니다.

```go
func (c *Reasoning) Root() *Widget
```

Root는 행의 접을 수 있는 위젯을 반환합니다.

```go
func (c *Reasoning) SetActive(active bool)
```

SetActive는 모델이 아직 생각 중인지 설정합니다. 생각 중이면 반짝이는 효과와 함께 "생각 중"으로, 그렇지 않으면 "생각"으로 표시됩니다. 활성 상태가 아닌 행은 프레임을 요청하지 않습니다.

```go
func (c *Reasoning) SetOpen(open bool)
```

SetOpen은 사용자가 직접 조작한 것처럼 행을 열거나 닫으므로 OnOpenChange가 호출됩니다.

```go
func (c *Reasoning) SetText(text string)
```

SetText는 추론을 교체합니다.

```go
func (c *Reasoning) Text() string
```

Text는 Markdown 형식의 추론을 반환합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewReasoning`을 실행하세요.
