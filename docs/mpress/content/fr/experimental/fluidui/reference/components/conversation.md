---
title: "Conversation"
description: "Une conversation affiche l’historique d’une discussion à partir de simples données de tours de parole : qui a dit quoi, avec un avatar, un état, des actions et les lignes d’outils exécutées par un assistant. Elle permet le défilement, conserve sa position à l’arrivée de nouveaux messages et suit le plus récent."
slug: "experimental/fluidui/reference/components/conversation"
sourcePath: "experimental/fluidui/reference/components/conversation.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/conversation-dark.webp?theme=dark" alt="Une discussion entre un utilisateur et un assistant : deux messages de l’utilisateur et une réponse de l’assistant, avec une ligne Read config.go marquée comme terminée et une ligne Run go test marquée comme en cours d’exécution" width="783" height="439">
<img src="/assets/fluidui/reference/conversation-light.webp?theme=light" alt="Une discussion entre un utilisateur et un assistant : deux messages de l’utilisateur et une réponse de l’assistant, avec une ligne Read config.go marquée comme terminée et une ligne Run go test marquée comme en cours d’exécution" width="783" height="439">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer
partout où l’arbre d’une fenêtre en accepte un.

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

NewConversation est un historique de messages : des tours de parole avec leur auteur, leur avatar, leur état et leur activité. Il suit les nouveaux messages, sauf si le lecteur a fait défiler l’historique. Toutes les données des messages sont vérifiées avant la création de quoi que ce soit. id remplace Options.ID. Utilisez Into pour accéder à son \*Conversation.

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

ConversationOptions configure un historique vertical de conversation. Il réutilise le composant natif MessageScroller pour conserver la position de défilement, suivre les nouveaux messages et gérer l’ancrage. Si Label est vide, la valeur « Conversation » est utilisée.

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

ConversationMessage représente les données d’un tour de parole appartenant à l’application. Ces données sont converties en widgets NewMessage persistants lors du montage de la conversation ou de l’ajout de messages ; le composant ne possède jamais de transport, d’historique ni de modèle d’exécution.

Les identifiants de widgets générés sont les suivants :

  - le tour de parole : Message.ID
  - le message natif : Message.ID + "::message"
  - chaque ligne d’activité : ConversationActivity.ID, ou Message.ID + "::activity:\<index>"

### ConversationActivity

```go
type ConversationActivity struct {
	ID, Label, Detail string
	Status            ConversationActivityStatus
}
```

ConversationActivity est une ligne facultative d’activité ou d’outil associée à un message. Label est la ligne principale et Detail le texte secondaire. ID est facultatif ; les lignes générées utilisent "\<message-id>::activity:\<index>".

### UI.AddConversation

```go
func (ui *UI) AddConversation(options ConversationOptions) (*Conversation, error)
```

AddConversation ajoute une conversation à l’interface utilisateur, comme le font NewConversation et AddTree.

### Conversation

```go
type Conversation struct {
	// contains filtered or unexported fields
}
```

Conversation est une conversation montée. Ses données restent la propriété de l’application ; les appelants transmettent des valeurs ConversationMessage à Append et Prepend.

#### Méthodes

```go
func (c *Conversation) Append(messages ...ConversationMessage) error
```

Append ajoute des messages de l’application à la fin de l’historique.

```go
func (c *Conversation) JumpToLatest()
```

JumpToLatest active le suivi et accède au message le plus récent.

```go
func (c *Conversation) Prepend(messages ...ConversationMessage) error
```

Prepend ajoute des messages de l’application au début de l’historique.

```go
func (c *Conversation) Root() *Widget
```

Root renvoie la racine persistante du composant de défilement.

```go
func (c *Conversation) ScrollToMessage(messageID string) error
```

ScrollToMessage aligne un tour de parole sur le haut de la zone d’affichage.

```go
func (c *Conversation) SetFollow(enabled bool)
```

SetFollow active ou désactive le suivi automatique des nouveaux messages.

```go
func (c *Conversation) State() MessageScrollerState
```

State indique l’historique actuel et l’état de suivi du composant de défilement natif.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewConversation` avec l’un des noms ci-dessus.
