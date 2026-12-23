---
title: "Conversa"
description: "Uma conversa mostra um histórico de chat com base em dados simples de turnos: quem disse o quê, com avatar, status, ações e as linhas de ferramentas executadas por um assistente. Ela permite rolagem, mantém a posição à medida que as mensagens chegam e acompanha a mensagem mais recente."
slug: "experimental/fluidui/reference/components/conversation"
sourcePath: "experimental/fluidui/reference/components/conversation.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/conversation-dark.webp?theme=dark" alt="Um chat entre um usuário e um assistente: duas mensagens do usuário e uma resposta do assistente com uma linha Read config.go marcada como concluída e uma linha Run go test marcada como em execução" width="783" height="439">
<img src="/assets/fluidui/reference/conversation-light.webp?theme=light" alt="Um chat entre um usuário e um assistente: duas mensagens do usuário e uma resposta do assistente com uma linha Read config.go marcada como concluída e uma linha Run go test marcada como em execução" width="783" height="439">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar da árvore de uma janela que aceite um.

```go
func conversationExample() fluidui.Element {
	return fluidui.NewConversation(fluidui.ConversationOptions{
		Label:   "Support chat",
		Follow:  true,
		Padding: fluidui.AllEdges(12),
		Flex:    &fluidui.FlexStyle{Height: fluidui.Px(300)},
		Messages: []fluidui.ConversationMessage{
			{ID: "q1", Role: fluidui.MessageUser, Initials: "ME", Text: "Why does the config ignore my defaults?"},
			{ID: "a1", Role: fluidui.MessageAssistant, Initials: "AI", Text: "It reads the file before the defaults are applied, so an empty value wins. I'll check the loader.",
				// Activities are the tool rows an assistant turn shows under its text.
				Activities: []fluidui.ConversationActivity{
					{Label: "Read config.go", Detail: "pkg/config", Status: fluidui.ConversationActivityComplete},
					{Label: "Run go test", Detail: "./pkg/config/...", Status: fluidui.ConversationActivityRunning},
				}},
			{ID: "q2", Role: fluidui.MessageUser, Initials: "ME", Text: "Thanks, please fix it."},
		},
	})
}
```

## API

### NewConversation

```go
func NewConversation(options ConversationOptions) Element
```

NewConversation é um histórico de mensagens: turnos com autor, avatar, status e atividade, que acompanha as novas mensagens, a menos que o leitor tenha rolado para outra posição. Todos os dados das mensagens são verificados antes que qualquer elemento seja criado. Options.ID é substituído por id. Use Into para acessar seu \*Conversation.

### ConversationOptions

```go
type ConversationOptions struct {
	ID, Parent    string
	Bounds        Rect
	Flex          *FlexStyle
	Gap           float64
	Padding       Edges
	Follow        bool
	TailThreshold float64
	Label         string
	Messages      []ConversationMessage
	OnChange      func(MessageScrollerState)
}
```

ConversationOptions configura um histórico vertical de conversas. Ele reutiliza o MessageScroller nativo para preservar a posição da rolagem, acompanhar novas mensagens e fazer a ancoragem. Quando Label está vazio, usa "Conversation".

### ConversationMessage

```go
type ConversationMessage struct {
	ID                   string
	Role                 MessageRole
	Text, Author, Status string
	Initials             string
	Avatar               *Bitmap
	Bubble               BubbleProps
	Actions              []MessageAction
	Activities           []ConversationActivity
}
```

ConversationMessage contém os dados de um turno pertencentes à aplicação. Esses dados são convertidos em widgets NewMessage retidos quando a conversa é montada ou quando mensagens são acrescentadas; o componente nunca gerencia um transporte, histórico ou modelo de execução.

Os IDs de widgets gerados são:

  - o turno: Message.ID
  - a mensagem nativa: Message.ID + "::message"
  - cada linha de atividade: ConversationActivity.ID ou Message.ID + "::activity:\<index>"

### ConversationActivity

```go
type ConversationActivity struct {
	ID, Label, Detail string
	Status            ConversationActivityStatus
}
```

ConversationActivity é uma linha opcional de atividade ou ferramenta anexada a uma mensagem. Label é a linha principal; Detail é o texto secundário. ID é opcional; as linhas geradas usam "\<message-id>::activity:\<index>".

### UI.AddConversation

```go
func (ui *UI) AddConversation(options ConversationOptions) (*Conversation, error)
```

AddConversation adiciona uma conversa à interface do usuário, assim como NewConversation e AddTree.

### Conversation

```go
type Conversation struct {
	// contains filtered or unexported fields
}
```

Conversation é uma conversa montada. Seus dados continuam pertencendo à aplicação; os chamadores passam valores ConversationMessage para Append e Prepend.

#### Métodos

```go
func (c *Conversation) Append(messages ...ConversationMessage) error
```

Append adiciona mensagens da aplicação ao final do histórico.

```go
func (c *Conversation) JumpToLatest()
```

JumpToLatest ativa o acompanhamento e vai para a mensagem mais recente.

```go
func (c *Conversation) Prepend(messages ...ConversationMessage) error
```

Prepend adiciona mensagens da aplicação ao início do histórico.

```go
func (c *Conversation) Root() *Widget
```

Root retorna a raiz retida do componente de rolagem.

```go
func (c *Conversation) ScrollToMessage(messageID string) error
```

ScrollToMessage alinha um turno de mensagem ao topo da área de visualização.

```go
func (c *Conversation) SetFollow(enabled bool)
```

SetFollow ativa ou desativa o acompanhamento automático de novas mensagens.

```go
func (c *Conversation) State() MessageScrollerState
```

State informa o histórico atual e o estado de acompanhamento do componente de rolagem nativo.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewConversation` com qualquer um dos nomes acima.
