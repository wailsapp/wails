---
title: "구분선"
description: "구분선은 열을 가로질러 콘텐츠를 나누거나 행에서 인접한 항목 사이를 나누는 가는 선입니다. 가로로 표시하려면 높이를 1픽셀로 지정하고, 항목 사이에 세로로 표시하려면 너비를 1픽셀로 지정한 뒤 높이를 설정하세요."
slug: "experimental/fluidui/reference/components/separator"
sourcePath: "experimental/fluidui/reference/components/separator.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/separator-dark.webp?theme=dark" alt="제목과 태그라인, 가로선, 그리고 그 아래에 짧은 세로선으로 구분된 Docs, Source, Blog 링크 세 개" width="503" height="189">
<img src="/assets/fluidui/reference/separator-light.webp?theme=light" alt="제목과 태그라인, 가로선, 그리고 그 아래에 짧은 세로선으로 구분된 Docs, Source, Blog 링크 세 개" width="503" height="189">
</figure>

## 예제

위 그림을 그리는 데 사용한 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에든 배치할 수 있습니다.

```go
func separatorExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(320)},
		fluidui.NewTypography("Wails", fluidui.TypographyProps{Style: fluidui.Heading4}).ID("name"),
		fluidui.NewText("Desktop apps in Go.", fluidui.TextProps{}),
		fluidui.NewSeparator().WithHeight(fluidui.Px(1)),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter, Height: fluidui.Px(20)},
			fluidui.NewText("Docs", fluidui.TextProps{}),
			fluidui.NewSeparator().WithWidth(fluidui.Px(1)).WithHeight(fluidui.Px(16)),
			fluidui.NewText("Source", fluidui.TextProps{}),
			fluidui.NewSeparator().WithWidth(fluidui.Px(1)).WithHeight(fluidui.Px(16)),
			fluidui.NewText("Blog", fluidui.TextProps{})))
}
```

## API

### NewSeparator

```go
func NewSeparator() Element
```

터미널에서 이 API를 읽으려면 위에 나온 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSeparator`을 실행하세요.
