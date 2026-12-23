---
title: "입력 그룹"
description: "입력 그룹은 URL 접두사나 제출 버튼처럼 입력 필드 양쪽 가장자리의 텍스트와 버튼을 입력 필드에 결합하여 하나의 컨트롤처럼 보이게 합니다."
slug: "experimental/fluidui/reference/components/input-group"
sourcePath: "experimental/fluidui/reference/components/input-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-group-dark.webp?theme=dark" alt="왼쪽에 https:// 텍스트, 가운데에 example.com 자리표시자가 있는 입력 필드, 오른쪽에 Go 버튼이 하나로 결합되어 있고 그 아래에 Type an address 문구가 있는 컨트롤" width="588" height="147">
<img src="/assets/fluidui/reference/input-group-light.webp?theme=light" alt="왼쪽에 https:// 텍스트, 가운데에 example.com 자리표시자가 있는 입력 필드, 오른쪽에 Go 버튼이 하나로 결합되어 있고 그 아래에 Type an address 문구가 있는 컨트롤" width="588" height="147">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 어느 위치에나 배치할 수 있습니다.

```go
func inputGroupExample() fluidui.Element {
	status := fluidui.NewText("Type an address", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(380)},
		fluidui.NewInputGroup(
			fluidui.NewInputGroupAddon(fluidui.InputGroupAddonOptions{},
				fluidui.NewInputGroupText("https://")),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "example.com"}),
			fluidui.NewInputGroupAddon(fluidui.InputGroupAddonOptions{Align: fluidui.InputGroupInlineEnd},
				fluidui.NewInputGroupButton("Go", fluidui.InputGroupButtonProps{ButtonProps: fluidui.ButtonProps{
					Variant: fluidui.Secondary,
					OnClick: func() { status.Widget.Text = "Address submitted" },
				}}))),
		status)
}
```

## API

### NewInputGroup

```go
func NewInputGroup(children ...Element) Element
```

### NewInputGroupAddon

```go
func NewInputGroupAddon(options InputGroupAddonOptions, children ...Element) Element
```

### InputGroupAddonOptions

```go
type InputGroupAddonOptions struct{ Align InputGroupAlign }
```

### NewInputGroupText

```go
func NewInputGroupText(text string) Element
```

### NewInputGroupButton

```go
func NewInputGroupButton(text string, props InputGroupButtonProps) Element
```

### InputGroupButtonProps

```go
type InputGroupButtonProps struct {
	ButtonProps
	Size InputGroupButtonSize
}
```

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInputGroup`을 실행하세요.
