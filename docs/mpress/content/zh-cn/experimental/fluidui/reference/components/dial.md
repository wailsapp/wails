---
title: "旋钮"
description: "旋钮可通过拖动或使用方向键在指定范围内选取数值，适合画笔大小等紧凑型控件。"
slug: "experimental/fluidui/reference/components/dial"
sourcePath: "experimental/fluidui/reference/components/dial.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/dial-dark.webp?theme=dark" alt="一个设为中间值的圆形旋钮，旁边显示文本“画笔大小：50”" width="268" height="114">
<img src="/assets/fluidui/reference/dial-light.webp?theme=light" alt="一个设为中间值的圆形旋钮，旁边显示文本“画笔大小：50”" width="268" height="114">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可放在窗口树中任何接受该类型的位置。

```go
func dialExample() fluidui.Element {
	size := fluidui.NewText("Brush size: 50", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 16, AlignItems: fluidui.AlignCenter},
		fluidui.NewDial(fluidui.SliderProps{
			Value: 50,
			Max:   100,
			OnChange: func(v float64) {
				size.Widget.Text = fmt.Sprintf("Brush size: %.0f", v)
			},
		}),
		size)
}
```

## API

### NewDial

```go
func NewDial(p SliderProps) Element
```

NewDial 是一种绘制为圆形旋钮的滑块：可在旋钮上拖动，也可使用滑块的方向键、Home 键和 End 键进行操作。它的值、范围、步长和回调与 Slider 相同。

### SliderProps

```go
type SliderProps struct {
	Value, Min, Max, Step float64
	Disabled, Invalid     bool
	OnChange, OnCommit    func(float64)
}
```

当上下界均为零时，SliderProps 使用0..100范围。Step 默认为1。

要在终端中查看此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDial`，并使用上面的任意名称。
