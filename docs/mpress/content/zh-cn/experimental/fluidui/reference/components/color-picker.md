---
title: "颜色选择器"
description: "颜色选择器通过饱和度与亮度方块和色相滑块来选取颜色，并提供十六进制输入框和可选的 Alpha 通道。NewColorPicker 返回一个控制器，你可以将其转换为元素。"
slug: "experimental/fluidui/reference/components/color-picker"
sourcePath: "experimental/fluidui/reference/components/color-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/color-picker-dark.webp?theme=dark" alt="一个颜色选择器，其中包含紫色饱和度方块、色相滑块和显示 7C3AED 的十六进制输入框，其下方显示“强调色 #7C3AED”" width="403" height="408">
<img src="/assets/fluidui/reference/color-picker-light.webp?theme=light" alt="一个颜色选择器，其中包含紫色饱和度方块、色相滑块和显示 7C3AED 的十六进制输入框，其下方显示“强调色 #7C3AED”" width="403" height="408">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，你可以将其放在窗口树中任何接受该类型的位置。

```go
func colorPickerExample() fluidui.Element {
	status := fluidui.NewText("Accent #7C3AED", fluidui.TextProps{})
	picker := fluidui.NewColorPicker(fluidui.ColorPickerOptions{
		Color: color.NRGBA{R: 0x7c, G: 0x3a, B: 0xed, A: 0xff},
		OnCommit: func(c color.NRGBA) {
			status.Widget.Text = fmt.Sprintf("Accent #%02X%02X%02X", c.R, c.G, c.B)
		},
	})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		picker.Element("accent"),
		status)
}
```

## API

### NewColorPicker

```go
func NewColorPicker(options ColorPickerOptions) *ColorPicker
```

NewColorPicker 是一个带十六进制输入框的色相、饱和度和值选择器，初始颜色为 options.Color。可通过 Element 将其放入树中，或通过 Widgets 与 AddTree 配合使用；使用 Color 和 SetColor 读取或设置其颜色。

### ColorPickerOptions

```go
type ColorPickerOptions struct {
	Color              color.NRGBA
	Alpha, Compact     bool
	OnChange, OnCommit func(color.NRGBA)
}
```

ColorPickerOptions 用于配置由 GPU 绘制的 HSV 选择器。Alpha 会启用不透明度渐变条和八位十六进制颜色值。Compact 会显示一个色样和十六进制输入框，点击后在弹出层中打开选择器。OnChange 会报告实时修改；OnCommit 会报告已完成的指针手势、键盘步进操作或有效的十六进制值修改。取消指针操作会将颜色恢复为手势开始时的颜色，且不会提交更改。

### ColorPicker

```go
type ColorPicker struct {
	// contains filtered or unexported fields
}
```

ColorPicker 是一个已挂载选择器的渲染器无关状态。Widgets 将其绑定到一棵 UI 树。所有方法和回调都使用该 UI 的 goroutine。

#### 方法

```go
func (p *ColorPicker) BindValue(r Ref[string]) (unbind func(), err error)
```

BindValue 将选择器与 r 以十六进制颜色值进行双向绑定，就像 Element.BindValue 对控件所做的那样。选择器不是 Element：它通过 Widgets 接入树，因此请在注册 Widgets 后，在 UI 线程上调用此方法。空值会保持当前颜色不变。

```go
func (p *ColorPicker) Color() color.NRGBA
```

```go
func (p *ColorPicker) Element(id string) Element
```

Element 将选择器作为普通元素返回，可像其他元素一样放入树中，并以 id 作为其 ID；选择器会绑定到树所加入的 UI。与 Widgets 一样，它同一时间只能用于一棵已挂载的树。

```go
func (p *ColorPicker) Open()
```

Open 会在 Compact 选择器的色样下方显示其弹出层（或将其关闭）。

```go
func (p *ColorPicker) SetColor(value color.NRGBA)
```

SetColor 更新选择器，但不会调用回调。无彩色会保留上一次的色相，因此拖动经过白色或黑色时不会重置色相。

```go
func (p *ColorPicker) Widgets(app *UI, id, parent string) []*Widget
```

Widgets 返回供 AddTree 或 Replace 使用的、父项在子项之前的定义。第一个 widget 是一个弹性布局容器，调用方可以更改其位置和宽度。每个 ColorPicker 实例同一时间只能绑定到一棵已挂载的树。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewColorPicker`，并使用上面的任意名称。
