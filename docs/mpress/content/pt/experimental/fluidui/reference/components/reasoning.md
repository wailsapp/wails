---
title: "Raciocínio"
description: "Uma linha de raciocínio mostra o que um modelo pensou antes de responder. Ela pode ser recolhida e, enquanto o modelo ainda está pensando, exibe Pensando com um efeito cintilante."
slug: "experimental/fluidui/reference/components/reasoning"
sourcePath: "experimental/fluidui/reference/components/reasoning.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/reasoning-dark.webp?theme=dark" alt="Duas linhas de raciocínio: uma linha Pensamento aberta com dois parágrafos em Markdown e uma linha Pensando que ainda está em execução" width="796" height="249">
<img src="/assets/fluidui/reference/reasoning-light.webp?theme=light" alt="Duas linhas de raciocínio: uma linha Pensamento aberta com dois parágrafos em Markdown e uma linha Pensando que ainda está em execução" width="796" height="249">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que pode ser colocado em qualquer lugar que aceite um em uma árvore de janela.

```go
func reasoningExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewReasoning(fluidui.ReasoningProps{
			Open: true,
			Text: "The user wants the **defaults** applied before the file is read.\n\nThe loader zeroes the struct, so the defaults are lost. I'll apply them first, then decode.",
		}),
		// An active row says "Thinking" and shimmers until you set it inactive.
		fluidui.NewReasoning(fluidui.ReasoningProps{Active: true, Text: "Let me check the tests"}))
}
```

## API

### NewReasoning

```go
func NewReasoning(props ReasoningProps) Element
```

NewReasoning é uma linha para o raciocínio de um modelo na linha do tempo de um agente. Quando fechada, ocupa uma única linha: um ícone de cérebro; "Pensando" enquanto estiver Active, com um efeito cintilante, ou "Pensamento" quando terminar; o início do raciocínio como texto simples e discreto, truncado para caber; e uma seta. O ponteiro, Enter e Espaço abrem a linha para mostrar o raciocínio como Markdown, na cor discreta, abaixo do rótulo. Raciocínios longos podem ser rolados além de uma altura limitada e, enquanto a linha estiver Active e aberta, o texto mais recente permanecerá visível, a menos que o leitor tenha rolado para cima para ler. BindOpen abre e fecha a linha. Use Into para acessar seu \*Reasoning:

	var thought *fluidui.Reasoning
	fluidui.NewReasoning(fluidui.ReasoningProps{Active: true}).Into(&thought)
	// as deltas stream in
	thought.AppendText(delta)
	// when the model stops thinking
	thought.SetActive(false)

### ReasoningProps

```go
type ReasoningProps struct {
	Text         string
	Active, Open bool
	OnOpenChange func(bool)
}
```

ReasoningProps configura uma linha Reasoning. Text contém o raciocínio do modelo em Markdown. Active indica que o modelo ainda está pensando: a linha exibe "Pensando" com um efeito cintilante e, quando deixa de estar ativa, exibe "Pensamento". Open faz com que ela comece aberta. OnOpenChange é chamado quando o usuário a abre ou fecha.

### Reasoning

```go
type Reasoning struct {
	// contains filtered or unexported fields
}
```

Reasoning representa o raciocínio de um modelo na linha do tempo de um agente: uma linha discreta que pode ser aberta para mostrá-lo por completo.

#### Métodos

```go
func (c *Reasoning) Active() bool
```

Active informa se o modelo ainda está pensando.

```go
func (c *Reasoning) AppendText(delta string)
```

AppendText adiciona um delta ao final do raciocínio conforme o modelo o transmite.

```go
func (c *Reasoning) Open() bool
```

Open informa se a linha mostra o raciocínio completo.

```go
func (c *Reasoning) Root() *Widget
```

Root retorna o widget recolhível da linha.

```go
func (c *Reasoning) SetActive(active bool)
```

SetActive define se o modelo ainda está pensando: "Pensando", com um efeito cintilante, ou "Pensamento". Uma linha que não está ativa não solicita nenhum quadro.

```go
func (c *Reasoning) SetOpen(open bool)
```

SetOpen abre ou fecha a linha como o usuário faria, portanto OnOpenChange é chamado.

```go
func (c *Reasoning) SetText(text string)
```

SetText substitui o raciocínio.

```go
func (c *Reasoning) Text() string
```

Text retorna o raciocínio em Markdown.

Para ler esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewReasoning` com qualquer nome acima.
