---
title: "入力"
description: "入力は、1 行のテキストフィールドです。変更のたびに通知し、プレースホルダーを表示でき、無効としてマークすることもできます。"
slug: "experimental/fluidui/reference/components/input"
sourcePath: "experimental/fluidui/reference/components/input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-dark.webp?theme=dark" alt="「Your name」というラベルと「Ada Lovelace」というプレースホルダーが付いたテキスト入力、その下の挨拶文、さらに「Email」というラベルが付き、ada@example が入力され、無効であることを示す赤い枠線で囲まれた入力" width="503" height="268">
<img src="/assets/fluidui/reference/input-light.webp?theme=light" alt="「Your name」というラベルと「Ada Lovelace」というプレースホルダーが付いたテキスト入力、その下の挨拶文、さらに「Email」というラベルが付き、ada@example が入力され、無効であることを示す赤い枠線で囲まれた入力" width="503" height="268">
</figure>

## 例

上の画像を描画したコードを次に示します。このコードは `Element` を返します。これは、ウィンドウのツリーが同じ型の値を受け取る任意の場所に配置できます。

```go
func inputExample() fluidui.Element {
	greeting := fluidui.NewText("Hello, stranger!", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(320)},
		fluidui.NewLabel("Your name").For("name"),
		fluidui.NewInput(fluidui.InputProps{
			Placeholder: "Ada Lovelace",
			OnChange: func(name string) {
				if name == "" {
					name = "stranger"
				}
				greeting.Widget.Text = "Hello, " + name + "!"
			},
		}).ID("name"),
		greeting,
		fluidui.NewLabel("Email").For("email"),
		// Invalid marks the value as wrong with a red outline.
		fluidui.NewInput(fluidui.InputProps{Value: "ada@example", Invalid: true}).ID("email"))
}
```

## API

### NewInput

```go
func NewInput(props InputProps) Element
```

### InputProps

```go
type InputProps struct {
	Value, Placeholder string
	Disabled, Invalid  bool
	// Resizable adds a drag grip so users can change a Textarea's height.
	// Textareas are fixed-size by default; Inputs ignore it.
	Resizable bool
	// LineNumbers adds a gutter to a Textarea. Wrapped continuations share the
	// source line's number; Inputs ignore this option.
	LineNumbers        bool
	OnChange, OnCommit func(string)
}
```

この API をターミナルで参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInput` を実行します。
