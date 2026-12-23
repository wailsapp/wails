---
title: "Диалог"
description: "Диалог отображает историю чата на основе простых данных о репликах: кто и что сказал, а также аватар, состояние, действия и строки инструментов, запущенных ассистентом. Диалог прокручивается, сохраняет позицию при поступлении сообщений и следует за самым новым сообщением."
slug: "experimental/fluidui/reference/components/conversation"
sourcePath: "experimental/fluidui/reference/components/conversation.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/conversation-dark.webp?theme=dark" alt="Чат пользователя с ассистентом: два сообщения пользователя и ответ ассистента со строкой Read config.go, помеченной как завершённая, и строкой Run go test, помеченной как выполняющаяся" width="783" height="439">
<img src="/assets/fluidui/reference/conversation-light.webp?theme=light" alt="Чат пользователя с ассистентом: два сообщения пользователя и ответ ассистента со строкой Read config.go, помеченной как завершённая, и строкой Run go test, помеченной как выполняющаяся" width="783" height="439">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить
в любое место дерева окна, принимающее такое значение.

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

NewConversation представляет историю сообщений: реплики с указанием автора, аватара, состояния и активности. Компонент следует за новыми сообщениями, если читатель не прокрутил историю в другое место. Все данные сообщений проверяются до создания каких-либо элементов. Значение Options.ID заменяется на id. Используйте Into для доступа к связанному \*Conversation.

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

ConversationOptions настраивают вертикальную историю диалога. Для сохранения позиции прокрутки, режима следования и привязки повторно используется нативный MessageScroller. Если Label пуст, используется значение "Диалог".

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

ConversationMessage — принадлежащие приложению данные реплики. При монтировании диалога или добавлении сообщений эти данные преобразуются в сохраняемые виджеты NewMessage. Компонент не владеет транспортом, историей или моделью выполнения.

Идентификаторы создаваемых виджетов:

  - реплика: Message.ID
  - нативное сообщение: Message.ID + "::message"
  - каждая строка активности: ConversationActivity.ID или Message.ID + "::activity:\<index>"

### ConversationActivity

```go
type ConversationActivity struct {
	ID, Label, Detail string
	Status            ConversationActivityStatus
}
```

ConversationActivity — необязательная строка активности или инструмента, прикреплённая к сообщению. Label содержит основную строку, а Detail — дополнительный текст. ID необязателен; создаваемые строки используют "\<message-id>::activity:\<index>".

### UI.AddConversation

```go
func (ui *UI) AddConversation(options ConversationOptions) (*Conversation, error)
```

AddConversation добавляет диалог в пользовательский интерфейс так же, как NewConversation и AddTree.

### Conversation

```go
type Conversation struct {
	// contains filtered or unexported fields
}
```

Conversation — смонтированный диалог. Его данные по-прежнему принадлежат приложению; вызывающий код передаёт значения ConversationMessage в Append и Prepend.

#### Методы

```go
func (c *Conversation) Append(messages ...ConversationMessage) error
```

Append добавляет сообщения приложения в конец истории.

```go
func (c *Conversation) JumpToLatest()
```

JumpToLatest включает режим следования и переходит к самому новому сообщению.

```go
func (c *Conversation) Prepend(messages ...ConversationMessage) error
```

Prepend добавляет сообщения приложения в начало истории.

```go
func (c *Conversation) Root() *Widget
```

Root возвращает корневой элемент сохраняемого компонента прокрутки.

```go
func (c *Conversation) ScrollToMessage(messageID string) error
```

ScrollToMessage выравнивает реплику сообщения по верхнему краю области просмотра.

```go
func (c *Conversation) SetFollow(enabled bool)
```

SetFollow включает или отключает автоматическое следование за новыми сообщениями.

```go
func (c *Conversation) State() MessageScrollerState
```

State возвращает текущую историю и состояние режима следования нативного компонента прокрутки.

Чтобы прочитать документацию этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewConversation`, указав любое из приведённых выше имён.
