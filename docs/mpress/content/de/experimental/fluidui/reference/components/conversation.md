---
title: "Konversation"
description: "Eine Konversation zeigt einen Chatverlauf aus einfachen Gesprächsdaten: wer was gesagt hat, zusammen mit Avatar, Status, Aktionen und den vom Assistenten ausgeführten Werkzeugzeilen. Sie ist scrollbar, behält ihre Position bei neu eintreffenden Nachrichten bei und folgt der neuesten Nachricht."
slug: "experimental/fluidui/reference/components/conversation"
sourcePath: "experimental/fluidui/reference/components/conversation.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/conversation-dark.webp?theme=dark" alt="Ein Chat zwischen einem Benutzer und einem Assistenten: zwei Benutzernachrichten und eine Antwort des Assistenten mit einer als abgeschlossen markierten Zeile Read config.go und einer als laufend markierten Zeile Run go test" width="783" height="439">
<img src="/assets/fluidui/reference/conversation-light.webp?theme=light" alt="Ein Chat zwischen einem Benutzer und einem Assistenten: zwei Benutzernachrichten und eine Antwort des Assistenten mit einer als abgeschlossen markierten Zeile Read config.go und einer als laufend markierten Zeile Run go test" width="783" height="439">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das überall verwendet werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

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

NewConversation ist ein Nachrichtenverlauf aus Gesprächsbeiträgen mit Autor, Avatar, Status und Aktivität. Er folgt neuen Nachrichten, sofern der Leser nicht weggescrollt hat. Alle Nachrichtendaten werden geprüft, bevor etwas erstellt wird. Options.ID wird durch id ersetzt. Verwenden Sie Into, um auf die \*Conversation zuzugreifen.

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

ConversationOptions konfiguriert einen vertikalen Konversationsverlauf. Dabei wird der native MessageScroller für die beibehaltene Scrollposition, das Folgeverhalten und die Verankerung wiederverwendet. Bei einem leeren Label wird „Conversation“ verwendet.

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

ConversationMessage enthält die anwendungseigenen Daten eines Gesprächsbeitrags. Beim Einbinden oder Erweitern der Konversation werden sie in beibehaltene NewMessage-Widgets umgewandelt. Die Komponente verwaltet niemals ein Transport-, Verlaufs- oder Ausführungsmodell.

Die generierten Widget-IDs lauten:

  - Gesprächsbeitrag: Message.ID
  - native Nachricht: Message.ID + "::message"
  - jede Aktivitätszeile: ConversationActivity.ID oder Message.ID + "::activity:\<index>"

### ConversationActivity

```go
type ConversationActivity struct {
	ID, Label, Detail string
	Status            ConversationActivityStatus
}
```

ConversationActivity ist eine optionale Aktivitäts- oder Werkzeugzeile, die einer Nachricht zugeordnet ist. Label ist die primäre Zeile, Detail der sekundäre Text. ID ist optional; generierte Zeilen verwenden "\<message-id>::activity:\<index>".

### UI.AddConversation

```go
func (ui *UI) AddConversation(options ConversationOptions) (*Conversation, error)
```

AddConversation fügt der Benutzeroberfläche eine Konversation hinzu, ebenso wie NewConversation und AddTree.

### Conversation

```go
type Conversation struct {
	// contains filtered or unexported fields
}
```

Conversation ist eine eingebundene Konversation. Ihre Daten bleiben Eigentum der Anwendung; Aufrufer übergeben ConversationMessage-Werte an Append und Prepend.

#### Methoden

```go
func (c *Conversation) Append(messages ...ConversationMessage) error
```

Append fügt Anwendungsnachrichten am Ende des Verlaufs hinzu.

```go
func (c *Conversation) JumpToLatest()
```

JumpToLatest aktiviert das Folgen und wechselt zur neuesten Nachricht.

```go
func (c *Conversation) Prepend(messages ...ConversationMessage) error
```

Prepend fügt Anwendungsnachrichten am Anfang des Verlaufs hinzu.

```go
func (c *Conversation) Root() *Widget
```

Root gibt das beibehaltene Stammelement des Scrollers zurück.

```go
func (c *Conversation) ScrollToMessage(messageID string) error
```

ScrollToMessage richtet einen Gesprächsbeitrag am oberen Rand des Viewports aus.

```go
func (c *Conversation) SetFollow(enabled bool)
```

SetFollow aktiviert oder deaktiviert das automatische Folgen neuer Nachrichten.

```go
func (c *Conversation) State() MessageScrollerState
```

State gibt den aktuellen Verlauf und Folgestatus des nativen Scrollers zurück.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewConversation` mit einem beliebigen der oben genannten Namen aus.
