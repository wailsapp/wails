---
title: "图标"
description: "图标以清晰的线条图形式绘制内置 Lucide 图标集中的一个字形。除非另行指定颜色，否则它会使用主题的文本颜色，并缩放至你设置的任意尺寸。"
slug: "experimental/fluidui/reference/components/icon"
sourcePath: "experimental/fluidui/reference/components/icon.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/icon-dark.webp?theme=dark" alt="一行四个图标：放大镜、红心、细描边齿轮和一个较大的星形" width="302" height="115">
<img src="/assets/fluidui/reference/icon-light.webp?theme=light" alt="一行四个图标：放大镜、红心、细描边齿轮和一个较大的星形" width="302" height="115">
</figure>

## 示例

这是绘制上图的代码。它会返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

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

NewIcon 单独显示一个 Lucide 图标。其自然尺寸为24×24。若要在按钮、开关或类似组件中放置图标，请改为向该组件提供 IconSlots。Element.Icon(name) 接受字符串名称，适用于只能在运行时确定的名称。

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

IconOptions 遵循 Lucide 的 SVG 默认设置：使用圆形线帽和连接，无填充（上游已有填充的细节除外），描边宽度为2个 viewBox 单位。

若要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewIcon`，并使用上面的任意名称。
