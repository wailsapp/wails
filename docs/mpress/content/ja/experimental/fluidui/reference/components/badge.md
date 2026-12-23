---
title: "バッジ"
description: "バッジは、ステータスや件数などを1、2語で示す小さなピル型のラベルです。Variantで外観を設定し、Toneで意味に応じた色を付けます。"
slug: "experimental/fluidui/reference/components/badge"
sourcePath: "experimental/fluidui/reference/components/badge.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/badge-dark.webp?theme=dark" alt="Default、Secondary、Outline、Destructiveの4つのバッジの列と、その下にある色調付きバッジ3つの列：緑の「出荷済み」、アンバーの「レビュー中」、紫の「ベータ」" width="485" height="134">
<img src="/assets/fluidui/reference/badge-light.webp?theme=light" alt="Default、Secondary、Outline、Destructiveの4つのバッジの列と、その下にある色調付きバッジ3つの列：緑の「出荷済み」、アンバーの「レビュー中」、紫の「ベータ」" width="485" height="134">
</figure>

## 例

上の画像は次のコードで描画されています。このコードは`Element`を返すため、ウィンドウツリーで受け入れられる任意の場所に配置できます。

```go
func badgeExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("Default", fluidui.Default),
			fluidui.NewBadge("Secondary", fluidui.Secondary),
			fluidui.NewBadge("Outline", fluidui.Outline),
			fluidui.NewBadge("Destructive", fluidui.Destructive)),
		// A tone colours a badge by what it means, in light and dark themes alike.
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter},
			fluidui.NewBadge("Shipped", fluidui.Secondary).Tone(fluidui.ToneSuccess),
			fluidui.NewBadge("In review", fluidui.Secondary).Tone(fluidui.ToneWarning),
			fluidui.NewBadge("Beta", fluidui.Secondary).Tone(fluidui.TonePurple)))
}
```

## API

### NewBadge

```go
func NewBadge(text string, variant Variant) Element
```

### Variant

```go
type Variant string
```

Variantはコントロールの外観を選択します。ゼロ値はDefaultと同等です。

```go
const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)
```

### Tone

```go
type Tone string
```

Toneは、Variantとは独立してコンポーネントに指定する名前付きの色です。たとえば、Successバッジ、Warningアラート、Purpleトグル、Mutedテキストに使用します。各Toneには明るい値と暗い値があり、アクティブなテーマから選択されます。独自の色を使用するにはElement.Colorを使います。

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructiveは、各スキンのライトとダークでDestructiveボタンに使われる、テーマの破壊的操作用の色です。タスク失敗時のStatusDotなど、エラー状態に使用します。Variant Destructiveだけでコントロールに同じ外観を与えられるため、Tonesには含まれていません。

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMutedは、各スキンのライトとダークで使用される、テーマの控えめなテキスト色です。テキストとタイポグラフィ用であり、コントロールに適用するアクセントはありません。

```go
const ToneNone Tone = ""
```

```go
const TonePink Tone = "pink"
```

```go
const TonePurple Tone = "purple"
```

```go
const ToneSuccess Tone = "success"
```

```go
const ToneTeal Tone = "teal"
```

```go
const ToneWarning Tone = "warning"
```

### Element.Tone

```go
func (e Element) Tone(t Tone) Element
```

Toneは、名前付きのアクセントで要素の色を変更します。Badge、Button、Toggle、ToggleGroup、Alert、Checkbox、Switch、Radio、Slider、Progress、Text、Typographyがこれに対応しています。

このAPIをターミナルで確認するには、上記の任意の名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBadge`を実行します。
