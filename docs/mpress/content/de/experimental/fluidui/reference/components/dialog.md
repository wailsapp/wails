---
title: "Dialog"
description: "Ein Dialog ist ein Fenster über der Anwendung, auf dem der Fokus bleibt, bis es geschlossen wird. Eine Schaltfläche öffnet ihn, indem sie ihn als Trigger angibt. Escape, die Schließen-Schaltfläche oder eine Schaltfläche, die ihn als CloseTarget angibt, schließt ihn. Auch ein Klick außerhalb des Dialogs schließt ihn, sofern StayOpen nicht gesetzt ist."
slug: "experimental/fluidui/reference/components/dialog"
sourcePath: "experimental/fluidui/reference/components/dialog.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/dialog-dark.webp?theme=dark" alt="Ein geöffneter Dialog mit dem Titel „Profil bearbeiten“, einer Beschreibung, einem Texteingabefeld und einer Fertig-Schaltfläche über einem abgedunkelten Fenster mit der Schaltfläche „Dialog öffnen“, die ihn geöffnet hat" width="840" height="319">
<img src="/assets/fluidui/reference/dialog-light.webp?theme=light" alt="Ein geöffneter Dialog mit dem Titel „Profil bearbeiten“, einer Beschreibung, einem Texteingabefeld und einer Fertig-Schaltfläche über einem abgedunkelten Fenster mit der Schaltfläche „Dialog öffnen“, die ihn geöffnet hat" width="840" height="319">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das überall verwendet werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func dialogExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Open dialog", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dialog"}).ID("open"),
		fluidui.NewDialog(fluidui.DialogProps{
			Title:       "Edit profile",
			Description: "Make changes to your profile, then choose Done.",
			Options:     fluidui.DialogOptions{ContentID: "dialog-body"},
		},
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(280)},
				fluidui.NewInput(fluidui.InputProps{Placeholder: "Your name"}).ID("name"),
				fluidui.NewButton("Done", fluidui.ButtonProps{CloseTarget: "dialog"})).ID("dialog-body")).ID("dialog"))
}
```

## API

### NewDialog

```go
func NewDialog(props DialogProps, children ...Element) Element
```

NewDialog wird im Viewport zentriert. Seine regulären Kindelemente bilden einen vertikalen Inhaltsstapel mit einem Abstand von 16px. ContentID wählt einen benutzerdefinierten Inhaltscontainer aus. FooterID hält einen benannten Footer außerhalb dieses Stapels; ist keiner angegeben, dient ein letztes Kindelement, das aus einer Reihe von Schaltflächen besteht, als Footer. ManualPosition verwendet die bereitgestellten Kindelemente und Bounds unverändert.

Der Dialog ist so hoch wie sein Titel, Inhalt und Footer, höchstens jedoch so hoch wie das Fenster abzüglich eines Rands von 16px. Wird diese Höhe überschritten, scrollt der Inhalt in einem Scrollbereich mit der ID ID::scroll, die zu Options.ContentID wird, während Titel und Footer an ihrer Position bleiben. Eine für den Dialog festgelegte Height bestimmt stattdessen seine Höhe.

### DialogProps

```go
type DialogProps struct {
	Title, Description string
	Options            DialogOptions
	Open, HideClose    bool
	OnOpenChange       func(bool)
}
```

### DialogOptions

```go
type DialogOptions struct {
	ContentID      string
	FooterID       string
	ManualPosition bool
	// StayOpen ignores presses outside the dialog. Escape still closes it.
	StayOpen bool
}
```

DialogOptions verwendet die zentrierte, Viewport-relative Positionierung von shadcn. Die Standardbreite ist ab dem Breakpoint von 640px auf 512px begrenzt und lässt darunter seitliche Ränder von 16px. Height umfasst den Header, die Kindelemente und das optionale FooterID-Flex-Kindelement. ContentID benennt optional ein direktes Flex- oder Scrollbereich-Kindelement. Dieses füllt den Raum zwischen Header und Footer mit einem seitlichen Innenabstand von 24px und Abständen von 16px. Ein Scrollbereich ohne eigene Height nimmt die Höhe seines Inhalts an. Der Dialog wächst mit ihm bis zur Höhe des Fensters abzüglich Rändern von 16px. Wird diese Höhe überschritten, scrollt der Scrollbereich, während Header und Footer an ihrer Position bleiben. Eine für den Dialog festgelegte Height, MinHeight, MaxHeight oder Höhe in Bounds bestimmt stattdessen seine Höhe. Ändert sich bei geöffnetem Dialog die Höhe seines Inhalts, geht der Dialog mit einer Übergangsanimation um seinen Mittelpunkt in seine neue Größe über. Die Koordinaten der Kindelemente beginnen innerhalb des Rahmens, wie bei Sheets und Warndialogen. ManualPosition behält die bereitgestellten Bounds und die relativ zum Vorgängerelement angegebenen Koordinaten bei.

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay zeigt einen Dialog oder ein Popover an, löst OpenChange aus und fokussiert dessen erstes aktiviertes Kindelement. Beim Schließen wird der vorherige Fokus wiederhergestellt. Dialoge halten den Tastaturfokus innerhalb des Dialogs.

Um diese API in einem Terminal zu lesen, führe `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDialog` mit einem beliebigen der oben genannten Namen aus.
