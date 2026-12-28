---
title: "按鈕"
description: "使用指標、Enter 鍵或空白鍵按下按鈕時，按鈕會執行動作。它提供六種樣式變體、可包含圖示，也可僅顯示圖示。"
slug: "experimental/fluidui/reference/components/button"
sourcePath: "experimental/fluidui/reference/components/button.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/button-dark.webp?theme=dark" alt="七個按鈕：預設、次要、外框、幽靈、破壞性、以彩色文字呈現的連結，以及淡化顯示的停用按鈕；接著是一列含圖示的按鈕，以及一行顯示其中一個按鈕已被按下幾次的文字" width="772" height="270">
<img src="/assets/fluidui/reference/button-light.webp?theme=light" alt="七個按鈕：預設、次要、外框、幽靈、破壞性、以彩色文字呈現的連結，以及淡化顯示的停用按鈕；接著是一列含圖示的按鈕，以及一行顯示其中一個按鈕已被按下幾次的文字" width="772" height="270">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回`Element`，可放在視窗樹狀結構中任何接受該值的位置。

```go
func buttonExample() fluidui.Element {
	presses := 0
	status := fluidui.NewText("Press any button", fluidui.TextProps{})
	press := func() {
		presses++
		status.Widget.Text = fmt.Sprintf("Pressed %d times", presses)
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("Default", fluidui.ButtonProps{OnClick: press}),
			fluidui.NewButton("Secondary", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: press}),
			fluidui.NewButton("Outline", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: press}),
			fluidui.NewButton("Ghost", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: press}),
			fluidui.NewButton("Destructive", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: press}),
			fluidui.NewButton("Link", fluidui.ButtonProps{Variant: fluidui.Link, OnClick: press}),
			fluidui.NewButton("Disabled", fluidui.ButtonProps{Disabled: true})),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("Download", fluidui.ButtonProps{Icons: fluidui.IconSlots{Leading: lucide.Download}, OnClick: press}),
			fluidui.NewButton("Next", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Trailing: lucide.ChevronRight}, OnClick: press}),
			// An icon-only button keeps its text as its tooltip and accessible name.
			fluidui.NewButton("Add", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, IconOnly: true, OnClick: press})),
		status)
}
```

## API

### NewButton

```go
func NewButton(text string, props ButtonProps) Element
```

NewButton 是一個標示為 text 的按鈕；使用指標、Enter 鍵或空白鍵按下時，會執行 props.OnClick。設定 IconOnly 後，text 會作為工具提示，以及螢幕閱讀器讀出的名稱。

### ButtonProps

```go
type ButtonProps struct {
	Variant  Variant
	Disabled bool
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square button. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly             bool
	Trigger, CloseTarget string
	OnClick              func()
}
```

ButtonProps 用於設定動作。Trigger 會開啟覆疊層或切換可摺疊元件；CloseTarget 會關閉覆疊層。OnClick 會在啟用後執行。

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

### IconSlots

```go
type IconSlots struct {
	Leading, Trailing lucide.Icon
	Options           IconOptions
	// contains filtered or unexported fields
}
```

IconSlots 會在元件文字的前後配置 Lucide 圖示。這是在元件中放置圖示的建議方式：圖示是具型別的 lucide.Icon 值，會在編譯程式碼時接受檢查。Element.Icon(name) 透過字串名稱執行相同操作，而 NewIcon 則建立可獨立顯示的圖示。元件會管理大小、間距、狀態色彩及停用時的不透明度。若控制項僅顯示圖示，請在 ButtonProps 或 ToggleProps 上設定 IconOnly。Options 會覆寫圖示的色彩或筆畫，而非標籤的外觀。具型別的圖示和 Renderer.DrawIcon 一樣，需要 GPU IconBackend。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewButton`，並使用上述任一名稱。
