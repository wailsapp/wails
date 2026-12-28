---
title: "Benutzerdefiniertes Zeichnen"
description: "Ein benutzerdefiniertes Element zeichnet sich selbst: NewCustom übernimmt eine Funktion, die mit dem Renderer in den vom Layout zugewiesenen Bereich zeichnet. Verwenden Sie es für eine Form, die von keiner Komponente gezeichnet wird. Es besitzt keine eigene Größe; weisen Sie ihm daher eine zu und beziehen Sie die Farben aus dem Theme des Renderers, damit es dem hellen und dunklen Modus folgt. Der Renderer ist öffentlich, kann sich jedoch ändern."
slug: "experimental/fluidui/reference/components/custom"
sourcePath: "experimental/fluidui/reference/components/custom.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/custom-dark.webp?theme=dark" alt="Drei beschriftete Balken: Speicherplatz, 72 % belegt, Arbeitsspeicher, 35 % belegt, und Akku, 90 % verbleibend; jeweils eine abgerundete graue Spur, die entsprechend diesem Anteil mit der Akzentfarbe gefüllt ist" width="459" height="229">
<img src="/assets/fluidui/reference/custom-light.webp?theme=light" alt="Drei beschriftete Balken: Speicherplatz, 72 % belegt, Arbeitsspeicher, 35 % belegt, und Akku, 90 % verbleibend; jeweils eine abgerundete graue Spur, die entsprechend diesem Anteil mit der Akzentfarbe gefüllt ist" width="459" height="229">
</figure>

## Beispiel

Dies ist der Code, mit dem die obige Abbildung gezeichnet wurde. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func customExample() fluidui.Element {
	// meter is a bar filled to share, from 0 to 1, painted by hand.
	meter := func(share float64) fluidui.Element {
		return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
			r.Fill(b, 4, r.Theme.Muted)
			r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W * share, H: b.H}, 4, r.Theme.Primary)
		}).Height(fluidui.Px(8))
	}
	row := func(label string, share float64) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6},
			fluidui.NewText(label, fluidui.TextProps{}), meter(share))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(320)},
		row("Storage, 72% used", .72), row("Memory, 35% used", .35), row("Battery, 90% left", .9))
}
```

## API

### NewCustom

```go
func NewCustom(paint func(*Renderer, Rect)) Element
```

NewCustom bindet einen benutzerdefinierten Zeichen-Callback in das reguläre System für Layout, Beschneidung und Deckkraft ein. Die Methoden des Renderers verwenden das ausgewählte Rendering-Backend.

### Renderer

```go
type Renderer struct {
	Theme Theme
	Font  string
	// contains filtered or unexported fields
}
```

### Rect

```go
type Rect struct{ X, Y, W, H float64 }
```

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCustom` mit einem beliebigen der oben genannten Namen aus.
