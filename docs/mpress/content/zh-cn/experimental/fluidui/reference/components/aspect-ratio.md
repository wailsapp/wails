---
title: "宽高比"
description: "宽高比容器按宽度比例保持高度，因此视频或图片在任何尺寸下都能保持其形状。如果子元素使用 .Fill()，它将填满该容器。"
slug: "experimental/fluidui/reference/components/aspect-ratio"
sourcePath: "experimental/fluidui/reference/components/aspect-ratio.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/aspect-ratio-dark.webp?theme=dark" alt="一张带有文本 16 : 9 的卡片，宽大于高，比例为 16 比 9" width="503" height="308">
<img src="/assets/fluidui/reference/aspect-ratio-light.webp?theme=light" alt="一张带有文本 16 : 9 的卡片，宽大于高，比例为 16 比 9" width="503" height="308">
</figure>

## 示例

以下是绘制上图的代码。它返回一个 `Element`，你可以将其放在窗口树中任何接受该类型的位置。

```go
func aspectRatioExample() fluidui.Element {
	// The box is 16:9 whatever its width, so a picture placed in it never jumps.
	return fluidui.NewAspectRatio(16.0/9,
		fluidui.NewCard(fluidui.CardProps{},
			fluidui.NewTypography("16 : 9", fluidui.TypographyProps{Style: fluidui.Heading2})).ID("poster").Fill()).ID("video").
		WithWidth(fluidui.Px(320))
}
```

## API

### NewAspectRatio

```go
func NewAspectRatio(ratio float64, children ...Element) Element
```

要在终端中阅读此 API 的文档，请使用上面的任意名称运行 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAspectRatio`。
