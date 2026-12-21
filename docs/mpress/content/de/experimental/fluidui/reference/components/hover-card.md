---
title: "Hover-Karte"
description: "Eine Hover-Karte zeigt eine Vorschau auf das Ziel eines Links oder Namens an, wenn der Zeiger darauf verweilt, und wird geschlossen, wenn der Zeiger das Element verlässt. Sie ist für zusätzliche Details vorgesehen, die übersprungen werden können."
slug: "experimental/fluidui/reference/components/hover-card"
sourcePath: "experimental/fluidui/reference/components/hover-card.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/hover-card-dark.webp?theme=dark" alt="Eine Zeile mit „Veröffentlicht von“ und dem Link @wails; darunter eine geöffnete Karte mit dem Titel „Das Wails-Team“ und einer kurzen Beschreibung" width="399" height="230">
<img src="/assets/fluidui/reference/hover-card-light.webp?theme=light" alt="Eine Zeile mit „Veröffentlicht von“ und dem Link @wails; darunter eine geöffnete Karte mit dem Titel „Das Wails-Team“ und einer kurzen Beschreibung" width="399" height="230">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das überall verwendet werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func hoverCardExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
		fluidui.NewText("Released by", fluidui.TextProps{}),
		fluidui.NewButton("@wails", fluidui.ButtonProps{Variant: fluidui.Link}).ID("author"),
		// The card opens when the pointer rests on the anchor, and closes when it leaves.
		fluidui.NewHoverCard(fluidui.HoverCardProps{
			Title:       "The Wails team",
			Description: "Build desktop apps in Go with a native look. Joined March 2019.",
			Options:     fluidui.HoverCardOptions{AnchorID: "author"},
		}).ID("author-card"))
}
```

## API

### NewHoverCard

```go
func NewHoverCard(props HoverCardProps, children ...Element) Element
```

### HoverCardProps

```go
type HoverCardProps struct {
	Title, Description string
	Options            HoverCardOptions
	OnOpenChange       func(bool)
}
```

### HoverCardOptions

```go
type HoverCardOptions struct {
	AnchorID              string
	Side                  HoverCardSide
	Align                 HoverCardAlign
	SideOffset            *float64
	AlignOffset           float64
	OpenDelay, CloseDelay *time.Duration
	CollisionPadding      float64
	Manual                bool
	// contains filtered or unexported fields
}
```

HoverCardOptions fügt einem vorhandenen Widget eine nichtmodale Vorschau hinzu. Bei nil für die Verzögerungen gelten die Radix-Standardwerte von 700 ms für das Öffnen und 300 ms für das Schließen; ein Zeiger auf null bewirkt die sofortige Ausführung. Bei nil beträgt SideOffset 4 px. Side und Align sind standardmäßig auf unten beziehungsweise zentriert gesetzt. Bounds.W ist standardmäßig 256 px breit, Bounds.H wird aus dem Inhalt abgeleitet. Parent verwendet standardmäßig das übergeordnete Element des Ankers. Dadurch bleibt die modale Zugehörigkeit erhalten, während die Karte selbst nicht durch übergeordnete Elemente beschnitten wird. Text/Content bilden einen auswählbaren Titel und Textkörper. Beliebige untergeordnete Widgets werden unterstützt, sind aber wie bei Radix HoverCard von der sequenziellen Tab-Navigation ausgeschlossen.

Manual ist für eine Karte vorgesehen, die eine Person explizit anfordert: Zeiger und Fokus auf dem Anker bewirken nichts; die Karte wird mit OpenHoverCard und CloseHoverCard geöffnet und geschlossen. Sie bleibt nichtmodal. Daher wird sie weiterhin durch einen Klick außerhalb oder durch Escape geschlossen, und der Klick wird an das getroffene Element weitergegeben. AlignOffset verschiebt die Karte entlang der Kante des Ankers.

### UI.OpenHoverCard

```go
func (ui *UI) OpenHoverCard(id string) error
```

OpenHoverCard öffnet die Karte sofort, ohne den Fokus zu verschieben oder eine Zeigergeste zu unterbrechen. Verwenden Sie für die konfigurierten Verzögerungen Zeiger- und Fokusereignisse sowie StepHoverCards.

### UI.CloseHoverCard

```go
func (ui *UI) CloseHoverCard(id string) error
```

CloseHoverCard schließt die Karte sofort. Ein unveränderter Zeiger oder Fokus öffnet eine geschlossene Vorschau nicht erneut; wenn der Zeiger beziehungsweise Fokus den Anker verlässt und erneut darauf gelangt, beginnt eine neue Verzögerung.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoverCard` mit einem beliebigen der oben genannten Namen aus.
