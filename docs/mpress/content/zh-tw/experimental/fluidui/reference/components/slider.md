---
title: "滑桿"
description: "滑桿可透過拖曳滑塊或使用方向鍵，在指定範圍內選取數值。它可以貼齊至指定的步進值。"
slug: "experimental/fluidui/reference/components/slider"
sourcePath: "experimental/fluidui/reference/components/slider.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/slider-dark.webp?theme=dark" alt="兩個水平滑桿；第一個位於 100 中的 40，下方顯示「音量：40」；第二個位於其軌道前三分之一略低的位置" width="548" height="176">
<img src="/assets/fluidui/reference/slider-light.webp?theme=light" alt="兩個水平滑桿；第一個位於 100 中的 40，下方顯示「音量：40」；第二個位於其軌道前三分之一略低的位置" width="548" height="176">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，可放在視窗樹中任何接受此型別的位置。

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

當上下限皆為零時，SliderProps 會使用0..100範圍。Step 的預設值為1。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSlider`。
