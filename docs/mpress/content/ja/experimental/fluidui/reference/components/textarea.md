---
title: "テキストエリア"
description: "テキストエリアは、複数行のテキストフィールドです。テキストが領域に収まらなくなるとスクロールし、ユーザーが隅をドラッグしてサイズを変更できるようにもできます。"
slug: "experimental/fluidui/reference/components/textarea"
sourcePath: "experimental/fluidui/reference/components/textarea.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/textarea-dark.webp?theme=dark" alt="ラベル「Message」、プレースホルダーテキスト、サイズ変更用の隅を備え、その下に「0 文字」と表示されたテキストエリア" width="588" height="274">
<img src="/assets/fluidui/reference/textarea-light.webp?theme=light" alt="ラベル「Message」、プレースホルダーテキスト、サイズ変更用の隅を備え、その下に「0 文字」と表示されたテキストエリア" width="588" height="274">
</figure>

## 例

上の画像を描画したコードです。`Element` を返すため、ウィンドウツリーでそれを受け取る任意の場所に配置できます。

```go
func textareaExample() fluidui.Element {
	count := fluidui.NewText("0 characters", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(380)},
		fluidui.NewLabel("Message").For("message"),
		fluidui.NewTextarea(fluidui.TextareaProps{
			Placeholder: "Tell us what you think",
			Resizable:   true,
			OnChange: func(text string) {
				count.Widget.Text = fmt.Sprintf("%d characters", len([]rune(text)))
			},
		}).ID("message").WithHeight(fluidui.Px(110)),
		count)
}
```

## API

### NewTextarea

```go
func NewTextarea(props TextareaProps) Element
```

### TextareaProps

```go
type TextareaProps = InputProps
```

この API をターミナルで読むには、`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTextarea` を実行し、上記のいずれかの名前を指定します。
