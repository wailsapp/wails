---
title: "Flex"
description: "Flex コンテナは、子要素を行または列に配置し、子要素間に隙間を設けて、余白を配分します。これはほとんどのレイアウトの構成要素であり、CSS flexbox と同様に折り返し、整列、均等配置を行います。"
slug: "experimental/fluidui/reference/components/flex"
sourcePath: "experimental/fluidui/reference/components/flex.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/flex-dark.webp?theme=dark" alt="リリースカード：タイトル「Release 2.4」と右側の Share ボタンおよび Publish ボタンを含む行、折り返されたタグの行、区切り線、左側に日付、右側にサイズを配置したフッター" width="829" height="219">
<img src="/assets/fluidui/reference/flex-light.webp?theme=light" alt="リリースカード：タイトル「Release 2.4」と右側の Share ボタンおよび Publish ボタンを含む行、折り返されたタグの行、区切り線、左側に日付、右側にサイズを配置したフッター" width="829" height="219">
</figure>

## 例

上の画像はこのコードで描画されています。このコードは `Element` を返すため、ウィンドウのツリーがそれを受け取る任意の場所に配置できます。

```go
func flexExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		// A row: the title takes the free space and the buttons keep their size.
		fluidui.NewFlex(fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 8},
			fluidui.NewText("Release 2.4", fluidui.TextProps{Size: 18, Weight: 600}).WithFlex(fluidui.FlexStyle{Grow: 1}),
			fluidui.NewButton("Share", fluidui.ButtonProps{Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: lucide.Share2}}),
			fluidui.NewButton("Publish", fluidui.ButtonProps{})),
		// Wrap lets the tags continue on the next line when they run out of room.
		fluidui.NewFlex(fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 6},
			fluidui.NewBadge("performance", fluidui.Secondary),
			fluidui.NewBadge("accessibility", fluidui.Secondary),
			fluidui.NewBadge("windows", fluidui.Outline),
			fluidui.NewBadge("macos", fluidui.Outline),
			fluidui.NewBadge("linux", fluidui.Outline),
			fluidui.NewBadge("breaking change", fluidui.Destructive)),
		fluidui.NewSeparator(),
		// Justify spreads the free space between the items.
		fluidui.NewFlex(fluidui.FlexStyle{Justify: fluidui.SpaceBetween, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Released 12 November", fluidui.TextProps{Size: 12}),
			fluidui.NewText("18.4 MB", fluidui.TextProps{Size: 12})))
}
```

## API

### NewFlex

```go
func NewFlex(style FlexStyle, children ...Element) Element
```

NewFlex は、既存の Flex レイアウトエンジンを使用して子要素を配置します。

### FlexStyle

```go
type FlexStyle struct {
	Direction                           FlexDirection
	Wrap                                FlexWrap
	Justify                             FlexJustify
	AlignItems, AlignContent, AlignSelf FlexAlign
	Gap, RowGap, ColumnGap              float64
	Padding, Margin                     Edges
	AutoMargin                          AutoMargins
	Grow, Shrink                        float64
	NoShrink                            bool
	// AspectRatio is the preferred border-box width/height ratio. Zero is auto
	// (ImageKind uses its bitmap's natural ratio);
	// a positive finite ratio supplies an automatic dimension from the other
	// dimension. Two definite dimensions and cross-axis stretching take precedence.
	AspectRatio                              float64
	Basis, Width, Height                     Length
	MinWidth, MinHeight, MaxWidth, MaxHeight Length
	Order                                    int
	Position                                 FlexPosition
	Left, Right, Top, Bottom                 Length
}
```

FlexStyle は、コンテナプロパティとアイテムプロパティの両方を指定します。FlexKind は子要素を配置します。それ以外のウィジェット種別では、アイテムプロパティのみを使用します。Width と Height はボーダーボックスの長さです。自動最小寸法はゼロです。Shrink のゼロ値は 1 を意味します。NoShrink は縮小を明示的に無効にします。レイアウトでは、外部エンジン、Rust、Cgo、追加のネイティブライブラリを使用しません。

### Edges

```go
type Edges struct{ Top, Right, Bottom, Left float64 }
```

### Length

```go
type Length struct {
	Value float64
	Unit  LengthUnit
}
```

Length のゼロ値は auto です。Percent には .5 ではなく、Percent(50) のような値を使用します。

ターミナルでこの API を参照するには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewFlex` を実行します。
