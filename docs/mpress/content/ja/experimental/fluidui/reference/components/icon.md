---
title: "アイコン"
description: "アイコンは、組み込みの Lucide セットから1つのグリフを鮮明な線画として描画します。別の色を指定しない限りテーマのテキスト色を使用し、設定したサイズに合わせて拡大・縮小します。"
slug: "experimental/fluidui/reference/components/icon"
sourcePath: "experimental/fluidui/reference/components/icon.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/icon-dark.webp?theme=dark" alt="横一列に並んだ4つのアイコン：虫眼鏡、赤いハート、細い線の歯車、大きな星" width="302" height="115">
<img src="/assets/fluidui/reference/icon-light.webp?theme=light" alt="横一列に並んだ4つのアイコン：虫眼鏡、赤いハート、細い線の歯車、大きな星" width="302" height="115">
</figure>

## 例

上の画像を描画したコードを次に示します。このコードは `Element` を返すため、ウィンドウツリー内でそれを受け取る任意の場所に配置できます。

```go
func iconExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 20, AlignItems: fluidui.AlignCenter},
		fluidui.NewIcon(lucide.Search, fluidui.IconOptions{}),
		// With no colour an icon follows the theme's foreground.
		fluidui.NewIcon(lucide.Heart, fluidui.IconOptions{Color: color.NRGBA{R: 225, G: 29, B: 72, A: 255}}),
		fluidui.NewIcon(lucide.Settings, fluidui.IconOptions{StrokeWidth: 1}).ID("settings"),
		fluidui.NewIcon(lucide.Star, fluidui.IconOptions{}).WithWidth(fluidui.Px(48)).WithHeight(fluidui.Px(48)))
}
```

## API

### NewIcon

```go
func NewIcon(glyph lucide.Icon, options IconOptions) Element
```

NewIcon は、Lucide アイコンを単独で1つ表示します。標準サイズは 24×24 です。ボタン、トグルなどの内部にアイコンを配置する場合は、代わりにそのコンポーネントへ IconSlots を指定します。Element.Icon(name) は文字列の名前を受け取り、実行時にしか判明しない名前に適しています。

### IconOptions

```go
type IconOptions struct {
	// Nil inherits Theme.Foreground. A ThemeColor is read from the theme as the icon
	// draws, so it follows a theme change. Explicit transparent colours draw nothing.
	Color color.Color
	// Zero selects Lucide's default 2; negative or nonfinite widths draw nothing.
	StrokeWidth float64
	// Keep stroke width in logical pixels as the icon is resized. Device scale
	// still applies, just as CSS pixels become physical pixels on Retina screens.
	AbsoluteStrokeWidth bool
}
```

IconOptions は Lucide の SVG デフォルトに従います。線端と線の結合部は丸く、上流で塗りつぶされた細部を除いて塗りつぶしはなく、線幅は viewBox 単位で 2 です。

この API をターミナルで読むには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewIcon` を実行します。
