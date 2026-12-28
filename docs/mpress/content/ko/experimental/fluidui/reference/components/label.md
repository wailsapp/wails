---
title: "레이블"
description: "레이블은 컨트롤에 표시되는 이름입니다. 레이블을 For로 연결하면 레이블을 클릭할 때 컨트롤에 포커스가 이동하며, 해당 레이블이 컨트롤의 접근성 이름으로 지정됩니다."
slug: "experimental/fluidui/reference/components/label"
sourcePath: "experimental/fluidui/reference/components/label.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/label-dark.webp?theme=dark" alt="비어 있는 텍스트 입력란 위에 Email address 레이블이 있고 자리표시자는 name@example.com인 모습" width="475" height="134">
<img src="/assets/fluidui/reference/label-light.webp?theme=light" alt="비어 있는 텍스트 입력란 위에 Email address 레이블이 있고 자리표시자는 name@example.com인 모습" width="475" height="134">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이면 어디에나 넣을 수 있습니다.

```go
func labelExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(300)},
		// For links the label to its control: clicking the label focuses it.
		fluidui.NewLabel("Email address").For("email"),
		fluidui.NewInput(fluidui.InputProps{Placeholder: "name@example.com"}).ID("email"))
}
```

## API

### NewLabel

```go
func NewLabel(text string) Element
```

### Element.For

```go
func (e Element) For(controlID string) Element
```

For는 Label이 지정된 ID를 가진 컨트롤의 캡션 역할을 하게 합니다. 레이블을 누르면 컨트롤에 포커스가 이동하며, Checkbox, Switch, Radio 또는 Toggle의 경우에는 컨트롤 자체를 클릭한 것처럼 활성화됩니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewLabel`을 실행하세요.
