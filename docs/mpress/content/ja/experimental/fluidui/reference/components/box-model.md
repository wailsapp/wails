---
title: "ボックスモデル"
description: "ボックスモデル図は、ブラウザーの開発者ツールと同様に、要素のマージン、ボーダー、パディング、コンテンツのサイズを入れ子状のボックスとして表示します。"
slug: "experimental/fluidui/reference/components/box-model"
sourcePath: "experimental/fluidui/reference/components/box-model.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/box-model-dark.webp?theme=dark" alt="320 × 96 のコンテンツボックスを囲む、margin、border、padding とラベル付けされた入れ子状のボックス" width="817" height="352">
<img src="/assets/fluidui/reference/box-model-light.webp?theme=light" alt="320 × 96 のコンテンツボックスを囲む、margin、border、padding とラベル付けされた入れ子状のボックス" width="817" height="352">
</figure>

## 例

上の図を描画したコードを示します。このコードは `Element` を返します。ウィンドウツリーがこれを受け取る任意の場所に配置できます。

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

NewBoxModel は、\*values のマージン、ボーダー、パディング、コンテンツの各ボックスを入れ子状に描画します。アプリケーションはこれらの値をその場で更新し、その後ホストを無効化します。Hover が設定されている場合、各領域にポインターを合わせると、OnHover を通じてその領域が報告されます（"margin"、"border"、"padding"、"content"、または ""）。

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

BoxModelValues は、ボックスモデル図に表示される内容を表します。具体的には、使用値としての上、右、下、左の各辺と、コンテンツのサイズです。ボックスを持たない要素では、Present は false です。

ターミナルでこの API を確認するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBoxModel` を実行します。
