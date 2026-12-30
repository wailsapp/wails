---
title: "セパレーター"
description: "セパレーターは、列を横切るように、または行内で隣り合う項目の間に配置して、コンテンツを分割する細い線です。横線にするには高さを1ピクセルにし、項目間に立てる縦線にするには幅を1ピクセルにして高さを指定します。"
slug: "experimental/fluidui/reference/components/separator"
sourcePath: "experimental/fluidui/reference/components/separator.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/separator-dark.webp?theme=dark" alt="見出しとキャッチフレーズ、水平線、その下に短い垂直線で区切られた Docs、Source、Blog の3つのリンク" width="503" height="189">
<img src="/assets/fluidui/reference/separator-light.webp?theme=light" alt="見出しとキャッチフレーズ、水平線、その下に短い垂直線で区切られた Docs、Source、Blog の3つのリンク" width="503" height="189">
</figure>

## 例

これは、上の画像を描画したコードです。`Element` を返すため、これを受け付けるウィンドウツリー内の任意の場所に配置できます。

```go
func separatorExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(320)},
		fluidui.NewTypography("Wails", fluidui.TypographyProps{Style: fluidui.Heading4}).ID("name"),
		fluidui.NewText("Desktop apps in Go.", fluidui.TextProps{}),
		fluidui.NewSeparator().WithHeight(fluidui.Px(1)),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter, Height: fluidui.Px(20)},
			fluidui.NewText("Docs", fluidui.TextProps{}),
			fluidui.NewSeparator().WithWidth(fluidui.Px(1)).WithHeight(fluidui.Px(16)),
			fluidui.NewText("Source", fluidui.TextProps{}),
			fluidui.NewSeparator().WithWidth(fluidui.Px(1)).WithHeight(fluidui.Px(16)),
			fluidui.NewText("Blog", fluidui.TextProps{})))
}
```

## API

### NewSeparator

```go
func NewSeparator() Element
```

この API をターミナルで参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSeparator` を実行します。
