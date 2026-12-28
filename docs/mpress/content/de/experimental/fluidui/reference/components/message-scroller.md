---
title: "Nachrichten-Scroller"
description: "Ein Nachrichten-Scroller hält beliebige Elemente als scrollbaren Verlauf vor, sodass ein Chat Nachrichten, Markierungen und Markdown-Antworten kombinieren kann. Beim Voranstellen älterer Nachrichten behält er die Leseposition bei; beim Anhängen folgt er der neuesten Nachricht."
slug: "experimental/fluidui/reference/components/message-scroller"
sourcePath: "experimental/fluidui/reference/components/message-scroller.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/message-scroller-dark.webp?theme=dark" alt="Ein scrollbarer Verlauf mit einer Heute-Markierung, gefolgt von abwechselnden Nachrichten eines Benutzers und des CI-Systems sowie einer Bildlaufleiste auf der rechten Seite" width="810" height="526">
<img src="/assets/fluidui/reference/message-scroller-light.webp?theme=light" alt="Ein scrollbarer Verlauf mit einer Heute-Markierung, gefolgt von abwechselnden Nachrichten eines Benutzers und des CI-Systems sowie einer Bildlaufleiste auf der rechten Seite" width="810" height="526">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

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

NewMessageScroller ist eine Konversation, die beim Eintreffen von Nachrichten die Leseposition beibehält. Options.ID wird durch id ersetzt. Verwenden Sie Into, um auf den zugehörigen \*MessageScroller zuzugreifen.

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

MessageScrollerOptions konfiguriert einen vertikalen Verlauf beibehaltener Elements. Standardmäßig beginnt er oben. Follow beginnt bei der neuesten Nachricht und folgt eingehenden Inhalten, bis der Leser wegscrollt; sobald das Ende wieder erreicht wird, setzt es die Folgefunktion fort. Gap ist standardmäßig auf 12 logische Pixel und TailThreshold auf 2 festgelegt.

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

MessageScroller verankert den Umbruch an der ersten sichtbaren Nachricht. Dadurch bleibt beim Voranstellen des Verlaufs und bei Größenänderungen die Leseposition erhalten, statt jeden Umbruch am unteren Rand zu verankern. Rufen Sie nach Änderungen am Inhalt UI.Layout auf.

#### Methoden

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

ScrollToMessage richtet den oberen Rand der Nachricht nach Möglichkeit am Viewport aus. Die Anforderung bleibt auch für ein bevorstehendes Layout nach dem Anhängen oder Voranstellen bestehen.

```go
func (s *MessageScroller) SetFollow(enabled bool)
```

SetFollow aktiviert oder deaktiviert das Folgen. Das explizite Aktivieren springt zur neuesten Nachricht; beim Deaktivieren bleibt die aktuelle Leseposition unverändert.

```go
func (s *MessageScroller) State() MessageScrollerState
```


Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMessageScroller` mit einem beliebigen der oben genannten Namen aus.
