---
title: "麵包屑導覽"
description: "麵包屑導覽以連結路徑顯示使用者目前在階層結構中的位置，並可讓使用者返回上層。標示為「目前」的項目即為目前頁面。"
slug: "experimental/fluidui/reference/components/breadcrumb"
sourcePath: "experimental/fluidui/reference/components/breadcrumb.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/breadcrumb-dark.webp?theme=dark" alt="一條依序顯示「首頁」、「元件」和「麵包屑導覽」的路徑，各項之間以 V 形箭頭分隔，最後一項以粗體顯示；下方有一行文字提示點選麵包屑項目" width="411" height="114">
<img src="/assets/fluidui/reference/breadcrumb-light.webp?theme=light" alt="一條依序顯示「首頁」、「元件」和「麵包屑導覽」的路徑，各項之間以 V 形箭頭分隔，最後一項以粗體顯示；下方有一行文字提示點選麵包屑項目" width="411" height="114">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，可放在視窗樹中任何接受此類項目的位置。

```go
func breadcrumbExample() fluidui.Element {
	status := fluidui.NewText("Click a crumb", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewBreadcrumb(fluidui.BreadcrumbProps{
			Items: []fluidui.BreadcrumbItem{
				{Value: "home", Text: "Home"},
				{Value: "components", Text: "Components"},
				{Value: "breadcrumb", Text: "Breadcrumb", Current: true},
			},
			OnNavigate: func(value string) { status.Widget.Text = "Go to " + value },
		}),
		status)
}
```

## API

### NewBreadcrumb

```go
func NewBreadcrumb(props BreadcrumbProps) Element
```

### BreadcrumbProps

```go
type BreadcrumbProps struct {
	Items      []BreadcrumbItem
	OnNavigate func(string)
}
```

### BreadcrumbItem

```go
type BreadcrumbItem struct {
	Value, Text string
	Current     bool
}
```

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBreadcrumb`。
