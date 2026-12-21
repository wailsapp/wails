---
title: "徽章"
description: "徽章是一種小型膠囊形標籤，以一兩個詞標示狀態、數量等資訊。Variant 決定其外觀，Tone 則依語意為其著色。"
slug: "experimental/fluidui/reference/components/badge"
sourcePath: "experimental/fluidui/reference/components/badge.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/badge-dark.webp?theme=dark" alt="上方一列有四個徽章：預設、次要、外框和破壞性；下方一列有三個帶色調的徽章：綠色的「已出貨」、琥珀色的「審查中」和紫色的「Beta」" width="485" height="134">
<img src="/assets/fluidui/reference/badge-light.webp?theme=light" alt="上方一列有四個徽章：預設、次要、外框和破壞性；下方一列有三個帶色調的徽章：綠色的「已出貨」、琥珀色的「審查中」和紫色的「Beta」" width="485" height="134">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，可放在視窗樹中任何接受此元素的位置。

```go
func badgeExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("Default", fluidui.Default),
			fluidui.NewBadge("Secondary", fluidui.Secondary),
			fluidui.NewBadge("Outline", fluidui.Outline),
			fluidui.NewBadge("Destructive", fluidui.Destructive)),
		// A tone colours a badge by what it means, in light and dark themes alike.
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("Shipped", fluidui.Secondary).Tone(fluidui.ToneSuccess),
			fluidui.NewBadge("In review", fluidui.Secondary).Tone(fluidui.ToneWarning),
			fluidui.NewBadge("Beta", fluidui.Secondary).Tone(fluidui.TonePurple)))
}
```

## API

### NewBadge

```go
func NewBadge(text string, variant Variant) Element
```

### Variant

```go
type Variant string
```

Variant 用於選擇控制項的外觀。其零值等同於 Default。

```go
const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)
```

### Tone

```go
type Tone string
```

Tone 是元件的具名色彩，與其 Variant 無關，例如 Success 徽章、Warning 警示、Purple 切換控制項和 Muted 文字。每種色調都有淺色值和深色值，並從目前使用的佈景主題中選取。如要使用自訂色彩，請使用 Element.Color。

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive 是佈景主題的破壞性操作色彩，也就是 Destructive 按鈕在每種外觀配置之淺色和深色模式下所使用的色彩；它適用於錯誤狀態，例如失敗工作項目的 StatusDot。Tones 不會列出此色調，因為 Variant Destructive 已能讓控制項呈現這種外觀。

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted 是佈景主題較低調的文字色彩，在每種外觀配置中皆有淺色值和深色值。它用於文字和排版，並不提供可套用至控制項的強調色。

```go
const ToneNone Tone = ""
```

```go
const TonePink Tone = "pink"
```

```go
const TonePurple Tone = "purple"
```

```go
const ToneSuccess Tone = "success"
```

```go
const ToneTeal Tone = "teal"
```

```go
const ToneWarning Tone = "warning"
```

### Element.Tone

```go
func (e Element) Tone(t Tone) Element
```

Tone 會以具名強調色重新為元素著色；Badge、Button、Toggle、ToggleGroup、Alert、Checkbox、Switch、Radio、Slider、Progress、Text 和 Typography 都會採用此設定。

若要在終端機中閱讀此 API，請以以上任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBadge`。
