---
title: "テキスト"
description: "Text は、スキンの本文用フォントで一連の単語を表示します。指定された幅で折り返すか、省略するよう指定された場合は1行のまま末尾を省略記号にします。"
slug: "experimental/fluidui/reference/components/text"
sourcePath: "experimental/fluidui/reference/components/text.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/text-dark.webp?theme=dark" alt="3行のテキスト：通常の文、大きな太字の行、省略記号で途中までに短縮された長い行" width="698" height="161">
<img src="/assets/fluidui/reference/text-light.webp?theme=light" alt="3行のテキスト：通常の文、大きな太字の行、省略記号で途中までに短縮された長い行" width="698" height="161">
</figure>

## 例

上の図を描画したコードです。`Element` を返すため、ウィンドウのツリーでこれを受け取る任意の場所に配置できます。

```go
func textExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewText("Text wraps at the width it is given, and a single line is only as wide as itself.", fluidui.TextProps{}),
		fluidui.NewText("Heavier and larger", fluidui.TextProps{Size: 20, Weight: 700}),
		// Truncate keeps one line and ends it with an ellipsis where the width runs out.
		fluidui.NewText("Quarterly planning notes, revised after the review with the whole design and platform teams", fluidui.TextProps{Truncate: true}).
			WithWidth(fluidui.Px(320)))
}
```

## API

### NewText

```go
func NewText(text string, props TextProps) Element
```

### TextProps

```go
type TextProps struct {
	// Size zero uses the skin's text size.
	Size   float64
	Weight int
	// Truncate keeps the text to one line, shortened with an ellipsis to fit its width.
	Truncate bool
	// Align places each line across the width: start, centre or end.
	Align TextAlign
}
```

TextProps は Text のスタイルを設定します。Text はレイアウトから与えられた幅で折り返され、その高さは折り返し後の行数に応じた高さになります。幅に収まるテキストは1行となり、その幅はテキスト自体の幅になります。

### TextAlign

```go
type TextAlign uint8
```

TextAlign は、Text の各行をその幅の範囲内に配置します。ゼロ値は開始端を表し、右から左に記述するテキストでは右端になります。

```go
const (
	TextAlignStart TextAlign = iota
	TextAlignCenter
	TextAlignEnd
)
```

この API をターミナルで読むには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewText` を実行します。
