---
title: "Texto"
description: "Texto exibe uma sequência de palavras usando a fonte de corpo do tema. Ele quebra linhas na largura fornecida ou permanece em uma única linha e termina com reticências quando configurado para ser truncado."
slug: "experimental/fluidui/reference/components/text"
sourcePath: "experimental/fluidui/reference/components/text.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/text-dark.webp?theme=dark" alt="Três linhas de texto: uma frase simples, uma linha maior em negrito e uma linha longa cortada com reticências" width="698" height="161">
<img src="/assets/fluidui/reference/text-light.webp?theme=light" alt="Três linhas de texto: uma frase simples, uma linha maior em negrito e uma linha longa cortada com reticências" width="698" height="161">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse valor.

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

TextProps define o estilo de um Text. Um Text quebra linhas na largura fornecida pelo layout, e sua altura corresponde à das linhas resultantes; se o texto couber, ele ocupará uma única linha com sua própria largura.

### TextAlign

```go
type TextAlign uint8
```

TextAlign posiciona cada linha de um Text ao longo de sua largura. O valor zero corresponde à borda inicial, que fica à direita em textos escritos da direita para a esquerda.

```go
const (
	TextAlignStart TextAlign = iota
	TextAlignCenter
	TextAlignEnd
)
```

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewText` com qualquer um dos nomes acima.
