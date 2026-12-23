---
title: "Défilement des messages"
description: "Un défilement de messages conserve n’importe quels éléments sous forme d’historique déroulant, afin qu’une conversation puisse combiner messages, repères et réponses en Markdown. Il maintient la position de lecture lorsque vous ajoutez des messages plus anciens au début et suit le message le plus récent lorsque vous en ajoutez à la fin."
slug: "experimental/fluidui/reference/components/message-scroller"
sourcePath: "experimental/fluidui/reference/components/message-scroller.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/message-scroller-dark.webp?theme=dark" alt="Un historique déroulant avec un repère Aujourd’hui, suivi de messages alternés provenant d’un utilisateur et de l’intégration continue, avec une barre de défilement à droite" width="810" height="526">
<img src="/assets/fluidui/reference/message-scroller-light.webp?theme=light" alt="Un historique déroulant avec un repère Aujourd’hui, suivi de messages alternés provenant d’un utilisateur et de l’intégration continue, avec une barre de défilement à droite" width="810" height="526">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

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

NewMessageScroller est une conversation qui maintient la position de lecture à mesure que les messages arrivent. id remplace Options.ID. Utilisez Into pour accéder à son \*MessageScroller.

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

MessageScrollerOptions configure un historique vertical d’Elements conservés. Par défaut, l’affichage commence en haut. Follow commence au message le plus récent et suit le contenu entrant jusqu’à ce que le lecteur fasse défiler la vue ailleurs ; atteindre la fin réactive ce suivi. Gap vaut par défaut 12 pixels logiques et TailThreshold, 2.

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

MessageScroller ancre la redistribution au premier message visible. L’ajout d’un historique au début et le redimensionnement préservent donc la position de lecture, au lieu d’ancrer chaque redistribution en bas. Appelez UI.Layout après avoir modifié le contenu.

#### Méthodes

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

ScrollToMessage aligne, lorsque c’est possible, le haut du message avec la fenêtre d’affichage. La requête reste également valide lors de la prochaine mise en page après un ajout à la fin ou au début.

```go
func (s *MessageScroller) SetFollow(enabled bool)
```

SetFollow active ou désactive le suivi. Son activation explicite fait défiler jusqu’au message le plus récent ; sa désactivation laisse la position de lecture actuelle inchangée.

```go
func (s *MessageScroller) State() MessageScrollerState
```


Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMessageScroller` en utilisant n’importe lequel des noms ci-dessus.
