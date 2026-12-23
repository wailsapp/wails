---
title: "空状态"
description: "空状态会填充尚无内容的空间，说明缺少什么以及如何处理。请为其搭配一个用于启动首个操作的按钮。"
slug: "experimental/fluidui/reference/components/empty"
sourcePath: "experimental/fluidui/reference/components/empty.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/empty-dark.webp?theme=dark" alt="居中显示的文件夹图标、标题“尚无项目”、一行说明文字和“创建项目”按钮" width="337" height="340">
<img src="/assets/fluidui/reference/empty-light.webp?theme=light" alt="居中显示的文件夹图标、标题“尚无项目”、一行说明文字和“创建项目”按钮" width="337" height="340">
</figure>

## 示例

以下是绘制上图的代码。它会返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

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

要在终端中阅读此 API，请使用上面的任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewEmpty`。
