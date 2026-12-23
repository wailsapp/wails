---
title: "骨架屏"
description: "骨架屏是柔和的灰色区块，用来为仍在加载的内容预留位置，避免内容载入时页面发生跳动。"
slug: "experimental/fluidui/reference/components/skeleton"
sourcePath: "experimental/fluidui/reference/components/skeleton.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/skeleton-dark.webp?theme=dark" alt="一个灰色圆形，旁边有两条长度不同的灰色横条，勾勒出带有标题和副标题的头像轮廓" width="840" height="134">
<img src="/assets/fluidui/reference/skeleton-light.webp?theme=light" alt="一个灰色圆形，旁边有两条长度不同的灰色横条，勾勒出带有标题和副标题的头像轮廓" width="840" height="134">
</figure>

## 示例

以下是绘制上图的代码。它会返回一个`Element`，你可以将其放在窗口树中任何接受此类型的位置。

```go
func skeletonExample() fluidui.Element {
	// A skeleton holds the place of content that is still loading.
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewSkeleton().ID("avatar").WithWidth(fluidui.Px(48)).WithHeight(fluidui.Px(48)),
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
			fluidui.NewSkeleton().WithWidth(fluidui.Px(260)).WithHeight(fluidui.Px(16)),
			fluidui.NewSkeleton().WithWidth(fluidui.Px(190)).WithHeight(fluidui.Px(16))))
}
```

## API

### NewSkeleton

```go
func NewSkeleton() Element
```

若要在终端中阅读此 API，请使用上方任一名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSkeleton`。
