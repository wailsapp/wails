---
title: "Rolagem de mensagens"
description: "Uma rolagem de mensagens mantém quaisquer elementos em um histórico rolável, permitindo que um chat combine mensagens, marcadores e respostas em Markdown. Ela preserva a posição de leitura quando você adiciona mensagens mais antigas no início e acompanha a mensagem mais recente quando você a adiciona ao final."
slug: "experimental/fluidui/reference/components/message-scroller"
sourcePath: "experimental/fluidui/reference/components/message-scroller.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/message-scroller-dark.webp?theme=dark" alt="Um histórico rolável com um marcador Hoje, seguido por mensagens alternadas de um usuário e da CI, com uma barra de rolagem à direita" width="810" height="526">
<img src="/assets/fluidui/reference/message-scroller-light.webp?theme=light" alt="Um histórico rolável com um marcador Hoje, seguido por mensagens alternadas de um usuário e da CI, com uma barra de rolagem à direita" width="810" height="526">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse elemento.

```go
func messageScrollerExample() fluidui.Element {
	return fluidui.NewMessageScroller(fluidui.MessageScrollerOptions{
		Padding: fluidui.AllEdges(12),
		Flex:    &fluidui.FlexStyle{Height: fluidui.Px(340)},
		Messages: []fluidui.Element{
			fluidui.NewMarker("Today", fluidui.MarkerProps{}),
			fluidui.NewMessage("Did the build finish?", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
			fluidui.NewMessage("Yes, all 214 tests passed.", fluidui.MessageProps{Author: "CI", Initials: "CI"}),
			fluidui.NewMessage("Great, can you tag a release?", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
			fluidui.NewMessage("Tagged v2.4.0 and started the publish job.", fluidui.MessageProps{Author: "CI", Initials: "CI"}),
			fluidui.NewMessage("Thank you!", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
		},
	})
}
```

## API

### NewMessageScroller

```go
func NewMessageScroller(options MessageScrollerOptions) Element
```

NewMessageScroller é uma conversa que preserva a posição de leitura à medida que as mensagens chegam. Options.ID é substituído por id. Use Into para acessar seu \*MessageScroller.

### MessageScrollerOptions

```go
type MessageScrollerOptions struct {
	ID, Parent    string
	Bounds        Rect
	Flex          *FlexStyle
	Gap           float64
	Padding       Edges
	Follow        bool
	TailThreshold float64
	// MaxWidth caps the message column, centred in the scroller, so lines stay
	// readable in a wide window. Padding is inside it; the scroll area and its
	// scroll bar still span the full width. Zero means no cap.
	MaxWidth float64
	Messages []Element
	OnChange func(MessageScrollerState)
}
```

MessageScrollerOptions configura um histórico vertical de Elements mantidos. Por padrão, ele começa no topo. Follow começa na mensagem mais recente e acompanha o conteúdo recebido até que o leitor role para outra posição; ao chegar ao final, o acompanhamento é retomado. O valor padrão de Gap é 12 pixels lógicos, e o de TailThreshold é 2.

### UI.AddMessageScroller

```go
func (ui *UI) AddMessageScroller(options MessageScrollerOptions) (*MessageScroller, error)
```

### MessageScroller

```go
type MessageScroller struct {
	// contains filtered or unexported fields
}
```

MessageScroller ancora o refluxo de layout na primeira mensagem visível. Portanto, adicionar histórico no início e redimensionar preservam a posição de leitura, em vez de ancorar cada refluxo na parte inferior. Chame UI.Layout depois de alterar o conteúdo.

#### Métodos

```go
func (s *MessageScroller) Append(messages ...Element) error
```

```go
func (s *MessageScroller) JumpToLatest()
```

```go
func (s *MessageScroller) Prepend(messages ...Element) error
```

```go
func (s *MessageScroller) Root() *Widget
```

```go
func (s *MessageScroller) ScrollToMessage(id string) error
```

ScrollToMessage alinha, quando possível, a parte superior da mensagem à área de exibição. A solicitação também permanece válida durante um próximo layout após uma adição ao final ou ao início.

```go
func (s *MessageScroller) SetFollow(enabled bool)
```

SetFollow ativa ou desativa o acompanhamento. Ativá-lo explicitamente move a visualização para a mensagem mais recente; desativá-lo mantém inalterada a posição de leitura atual.

```go
func (s *MessageScroller) State() MessageScrollerState
```


Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMessageScroller` com qualquer um dos nomes acima.
