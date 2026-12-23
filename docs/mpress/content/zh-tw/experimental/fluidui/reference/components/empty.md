---
title: "空白狀態"
description: "空白狀態會填滿尚無內容的空間，說明缺少什麼以及該如何處理。請搭配一個可啟動第一個操作的按鈕。"
slug: "experimental/fluidui/reference/components/empty"
sourcePath: "experimental/fluidui/reference/components/empty.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/empty-dark.webp?theme=dark" alt="置中的資料夾圖示，下方依序是「尚無專案」標題、一行說明文字和「建立專案」按鈕" width="337" height="340">
<img src="/assets/fluidui/reference/empty-light.webp?theme=light" alt="置中的資料夾圖示，下方依序是「尚無專案」標題、一行說明文字和「建立專案」按鈕" width="337" height="340">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回一個`Element`，您可以將其放在視窗樹中任何可接受此物件的位置。

```go
func emptyExample() fluidui.Element {
	status := fluidui.NewText("", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewEmpty("No projects yet", fluidui.EmptyProps{Description: "Create a project to get started.", Icon: "folder"}),
		fluidui.NewButton("Create project", fluidui.ButtonProps{OnClick: func() { status.Widget.Text = "Creating a project…" }}),
		status)
}
```

## API

### NewEmpty

```go
func NewEmpty(title string, props EmptyProps) Element
```

### EmptyProps

```go
type EmptyProps struct{ Description, Icon string }
```

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewEmpty`。
