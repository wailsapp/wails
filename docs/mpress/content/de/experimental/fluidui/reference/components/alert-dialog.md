---
title: "Warndialog"
description: "Ein Warndialog fordert den Benutzer auf, eine nicht rückgängig zu machende Aktion zu bestätigen. Er ist modal, ignoriert Klicks außerhalb des Dialogs und setzt den Fokus auf seine Abbrechen-Schaltfläche, wenn CancelID diese bezeichnet, sodass die Eingabetaste die Aktion niemals versehentlich bestätigt."
slug: "experimental/fluidui/reference/components/alert-dialog"
sourcePath: "experimental/fluidui/reference/components/alert-dialog.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/alert-dialog-dark.webp?theme=dark" alt="Ein geöffneter Warndialog mit der Frage „Dieses Projekt löschen?“, einem Hinweis, dass dies nicht rückgängig gemacht werden kann, sowie den Schaltflächen „Abbrechen“ und „Löschen“ über einem abgedunkelten Fenster mit der Schaltfläche „Projekt löschen“" width="840" height="324">
<img src="/assets/fluidui/reference/alert-dialog-light.webp?theme=light" alt="Ein geöffneter Warndialog mit der Frage „Dieses Projekt löschen?“, einem Hinweis, dass dies nicht rückgängig gemacht werden kann, sowie den Schaltflächen „Abbrechen“ und „Löschen“ über einem abgedunkelten Fenster mit der Schaltfläche „Projekt löschen“" width="840" height="324">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das überall verwendet werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func alertDialogExample() fluidui.Element {
	status := fluidui.NewText("Project kept", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Delete project", fluidui.ButtonProps{Variant: fluidui.Destructive, Trigger: "confirm"}),
		status,
		// Cancel gets the focus first, so Enter never confirms by accident.
		fluidui.NewAlertDialog(fluidui.AlertDialogProps{
			Title:       "Delete this project?",
			Description: "This removes all 14 files and cannot be undone.",
			Options:     fluidui.AlertDialogOptions{CancelID: "cancel", FooterID: "confirm-footer"},
		},
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("Cancel", fluidui.ButtonProps{Variant: fluidui.Outline, CloseTarget: "confirm"}).ID("cancel"),
				fluidui.NewButton("Delete", fluidui.ButtonProps{Variant: fluidui.Destructive, CloseTarget: "confirm",
					OnClick: func() { status.Widget.Text = "Project deleted" }})).ID("confirm-footer")).ID("confirm"))
}
```

## API

### NewAlertDialog

```go
func NewAlertDialog(props AlertDialogProps, children ...Element) Element
```

NewAlertDialog ist eine Bestätigungsabfrage mit einem Titel, einer Beschreibung und Schaltflächen. Ohne FooterID dient eine einzelne Zeile als Fußbereich, ebenso eine letzte Zeile mit Schaltflächen. Schaltflächen ohne Zeile erhalten eine eigene. Siehe AlertDialog.

### AlertDialogProps

```go
type AlertDialogProps struct {
	Title, Description string
	Options            AlertDialogOptions
	Open               bool
	OnOpenChange       func(bool)
}
```

### AlertDialogOptions

```go
type AlertDialogOptions struct {
	Small    bool
	CancelID string
	FooterID string
}
```

AlertDialogOptions konfiguriert einen modalen Bestätigungsdialog. CancelID bezeichnet unabhängig von der Einfügereihenfolge das aktivierte untergeordnete Element, das anfänglich den Fokus erhält. Ist kein Abbruch-Steuerelement verfügbar, erhält der modale Dialog selbst den Fokus. Schaltflächen können zum Schließen CloseTarget verwenden. Zeigereingaben außerhalb des Dialogs schließen ihn nie. FooterID bezeichnet optional ein direktes untergeordnetes Element vom Typ FlexKind; dessen responsives Layout entspricht AlertDialogFooter. Small verwendet die kompakte, zentrierte 320-px-Variante von shadcn.

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay zeigt einen Dialog oder ein Popover an, löst OpenChange aus und fokussiert das erste aktivierte untergeordnete Element. Beim Schließen wird der vorherige Fokus wiederhergestellt. Dialoge halten den Tastaturfokus innerhalb des Dialogs.

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay schließt ein Overlay und alle darin verschachtelten Overlays und Auswahlfelder, ohne ein darunterliegendes Steuerelement zu aktivieren.

Um diese API in einem Terminal zu lesen, führe `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAlertDialog` mit einem beliebigen der obigen Namen aus.
