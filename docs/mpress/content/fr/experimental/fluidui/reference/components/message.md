---
title: "Message"
description: "Un message correspond à un tour de conversation : un avatar, un auteur, une bulle contenant le texte, une ligne d’état et de petites actions telles que Répondre. Le rôle détermine de quel côté il apparaît, tandis qu’un message système est une notification discrète."
slug: "experimental/fluidui/reference/components/message"
sourcePath: "experimental/fluidui/reference/components/message.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/message-dark.webp?theme=dark" alt="Trois messages : un message d’un utilisateur à droite, un message de Riley à gauche avec l’état Vu et les actions Répondre et Copier, ainsi qu’une notification système indiquant que Riley a rejoint la conversation" width="820" height="403">
<img src="/assets/fluidui/reference/message-light.webp?theme=light" alt="Trois messages : un message d’un utilisateur à droite, un message de Riley à gauche avec l’état Vu et les actions Répondre et Copier, ainsi qu’une notification système indiquant que Riley a rejoint la conversation" width="820" height="403">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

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

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMessage` avec l’un des noms ci-dessus.
