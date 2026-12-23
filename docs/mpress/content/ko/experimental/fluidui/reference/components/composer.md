---
title: "작성기"
description: "작성기는 사용자가 메시지를 입력하는 상자입니다. Enter를 누르면 전송되고 Shift+Enter를 누르면 새 줄이 시작되며, 안내 문구와 처리 중 상태 및 비활성화 상태를 표시할 수 있습니다. 기록을 보관하지 않으며 전송을 시작하지도 않습니다."
slug: "experimental/fluidui/reference/components/composer"
sourcePath: "experimental/fluidui/reference/components/composer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/composer-dark.webp?theme=dark" alt="답장 작성 플레이스홀더, Enter 및 Shift+Enter에 관한 안내, 보내기 버튼이 있고 아래에 상태 표시줄이 있는 메시지 상자" width="828" height="236">
<img src="/assets/fluidui/reference/composer-light.webp?theme=light" alt="답장 작성 플레이스홀더, Enter 및 Shift+Enter에 관한 안내, 보내기 버튼이 있고 아래에 상태 표시줄이 있는 메시지 상자" width="828" height="236">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면
어디에든 넣을 수 있습니다.

```go
func composerExample() fluidui.Element {
	status := fluidui.NewText("Nothing sent yet", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewComposer(fluidui.ComposerProps{
			Placeholder: "Write a reply",
			Hint:        "Enter to send, Shift+Enter for a new line",
			SubmitLabel: "Send",
			OnSubmit:    func(text string) { status.Widget.Text = fmt.Sprintf("Sent %d characters", len(text)) },
		}),
		status)
}
```

## API

### NewComposer

```go
func NewComposer(props ComposerProps) Element
```

NewComposer는 작성기를 생성합니다. 생성되는 ID는 "\<id>::input", "\<id>::submit", "\<id>::hint"입니다. 해당 \*Composer에 접근하려면 Into를 사용하세요.

### ComposerProps

```go
type ComposerProps struct {
	Value, Placeholder string
	Disabled, Busy     bool
	Label, Hint        string
	SubmitLabel        string
	BusyLabel          string
	OnChange, OnSubmit func(string)
	OnKey              func(Key, Modifiers) bool
}
```

ComposerProps는 여러 줄 메시지 작성기를 구성합니다. Value는 초기 초안입니다. Disabled는 편집과 전송을 비활성화합니다. Busy는 초안을 계속 편집할 수 있게 두되 전송을 비활성화하고 전송 동작을 처리 중으로 표시합니다.

Enter를 누르면 전송되고 Shift+Enter를 누르면 줄 바꿈이 삽입되며, OnKey는 이러한 기본 동작보다 먼저 다른 키를 처리할 수 있습니다. OnSubmit은 앞뒤 공백이 제거된 초안을 받으며, 작성기가 비어 있거나 사용할 수 없으면 호출되지 않습니다. 이 컴포넌트는 초안을 지우거나 전송을 시작하지 않습니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewComposer`을 실행하세요.
