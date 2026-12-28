---
title: "文字"
description: "文字會以外觀主題的內文字型顯示一串詞句。它會依指定的寬度換行；若設定為截斷，則會保持單行並以省略號結尾。"
slug: "experimental/fluidui/reference/components/text"
sourcePath: "experimental/fluidui/reference/components/text.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/text-dark.webp?theme=dark" alt="三行文字：一般句子、較大的粗體文字，以及以省略號截短的長文字" width="698" height="161">
<img src="/assets/fluidui/reference/text-light.webp?theme=light" alt="三行文字：一般句子、較大的粗體文字，以及以省略號截短的長文字" width="698" height="161">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回一個`Element`，可放在視窗樹中任何接受此類項目的位置。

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

TextProps 用於設定 Text 的樣式。Text 會依版面配置所提供的寬度換行，其高度等於換行後各行的總高度；若文字可完整容納，則會顯示為單行，寬度等於文字本身的寬度。

### TextAlign

```go
type TextAlign uint8
```

TextAlign 會沿著 Text 的寬度排列各行。零值表示起始邊緣；在由右至左的文字中，起始邊緣位於右側。

```go
const (
	TextAlignStart TextAlign = iota
	TextAlignCenter
	TextAlignEnd
)
```

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewText`。
