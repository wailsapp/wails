---
title: "源列表"
description: "源列表是一种 macOS 风格的侧边栏：带色调的面板包含小型分区标题和多行项目，每行都有图标，并以圆角样式显示选中项。它可以像 Finder 中那样完全折叠隐藏。"
slug: "experimental/fluidui/reference/components/source-list"
sourcePath: "experimental/fluidui/reference/components/source-list.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/source-list-dark.webp?theme=dark" alt="带色调的侧边栏，其中“个人收藏”分区包含“最近使用”“文稿”和“下载”，“位置”分区包含“Macintosh HD”和“云端”；“最近使用”已选中，侧边显示所选项目的名称" width="457" height="420">
<img src="/assets/fluidui/reference/source-list-light.webp?theme=light" alt="带色调的侧边栏，其中“个人收藏”分区包含“最近使用”“文稿”和“下载”，“位置”分区包含“Macintosh HD”和“云端”；“最近使用”已选中，侧边显示所选项目的名称" width="457" height="420">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可放在窗口树中任何接受该值的位置。

```go
func sourceListExample() fluidui.Element {
	status := fluidui.NewText("Recents", fluidui.TextProps{})
	list, err := fluidui.NewSourceList("places", fluidui.SourceListProps{
		Sections: []fluidui.SourceListSection{
			{Title: "Favourites", Items: []fluidui.SourceListItem{
				{ID: "recents", Title: "Recents", Icon: lucide.Clock},
				{ID: "documents", Title: "Documents", Icon: lucide.FileText},
				{ID: "downloads", Title: "Downloads", Icon: lucide.Download},
			}},
			{Title: "Locations", Items: []fluidui.SourceListItem{
				{ID: "disk", Title: "Macintosh HD", Icon: lucide.HardDrive},
				{ID: "cloud", Title: "Cloud", Icon: lucide.Cloud},
			}},
		},
		Selected: "recents",
		OnSelect: func(id string) { status.Widget.Text = id },
	})
	if err != nil {
		return fluidui.NewText(err.Error(), fluidui.TextProps{})
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(260)},
		list.Element,
		fluidui.NewFlex(fluidui.FlexStyle{Grow: 1, Padding: fluidui.AllEdges(16)}, status))
}
```

## API

### NewSourceList

```go
func NewSourceList(id string, p SourceListProps) (*SourceList, error)
```

NewSourceList 用于构建侧边栏。ID 必须唯一且不能为空。

### SourceListProps

```go
type SourceListProps struct {
	Sections []SourceListSection
	Selected string  // ID of the initially selected item; default is the first item
	Width    float64 // default 232
	// OnSelect runs on the UI goroutine after the selection changes.
	OnSelect func(id string)
}
```

SourceListProps 用于配置 NewSourceList。

### SourceListSection

```go
type SourceListSection struct {
	Title string
	Items []SourceListItem
}
```

SourceListSection 将项目归入一个小型弱化标题下，类似 Finder 中的“个人收藏”/“iCloud”/“位置”。

### SourceListItem

```go
type SourceListItem struct {
	ID, Title string
	Icon      lucide.Icon
}
```

SourceListItem 表示侧边栏分区中的一个目标位置。

### SourceList

```go
type SourceList struct {
	// Element is the sidebar to place in a Row. When collapsed it takes no space.
	Element Element

}
```

SourceList 是一种 macOS 风格的源列表：带色调的侧边栏表面、弱化的分区标题，以及带有蓝色图标和圆角选中样式的项目行。它可以像 Finder 中那样完全折叠，并通过 SourceListToggle 切换。

要在终端中阅读此 API，请使用上述任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSourceList`。
