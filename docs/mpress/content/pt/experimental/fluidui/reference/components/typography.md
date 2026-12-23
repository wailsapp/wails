---
title: "Tipografia"
description: "Tipografia é texto com uma função: título, parágrafo de destaque, corpo, citação ou observação discreta. Cada função recebe do tema seu tamanho, peso e cor, para que a página mantenha um ritmo uniforme sem que seja necessário escolher os tamanhos manualmente."
slug: "experimental/fluidui/reference/components/typography"
sourcePath: "experimental/fluidui/reference/components/typography.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/typography-dark.webp?theme=dark" alt="Um título grande, um título de seção menor, um parágrafo de destaque, texto do corpo, uma citação recuada e uma observação discreta, do maior para o menor" width="814" height="430">
<img src="/assets/fluidui/reference/typography-light.webp?theme=light" alt="Um título grande, um título de seção menor, um parágrafo de destaque, texto do corpo, uma citação recuada e uma observação discreta, do maior para o menor" width="814" height="430">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que pode ser colocado em qualquer lugar da árvore de uma janela que aceite um.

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

NewTypography cria texto corrido com quebra de linha como uma folha de layout retida. BindText exibe uma Ref, e Tone altera sua cor. Use um Input ou Textarea quando os usuários precisarem editar e selecionar texto.

### TypographyProps

```go
type TypographyProps struct{ Style TypographyStyle }
```

TypographyProps escolhe o tratamento semântico do texto. O texto é quebrado na largura alocada e sua altura medida é contabilizada no layout flexível.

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

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTypography` com qualquer um dos nomes acima.
