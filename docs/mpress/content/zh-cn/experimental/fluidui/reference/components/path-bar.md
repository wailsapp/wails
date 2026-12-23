---
title: "路径栏"
description: "路径栏以轨迹形式显示文件路径或其他深层位置，类似文件管理器中的路径栏。当路径长度超出可用空间时，它会保持末端可见，并且每个路径层级都可选择。"
slug: "experimental/fluidui/reference/components/path-bar"
sourcePath: "experimental/fluidui/reference/components/path-bar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/path-bar-dark.webp?theme=dark" alt="由五个层级 Home、Projects、website、assets 和 images 组成的路径轨迹，各层级之间以尖括号分隔，最后一个层级突出显示；其下方有一行文字，提示单击文件夹" width="505" height="122">
<img src="/assets/fluidui/reference/path-bar-light.webp?theme=light" alt="由五个层级 Home、Projects、website、assets 和 images 组成的路径轨迹，各层级之间以尖括号分隔，最后一个层级突出显示；其下方有一行文字，提示单击文件夹" width="505" height="122">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

```go
func pathBarExample() fluidui.Element {
	status := fluidui.NewText("Click a folder", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPathBar(&fluidui.PathBar{
			Items: []fluidui.PathStep{
				{ID: "home", Text: "Home"},
				{ID: "projects", Text: "Projects"},
				{ID: "website", Text: "website"},
				{ID: "assets", Text: "assets"},
				{ID: "images", Text: "images"},
			},
			Active:   "images",
			OnSelect: func(id string) { status.Widget.Text = "Open " + id },
		}),
		status)
}
```

## API

### NewPathBar

```go
func NewPathBar(b *PathBar) Element
```

NewPathBar 提供一个 Tab 停靠点。按 Left/Right 和 Home/End 可移动键盘光标；按 Enter/Space 可通过 OnSelect 激活光标所在项。每个层级还会公开原生无障碍焦点和激活操作。

### PathBar

```go
type PathBar struct {
	Items    []PathStep
	Active   string
	OnSelect func(id string)
	// contains filtered or unexported fields
}
```

PathBar 表示路径轨迹的状态：应用程序就地更改 Items 和 Active，然后使宿主失效。当路径轨迹的长度超出其宽度时，它会保持末端可见。获得键盘焦点时，会显示当前聚焦的层级。

### PathStep

```go
type PathStep struct{ ID, Text string }
```

PathStep 是面包屑路径中的一个层级。ID 用于标识逻辑层级，在同一条路径轨迹中应保持唯一。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPathBar`，并使用上面的任意名称。
