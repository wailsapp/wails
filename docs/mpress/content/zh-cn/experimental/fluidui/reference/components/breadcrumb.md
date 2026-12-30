---
title: "面包屑导航"
description: "面包屑以链接路径的形式显示用户在层级结构中的当前位置，并可让用户返回上级。标记为“当前”的项目表示当前页面。"
slug: "experimental/fluidui/reference/components/breadcrumb"
sourcePath: "experimental/fluidui/reference/components/breadcrumb.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/breadcrumb-dark.webp?theme=dark" alt="一条由箭头分隔的路径，依次显示“首页”、“组件”和“面包屑导航”，最后一项以粗体显示；其下方有一行文字，提示点击某个面包屑项" width="411" height="114">
<img src="/assets/fluidui/reference/breadcrumb-light.webp?theme=light" alt="一条由箭头分隔的路径，依次显示“首页”、“组件”和“面包屑导航”，最后一项以粗体显示；其下方有一行文字，提示点击某个面包屑项" width="411" height="114">
</figure>

## 示例

以上图片由这段代码绘制。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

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

要在终端中查看此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBreadcrumb`，并使用上面的任意名称。
