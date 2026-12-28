---
title: "列表项"
description: "列表项是列表中的一行，由图标、标题和说明组成。它适用于设置、搜索结果以及每个条目都用于指称某项内容的任何列表。"
slug: "experimental/fluidui/reference/components/item"
sourcePath: "experimental/fluidui/reference/components/item.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/item-dark.webp?theme=dark" alt="两个列表行：Documentation 带有图标和轮廓，Release notes 不带图标和轮廓" width="644" height="263">
<img src="/assets/fluidui/reference/item-light.webp?theme=light" alt="两个列表行：Documentation 带有图标和轮廓，Release notes 不带图标和轮廓" width="644" height="263">
</figure>

## 示例

以上图片由这段代码绘制。它返回一个`Element`，你可以将其放在窗口树中任何接受该类型的位置。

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

要在终端中查看此 API，请使用上述任一名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewItem`。
