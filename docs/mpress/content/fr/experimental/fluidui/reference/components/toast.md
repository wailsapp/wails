---
title: "Toast"
description: "Un toast est un bref message qui s’affiche dans un coin de la fenêtre, puis disparaît automatiquement. Placez un NewToaster dans la fenêtre, puis ajoutez-y des toasts depuis votre code, avec éventuellement une action telle que Undo."
slug: "experimental/fluidui/reference/components/toast"
sourcePath: "experimental/fluidui/reference/components/toast.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toast-dark.webp?theme=dark" alt="Une fenêtre avec les boutons Enregistrer et Échouer et, dans son coin inférieur droit, deux cartes de toast : Modifications enregistrées avec les boutons Annuler et Fermer, et un message rouge Impossible d’enregistrer" width="554" height="383">
<img src="/assets/fluidui/reference/toast-light.webp?theme=light" alt="Une fenêtre avec les boutons Enregistrer et Échouer et, dans son coin inférieur droit, deux cartes de toast : Modifications enregistrées avec les boutons Annuler et Fermer, et un message rouge Impossible d’enregistrer" width="554" height="383">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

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

NewToaster affiche les notifications dans un coin de la fenêtre. Placez-le directement et en dernier dans la racine, afin que les toasts s’affichent au-dessus des éléments voisins : il n’y occupe aucun espace. Options.ID est remplacé par id. Utilisez Into pour accéder à son \*Toaster, puis appelez Add.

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

#### Méthodes

```go
func (t *Toaster) Add(options ToastOptions) (string, error)
```

Add met en file d’attente une véritable notification et renvoie son identifiant stable. Les délais d’expiration sont suspendus lorsque le pointeur survole la notification ou que celle-ci reçoit le focus clavier. Le temps ne s’écoule pour les entrées en file d’attente que lorsqu’elles sont visibles.

```go
func (t *Toaster) Dismiss(id string) error
```

```go
func (t *Toaster) KeepFootClear(height float64)
```

KeepFootClear maintient les toasts situés dans un coin inférieur à cette distance au-dessus du pied de la fenêtre, afin de laisser la place à une barre que l’application y a placée. Une valeur nulle libère de nouveau cet espace.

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

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToaster` avec l’un des noms ci-dessus.
