---
title: "トグルグループ"
description: "トグルグループは、相互に関連するトグルを横一列に並べたものです。デフォルトではラジオボタンと同様に一度に1つだけオンにできますが、Multiple を使用すると任意の数をオンにできます。"
slug: "experimental/fluidui/reference/components/toggle-group"
sourcePath: "experimental/fluidui/reference/components/toggle-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toggle-group-dark.webp?theme=dark" alt="アイコン付きのアウトライン表示のトグル3つ（Left は押下状態で色付き、Centre、Right）を連結して横一列に並べ、その下に「Alignment: left」と表示し、さらに Bold、Italic、Underline の2行目を配置して Bold と Italic を押下状態にしたもの" width="439" height="217">
<img src="/assets/fluidui/reference/toggle-group-light.webp?theme=light" alt="アイコン付きのアウトライン表示のトグル3つ（Left は押下状態で色付き、Centre、Right）を連結して横一列に並べ、その下に「Alignment: left」と表示し、さらに Bold、Italic、Underline の2行目を配置して Bold と Italic を押下状態にしたもの" width="439" height="217">
</figure>

## 例

上の画像はこのコードで描画されています。このコードは `Element` を返すため、ウィンドウのツリーがそれを受け取る任意の場所に配置できます。

```go
func toggleGroupExample() fluidui.Element {
	status := fluidui.NewText("Alignment: left", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		// A single-choice group behaves like a set of radio buttons.
		fluidui.NewToggleGroup(fluidui.ToggleGroupProps{
			Variant: fluidui.Outline,
			Values:  []string{"left"},
			Options: []fluidui.Choice{
				{Value: "left", Text: "Left", Icons: fluidui.IconSlots{Leading: lucide.TextAlignStart}},
				{Value: "center", Text: "Centre", Icons: fluidui.IconSlots{Leading: lucide.TextAlignCenter}},
				{Value: "right", Text: "Right", Icons: fluidui.IconSlots{Leading: lucide.TextAlignEnd}},
			},
			OnChange: func(values []string) {
				if len(values) > 0 {
					status.Widget.Text = "Alignment: " + values[0]
				}
			},
		}),
		status,
		// Multiple lets several be on at once.
		fluidui.NewToggleGroup(fluidui.ToggleGroupProps{
			Variant:  fluidui.Outline,
			Multiple: true,
			Values:   []string{"bold", "italic"},
			Options: []fluidui.Choice{
				{Value: "bold", Text: "Bold"},
				{Value: "italic", Text: "Italic"},
				{Value: "underline", Text: "Underline"},
			},
		}))
}
```

## API

### NewToggleGroup

```go
func NewToggleGroup(props ToggleGroupProps) Element
```

### ToggleGroupProps

```go
type ToggleGroupProps struct {
	Options            []Choice
	Values             []string
	Multiple, Disabled bool
	Variant            Variant
	// Spaced separates the segments with a gap, each fully rounded. By default
	// segments are attached and only the outer ends of the group are rounded.
	Spaced   bool
	OnChange func([]string)
}
```

### Choice

```go
type Choice struct {
	Value, Text string
	Disabled    bool
	// Icons place Lucide icons beside the label where the component draws them
	// (toggle groups); other components ignore it.
	Icons IconSlots
}
```

Choice は、保持型選択グループ内の1つの値を表します。

### Variant

```go
type Variant string
```

Variant はコントロールの外観を選択します。ゼロ値は Default と同等です。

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

ターミナルでこの API を参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToggleGroup` を実行します。
