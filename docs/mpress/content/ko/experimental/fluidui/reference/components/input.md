---
title: "입력 필드"
description: "입력 필드는 한 줄짜리 텍스트 필드입니다. 모든 변경 사항을 보고하며, 플레이스홀더를 표시할 수 있고, 유효하지 않은 상태로 표시할 수도 있습니다."
slug: "experimental/fluidui/reference/components/input"
sourcePath: "experimental/fluidui/reference/components/input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-dark.webp?theme=dark" alt="Your name 레이블과 Ada Lovelace 플레이스홀더가 있는 텍스트 입력 필드, 그 아래의 인사말 한 줄, 그리고 ada@example이 입력되어 있고 유효하지 않음을 나타내는 빨간색 테두리가 있는 Email 레이블의 입력 필드" width="503" height="268">
<img src="/assets/fluidui/reference/input-light.webp?theme=light" alt="Your name 레이블과 Ada Lovelace 플레이스홀더가 있는 텍스트 입력 필드, 그 아래의 인사말 한 줄, 그리고 ada@example이 입력되어 있고 유효하지 않음을 나타내는 빨간색 테두리가 있는 Email 레이블의 입력 필드" width="503" height="268">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에든 넣을 수 있습니다.

```go
func inputExample() fluidui.Element {
	greeting := fluidui.NewText("Hello, stranger!", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(320)},
		fluidui.NewLabel("Your name").For("name"),
		fluidui.NewInput(fluidui.InputProps{
			Placeholder: "Ada Lovelace",
			OnChange: func(name string) {
				if name == "" {
					name = "stranger"
				}
				greeting.Widget.Text = "Hello, " + name + "!"
			},
		}).ID("name"),
		greeting,
		fluidui.NewLabel("Email").For("email"),
		// Invalid marks the value as wrong with a red outline.
		fluidui.NewInput(fluidui.InputProps{Value: "ada@example", Invalid: true}).ID("email"))
}
```

## API

### NewInput

```go
func NewInput(props InputProps) Element
```

### InputProps

```go
type InputProps struct {
	Value, Placeholder string
	Disabled, Invalid  bool
	// Resizable adds a drag grip so users can change a Textarea's height.
	// Textareas are fixed-size by default; Inputs ignore it.
	Resizable bool
	// LineNumbers adds a gutter to a Textarea. Wrapped continuations share the
	// source line's number; Inputs ignore this option.
	LineNumbers        bool
	OnChange, OnCommit func(string)
}
```

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInput`을 실행하세요.
