---
title: "ボタングループ"
description: "ボタングループは、関連するボタンを1つのセグメント化されたコントロールとして連結し、必要に応じてボタン間にセパレーターやテキストラベルを配置できます。"
slug: "experimental/fluidui/reference/components/button-group"
sourcePath: "experimental/fluidui/reference/components/button-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/button-group-dark.webp?theme=dark" alt="「List」、「Grid」、「Board」という3つのセカンダリーボタンを細いセパレーターで区切って連結した行、「Zoom」というラベルとアイコンのみのボタン2つを含む別の連結グループ、および「Choose a layout」というテキストの行" width="322" height="214">
<img src="/assets/fluidui/reference/button-group-light.webp?theme=light" alt="「List」、「Grid」、「Board」という3つのセカンダリーボタンを細いセパレーターで区切って連結した行、「Zoom」というラベルとアイコンのみのボタン2つを含む別の連結グループ、および「Choose a layout」というテキストの行" width="322" height="214">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返します。ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

```go
func buttonGroupExample() fluidui.Element {
	status := fluidui.NewText("Choose a layout", fluidui.TextProps{})
	pick := func(name string) func() { return func() { status.Widget.Text = name + " layout" } }
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		fluidui.NewButtonGroup(fluidui.ButtonGroupOptions{},
			fluidui.NewButton("List", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("List")}),
			fluidui.NewButtonGroupSeparator(fluidui.ButtonGroupSeparatorOptions{}),
			fluidui.NewButton("Grid", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("Grid")}).ID("grid"),
			fluidui.NewButtonGroupSeparator(fluidui.ButtonGroupSeparatorOptions{}),
			fluidui.NewButton("Board", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("Board")})),
		// A group can also hold plain text, and stack its buttons.
		fluidui.NewButtonGroup(fluidui.ButtonGroupOptions{},
			fluidui.NewButtonGroupText("Zoom"),
			fluidui.NewButton("Zoom out", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Minus}, IconOnly: true}),
			fluidui.NewButton("Zoom in", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, IconOnly: true})).ID("zoom"),
		status)
}
```

## API

### NewButtonGroup

```go
func NewButtonGroup(options ButtonGroupOptions, children ...Element) Element
```

NewButtonGroup は、関連するボタンを1つのコントロールとして連結します。子要素は境界線を共有し、グループの外側の角だけが丸くなります。各ボタンは個別の Tab ストップとして維持され、それぞれ独自のイベントを持ちます。子要素には、ボタン、トグル、NewButtonGroupText ラベル、NewButtonGroupSeparator の区切り線を使用できます。ネストされたグループでは、グループ内の連結が維持されます。Vertical を指定すると縦に積み重ねられます。

### ButtonGroupOptions

```go
type ButtonGroupOptions struct {
	Vertical bool
}
```

ButtonGroupOptions は、直接の子要素の角と境界線を連結します。ネストされたグループは8ピクセルの間隔で区切られ、グループ内の子要素の連結が維持されます。ボタンは引き続き個別の Tab ストップとなり、通常のクリックイベントとキーボードイベントを持ちます。

### NewButtonGroupSeparator

```go
func NewButtonGroupSeparator(options ButtonGroupSeparatorOptions) Element
```

NewButtonGroupSeparator は、グループ内のボタン間に配置する細い区切り線です。ボタン同士を区切る独自の境界線を持たないバリアントのボタンに使用します。

### ButtonGroupSeparatorOptions

```go
type ButtonGroupSeparatorOptions struct {
	Horizontal bool
}
```

ButtonGroupSeparatorOptions のデフォルトは、グループの向きにかかわらず垂直セパレーターです。縦方向のグループ内で水平セパレーターを使用するには、Horizontal を設定します。

### NewButtonGroupText

```go
func NewButtonGroupText(text string) Element
```

NewButtonGroupText は、ボタングループ内に配置するラベルです。たとえば、単位や、隣接するボタンのキャプションとして使用します。

ターミナルでこの API を参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewButtonGroup` を実行します。
