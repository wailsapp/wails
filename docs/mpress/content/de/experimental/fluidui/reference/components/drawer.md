---
title: "Schublade"
description: "Eine Schublade ist ein Panel, das vom unteren Rand nach oben gleitet und bei festgelegten Größen einrastet. Benutzer ziehen am Griff oder verwenden darauf die Pfeiltasten, um es höher oder niedriger zu machen."
slug: "experimental/fluidui/reference/components/drawer"
sourcePath: "experimental/fluidui/reference/components/drawer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/drawer-dark.webp?theme=dark" alt="Eine geöffnete Schublade am unteren Fensterrand mit Ziehgriff, dem Titel „Tägliches Bewegungsziel“, einer Beschreibung, einem Schieberegler und einer Schaltfläche „Fertig“ über einem abgedunkelten Fenster sowie einem kleinen Tooltip über dem Griff" width="840" height="380">
<img src="/assets/fluidui/reference/drawer-light.webp?theme=light" alt="Eine geöffnete Schublade am unteren Fensterrand mit Ziehgriff, dem Titel „Tägliches Bewegungsziel“, einer Beschreibung, einem Schieberegler und einer Schaltfläche „Fertig“ über einem abgedunkelten Fenster sowie einem kleinen Tooltip über dem Griff" width="840" height="380">
</figure>

## Beispiel

Mit diesem Code wurde die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das überall verwendet werden kann, wo die Baumstruktur eines Fensters ein solches Element akzeptiert.

```go
func drawerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Set daily goal", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "goal"}).ID("open"),
		// A drawer rises from the bottom and snaps to the sizes in SnapPoints; drag its handle or use the arrow keys.
		fluidui.NewDrawer(fluidui.DrawerOptions{
			Title:       "Daily move goal",
			Description: "Set how many calories you want to burn each day.",
			SnapPoints:  []float64{.6, .9},
			Content: []fluidui.Element{
				fluidui.NewSlider(fluidui.SliderProps{Value: 350, Min: 100, Max: 800}),
			},
			Footer: []fluidui.Element{fluidui.NewButton("Done", fluidui.ButtonProps{CloseTarget: "goal"})},
		}).ID("goal"))
}
```

## API

### NewDrawer

```go
func NewDrawer(options DrawerOptions) Element
```

NewDrawer ist ein Panel, das bei festgelegten Größen einrastet und sich an seinem Griff ziehen lässt. Options.ID wird durch id ersetzt. Verwenden Sie Into, um auf den zugehörigen \*Drawer zuzugreifen.

### DrawerOptions

```go
type DrawerOptions struct {
	ID, Parent, Title, Description string
	Side                           SheetSide
	SnapPoints                     []float64
	InitialSnap                    int
	Open                           bool
	Content, Footer                []Element
	AnimationDuration              time.Duration
	OnEvent                        func(Event)
	OnOpenChange                   func(bool)
	OnSnapChange                   func(DrawerSnap)
}
```

DrawerOptions setzt ein modales Sheet aus einem per Tastatur bedienbaren Ziehgriff, unabhängig scrollendem Content und einem fixierten Footer zusammen. Side ist standardmäßig bottom. SnapPoints sind aufsteigende Bruchteile der relevanten Achse des Viewports im Intervall (0,1]; werden sie weggelassen, gelten standardmäßig 50 % und 85 %. InitialSnap ist ein nullbasierter Index. AnimationDuration ermöglicht optional einen weich animierten Übergang zwischen Einrastpunkten unter Verwendung der Uhr von UI.Update; der Wert null wendet Änderungen sofort an. Öffnen und Schließen verwenden den bestehenden modalen Lebenszyklus.

### Drawer

```go
type Drawer struct {
	HandleID, ContentID, BodyID, FooterID string
	// contains filtered or unexported fields
}
```

Drawer ist ein zustandsbehafteter Sheet-Controller. Root kann als Trigger oder CloseTarget einer gewöhnlichen Schaltfläche dienen. Das Ziehen ist auf HandleID beschränkt, sodass beim Scrollen und Bearbeiten von Inhalten niemals eine Schubladengeste ausgelöst wird.

### UI.AddDrawer

```go
func (ui *UI) AddDrawer(options DrawerOptions) (*Drawer, error)
```

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay zeigt einen Dialog oder ein Popover an, löst OpenChange aus und fokussiert das erste aktivierte untergeordnete Element. Beim Schließen wird der vorherige Fokus wiederhergestellt. Dialoge halten den Tastaturfokus innerhalb des Dialogs.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDrawer` mit einem beliebigen der obigen Namen aus.
