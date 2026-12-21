---
title: "折叠面板"
description: "按下触发控件时，折叠面板会显示或隐藏一块内容。隐藏期间，内容会保留其状态，例如已输入的文本。"
slug: "experimental/fluidui/reference/components/collapsible"
sourcePath: "experimental/fluidui/reference/components/collapsible.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/collapsible-dark.webp?theme=dark" alt="一个标有“显示已更改文件”并带有展开图标的轮廓按钮，其下方是一个已展开的列表，其中包含三个文件名" width="308" height="214">
<img src="/assets/fluidui/reference/collapsible-light.webp?theme=light" alt="一个标有“显示已更改文件”并带有展开图标的轮廓按钮，其下方是一个已展开的列表，其中包含三个文件名" width="308" height="214">
</figure>

## 示例

以上图片由这段代码绘制。它返回一个`Element`，你可以将其放在窗口树中任何接受该类型的位置。

```go
func collapsibleExample() fluidui.Element {
	return fluidui.NewCollapsible(fluidui.CollapsibleProps{Open: true},
		fluidui.NewButton("Show changed files", fluidui.ButtonProps{
			Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.ChevronsUpDown}, Trigger: "repo-files",
		}).WithFlex(fluidui.FlexStyle{AlignSelf: fluidui.AlignStart}),
		// The content keeps its state while it is closed.
		fluidui.NewCollapsibleContent(
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, Padding: fluidui.AllEdges(8)},
				fluidui.NewText("README.md", fluidui.TextProps{}),
				fluidui.NewText("docs/install.md", fluidui.TextProps{}),
				fluidui.NewText("cmd/server/main.go", fluidui.TextProps{})))).ID("repo-files")
}
```

## API

### NewCollapsible

```go
func NewCollapsible(props CollapsibleProps, children ...Element) Element
```

### NewCollapsibleContent

```go
func NewCollapsibleContent(children ...Element) Element
```

### CollapsibleProps

```go
type CollapsibleProps struct {
	Open         bool
	OnOpenChange func(bool)
}
```

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCollapsible`，并使用上述任意名称。
