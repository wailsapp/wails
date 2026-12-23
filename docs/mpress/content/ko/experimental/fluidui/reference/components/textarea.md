---
title: "텍스트 영역"
description: "텍스트 영역은 여러 줄을 입력할 수 있는 텍스트 필드입니다. 텍스트가 영역을 벗어나면 스크롤되며, 사용자가 모서리를 드래그하여 크기를 조절할 수 있습니다."
slug: "experimental/fluidui/reference/components/textarea"
sourcePath: "experimental/fluidui/reference/components/textarea.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/textarea-dark.webp?theme=dark" alt="레이블이 Message이고 자리표시자 텍스트와 크기 조절 모서리가 있으며, 아래에 0자라고 표시된 텍스트 영역" width="588" height="274">
<img src="/assets/fluidui/reference/textarea-light.webp?theme=light" alt="레이블이 Message이고 자리표시자 텍스트와 크기 조절 모서리가 있으며, 아래에 0자라고 표시된 텍스트 영역" width="588" height="274">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 어느 위치에나 넣을 수 있습니다.

```go
func textareaExample() fluidui.Element {
	count := fluidui.NewText("0 characters", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(380)},
		fluidui.NewLabel("Message").For("message"),
		fluidui.NewTextarea(fluidui.TextareaProps{
			Placeholder: "Tell us what you think",
			Resizable:   true,
			OnChange: func(text string) {
				count.Widget.Text = fmt.Sprintf("%d characters", len([]rune(text)))
			},
		}).ID("message").WithHeight(fluidui.Px(110)),
		count)
}
```

## API

### NewTextarea

```go
func NewTextarea(props TextareaProps) Element
```

### TextareaProps

```go
type TextareaProps = InputProps
```

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTextarea`을 실행하세요.
