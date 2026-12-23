---
title: "Flex"
description: "Flex 컨테이너는 자식 요소를 행이나 열로 배치하고, 요소 사이에 간격을 두며, 남는 공간을 분배합니다. 대부분의 레이아웃을 구성하는 기본 요소로, CSS flexbox처럼 줄 바꿈, 정렬 및 양끝 맞춤을 지원합니다."
slug: "experimental/fluidui/reference/components/flex"
sourcePath: "experimental/fluidui/reference/components/flex.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/flex-dark.webp?theme=dark" alt="릴리스 카드: 제목 Release 2.4이 있는 행과 오른쪽의 Share 및 Publish 버튼, 여러 줄로 줄 바꿈된 태그 행, 구분선, 그리고 왼쪽에 날짜와 오른쪽에 크기가 있는 바닥글" width="829" height="219">
<img src="/assets/fluidui/reference/flex-light.webp?theme=light" alt="릴리스 카드: 제목 Release 2.4이 있는 행과 오른쪽의 Share 및 Publish 버튼, 여러 줄로 줄 바꿈된 태그 행, 구분선, 그리고 왼쪽에 날짜와 오른쪽에 크기가 있는 바닥글" width="829" height="219">
</figure>

## 예제

위 그림을 그린 코드입니다. `Element`을 반환하므로, 이를 받는 창 트리의 어느 위치에나 넣을 수 있습니다.

```go
func flexExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		// A row: the title takes the free space and the buttons keep their size.
		fluidui.NewFlex(fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 8},
			fluidui.NewText("Release 2.4", fluidui.TextProps{Size: 18, Weight: 600}).WithFlex(fluidui.FlexStyle{Grow: 1}),
			fluidui.NewButton("Share", fluidui.ButtonProps{Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: lucide.Share2}}),
			fluidui.NewButton("Publish", fluidui.ButtonProps{})),
		// Wrap lets the tags continue on the next line when they run out of room.
		fluidui.NewFlex(fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 6},
			fluidui.NewBadge("performance", fluidui.Secondary),
			fluidui.NewBadge("accessibility", fluidui.Secondary),
			fluidui.NewBadge("windows", fluidui.Outline),
			fluidui.NewBadge("macos", fluidui.Outline),
			fluidui.NewBadge("linux", fluidui.Outline),
			fluidui.NewBadge("breaking change", fluidui.Destructive)),
		fluidui.NewSeparator(),
		// Justify spreads the free space between the items.
		fluidui.NewFlex(fluidui.FlexStyle{Justify: fluidui.SpaceBetween, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Released 12 November", fluidui.TextProps{Size: 12}),
			fluidui.NewText("18.4 MB", fluidui.TextProps{Size: 12})))
}
```

## API

### NewFlex

```go
func NewFlex(style FlexStyle, children ...Element) Element
```

NewFlex는 기존 Flex 레이아웃 엔진을 사용하여 자식 요소를 배치합니다.

### FlexStyle

```go
type FlexStyle struct {
	Direction                           FlexDirection
	Wrap                                FlexWrap
	Justify                             FlexJustify
	AlignItems, AlignContent, AlignSelf FlexAlign
	Gap, RowGap, ColumnGap              float64
	Padding, Margin                     Edges
	AutoMargin                          AutoMargins
	Grow, Shrink                        float64
	NoShrink                            bool
	// AspectRatio is the preferred border-box width/height ratio. Zero is auto
	// (ImageKind uses its bitmap's natural ratio);
	// a positive finite ratio supplies an automatic dimension from the other
	// dimension. Two definite dimensions and cross-axis stretching take precedence.
	AspectRatio                              float64
	Basis, Width, Height                     Length
	MinWidth, MinHeight, MaxWidth, MaxHeight Length
	Order                                    int
	Position                                 FlexPosition
	Left, Right, Top, Bottom                 Length
}
```

FlexStyle은 컨테이너 속성과 항목 속성을 모두 제공합니다. FlexKind는 자식 요소를 배치하며, 다른 위젯 종류는 항목 속성만 사용합니다. Width와 Height는 border-box 길이입니다. 자동 최소 크기는 0입니다. Shrink의 영값은 1을 의미하며, NoShrink는 축소를 명시적으로 비활성화합니다. 레이아웃에는 외부 엔진, Rust, Cgo 또는 추가 네이티브 라이브러리를 사용하지 않습니다.

### Edges

```go
type Edges struct{ Top, Right, Bottom, Left float64 }
```

### Length

```go
type Length struct {
	Value float64
	Unit  LengthUnit
}
```

Length의 영값은 auto입니다. Percent에는 .5이 아니라 Percent(50) 같은 값을 사용합니다.

터미널에서 이 API를 확인하려면 위에 나온 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewFlex`을 실행하세요.
