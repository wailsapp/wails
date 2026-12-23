---
title: "Karte"
description: "Eine Karte ist ein umrandetes Panel, das zusammengehörige Inhalte gruppiert. Mit einem Titel, einer Beschreibung oder Aktionen erhält sie oberhalb einer Haarlinie einen Kopfbereich; alle anderen Inhalte befinden sich darunter."
slug: "experimental/fluidui/reference/components/card"
sourcePath: "experimental/fluidui/reference/components/card.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/card-dark.webp?theme=dark" alt="Eine Karte mit dem Titel „Teamtarif“, rechts daneben einem „Beliebt“-Badge, einer Beschreibung, einem Preis, einer Zeile zu Sitzplätzen und einer Schaltfläche „Tarif auswählen“" width="588" height="324">
<img src="/assets/fluidui/reference/card-light.webp?theme=light" alt="Eine Karte mit dem Titel „Teamtarif“, rechts daneben einem „Beliebt“-Badge, einer Beschreibung, einem Preis, einer Zeile zu Sitzplätzen und einer Schaltfläche „Tarif auswählen“" width="588" height="324">
</figure>

## Beispiel

Dieser Code hat die Abbildung oben erzeugt. Er gibt ein `Element` zurück, das überall dort eingefügt werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func cardExample() fluidui.Element {
	return fluidui.NewCard(fluidui.CardProps{
		Title: "Team plan", Description: "Everything your team needs to ship.",
		Actions: []fluidui.Element{fluidui.NewBadge("Popular", fluidui.Secondary)}},
		fluidui.NewText("$24 per seat each month", fluidui.TextProps{Weight: 600}),
		fluidui.NewText("Up to 20 seats, 100 GB of shared storage.", fluidui.TextProps{}),
		fluidui.NewButton("Choose plan", fluidui.ButtonProps{})).ID("plan").
		WithWidth(fluidui.Px(380))
}
```

## API

### NewCard

```go
func NewCard(props CardProps, children ...Element) Element
```

NewCard ist ein Container: Seine untergeordneten Elemente nehmen am Layout und an der Interaktion teil.

### CardProps

```go
type CardProps struct {
	Title, Description string
	Actions            []Element
	Layout             *FlexStyle
}
```

CardProps steuert den Kopfbereich und das Inhaltslayout der Karte.

Mit Title, Description oder Actions verfügt die Karte über einen Kopfbereich oberhalb einer Haarlinie: den Titel, darunter die Beschreibung in dezenter Schrift und am Ende die Aktionen. Bei einem Nil-Layout wird der Inhalt in einer Spalte mit 16 px Innenabstand und 8 px Abstand angeordnet; ohne Kopfbereich in einer Spalte mit 24 px Innenabstand und 16 px Abstand. Ein angegebenes Layout wird unverändert verwendet.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCard` mit einem beliebigen der oben genannten Namen aus.
