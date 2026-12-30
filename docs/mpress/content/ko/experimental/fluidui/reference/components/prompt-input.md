---
title: "프롬프트 입력"
description: "프롬프트 입력은 에이전트와 채팅할 때 사용하는 작성기입니다. 사용자가 입력하면 높이가 늘어나고, 힌트나 모델 선택기를 위한 바닥글을 포함할 수 있으며, 에이전트가 작업하는 동안에는 보내기 버튼이 중지 버튼으로 바뀝니다."
slug: "experimental/fluidui/reference/components/prompt-input"
sourcePath: "experimental/fluidui/reference/components/prompt-input.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/prompt-input-dark.webp?theme=dark" alt="어시스턴트에게 변경을 요청하세요라는 자리표시자, 하단의 힌트, 보내기 버튼이 있고 그 아래에 상태 줄이 있는 여러 줄 프롬프트 상자" width="828" height="237">
<img src="/assets/fluidui/reference/prompt-input-light.webp?theme=light" alt="어시스턴트에게 변경을 요청하세요라는 자리표시자, 하단의 힌트, 보내기 버튼이 있고 그 아래에 상태 줄이 있는 여러 줄 프롬프트 상자" width="828" height="237">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창의 트리가 이를 받는 곳이라면 어디에나 넣을 수 있습니다.

```go
func promptInputExample() fluidui.Element {
	status := fluidui.NewText("Ask for a change", fluidui.TextProps{})
	var prompt *fluidui.PromptInput
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPromptInput(fluidui.PromptInputProps{
			Placeholder: "Ask the assistant to change something",
			Footer:      []fluidui.Element{fluidui.NewText("Enter to send, Shift+Enter for a new line", fluidui.TextProps{Size: 12, Truncate: true}).Muted()},
			OnSubmit: func(text string) {
				status.Widget.Text = "Working on: " + text
				// While busy the Send button becomes Stop.
				prompt.SetBusy(true)
			},
			OnStop: func() {
				status.Widget.Text = "Stopped"
				prompt.SetBusy(false)
			},
		}).Into(&prompt),
		status)
}
```

## API

### NewPromptInput

```go
func NewPromptInput(props PromptInputProps) Element
```

NewPromptInput은 채팅 작성기입니다. 텍스트에 따라 높이가 늘어나는 테두리 필드 아래에 Footer 요소 행과 보내기 버튼이 있으며, Busy 상태에서는 보내기 버튼 대신 중지 버튼이 표시됩니다. BindValue는 Textarea에서와 같이 필드의 텍스트를 바인딩하고, BindEnabled는 작성기 전체를 활성화합니다. Into를 사용하면 해당 \*PromptInput에 접근할 수 있습니다.

	var prompt *fluidui.PromptInput
	fluidui.NewPromptInput(fluidui.PromptInputProps{
		Placeholder: "Ask Claude to change something…",
		OnSubmit:    func(text string) { prompt.SetBusy(true); go run(text) },
		OnStop:      cancel,
	}).Into(&prompt)

### PromptInputProps

```go
type PromptInputProps struct {
	Placeholder      string
	Value            string
	SubmitLabel      string
	StopLabel        string
	Busy             bool
	Disabled         bool
	MinRows, MaxRows int
	OnSubmit         func(text string)
	OnStop           func()
	OnChange         func(string)
	Footer           []Element
}
```

PromptInputProps는 에이전트와 채팅할 때 사용하는 작성기인 PromptInput을 구성합니다. Value는 초기 초안이며, 필드가 비어 있을 때 Placeholder가 표시됩니다. SubmitLabel과 StopLabel은 버튼의 이름을 지정하며 기본값은 각각 "보내기"와 "중지"입니다. MinRows와 MaxRows는 필드 높이의 범위를 제한하며 기본값은 각각 2줄과 10줄입니다. 입력 내용에 따라 필드 높이가 늘어나다가 최대 높이에 도달하면 스크롤됩니다.

Enter를 누르면 제출되고 Shift+Enter를 누르면 새 줄이 시작됩니다. 제출하려면 공백이 아닌 텍스트가 있어야 하고, 작성기가 Busy 상태이거나 비활성화된 상태가 아니어야 하며, 입력기 조합이 진행 중이지 않아야 합니다. 따라서 조합을 확정하는 Enter는 조합만 확정합니다. 제출하면 필드가 지워지고 OnSubmit에는 앞뒤 공백이 제거된 텍스트가 전달됩니다. Busy 상태에서는 보내기 버튼 대신 중지 버튼이 표시되며, 이 버튼은 OnStop을 호출합니다. 이 상태에서도 초안을 편집할 수 있습니다. OnChange는 텍스트가 변경될 때마다 호출되며, 제출 시 필드가 지워지는 경우도 포함됩니다. Footer는 버튼 왼쪽에 표시되는 요소 행으로, 힌트나 모델 선택기에 사용할 수 있습니다.

### UI.AddPromptInput

```go
func (ui *UI) AddPromptInput(id string, props PromptInputProps) (*PromptInput, error)
```

AddPromptInput은 NewPromptInput을 호출한 다음 AddTree를 호출합니다.

### PromptInput

```go
type PromptInput struct {
	// contains filtered or unexported fields
}
```

PromptInput은 보내기 및 중지 버튼이 있는 여러 줄 작성기입니다. 툴킷의 textarea를 사용해 편집하므로 선택, 클립보드, 실행 취소 및 입력기가 다른 텍스트 필드에서와 동일하게 작동합니다.

#### 메서드

```go
func (p *PromptInput) Busy() bool
```

Busy는 에이전트가 작업 중인지 알려 주며, 작업 중이면 보내기 대신 중지가 표시됩니다.

```go
func (p *PromptInput) Focus() error
```

Focus는 필드에 키보드 포커스를 둡니다. 필드에 이미 키보드 포커스가 있지 않다면 캐럿은 초안 뒤에 놓입니다.

```go
func (p *PromptInput) Root() *Widget
```

Root는 작성기의 프레임을 반환합니다.

```go
func (p *PromptInput) SetBusy(busy bool)
```

SetBusy는 에이전트가 작업하는 동안 보내기 대신 중지를 표시하고, 작업이 끝나면 원래대로 되돌립니다. 사라지는 버튼에 키보드 포커스가 있으면 포커스가 중지 버튼으로 이동하며, 원래대로 되돌아갈 때는 필드로 이동합니다.

```go
func (p *PromptInput) SetValue(value string)
```

SetValue는 초안을 바꾸고 캐럿을 초안 끝에 놓습니다. OnChange가 호출되고 바인딩된 Ref가 업데이트됩니다.

```go
func (p *PromptInput) Submit() bool
```

Submit은 Enter와 동일하게 동작합니다. 작성기가 Busy 상태이거나 비활성화되었거나 비어 있지 않다면 필드를 지우고 앞뒤 공백을 제거한 텍스트로 OnSubmit을 호출합니다. 이 작업을 수행했는지 여부를 반환합니다.

```go
func (p *PromptInput) Value() string
```

Value는 앞뒤 공백을 포함하여 입력한 그대로의 초안을 반환합니다.

터미널에서 이 API를 읽으려면 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPromptInput`을 실행하고 위 이름 중 하나를 지정하세요.
