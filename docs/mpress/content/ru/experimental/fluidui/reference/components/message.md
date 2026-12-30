---
title: "Сообщение"
description: "Сообщение — это одна реплика в чате: аватар, автор, блок с текстом, строка состояния и небольшие действия, например «Ответить». Роль определяет, с какой стороны оно расположено, а системное сообщение представляет собой ненавязчивое уведомление."
slug: "experimental/fluidui/reference/components/message"
sourcePath: "experimental/fluidui/reference/components/message.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/message-dark.webp?theme=dark" alt="Три сообщения: сообщение пользователя справа, сообщение от Riley слева со статусом «Просмотрено» и действиями «Ответить» и «Копировать», а также системное уведомление о том, что Riley присоединился" width="820" height="403">
<img src="/assets/fluidui/reference/message-light.webp?theme=light" alt="Три сообщения: сообщение пользователя справа, сообщение от Riley слева со статусом «Просмотрено» и действиями «Ответить» и «Копировать», а также системное уведомление о том, что Riley присоединился" width="820" height="403">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такой элемент.

```go
func messageExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewMessage("Can you review my pull request?", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}),
		fluidui.NewMessage("Sure. I left two comments on the parser.", fluidui.MessageProps{
			Author: "Riley", Initials: "RK", Status: "Seen 2:14 PM",
			Actions: []fluidui.MessageAction{{Label: "Reply"}, {Label: "Copy"}},
		}),
		fluidui.NewMessage("Riley joined the thread", fluidui.MessageProps{Role: fluidui.MessageSystem}))
}
```

## API

### NewMessage

```go
func NewMessage(text string, props MessageProps, children ...Element) Element
```

### MessageProps

```go
type MessageProps struct {
	Role                     MessageRole
	Author, Status, Initials string
	Avatar                   *Bitmap
	Bubble                   BubbleProps
	Actions                  []MessageAction
}
```

### MessageRole

```go
type MessageRole string
```

```go
const (
	MessageAssistant MessageRole = "assistant"
	MessageUser      MessageRole = "user"
	MessageSystem    MessageRole = "system"
)
```

### MessageAction

```go
type MessageAction struct {
	Label   string
	OnClick func()
}
```

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMessage`, указав любое из приведённых выше имён.
