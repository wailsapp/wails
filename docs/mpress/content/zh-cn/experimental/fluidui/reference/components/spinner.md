---
title: "旋转指示器"
description: "旋转指示器是一段转动的圆弧，在无法确定进度时表示某项操作正在进行。对于已知进度，请使用进度条。"
slug: "experimental/fluidui/reference/components/spinner"
sourcePath: "experimental/fluidui/reference/components/spinner.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/spinner-dark.webp?theme=dark" alt="文本“正在同步你的资料库”旁的小型旋转指示器" width="289" height="84">
<img src="/assets/fluidui/reference/spinner-light.webp?theme=light" alt="文本“正在同步你的资料库”旁的小型旋转指示器" width="289" height="84">
</figure>

## 示例

这是绘制上图的代码。它返回一个`Element`，可放在窗口树中任何接受该对象的位置。

```go
func spinnerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewSpinner().WithWidth(fluidui.Px(24)).WithHeight(fluidui.Px(24)),
		fluidui.NewText("Syncing your library…", fluidui.TextProps{}))
}
```

## API

### NewSpinner

```go
func NewSpinner() Element
```

要在终端中查看此 API，请使用上面的任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSpinner`。
