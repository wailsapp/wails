---
title: "아이콘"
description: "아이콘은 기본 제공 Lucide 세트의 글리프 하나를 선명한 선화로 그립니다. 다른 색상을 지정하지 않으면 테마의 텍스트 색상을 사용하며, 설정한 크기에 맞게 조정됩니다."
slug: "experimental/fluidui/reference/components/icon"
sourcePath: "experimental/fluidui/reference/components/icon.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/icon-dark.webp?theme=dark" alt="한 줄로 나열된 아이콘 네 개: 돋보기, 빨간색 하트, 획이 가는 톱니바퀴, 더 큰 별" width="302" height="115">
<img src="/assets/fluidui/reference/icon-light.webp?theme=light" alt="한 줄로 나열된 아이콘 네 개: 돋보기, 빨간색 하트, 획이 가는 톱니바퀴, 더 큰 별" width="302" height="115">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 이를 허용하는 창 트리의 어느 위치에나 배치할 수 있습니다.

```go
func iconExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 20, AlignItems: fluidui.AlignCenter},
		fluidui.NewIcon(lucide.Search, fluidui.IconOptions{}),
		// With no colour an icon follows the theme's foreground.
		fluidui.NewIcon(lucide.Heart, fluidui.IconOptions{Color: color.NRGBA{R: 225, G: 29, B: 72, A: 255}}),
		fluidui.NewIcon(lucide.Settings, fluidui.IconOptions{StrokeWidth: 1}).ID("settings"),
		fluidui.NewIcon(lucide.Star, fluidui.IconOptions{}).WithWidth(fluidui.Px(48)).WithHeight(fluidui.Px(48)))
}
```

## API

### NewIcon

```go
func NewIcon(glyph lucide.Icon, options IconOptions) Element
```

NewIcon은 Lucide 아이콘 하나를 단독으로 표시합니다. 기본 크기는 24×24입니다. 버튼, 토글 등의 내부에 아이콘을 배치하려면 대신 해당 컴포넌트에 IconSlots를 지정하세요. Element.Icon(name)은 문자열 이름을 인수로 받으며, 런타임에만 알 수 있는 이름에 적합합니다.

### IconOptions

```go
type IconOptions struct {
	// Nil inherits Theme.Foreground. A ThemeColor is read from the theme as the icon
	// draws, so it follows a theme change. Explicit transparent colours draw nothing.
	Color color.Color
	// Zero selects Lucide's default 2; negative or nonfinite widths draw nothing.
	StrokeWidth float64
	// Keep stroke width in logical pixels as the icon is resized. Device scale
	// still applies, just as CSS pixels become physical pixels on Retina screens.
	AbsoluteStrokeWidth bool
}
```

IconOptions는 Lucide의 SVG 기본값을 따릅니다. 선 끝과 연결부는 둥글고, 원본에 채우기가 적용된 세부 요소를 제외하면 채우기가 없으며, 획 너비는 viewBox 단위로 2입니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewIcon`을 실행하세요.
