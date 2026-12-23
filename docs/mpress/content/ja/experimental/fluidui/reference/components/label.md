---
title: "ラベル"
description: "ラベルは、コントロールに表示される名前です。For でコントロールと関連付けると、ラベルをクリックしたときにコントロールへフォーカスが移り、そのラベルがコントロールのアクセシブル名になります。"
slug: "experimental/fluidui/reference/components/label"
sourcePath: "experimental/fluidui/reference/components/label.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/label-dark.webp?theme=dark" alt="空のテキスト入力欄の上に「メールアドレス」ラベルがあり、プレースホルダーとして name@example.com が表示されている" width="475" height="134">
<img src="/assets/fluidui/reference/label-light.webp?theme=light" alt="空のテキスト入力欄の上に「メールアドレス」ラベルがあり、プレースホルダーとして name@example.com が表示されている" width="475" height="134">
</figure>

## 例

上の図を描画したコードを示します。このコードは `Element` を返すため、ウィンドウツリーでそれを受け取れる任意の場所に配置できます。

```go
func labelExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(300)},
		// For links the label to its control: clicking the label focuses it.
		fluidui.NewLabel("Email address").For("email"),
		fluidui.NewInput(fluidui.InputProps{Placeholder: "name@example.com"}).ID("email"))
}
```

## API

### NewLabel

```go
func NewLabel(text string) Element
```

### Element.For

```go
func (e Element) For(controlID string) Element
```

For を使用すると、Label は指定した ID を持つコントロールのキャプションとして機能します。ラベルを押すとコントロールにフォーカスが移り、Checkbox、Switch、Radio、Toggle の場合は、コントロール自体をクリックしたときと同様にコントロールが有効になります。

この API をターミナルで読むには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewLabel` を実行します。
