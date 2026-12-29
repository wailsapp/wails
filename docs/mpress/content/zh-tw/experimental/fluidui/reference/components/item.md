---
title: "項目"
description: "項目是清單中的一列，包含圖示、標題和說明。可用於設定、搜尋結果，以及每個項目都為某個事物命名的任何清單。"
slug: "experimental/fluidui/reference/components/item"
sourcePath: "experimental/fluidui/reference/components/item.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/item-dark.webp?theme=dark" alt="兩列清單項目：「文件」有圖示和外框，「版本資訊」沒有圖示和外框" width="644" height="263">
<img src="/assets/fluidui/reference/item-light.webp?theme=light" alt="兩列清單項目：「文件」有圖示和外框，「版本資訊」沒有圖示和外框" width="644" height="263">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，您可以將其放在視窗樹狀結構中任何接受此項目的位置。

```go
func itemExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(420)},
		fluidui.NewItem("Documentation", fluidui.ItemProps{Description: "Guides and the API reference.", Icon: "info", Variant: fluidui.Outline}),
		fluidui.NewItem("Release notes", fluidui.ItemProps{Description: "What changed in version 3.2."}))
}
```

## API

### NewItem

```go
func NewItem(title string, props ItemProps) Element
```

### ItemProps

```go
type ItemProps struct {
	Description, Icon string
	Variant           Variant
}
```

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewItem`。
