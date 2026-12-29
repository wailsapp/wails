---
title: "圖示"
description: "圖示會從內建的 Lucide 圖示集中繪製一個清晰的線條字形。除非您另行指定顏色，否則它會採用佈景主題的文字顏色，並縮放至您設定的任何尺寸。"
slug: "experimental/fluidui/reference/components/icon"
sourcePath: "experimental/fluidui/reference/components/icon.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/icon-dark.webp?theme=dark" alt="一列四個圖示：放大鏡、紅色愛心、細筆畫齒輪，以及較大的星星" width="302" height="115">
<img src="/assets/fluidui/reference/icon-light.webp?theme=light" alt="一列四個圖示：放大鏡、紅色愛心、細筆畫齒輪，以及較大的星星" width="302" height="115">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，您可以將其放在視窗樹中任何接受此類項目的位置。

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

NewIcon 會單獨顯示一個 Lucide 圖示。其自然尺寸為24×24。若要將圖示放入按鈕、切換控制項或類似元件中，請改為向該元件提供 IconSlots。Element.Icon(name) 接受字串名稱，適合用於僅在執行階段才知道的名稱。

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

IconOptions 遵循 Lucide 的 SVG 預設值：圓形線帽與接合、除上游已填滿的細節外不填色，以及2個 viewBox 單位的筆畫寬度。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewIcon`。
