---
title: "入力グループ"
description: "入力グループは、URL プレフィックスや送信ボタンなどのテキストやボタンを入力欄の両端に結合し、1 つのコントロールとして見えるようにします。"
slug: "experimental/fluidui/reference/components/input-group"
sourcePath: "experimental/fluidui/reference/components/input-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/input-group-dark.webp?theme=dark" alt="左側にテキスト https://、中央にプレースホルダー example.com の入力欄、右側に Go ボタンを配置して結合した 1 つのコントロール。その下に「アドレスを入力」という行があります" width="588" height="147">
<img src="/assets/fluidui/reference/input-group-light.webp?theme=light" alt="左側にテキスト https://、中央にプレースホルダー example.com の入力欄、右側に Go ボタンを配置して結合した 1 つのコントロール。その下に「アドレスを入力」という行があります" width="588" height="147">
</figure>

## 例

上の図を描画したコードを示します。このコードは `Element` を返します。ウィンドウツリーがこれを受け取る任意の場所に配置できます。

```go
func inputGroupExample() fluidui.Element {
	status := fluidui.NewText("Type an address", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(380)},
		fluidui.NewInputGroup(
			fluidui.NewInputGroupAddon(fluidui.InputGroupAddonOptions{},
				fluidui.NewInputGroupText("https://")),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "example.com"}),
			fluidui.NewInputGroupAddon(fluidui.InputGroupAddonOptions{Align: fluidui.InputGroupInlineEnd},
				fluidui.NewInputGroupButton("Go", fluidui.InputGroupButtonProps{ButtonProps: fluidui.ButtonProps{
					Variant: fluidui.Secondary,
					OnClick: func() { status.Widget.Text = "Address submitted" },
				}}))),
		status)
}
```

## API

### NewInputGroup

```go
func NewInputGroup(children ...Element) Element
```

### NewInputGroupAddon

```go
func NewInputGroupAddon(options InputGroupAddonOptions, children ...Element) Element
```

### InputGroupAddonOptions

```go
type InputGroupAddonOptions struct{ Align InputGroupAlign }
```

### NewInputGroupText

```go
func NewInputGroupText(text string) Element
```

### NewInputGroupButton

```go
func NewInputGroupButton(text string, props InputGroupButtonProps) Element
```

### InputGroupButtonProps

```go
type InputGroupButtonProps struct {
	ButtonProps
	Size InputGroupButtonSize
}
```

この API をターミナルで参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewInputGroup` を実行します。
