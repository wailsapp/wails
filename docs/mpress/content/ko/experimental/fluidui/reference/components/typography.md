---
title: "타이포그래피"
description: "타이포그래피는 제목, 도입 문단, 본문, 인용문, 부가 설명처럼 역할이 있는 텍스트입니다. 각 역할의 크기, 굵기, 색상은 스킨에서 가져오므로 크기를 직접 선택하지 않아도 페이지 전체에서 일관된 리듬을 유지할 수 있습니다."
slug: "experimental/fluidui/reference/components/typography"
sourcePath: "experimental/fluidui/reference/components/typography.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/typography-dark.webp?theme=dark" alt="가장 큰 것부터 가장 작은 것까지 큰 제목, 작은 섹션 제목, 도입 문단, 본문 텍스트, 들여쓴 인용문, 흐리게 표시된 부가 설명" width="814" height="430">
<img src="/assets/fluidui/reference/typography-light.webp?theme=light" alt="가장 큰 것부터 가장 작은 것까지 큰 제목, 작은 섹션 제목, 도입 문단, 본문 텍스트, 들여쓴 인용문, 흐리게 표시된 부가 설명" width="814" height="430">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 어느 위치에나 넣을 수 있습니다.

```go
func typographyExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewTypography("Project FluidUI", fluidui.TypographyProps{Style: fluidui.Heading1}),
		fluidui.NewTypography("Getting started", fluidui.TypographyProps{Style: fluidui.Heading3}),
		fluidui.NewTypography("Build a desktop app with one codebase and a native look.", fluidui.TypographyProps{Style: fluidui.Lead}),
		fluidui.NewTypography("Typography picks the size, weight and colour for a role, so a page keeps one rhythm.", fluidui.TypographyProps{}),
		fluidui.NewTypography("Simplicity is the ultimate sophistication.", fluidui.TypographyProps{Style: fluidui.Blockquote}),
		fluidui.NewTypography("Last edited two days ago", fluidui.TypographyProps{Style: fluidui.MutedText}))
}
```

## API

### NewTypography

```go
func NewTypography(text string, props TypographyProps) Element
```

NewTypography는 줄 바꿈되는 산문 텍스트를 유지형 레이아웃의 리프 요소로 생성합니다. BindText는 Ref를 표시하고 Tone은 색상을 변경합니다. 사용자가 편집하고 선택해야 할 때는 Input 또는 Textarea를 사용하세요.

### TypographyProps

```go
type TypographyProps struct{ Style TypographyStyle }
```

TypographyProps는 텍스트의 의미론적 표현 방식을 선택합니다. 텍스트는 할당된 너비에 맞춰 줄 바꿈되며, 측정된 높이가 플렉스 레이아웃에 반영됩니다.

### TypographyStyle

```go
type TypographyStyle string
```

```go
const (
	Paragraph  TypographyStyle = ""
	Heading1   TypographyStyle = "h1"
	Heading2   TypographyStyle = "h2"
	Heading3   TypographyStyle = "h3"
	Heading4   TypographyStyle = "h4"
	Lead       TypographyStyle = "lead"
	SmallText  TypographyStyle = "small"
	MutedText  TypographyStyle = "muted"
	Blockquote TypographyStyle = "blockquote"
	InlineCode TypographyStyle = "code"
	CodeBlock  TypographyStyle = "pre"
)
```

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTypography`을 실행하세요.
