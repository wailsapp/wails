---
title: "スライダー"
description: "スライダーは、つまみをドラッグするか矢印キーを使って、範囲内の数値を選択します。指定したステップ単位にスナップできます。"
slug: "experimental/fluidui/reference/components/slider"
sourcePath: "experimental/fluidui/reference/components/slider.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/slider-dark.webp?theme=dark" alt="2つの水平スライダー。1つ目は100中の40に設定され、その下に「音量: 40」と表示されています。2つ目はトラックの3分の1より少し手前に設定されています" width="548" height="176">
<img src="/assets/fluidui/reference/slider-light.webp?theme=light" alt="2つの水平スライダー。1つ目は100中の40に設定され、その下に「音量: 40」と表示されています。2つ目はトラックの3分の1より少し手前に設定されています" width="548" height="176">
</figure>

## 例

上の画像を描画したコードです。`Element`を返すため、ウィンドウのツリーがそれを受け取る任意の場所に配置できます。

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

SliderPropsでは、両方の境界値がゼロの場合、0..100の範囲を使用します。Stepのデフォルト値は1です。

ターミナルでこのAPIを参照するには、上記のいずれかの名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSlider`を実行します。
