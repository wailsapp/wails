---
title: "タイポグラフィ"
description: "タイポグラフィは、見出し、リード段落、本文、引用、控えめな注記など、役割を持つテキストです。各役割のサイズ、太さ、色はスキンで定義されるため、サイズを手作業で選ばなくても、ページ全体で統一されたリズムを保てます。"
slug: "experimental/fluidui/reference/components/typography"
sourcePath: "experimental/fluidui/reference/components/typography.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/typography-dark.webp?theme=dark" alt="大きいものから順に、大見出し、小さめのセクション見出し、リード段落、本文、インデントされた引用、控えめな注記" width="814" height="430">
<img src="/assets/fluidui/reference/typography-light.webp?theme=light" alt="大きいものから順に、大見出し、小さめのセクション見出し、リード段落、本文、インデントされた引用、控えめな注記" width="814" height="430">
</figure>

## 例

これは、上の画像を描画したコードです。`Element` を返すため、ウィンドウのツリーでこれを受け取れる任意の場所に配置できます。

```go
func typographyExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewTypography("Project FluidUI", fluidui.TypographyProps{Style: fluidui.Heading1}),
		fluidui.NewTypography("Getting started", fluidui.TypographyProps{Style: fluidui.Heading3}),
		fluidui.NewTypography("Build a desktop app with one codebase and a native look.", fluidui.TypographyProps{Style: fluidui.Lead}),
		fluidui.NewTypography("Typography picks the size, weight and colour for a role, so a page keeps one rhythm.", fluidui.TypographyProps{}),
		fluidui.NewTypography("Simplicity is the ultimate sophistication.", fluidui.TypographyProps{Style: fluidui.Blockquote}),
		fluidui.NewTypography("Last edited two days ago", fluidui.TypographyProps{Style: fluidui.MutedText}))
}
```

## API

### NewTypography

```go
func NewTypography(text string, props TypographyProps) Element
```

NewTypography は、折り返された文章を保持型レイアウトのリーフとして作成します。BindText は Ref の内容を表示し、Tone はその色を変更します。ユーザーによる編集や選択が必要な場合は、Input または Textarea を使用してください。

### TypographyProps

```go
type TypographyProps struct{ Style TypographyStyle }
```

TypographyProps は、テキストの意味的な表現を選択します。テキストは割り当てられた幅で折り返され、測定された高さがフレックスレイアウトに反映されます。

### TypographyStyle

```go
type TypographyStyle string
```

```go
const (
	Paragraph  TypographyStyle = ""
	Heading1   TypographyStyle = "h1"
	Heading2   TypographyStyle = "h2"
	Heading3   TypographyStyle = "h3"
	Heading4   TypographyStyle = "h4"
	Lead       TypographyStyle = "lead"
	SmallText  TypographyStyle = "small"
	MutedText  TypographyStyle = "muted"
	Blockquote TypographyStyle = "blockquote"
	InlineCode TypographyStyle = "code"
	CodeBlock  TypographyStyle = "pre"
)
```

この API をターミナルで読むには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTypography` を実行します。
