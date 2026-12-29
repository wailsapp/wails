---
title: "排版"
description: "排版是具有特定角色的文字，例如標題、引言段落、正文、引文和淡化註記。每種角色的字級、字重與顏色都取自外觀主題，因此無須手動選擇字級，頁面也能維持一致的節奏。"
slug: "experimental/fluidui/reference/components/typography"
sourcePath: "experimental/fluidui/reference/components/typography.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/typography-dark.webp?theme=dark" alt="由大至小依序為大型標題、較小的章節標題、引言段落、正文、縮排引文和淡化註記" width="814" height="430">
<img src="/assets/fluidui/reference/typography-light.webp?theme=light" alt="由大至小依序為大型標題、較小的章節標題、引言段落、正文、縮排引文和淡化註記" width="814" height="430">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，您可以將其放在視窗樹中任何可接受此項目的位置。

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

NewTypography 會建立可自動換行的文章文字，並將其作為保留式版面配置的葉節點。BindText 會顯示 Ref，而 Tone 會變更其顏色。當使用者需要編輯及選取文字時，請使用 Input 或 Textarea。

### TypographyProps

```go
type TypographyProps struct{ Style TypographyStyle }
```

TypographyProps 會選擇文字的語意樣式。文字會依分配的寬度自動換行，並將其測量高度納入彈性版面配置。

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

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTypography`，並使用上方任一名稱。
