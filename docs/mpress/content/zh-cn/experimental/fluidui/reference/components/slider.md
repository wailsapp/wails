---
title: "滑块"
description: "滑块可通过拖动滑块手柄或使用方向键在一定范围内选择数值，并可按步长吸附。"
slug: "experimental/fluidui/reference/components/slider"
sourcePath: "experimental/fluidui/reference/components/slider.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/slider-dark.webp?theme=dark" alt="两个水平滑块：第一个位于 100 范围内的 40 处，其下方显示“音量：40”；第二个位于其轨道前三分之一处稍偏前的位置" width="548" height="176">
<img src="/assets/fluidui/reference/slider-light.webp?theme=light" alt="两个水平滑块：第一个位于 100 范围内的 40 处，其下方显示“音量：40”；第二个位于其轨道前三分之一处稍偏前的位置" width="548" height="176">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

```go
func sliderExample() fluidui.Element {
	volume := fluidui.NewText("Volume: 40", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(360)},
		fluidui.NewSlider(fluidui.SliderProps{
			Value: 40,
			Max:   100,
			OnChange: func(v float64) {
				volume.Widget.Text = fmt.Sprintf("Volume: %.0f", v)
			},
		}),
		volume,
		fluidui.NewSlider(fluidui.SliderProps{Min: 0.5, Max: 2, Step: 0.25, Value: 1}))
}
```

## API

### NewSlider

```go
func NewSlider(props SliderProps) Element
```

### SliderProps

```go
type SliderProps struct {
	Value, Min, Max, Step float64
	Disabled, Invalid     bool
	OnChange, OnCommit    func(float64)
}
```

当上下限均为零时，SliderProps 使用 0..100 范围。Step 的默认值为1。

要在终端中查看此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSlider`，并使用上面的任意名称。
