---
title: "필드"
description: "필드는 컨트롤을 레이블, 설명, 유효성 검사 메시지와 함께 그룹화하고 필수 컨트롤임을 명시적으로 표시합니다."
slug: "experimental/fluidui/reference/components/field"
sourcePath: "experimental/fluidui/reference/components/field.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/field-dark.webp?theme=dark" alt="세 개의 필드: 필수 항목 별표, 입력란, 그 아래 설명이 있는 이메일 필드, 빨간색 테두리의 입력란과 그 아래 빨간색 메시지가 있는 사용자 이름 필드, 레이블 옆에 스위치가 있는 알림 필드" width="532" height="411">
<img src="/assets/fluidui/reference/field-light.webp?theme=light" alt="세 개의 필드: 필수 항목 별표, 입력란, 그 아래 설명이 있는 이메일 필드, 빨간색 테두리의 입력란과 그 아래 빨간색 메시지가 있는 사용자 이름 필드, 레이블 옆에 스위치가 있는 알림 필드" width="532" height="411">
</figure>

## 예제

위 그림을 그리는 데 사용한 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에나 배치할 수 있습니다.

```go
func fieldExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(340)},
		fluidui.NewField(fluidui.FieldProps{
			Label:       "Email",
			Description: "We never share it.",
			Required:    true,
		}, fluidui.NewInput(fluidui.InputProps{Placeholder: "name@example.com"}).ID("email")),
		// Error shows the message and marks the control invalid.
		fluidui.NewField(fluidui.FieldProps{Label: "Username", Error: "Use at least three characters."},
			fluidui.NewInput(fluidui.InputProps{Value: "ab"})),
		fluidui.NewField(fluidui.FieldProps{Label: "Notifications", Horizontal: true},
			fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("notify")))
}
```

## API

### NewField

```go
func NewField(props FieldProps, control Element) Element
```

NewField는 컨트롤에 레이블을 지정하고, 보조 기술에서 연결된 상태로 해당 컨트롤 아래에 설명과 유효성 검사 메시지를 배치합니다. 레이블을 누르면 컨트롤에 포커스가 맞춰집니다. Error가 비어 있지 않으면 컨트롤을 유효하지 않은 상태로 표시하고 메시지를 보여 줍니다. Required는 레이블에 별표를 추가하고 메시지가 표시될 공간을 유지하므로, 메시지가 나타나도 레이아웃이 움직이지 않습니다. Horizontal은 레이블을 컨트롤 옆에 배치합니다.

### FieldProps

```go
type FieldProps struct {
	Label, Description, Error string
	Required, Horizontal      bool
}
```

FieldProps는 표시되는 레이블, 설명, 유효성 검사 메시지를 컨트롤에 연결합니다. 필수 여부는 색상으로만 나타내지 않고 명시적으로 표시합니다.

### NewFieldError

```go
func NewFieldError(message string) Element
```

NewFieldError는 테마의 오류 표시용 색상으로 유효성 검사 메시지를 생성하며, 메시지가 비어 있는 동안에는 숨깁니다.

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewField`을 실행하세요.
