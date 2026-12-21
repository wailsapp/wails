---
title: "Scrollbereich"
description: "Ein Scrollbereich stellt für Inhalte, die größer als ihr umgebendes Feld sind, einen scrollbaren Ansichtsbereich mit Scrollleisten sowie Scrollen per Mausrad, Touch-Geste und Tastatur bereit. Er meldet seine Scrollposition und kann angewiesen werden, zu einer bestimmten Position zu scrollen."
slug: "experimental/fluidui/reference/components/scroll-area"
sourcePath: "experimental/fluidui/reference/components/scroll-area.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/scroll-area-dark.webp?theme=dark" alt="Ein umrandetes Feld mit einer Liste von Versionen ab 2.30.0 abwärts, die am unteren Rand des Felds abgeschnitten wird und eine Scrollleiste aufweist; darunter eine Zeile mit der Aufforderung, durch die Liste zu scrollen" width="828" height="345">
<img src="/assets/fluidui/reference/scroll-area-light.webp?theme=light" alt="Ein umrandetes Feld mit einer Liste von Versionen ab 2.30.0 abwärts, die am unteren Rand des Felds abgeschnitten wird und eine Scrollleiste aufweist; darunter eine Zeile mit der Aufforderung, durch die Liste zu scrollen" width="828" height="345">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func scrollAreaExample() fluidui.Element {
	status := fluidui.NewText("Scroll the list", fluidui.TextProps{})
	list := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 4, Padding: fluidui.AllEdges(8)})
	for i := range 30 {
		list = list.WithChildren(fluidui.NewText(fmt.Sprintf("Version 2.%d.0", 30-i), fluidui.TextProps{}).ID(fmt.Sprintf("version-%d", i)))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewScrollArea(fluidui.ScrollAreaProps{
			Variant:  fluidui.Outline,
			OnScroll: func(offset fluidui.ScrollOffset) { status.Widget.Text = fmt.Sprintf("Scrolled %.0f px", offset.Y) },
		}, list).ID("changelog").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(180)}),
		status)
}
```

## API

### NewScrollArea

```go
func NewScrollArea(props ScrollAreaProps, children ...Element) Element
```

NewScrollArea beginnt mit einem Ansichtsbereich von 300x200; legen Sie seine Größe mit WithBounds/WithFlex fest. Die Inhaltsabmessungen können weggelassen werden, wenn beibehaltene untergeordnete Elemente sie definieren.

### ScrollAreaProps

```go
type ScrollAreaProps struct {
	ContentWidth, ContentHeight float64
	Offset                      ScrollOffset
	Variant                     Variant
	OnScroll                    func(ScrollOffset)
}
```

### ScrollOffset

```go
type ScrollOffset struct{ X, Y float64 }
```

ScrollOffset wird in logischen Inhaltspixeln angegeben.

### ScrollAreaOptions

```go
type ScrollAreaOptions struct {
	// AnchorOnResize keeps the first visible descendant at its vertical position
	// when the application viewport changes size. It uses layout coordinates;
	// transforms do not change the scroll extent. Default preserves raw offsets.
	AnchorOnResize bool
	// FadeWidth fades overflowing content at viewport edges; zero disables it.
	FadeWidth                                float64
	Behavior                                 ScrollBehavior
	HorizontalElasticity, VerticalElasticity ScrollElasticity
	PullToRefresh                            bool
	// FreeAxes lets one gesture move both axes at once, as a drawing canvas wants. By
	// default a gesture over an area that overflows both ways keeps to one axis.
	FreeAxes bool
	// RequireChildScrollFocus leaves wheel input with this area until a nested
	// scroller or control contains keyboard focus. Open popup menus are exempt.
	// This is useful for galleries containing independently scrollable examples.
	RequireChildScrollFocus bool
	// Zero selects 64 and 48 logical pixels respectively. Threshold measures
	// visible resisted displacement, not raw device movement.
	RefreshThreshold, RefreshHold float64
	// Scrollbars overrides UI.Scrollbars for this area.
	Scrollbars *ScrollbarStyle
}
```

ScrollAreaOptions konfiguriert ScrollAreaKind. Nil wählt eine gleichmäßige Bewegung und automatische Elastizität. Instant deaktiviert für reduzierte Bewegung außerdem Feder- und Easing-Animationen; direktes Ziehen und explizites Halten zum Aktualisieren bleiben verfügbar.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewScrollArea` mit einem beliebigen der oben genannten Namen aus.
