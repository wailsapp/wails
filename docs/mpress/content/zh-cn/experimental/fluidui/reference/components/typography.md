---
title: "排版"
description: "排版是具有特定角色的文本：标题、导语段落、正文、引用和弱化注释。每种角色的字号、字重和颜色都取自皮肤，因此无需手动选择字号，页面也能保持统一的节奏。"
slug: "experimental/fluidui/reference/components/typography"
sourcePath: "experimental/fluidui/reference/components/typography.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/typography-dark.webp?theme=dark" alt="从大到小依次为大标题、较小的章节标题、导语段落、正文、缩进引用和弱化注释" width="814" height="430">
<img src="/assets/fluidui/reference/typography-light.webp?theme=light" alt="从大到小依次为大标题、较小的章节标题、导语段落、正文、缩进引用和弱化注释" width="814" height="430">
</figure>

## 示例

以上图片由这段代码绘制。它返回一个`Element`，可以放在窗口树中任何接受该类型的位置。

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

NewTypography 创建自动换行的散文文本，并将其作为保留式布局的叶节点。BindText 用于显示 Ref，Tone 用于更改其颜色。当用户需要编辑和选择文本时，请使用 Input 或 Textarea。

### TypographyProps

```go
type TypographyProps struct{ Style TypographyStyle }
```

TypographyProps 用于选择文本的语义样式。文本会按分配的宽度自动换行，并将测得的高度计入弹性布局。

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

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTypography`，并使用上面的任意名称。
