---
title: "可调整大小"
description: "可调整大小的面板可左右或上下排列，面板之间设有可拖动的分隔条。面板可以设置大小限制并折叠，分隔条也支持键盘操作。"
slug: "experimental/fluidui/reference/components/resizable"
sourcePath: "experimental/fluidui/reference/components/resizable.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/resizable-dark.webp?theme=dark" alt="两张并排的卡片，左侧为“文件夹”，右侧为“消息”，中间是带抓握手柄的分隔条" width="828" height="308">
<img src="/assets/fluidui/reference/resizable-light.webp?theme=light" alt="两张并排的卡片，左侧为“文件夹”，右侧为“消息”，中间是带抓握手柄的分隔条" width="828" height="308">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可以放在窗口树中任何接受该对象的位置。

```go
func resizableExample() fluidui.Element {
	return fluidui.NewResizable(fluidui.ResizableProps{
		Options: fluidui.ResizableOptions{
			WithHandle: true,
			// Sizes are percentages, keyed by the panel's ID.
			Panels: map[string]fluidui.ResizablePanelOptions{
				"folders": {Size: 35, MinSize: 20, MaxSize: 60},
			},
		},
	},
		fluidui.NewCard(fluidui.CardProps{Title: "Folders", Description: "Drag the divider."},
			fluidui.NewText("Inbox, Sent, Drafts", fluidui.TextProps{})),
		fluidui.NewCard(fluidui.CardProps{Title: "Message", Description: "Or focus it and use the arrow keys."},
			fluidui.NewText("Hello, the new build is ready for review.", fluidui.TextProps{})).ID("message")).
		WithFlex(fluidui.FlexStyle{Height: fluidui.Px(180)})
}
```

## API

### NewResizable

```go
func NewResizable(props ResizableProps, panels ...Element) Element
```

### ResizableProps

```go
type ResizableProps struct {
	Options            ResizableOptions
	OnChange, OnCommit func([]ResizablePanelSize)
}
```

### ResizableOptions

```go
type ResizableOptions struct {
	Vertical, WithHandle bool
	KeyboardStep         float64
	Panels               map[string]ResizablePanelOptions
	// contains filtered or unexported fields
}
```

ResizableOptions 将组的直接子项排列为经过裁剪的面板。Panels 以子项 ID 为键；未包含的子项采用相同的自动大小且不受约束。组或窗口调整大小后，各面板的大小会以百分比形式保留。分隔条支持指针拖动、方向键（KeyboardStep%，默认为5）、Home/End 键，以及用 Enter 键折叠或恢复前一个面板。Escape 键可取消正在进行的拖动。

### ResizablePanelOptions

```go
type ResizablePanelOptions struct {
	Size, MinSize, MaxSize float64
	Collapsible, Collapsed bool
	CollapsedSize          float64
}
```

ResizablePanelOptions 描述扣除一像素分隔条后，各面板在组空间中所占的百分比。Size=0表示自动；MaxSize=0表示100。面板折叠时使用 CollapsedSize，否则其大小保持在 MinSize 和 MaxSize 之间。

### ResizablePanelSize

```go
type ResizablePanelSize struct {
	ID        string
	Size      float64
	Collapsed bool
}
```

ResizablePanelSize 是 Change 和 Commit 事件所携带的已复制\[]ResizablePanelSize 中的一个条目。新布局生成后会触发 Change；指针或键盘调整大小结束时会触发 Commit。CancelPointer/Escape 会恢复拖动前的原始布局。

要在终端中阅读此 API，请使用上述任一名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewResizable`。
