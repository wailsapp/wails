---
title: "鍵盤按鍵"
description: "Kbd 會繪製鍵帽，讓說明文字和選單能以使用者實際按下的按鍵顯示快捷鍵。每個按鍵各使用一個 Kbd。"
slug: "experimental/fluidui/reference/components/kbd"
sourcePath: "experimental/fluidui/reference/components/kbd.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/kbd-dark.webp?theme=dark" alt="兩行文字，每行後方都有鍵帽：使用 Ctrl 和 S 儲存，以及使用 Command、Shift 和 P 開啟命令面板" width="308" height="118">
<img src="/assets/fluidui/reference/kbd-light.webp?theme=light" alt="兩行文字，每行後方都有鍵帽：使用 Ctrl 和 S 儲存，以及使用 Command、Shift 和 P 開啟命令面板" width="308" height="118">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回一個`Element`，您可以將其放在
視窗樹中任何接受此類值的位置。

```go
func kbdExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Save", fluidui.TextProps{}),
			fluidui.NewKbd("Ctrl"), fluidui.NewKbd("S")).ID("save"),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Command palette", fluidui.TextProps{}),
			fluidui.NewKbd("⌘").ID("cmd"), fluidui.NewKbd("⇧"), fluidui.NewKbd("P")))
}
```

## API

### NewKbd

```go
func NewKbd(text string) Element
```

若要在終端機中閱讀此 API，請使用上方任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewKbd`。
