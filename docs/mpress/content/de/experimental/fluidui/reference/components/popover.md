---
title: "Popover"
description: "Ein Popover ist ein kleines Panel, das sich neben einer Schaltfläche öffnet und einige interaktive Inhalte enthält, etwa ein kurzes Formular. Es ist nicht modal: Ein Klick an eine andere Stelle oder Escape schließt es."
slug: "experimental/fluidui/reference/components/popover"
sourcePath: "experimental/fluidui/reference/components/popover.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/popover-dark.webp?theme=dark" alt="Ein geöffnetes Popover unter einer Schaltfläche „Abmessungen“ mit der Überschrift „Abmessungen“, einem dezent dargestellten Hinweis und zwei Eingabefeldern für Breite und Höhe" width="473" height="351">
<img src="/assets/fluidui/reference/popover-light.webp?theme=light" alt="Ein geöffnetes Popover unter einer Schaltfläche „Abmessungen“ mit der Überschrift „Abmessungen“, einem dezent dargestellten Hinweis und zwei Eingabefeldern für Breite und Höhe" width="473" height="351">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das überall dort eingefügt werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func popoverExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Dimensions", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dimensions"}).ID("open"),
		// The popover opens beside its anchor; its children stack under the title.
		fluidui.NewPopover(fluidui.PopoverProps{
			Title:       "Dimensions",
			Description: "Set the size of the layer.",
			Options:     fluidui.PopoverOptions{AnchorID: "open", Align: fluidui.PopoverStart},
		},
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Width, 100%"}),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Height, auto"})).ID("dimensions"))
}
```

## API

### NewPopover

```go
func NewPopover(props PopoverProps, children ...Element) Element
```

NewPopover ist ein an Options.AnchorID verankertes Panel, das durch eine Schaltfläche geöffnet wird, deren Trigger es bezeichnet. Wenn Title oder Description angegeben ist, werden die gewöhnlichen untergeordneten Elemente darunter mit einem Abstand von 12px gestapelt. Mit Bounds platzierte untergeordnete Elemente behalten ihre vom Panelrand aus gemessene Position bei.

### PopoverProps

```go
type PopoverProps struct {
	Title, Description string
	Options            PopoverOptions
	Open               bool
	OnOpenChange       func(bool)
}
```

### PopoverOptions

```go
type PopoverOptions struct {
	AnchorID          string
	Side              PopoverSide
	Align             PopoverAlign
	SideOffset        *float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
}
```

PopoverOptions positioniert ein Popup relativ zu einem vorhandenen Anker. Sind alle Optionen null, bleiben manuell festgelegte Bounds erhalten. Side/Align verwenden standardmäßig bottom/center, und bei nil für SideOffset beträgt der Abstand 4 logische Pixel. Ein Zeiger auf null entfernt den Abstand. Start/end richten sich nach der Textrichtung des Ankers. Bounds.W ist standardmäßig 288, und bei automatischer Höhe werden die untergeordneten Elemente mit 17px unterem Innenabstand umschlossen. Flex-Dimensionen können diese Größen überschreiben. Parent ist standardmäßig das übergeordnete Element des Ankers; die Platzierung ist nicht auf Scroll-Clipping-Bereiche übergeordneter Elemente beschränkt.

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay zeigt einen Dialog oder ein Popover an, löst OpenChange aus und fokussiert dessen erstes aktiviertes untergeordnetes Element. Beim Schließen wird der vorherige Fokus wiederhergestellt. Dialoge halten den Tastaturfokus innerhalb des Dialogs.

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay schließt ein Overlay und alle darin verschachtelten Overlays und Auswahlfelder, ohne ein darunterliegendes Steuerelement zu aktivieren.

Um diese API in einem Terminal zu lesen, führe `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPopover` mit einem beliebigen der oben genannten Namen aus.
