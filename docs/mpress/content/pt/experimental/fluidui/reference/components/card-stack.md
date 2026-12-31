---
title: "Pilha de cartões"
description: "Uma pilha de cartões mostra um cartão à frente, com os próximos aparecendo parcialmente atrás dele, e permite percorrê-los usando seus botões, o teclado ou um gesto de deslizar. É adequada para uma sequência curta, como as etapas de uma configuração."
slug: "experimental/fluidui/reference/components/card-stack"
sourcePath: "experimental/fluidui/reference/components/card-stack.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/card-stack-dark.webp?theme=dark" alt="Um cartão intitulado Criar uma conta, Etapa 1 de 3, com as bordas de mais dois cartões aparecendo atrás dele e, no canto inferior direito, um contador 1 / 3 com setas para voltar e avançar" width="833" height="345">
<img src="/assets/fluidui/reference/card-stack-light.webp?theme=light" alt="Um cartão intitulado Criar uma conta, Etapa 1 de 3, com as bordas de mais dois cartões aparecendo atrás dele e, no canto inferior direito, um contador 1 / 3 com setas para voltar e avançar" width="833" height="345">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que pode ser colocado
em qualquer ponto da árvore de uma janela que aceite um.

```go
func cardStackExample() fluidui.Element {
	return fluidui.NewCardStack(fluidui.CardStackProps{Label: "Setup steps", Height: 200},
		fluidui.CardStackCard{Title: "Create an account", Description: "Step 1 of 3",
			Content: []fluidui.Element{fluidui.NewText("Choose a name and a password.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Verify your email", Description: "Step 2 of 3",
			Content: []fluidui.Element{fluidui.NewText("Follow the link we sent you.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Invite your team", Description: "Step 3 of 3",
			Content: []fluidui.Element{fluidui.NewText("Add colleagues by email address.", fluidui.TextProps{})}})
}
```

## API

### NewCardStack

```go
func NewCardStack(props CardStackProps, cards ...CardStackCard) Element
```

NewCardStack compõe cartões flex retidos com uma raiz de pilha que pode receber foco. A raiz expõe a posição e o rótulo ativos como um grupo. Cada cartão visível é um grupo rotulado; os textos de título e descrição são omitidos da árvore de acessibilidade para que os rótulos não sejam repetidos.

Teclado: Esquerda/Para cima e Direita/Para baixo percorrem os cartões; Home/End saltam para uma das extremidades. Ponteiro: arrastar horizontalmente o cartão ativo troca de cartão, e pressionar um cartão atrás do ativo o traz para a frente. Os controles gerados de anterior e próximo oferecem a ativação comum de botões, incluindo ações de acessibilidade. Os IDs gerados são "\<id>::card:\<index>", "\<id>::previous", "\<id>::next", "\<id>::position", "\<id>::controls" e "\<id>::focus-ring". Use Into para acessar o respectivo \*CardStack.

### CardStackProps

```go
type CardStackProps struct {
	Label         string
	Active        int
	Depth         int
	Height        float64
	Loop          bool
	HideControls  bool
	ReducedMotion bool
	Motion        *Transition
	OnChange      func(CardStackState)
}
```

CardStackProps configura uma pilha de cartões ordenados. O cartão ativo é o único interativo; seus cartões vizinhos permanecem visíveis atrás dele para fornecer contexto.

Depth é o número de cartões visíveis atrás do cartão ativo. Zero usa o padrão de 3; um valor negativo mostra apenas o cartão ativo. A quantidade de cartões é limitada ao total disponível. A altura padrão é de 240 pixels lógicos.

Com Loop, a navegação volta ao início após chegar ao fim e vice-versa. Sem Loop, Next e Previous param nas extremidades. Por padrão, o movimento usa uma transformação ease-out de 220 ms; ReducedMotion faz a mudança instantaneamente. Os controles podem ser ocultados sem desativar a navegação pelo teclado e por gestos de deslizar.

### CardStackCard

```go
type CardStackCard struct {
	ID, Title, Description string
	Content                []Element
}
```

CardStackCard é um cartão retido. ID é opcional; um ID vazio se torna "\<stack-id>::card:\<index>". Title e Description são desenhados acima de Content e também formam o rótulo e a descrição acessíveis do cartão.

### CardStackState

```go
type CardStackState struct {
	Index, Count         int
	ActiveID, Title      string
	CanPrevious, CanNext bool
}
```

CardStackState descreve a posição ativa e a disponibilidade de navegação.

### CardStack

```go
type CardStack struct {
	// contains filtered or unexported fields
}
```

#### Métodos

```go
func (s *CardStack) Active() int
```

Active retorna o índice de base zero do cartão ativo.

```go
func (s *CardStack) Next() bool
```

Next seleciona o cartão seguinte. Ele informa se a posição mudou.

```go
func (s *CardStack) Previous() bool
```

Previous seleciona o cartão anterior. Ele informa se a posição mudou.

```go
func (s *CardStack) SetActive(index int) bool
```

SetActive seleciona um cartão e informa se a posição ativa mudou. Sem Loop, o índice é limitado ao intervalo disponível.

```go
func (s *CardStack) State() CardStackState
```

State retorna a posição atual e a disponibilidade de navegação.

Para ler esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCardStack` usando qualquer um dos nomes acima.
