---
title: "Sheet"
description: "Ein Sheet ist ein Panel, das für eine sekundäre Aufgabe wie Einstellungen von einem Fensterrand hereingleitet, während die Seite dahinter sichtbar bleibt. Es ist modal und wird mit Escape, über seine Schließen-Schaltfläche oder durch einen Klick außerhalb geschlossen."
slug: "experimental/fluidui/reference/components/sheet"
sourcePath: "experimental/fluidui/reference/components/sheet.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/sheet-dark.webp?theme=dark" alt="Ein geöffnetes Sheet am rechten Rand mit dem Titel „Einstellungen“, einer Beschreibung, einem Eingabefeld für den Anzeigenamen, einem aktivierten Schalter für E-Mail-Benachrichtigungen und einer Schaltfläche zum Speichern der Änderungen über einem abgedunkelten Fenster" width="475" height="475">
<img src="/assets/fluidui/reference/sheet-light.webp?theme=light" alt="Ein geöffnetes Sheet am rechten Rand mit dem Titel „Einstellungen“, einer Beschreibung, einem Eingabefeld für den Anzeigenamen, einem aktivierten Schalter für E-Mail-Benachrichtigungen und einer Schaltfläche zum Speichern der Änderungen über einem abgedunkelten Fenster" width="475" height="475">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo die Baumstruktur eines Fensters ein solches Element akzeptiert.

```go
func sheetExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Open settings", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "settings"}).ID("open"),
		// The children stack under the title and scroll if they need to; a last
		// row of buttons stays at the foot.
		fluidui.NewSheet(fluidui.SheetProps{
			Title:       "Settings",
			Description: "Change how the app looks and behaves.",
			Options:     fluidui.SheetOptions{Side: fluidui.SheetRight, Extent: 320},
		},
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Display name"}),
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
				fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("notify"),
				fluidui.NewText("Email notifications", fluidui.TextProps{})),
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("Save changes", fluidui.ButtonProps{CloseTarget: "settings"}).ID("save"))).ID("settings"))
}
```

## API

### NewSheet

```go
func NewSheet(props SheetProps, children ...Element) Element
```

NewSheet ist ein Panel, das von einem Fensterrand hereingleitet. Seine regulären untergeordneten Elemente werden unter Titel und Beschreibung mit einem Abstand von 16 px gestapelt und sind scrollbar, wenn sie höher als der verfügbare Platz sind. Ist das letzte untergeordnete Element eine Schaltflächenzeile, oder wird es durch FooterID benannt, dient es als Fußzeile am unteren Rand. Benennen Sie einen Bildlaufbereich als Options.ContentID, um den Inhalt selbst anzuordnen, oder positionieren Sie untergeordnete Elemente mit Bounds exakt.

### SheetProps

```go
type SheetProps struct {
	Title, Description string
	Options            SheetOptions
	Open, HideClose    bool
	OnOpenChange       func(bool)
}
```

### SheetOptions

```go
type SheetOptions struct {
	Side     SheetSide
	Extent   float64
	FooterID string
	// ContentID names a direct ScrollArea child that the sheet gives the room under
	// its header and above its footer. What it holds is laid out across the sheet,
	// and scrolls when it is taller than that room.
	ContentID string
	// StayOpen ignores presses outside the sheet. Escape still closes it.
	StayOpen bool
}
```

SheetOptions steuert ein am Viewport verankertes modales Panel. Side ist standardmäßig „right“. Extent gibt optional die Breite (links/rechts) oder Höhe (oben/unten) an; bei null wird die responsive Seitenbreite von shadcn beziehungsweise die Inhaltshöhe des horizontalen Sheets verwendet. FooterID benennt optional ein direkt untergeordnetes Element des Typs FlexKind. Die untergeordneten Elemente werden vertikal mit einem Abstand von 8 px angeordnet, und die Fußzeile hält einen Abstand von 16 px zu den Rändern des Sheets. Text und Content liefern Titel und Beschreibung; lassen Sie beide für benutzerdefinierte untergeordnete Kopfzeilenelemente weg. Die Koordinaten regulärer untergeordneter Elemente beginnen innerhalb des einzelnen Rahmens.

### SheetSide

```go
type SheetSide string
```

SheetSide bezeichnet den Viewport-Rand, an dem ein Sheet verankert wird.

```go
const (
	SheetRight  SheetSide = "right"
	SheetLeft   SheetSide = "left"
	SheetTop    SheetSide = "top"
	SheetBottom SheetSide = "bottom"
)
```

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay zeigt einen Dialog oder ein Popover an, löst OpenChange aus und fokussiert dessen erstes aktiviertes untergeordnetes Element. Beim Schließen wird der vorherige Fokus wiederhergestellt. Dialoge halten den Tastaturfokus innerhalb des Dialogs.

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay schließt ein Overlay sowie alle darin verschachtelten Overlays und Auswahlmenüs, ohne ein darunterliegendes Steuerelement zu aktivieren.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSheet` mit einem beliebigen der oben genannten Namen aus.
