---
title: "Nachricht"
description: "Eine Nachricht ist ein einzelner Beitrag in einem Chat: ein Avatar, ein Autor, eine Sprechblase mit dem Text, eine Statuszeile und kleine Aktionen wie „Antworten“. Die Rolle bestimmt, auf welcher Seite sie angezeigt wird; eine Systemnachricht ist ein dezenter Hinweis."
slug: "experimental/fluidui/reference/components/message"
sourcePath: "experimental/fluidui/reference/components/message.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/message-dark.webp?theme=dark" alt="Drei Nachrichten: rechts eine Nachricht eines Benutzers, links eine Nachricht von Riley mit dem Status „Gesehen“ und den Aktionen „Antworten“ und „Kopieren“ sowie ein Systemhinweis, dass Riley beigetreten ist" width="820" height="403">
<img src="/assets/fluidui/reference/message-light.webp?theme=light" alt="Drei Nachrichten: rechts eine Nachricht eines Benutzers, links eine Nachricht von Riley mit dem Status „Gesehen“ und den Aktionen „Antworten“ und „Kopieren“ sowie ein Systemhinweis, dass Riley beigetreten ist" width="820" height="403">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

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

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMessage` mit einem der oben genannten Namen aus.
