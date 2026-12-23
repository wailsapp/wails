---
title: "텍스트"
description: "Text는 스킨의 본문 글꼴로 일련의 단어를 표시합니다. 주어진 너비에 맞춰 줄을 바꾸며, 잘라내도록 설정하면 한 줄로 표시하고 말줄임표로 끝냅니다."
slug: "experimental/fluidui/reference/components/text"
sourcePath: "experimental/fluidui/reference/components/text.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/text-dark.webp?theme=dark" alt="세 줄의 텍스트: 일반 문장, 더 크고 굵은 줄, 말줄임표로 줄인 긴 줄" width="698" height="161">
<img src="/assets/fluidui/reference/text-light.webp?theme=light" alt="세 줄의 텍스트: 일반 문장, 더 크고 굵은 줄, 말줄임표로 줄인 긴 줄" width="698" height="161">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에나 넣을 수 있습니다.

```go
func textExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewText("Text wraps at the width it is given, and a single line is only as wide as itself.", fluidui.TextProps{}),
		fluidui.NewText("Heavier and larger", fluidui.TextProps{Size: 20, Weight: 700}),
		// Truncate keeps one line and ends it with an ellipsis where the width runs out.
		fluidui.NewText("Quarterly planning notes, revised after the review with the whole design and platform teams", fluidui.TextProps{Truncate: true}).
			WithWidth(fluidui.Px(320)))
}
```

## API

### NewText

```go
func NewText(text string, props TextProps) Element
```

### TextProps

```go
type TextProps struct {
	// Size zero uses the skin's text size.
	Size   float64
	Weight int
	// Truncate keeps the text to one line, shortened with an ellipsis to fit its width.
	Truncate bool
	// Align places each line across the width: start, centre or end.
	Align TextAlign
}
```

TextProps는 Text의 스타일을 지정합니다. Text는 레이아웃에서 할당받은 너비에 맞춰 줄을 바꾸며, 높이는 줄 바꿈으로 생긴 줄들의 전체 높이입니다. 너비 안에 들어가는 텍스트는 자체 너비를 가진 한 줄로 표시됩니다.

### TextAlign

```go
type TextAlign uint8
```

TextAlign은 Text의 각 줄을 너비 안에 배치합니다. 0 값은 시작 가장자리를 뜻하며, 오른쪽에서 왼쪽으로 쓰는 텍스트에서는 오른쪽입니다.

```go
const (
	TextAlignStart TextAlign = iota
	TextAlignCenter
	TextAlignEnd
)
```

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewText`을 실행하세요.
