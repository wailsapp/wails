---
title: "ダイヤル"
description: "ダイヤルは、ドラッグまたは矢印キーで範囲内の数値を選択する、ブラシサイズなどのコンパクトなコントロールです。"
slug: "experimental/fluidui/reference/components/dial"
sourcePath: "experimental/fluidui/reference/components/dial.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/dial-dark.webp?theme=dark" alt="中央に設定された丸いダイヤル。その隣に「ブラシサイズ: 50」というテキストがあります" width="268" height="114">
<img src="/assets/fluidui/reference/dial-light.webp?theme=light" alt="中央に設定された丸いダイヤル。その隣に「ブラシサイズ: 50」というテキストがあります" width="268" height="114">
</figure>

## 例

上の画像を描画したコードを以下に示します。このコードは `Element` を返すため、ウィンドウのツリーでそれを受け取れる任意の場所に配置できます。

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

NewDial は、丸いダイヤルとして描画されるスライダーです。ダイヤル上をドラッグするか、スライダーの矢印キー、Home キー、End キーを使用します。値、範囲、ステップ、およびコールバックは Slider のものです。

### SliderProps

```go
type SliderProps struct {
	Value, Min, Max, Step float64
	Disabled, Invalid     bool
	OnChange, OnCommit    func(float64)
}
```

SliderProps は、両方の境界値がゼロの場合、0..100 の範囲を使用します。Step のデフォルト値は 1 です。

この API をターミナルで参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDial` を実行します。
