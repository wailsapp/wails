---
title: "トグル"
description: "トグルは、もう一度押すまで押された状態を維持するボタンです。太字の有効／無効など、オン／オフを選択する場合に適しており、変更のたびに通知します。"
slug: "experimental/fluidui/reference/components/toggle"
sourcePath: "experimental/fluidui/reference/components/toggle.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toggle-dark.webp?theme=dark" alt="横一列に並んだ3つのアウトライン付きトグルボタン（太字、斜体［押下状態］、アイコンのみの下線）と、その下に表示された「太字はオフ」というテキスト" width="368" height="137">
<img src="/assets/fluidui/reference/toggle-light.webp?theme=light" alt="横一列に並んだ3つのアウトライン付きトグルボタン（太字、斜体［押下状態］、アイコンのみの下線）と、その下に表示された「太字はオフ」というテキスト" width="368" height="137">
</figure>

## 例

上の画像を描画したコードを次に示します。このコードは `Element` を返します。ウィンドウのツリーでこれを受け取れる任意の場所に配置できます。

```go
func toggleExample() fluidui.Element {
	status := fluidui.NewText("Bold is off", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
			fluidui.NewToggle("Bold", fluidui.ToggleProps{
				Variant: fluidui.Outline,
				Icons:   fluidui.IconSlots{Leading: lucide.Bold},
				OnChange: func(on bool) {
					if on {
						status.Widget.Text = "Bold is on"
					} else {
						status.Widget.Text = "Bold is off"
					}
				},
			}),
			fluidui.NewToggle("Italic", fluidui.ToggleProps{Variant: fluidui.Outline, Pressed: true, Icons: fluidui.IconSlots{Leading: lucide.Italic}}),
			fluidui.NewToggle("Underline", fluidui.ToggleProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Underline}, IconOnly: true})),
		status)
}
```

## API

### NewToggle

```go
func NewToggle(text string, props ToggleProps) Element
```

### ToggleProps

```go
type ToggleProps struct {
	Pressed, Disabled bool
	Variant           Variant
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square toggle. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly bool
	OnChange func(bool)
}
```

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

### IconSlots

```go
type IconSlots struct {
	Leading, Trailing lucide.Icon
	Options           IconOptions
	// contains filtered or unexported fields
}
```

IconSlots は、コンポーネントのテキストの前後に Lucide アイコンを配置します。コンポーネントにアイコンを配置する方法として推奨されます。アイコンには、コンパイル時に検査される型付きの lucide.Icon 値を使用します。Element.Icon(name) は文字列名を使用して同じ処理を行い、NewIcon は単独で使用するアイコンを作成します。サイズ、間隔、状態ごとの色、無効時の不透明度はコンポーネントが管理します。アイコンのみを表示するコントロールでは、ButtonProps または ToggleProps の IconOnly を設定します。Options はアイコンの色またはストロークを上書きしますが、ラベルの外観は変更しません。型付きアイコンには、Renderer.DrawIcon と同様に GPU IconBackend が必要です。

ターミナルでこの API を参照するには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToggle` を実行します。
