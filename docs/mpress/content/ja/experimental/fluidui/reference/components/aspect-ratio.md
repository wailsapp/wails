---
title: "アスペクト比"
description: "アスペクト比ボックスは高さを幅に比例させるため、動画や画像はどのようなサイズでも形状を維持します。子要素が .Fill() を使用している場合、その子要素はボックス全体に広がります。"
slug: "experimental/fluidui/reference/components/aspect-ratio"
sourcePath: "experimental/fluidui/reference/components/aspect-ratio.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/aspect-ratio-dark.webp?theme=dark" alt="テキスト 16 : 9 が表示された、高さより幅が広く、16 対 9 の比率のカード" width="503" height="308">
<img src="/assets/fluidui/reference/aspect-ratio-light.webp?theme=light" alt="テキスト 16 : 9 が表示された、高さより幅が広く、16 対 9 の比率のカード" width="503" height="308">
</figure>

## 例

これは、上の画像を描画したコードです。`Element` を返すため、これを受け取れるウィンドウツリー内の任意の場所に配置できます。

```go
func aspectRatioExample() fluidui.Element {
	// The box is 16:9 whatever its width, so a picture placed in it never jumps.
	return fluidui.NewAspectRatio(16.0/9,
		fluidui.NewCard(fluidui.CardProps{},
			fluidui.NewTypography("16 : 9", fluidui.TypographyProps{Style: fluidui.Heading2})).ID("poster").Fill()).ID("video").
		WithWidth(fluidui.Px(320))
}
```

## API

### NewAspectRatio

```go
func NewAspectRatio(ratio float64, children ...Element) Element
```

ターミナルでこの API の説明を読むには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAspectRatio` を実行します。
