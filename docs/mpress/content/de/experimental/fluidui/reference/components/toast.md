---
title: "Toast"
description: "Ein Toast ist eine kurze Meldung, die in einer Ecke des Fensters angezeigt wird und anschließend von selbst verschwindet. Fügen Sie dem Fenster einen NewToaster hinzu und fügen Sie diesem anschließend aus Ihrem Code Toasts hinzu, optional mit einer Aktion wie „Rückgängig“."
slug: "experimental/fluidui/reference/components/toast"
sourcePath: "experimental/fluidui/reference/components/toast.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toast-dark.webp?theme=dark" alt="Ein Fenster mit den Schaltflächen „Speichern“ und „Fehlschlagen“ sowie zwei Toast-Karten in der rechten unteren Ecke: „Änderungen gespeichert“ mit den Schaltflächen „Rückgängig“ und „Schließen“ sowie eine rote Karte „Speichern nicht möglich“" width="554" height="383">
<img src="/assets/fluidui/reference/toast-light.webp?theme=light" alt="Ein Fenster mit den Schaltflächen „Speichern“ und „Fehlschlagen“ sowie zwei Toast-Karten in der rechten unteren Ecke: „Änderungen gespeichert“ mit den Schaltflächen „Rückgängig“ und „Schließen“ sowie eine rote Karte „Speichern nicht möglich“" width="554" height="383">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo der Baum eines Fensters eines erwartet.

```go
func toastExample() fluidui.Element {
	var toaster *fluidui.Toaster
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
		fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
			_, _ = toaster.Add(fluidui.ToastOptions{Title: "Changes saved", Description: "Your profile was updated.",
				ActionLabel: "Undo", OnAction: func() {}})
		}}).ID("saved"),
		fluidui.NewButton("Fail", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: func() {
			_, _ = toaster.Add(fluidui.ToastOptions{Title: "Could not save", Description: "The server did not answer.", Variant: fluidui.Destructive})
		}}).ID("failed"),
		// Put the toaster last in the window's root, so toasts draw above everything else.
		fluidui.NewToaster(fluidui.ToasterOptions{Position: fluidui.ToastBottomRight}).ID("toaster").Into(&toaster))
}
```

## API

### NewToaster

```go
func NewToaster(options ToasterOptions) Element
```

NewToaster zeigt Benachrichtigungen in einer Ecke des Fensters an. Fügen Sie es als letztes Element direkt in die Wurzel ein, damit Toasts über ihren Geschwisterelementen gezeichnet werden; dort nimmt es keinen Platz ein. Options.ID wird durch id ersetzt. Greifen Sie mit Into auf den zugehörigen \*Toaster zu und rufen Sie anschließend Add auf.

### ToasterOptions

```go
type ToasterOptions struct {
	ID         string
	Position   ToastPosition
	MaxVisible int
}
```

### Toaster

```go
type Toaster struct {
	// contains filtered or unexported fields
}
```

#### Methoden

```go
func (t *Toaster) Add(options ToastOptions) (string, error)
```

Add reiht eine tatsächliche Benachrichtigung in die Warteschlange ein und gibt deren stabile ID zurück. Zeitüberschreitungen werden pausiert, solange sich der Mauszeiger über der Benachrichtigung befindet oder sie den Tastaturfokus hat. Einträge in der Warteschlange altern nur, während sie sichtbar sind.

```go
func (t *Toaster) Dismiss(id string) error
```

```go
func (t *Toaster) KeepFootClear(height float64)
```

KeepFootClear hält Toasts in einer unteren Ecke um diesen Abstand oberhalb des Fensterfußes, wenn die Anwendung dort eine Leiste platziert hat. Null gibt den Fensterfuß wieder frei.

```go
func (t *Toaster) Root() *Widget
```

```go
func (t *Toaster) State() []ToastState
```


### ToastOptions

```go
type ToastOptions struct {
	ID, Title, Description string
	Variant                Variant
	Duration               time.Duration
	Persistent             bool
	ActionLabel            string
	OnAction               func()
	OnDismiss              func()
}
```

### ToastPosition

```go
type ToastPosition string
```

```go
const (
	ToastBottomRight ToastPosition = ""
	ToastBottomLeft  ToastPosition = "bottom-left"
	ToastTopRight    ToastPosition = "top-right"
	ToastTopLeft     ToastPosition = "top-left"
)
```

### UI.AddToaster

```go
func (ui *UI) AddToaster(options ToasterOptions) (*Toaster, error)
```

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToaster` mit einem beliebigen der oben genannten Namen aus.
