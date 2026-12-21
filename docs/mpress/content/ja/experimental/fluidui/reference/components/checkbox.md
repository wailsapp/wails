---
title: "チェックボックス"
description: "チェックボックスは、オンまたはオフを選択するためのものです。子項目の一部だけが選択されている親項目では、不確定状態にすることもできます。"
slug: "experimental/fluidui/reference/components/checkbox"
sourcePath: "experimental/fluidui/reference/components/checkbox.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/checkbox-dark.webp?theme=dark" alt="ラベル付きの3つのチェックボックス。未選択の「利用規約に同意する」、選択済みの「製品ニュースを受け取る」、不確定状態を示す横線が入った「すべて選択」が、淡色表示された「続行」ボタンの上に並んでいる" width="371" height="240">
<img src="/assets/fluidui/reference/checkbox-light.webp?theme=light" alt="ラベル付きの3つのチェックボックス。未選択の「利用規約に同意する」、選択済みの「製品ニュースを受け取る」、不確定状態を示す横線が入った「すべて選択」が、淡色表示された「続行」ボタンの上に並んでいる" width="371" height="240">
</figure>

## 例

これは、上の画像を描画したコードです。`Element`を返すため、これを受け取るウィンドウツリー内の任意の場所に配置できます。

```go
func checkboxExample() fluidui.Element {
	next := fluidui.NewButton("Continue", fluidui.ButtonProps{Disabled: true})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox(fluidui.CheckboxProps{
				OnChange: func(accepted bool) { next.Widget.Disabled = !accepted },
			}).ID("terms"),
			fluidui.NewLabel("Accept the terms and conditions").For("terms")),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox(fluidui.CheckboxProps{Checked: true}).ID("news"),
			fluidui.NewLabel("Send me product news").For("news")),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox(fluidui.CheckboxProps{Indeterminate: true}).ID("some"),
			fluidui.NewLabel("Select all (some chosen)").For("some")),
		next)
}
```

## API

### NewCheckbox

```go
func NewCheckbox(props CheckboxProps) Element
```

### CheckboxProps

```go
type CheckboxProps struct {
	Checked, Disabled, Invalid bool
	// Indeterminate displays a mixed selection. Activation checks the checkbox
	// and clears this state. Ignored by switches.
	Indeterminate bool
	OnChange      func(bool)
}
```

このAPIをターミナルで確認するには、上記のいずれかの名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCheckbox`を実行します。
