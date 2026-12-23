---
title: "Symbol"
description: "Ein Symbol stellt eine Glyphe aus dem integrierten Lucide-Satz als scharfe Linienzeichnung dar. Sofern keine andere Farbe angegeben wird, übernimmt es die Textfarbe des Themes und wird auf die festgelegte Größe skaliert."
slug: "experimental/fluidui/reference/components/icon"
sourcePath: "experimental/fluidui/reference/components/icon.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/icon-dark.webp?theme=dark" alt="Vier Symbole nebeneinander: eine Lupe, ein rotes Herz, ein Zahnrad mit dünner Strichstärke und ein größerer Stern" width="302" height="115">
<img src="/assets/fluidui/reference/icon-light.webp?theme=light" alt="Vier Symbole nebeneinander: eine Lupe, ein rotes Herz, ein Zahnrad mit dünner Strichstärke und ein größerer Stern" width="302" height="115">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das überall verwendet werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func iconExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 20, AlignItems: fluidui.AlignCenter},
		fluidui.NewIcon(lucide.Search, fluidui.IconOptions{}),
		// With no colour an icon follows the theme's foreground.
		fluidui.NewIcon(lucide.Heart, fluidui.IconOptions{Color: color.NRGBA{R: 225, G: 29, B: 72, A: 255}}),
		fluidui.NewIcon(lucide.Settings, fluidui.IconOptions{StrokeWidth: 1}).ID("settings"),
		fluidui.NewIcon(lucide.Star, fluidui.IconOptions{}).WithWidth(fluidui.Px(48)).WithHeight(fluidui.Px(48)))
}
```

## API

### NewIcon

```go
func NewIcon(glyph lucide.Icon, options IconOptions) Element
```

NewIcon zeigt ein einzelnes Lucide-Symbol für sich an. Seine natürliche Größe beträgt 24×24. Um ein Symbol in einer Schaltfläche, einem Umschalter oder einer ähnlichen Komponente zu platzieren, weise der Komponente stattdessen IconSlots zu. Element.Icon(name) akzeptiert einen Namen als Zeichenfolge und eignet sich für Namen, die erst zur Laufzeit bekannt sind.

### IconOptions

```go
type IconOptions struct {
	// Nil inherits Theme.Foreground. A ThemeColor is read from the theme as the icon
	// draws, so it follows a theme change. Explicit transparent colours draw nothing.
	Color color.Color
	// Zero selects Lucide's default 2; negative or nonfinite widths draw nothing.
	StrokeWidth float64
	// Keep stroke width in logical pixels as the icon is resized. Device scale
	// still applies, just as CSS pixels become physical pixels on Retina screens.
	AbsoluteStrokeWidth bool
}
```

IconOptions verwendet die SVG-Standardwerte von Lucide: abgerundete Linienenden und -verbindungen, keine Füllung außer den bereits in Lucide gefüllten Details sowie eine Strichstärke von 2 viewBox-Einheiten.

Um diese API im Terminal anzuzeigen, führe `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewIcon` mit einem beliebigen der oben genannten Namen aus.
