---
title: "Karussell"
description: "Ein Karussell ist eine Reihe von Folien, die sich durch Ziehen, mit den Pfeiltasten oder über ihre Schaltflächen seitwärts scrollen lässt. Es kann endlos laufen, vertikal ausgerichtet sein oder mehrere Folien gleichzeitig anzeigen."
slug: "experimental/fluidui/reference/components/carousel"
sourcePath: "experimental/fluidui/reference/components/carousel.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/carousel-dark.webp?theme=dark" alt="Eine Karte mit dem Titel „Berge“, Foto 1 von 4, in einem Karussell, mit einer runden Schaltfläche für den Zurück-Pfeil auf der einen und einer runden Schaltfläche für den Weiter-Pfeil auf der anderen Seite" width="830" height="280">
<img src="/assets/fluidui/reference/carousel-light.webp?theme=light" alt="Eine Karte mit dem Titel „Berge“, Foto 1 von 4, in einem Karussell, mit einer runden Schaltfläche für den Zurück-Pfeil auf der einen und einer runden Schaltfläche für den Weiter-Pfeil auf der anderen Seite" width="830" height="280">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func carouselExample() fluidui.Element {
	var slides []fluidui.Element
	for i, title := range []string{"Mountains", "Lakes", "Forests", "Deserts"} {
		slides = append(slides, fluidui.NewCard(fluidui.CardProps{Title: title, Description: fmt.Sprintf("Photo %d of 4", i+1)},
			fluidui.NewText("Drag, use the arrow keys or press a button.", fluidui.TextProps{}).ID(fmt.Sprintf("caption-%d", i))).ID(fmt.Sprintf("slide-%d", i)))
	}
	// The buttons sit 16px outside the slides, so leave room for them.
	return fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.Edges{Left: 48, Right: 48}},
		fluidui.NewCarousel(fluidui.CarouselProps{Options: fluidui.CarouselOptions{Loop: true}}, slides...).
			WithFlex(fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(160)}))
}
```

## API

### NewCarousel

```go
func NewCarousel(props CarouselProps, slides ...Element) Element
```

### CarouselProps

```go
type CarouselProps struct {
	Options  CarouselOptions
	OnChange func(CarouselState)
}
```

### CarouselOptions

```go
type CarouselOptions struct {
	Vertical, Loop, HideControls bool
	ReducedMotion                bool
	Gap                          float64
	Index                        int
	Align                        CarouselAlign
}
```

CarouselOptions konfiguriert die direkten untergeordneten Elemente eines Karussells als beibehaltene Folien. Bounds beschreibt den beschnittenen Folien-Viewport. Die standardmäßigen, 32 px großen Navigationsschaltflächen befinden sich 16 px außerhalb davon; reservieren Sie im umgebenden Layout auf beiden Seiten jeweils 48 px. Gap beträgt standardmäßig 16 logische Pixel. FlexStyle.Basis einer Folie bestimmt die Größe ihres Platzes einschließlich des Abstands; auto füllt den Viewport aus. Percent(50) passt zwei Folien ein. Index ist eine nullbasierte Einrastposition; an begrenzten Enden können mehrere Folien zusammengefasst werden. Folien behalten ihren Widget-Zustand bei, wenn sie durch Navigation oder Größenänderung verschoben werden. Beim Ziehen mit der Maus kommt eine Federung zum Einsatz, die abhängig von der Geschwindigkeit zur Ruhe kommt. Navigationsschaltflächen, Tasten und ScrollCarouselTo verwenden Animationen, sofern ReducedMotion nicht lokal oder für UI gesetzt ist. Bei reduzierter Bewegung folgt die Folie den Zeigerbewegungen und rastet sofort ein. Autoplay ist nicht vorhanden.

### CarouselState

```go
type CarouselState struct {
	Index, Count         int
	CanPrevious, CanNext bool
}
```

CarouselState beschreibt den aktuellen Einrastindex, die Anzahl der Einrastpositionen und die verfügbaren Navigationsmöglichkeiten. Count kann kleiner als die Anzahl der Folien sein, wenn mehrere gleichzeitig hineinpassen. Carousel-Change-Ereignisse enthalten diesen Wert, nachdem sich die ausgewählte Folie geändert hat.

### CarouselAlign

```go
type CarouselAlign uint8
```

CarouselAlign steuert die Position einer Folie an ihrem Einrastpunkt. An beiden Enden halten nicht endlos laufende Karussells den Inhalt innerhalb der Grenzen, sodass am Ende kein leerer Rand entsteht.

```go
const (
	CarouselCenter CarouselAlign = iota
	CarouselStart
	CarouselEnd
)
```

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCarousel` mit einem beliebigen der oben genannten Namen aus.
