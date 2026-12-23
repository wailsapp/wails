---
title: "切換按鈕"
description: "切換按鈕按下後會保持按下狀態，直到再次按下為止。它適合用於粗體文字等開啟或關閉的選項，並會回報每次變更。"
slug: "experimental/fluidui/reference/components/toggle"
sourcePath: "experimental/fluidui/reference/components/toggle.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toggle-dark.webp?theme=dark" alt="一列三個外框樣式的切換按鈕：粗體、斜體（已按下）及僅顯示圖示的底線；其下方有一行文字顯示「粗體已關閉」" width="368" height="137">
<img src="/assets/fluidui/reference/toggle-light.webp?theme=light" alt="一列三個外框樣式的切換按鈕：粗體、斜體（已按下）及僅顯示圖示的底線；其下方有一行文字顯示「粗體已關閉」" width="368" height="137">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，您可以將其放在視窗樹中任何接受此類值的位置。

```go
func toggleExample() fluidui.Element {
	status := fluidui.NewText("Bold is off", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
			fluidui.NewToggle("Bold", fluidui.ToggleProps{
				Variant: fluidui.Outline,
				Icons:   fluidui.IconSlots{Leading: lucide.Bold},
				OnChange: func(on bool) {
					if on {
						status.Widget.Text = "Bold is on"
					} else {
						status.Widget.Text = "Bold is off"
					}
				},
			}),
			fluidui.NewToggle("Italic", fluidui.ToggleProps{Variant: fluidui.Outline, Pressed: true, Icons: fluidui.IconSlots{Leading: lucide.Italic}}),
			fluidui.NewToggle("Underline", fluidui.ToggleProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Underline}, IconOnly: true})),
		status)
}
```

## API

### NewToggle

```go
func NewToggle(text string, props ToggleProps) Element
```

### ToggleProps

```go
type ToggleProps struct {
	Pressed, Disabled bool
	Variant           Variant
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square toggle. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly bool
	OnChange func(bool)
}
```

### Variant

```go
type Variant string
```

Variant 用於選取控制項的外觀。其零值等同於 Default。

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

### IconSlots

```go
type IconSlots struct {
	Leading, Trailing lucide.Icon
	Options           IconOptions
	// contains filtered or unexported fields
}
```

IconSlots 會在元件文字的前後組合 Lucide 圖示。這是在元件中放置圖示的建議方式：圖示是具型別的 lucide.Icon 值，會在編譯程式碼時檢查。Element.Icon(name) 會使用字串名稱達成相同效果，而 NewIcon 則會建立可獨立顯示的圖示。元件會負責控制大小、間距、狀態色彩及停用時的不透明度。若控制項只顯示圖示，請在 ButtonProps 或 ToggleProps 上設定 IconOnly。Options 會覆寫圖示的色彩或筆畫，而不會改變標籤的外觀。具型別的圖示與 Renderer.DrawIcon 一樣，需要 GPU IconBackend。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToggle`。
