---
title: "盒模型"
description: "盒模型图像浏览器开发者工具一样，以嵌套框的形式显示元素的外边距、边框、内边距和内容尺寸。"
slug: "experimental/fluidui/reference/components/box-model"
sourcePath: "experimental/fluidui/reference/components/box-model.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/box-model-dark.webp?theme=dark" alt="在 320 × 96 的内容框周围，嵌套着标注为外边距、边框和内边距的框" width="817" height="352">
<img src="/assets/fluidui/reference/box-model-light.webp?theme=light" alt="在 320 × 96 的内容框周围，嵌套着标注为外边距、边框和内边距的框" width="817" height="352">
</figure>

## 示例

以下是绘制上图的代码。它返回一个`Element`，可放在窗口树中任何接受该对象的位置。

```go
func boxModelExample() fluidui.Element {
	return fluidui.NewBoxModel(&fluidui.BoxModelValues{
		Present: true,
		Margin:  [4]float64{16, 24, 16, 24},
		Border:  [4]float64{1, 1, 1, 1},
		Padding: [4]float64{12, 16, 12, 16},
		Width:   320,
		Height:  96,
	}).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(220), NoShrink: true})
}
```

## API

### NewBoxModel

```go
func NewBoxModel(values *BoxModelValues) Element
```

NewBoxModel 绘制\*values 的嵌套外边距框、边框、内边距框和内容框；应用程序会原地更新这些值（然后使宿主失效）。设置 Hover 后，将鼠标悬停在某一环形区域上时，会通过 OnHover 报告该区域（"margin"、"border"、"padding"、"content" 或 ""）。

### BoxModelValues

```go
type BoxModelValues struct {
	Margin, Border, Padding [4]float64
	Width, Height           float64
	Present                 bool
	// Position names the element's position when it is not static, for the
	// diagram's caption.
	Position string
}
```

BoxModelValues 表示盒模型图所显示的内容：实际使用的上、右、下、左各边值以及内容尺寸。对于没有盒子的元素，Present 为 false。

要在终端中查看此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBoxModel`，并使用上面的任意名称。
