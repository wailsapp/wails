---
title: "Marqueur"
description: "Un marqueur est une ligne libellée qui délimite une section dans une conversation, par exemple un en-tête de jour ou l’endroit où commencent les messages non lus."
slug: "experimental/fluidui/reference/components/marker"
sourcePath: "experimental/fluidui/reference/components/marker.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/marker-dark.webp?theme=dark" alt="Un marqueur Aujourd’hui au-dessus d’un message, puis, en dessous, un marqueur Messages non lus accompagné d’une note indiquant que la nouvelle activité commence ici" width="828" height="271">
<img src="/assets/fluidui/reference/marker-light.webp?theme=light" alt="Un marqueur Aujourd’hui au-dessus d’un message, puis, en dessous, un marqueur Messages non lus accompagné d’une note indiquant que la nouvelle activité commence ici" width="828" height="271">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func markerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		fluidui.NewMarker("Today", fluidui.MarkerProps{}),
		fluidui.NewMessage("Let's pick this up tomorrow.", fluidui.MessageProps{Role: fluidui.MessageUser, Initials: "ME"}).ID("message"),
		fluidui.NewMarker("Unread messages", fluidui.MarkerProps{Unread: true, Description: "New activity starts here."}))
}
```

## API

### NewMarker

```go
func NewMarker(text string, props MarkerProps) Element
```

### MarkerProps

```go
type MarkerProps struct {
	Description string
	Unread      bool
}
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMarker` avec l’un des noms ci-dessus.
