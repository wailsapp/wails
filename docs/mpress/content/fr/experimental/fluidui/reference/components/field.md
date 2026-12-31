---
title: "Champ"
description: "Un champ regroupe un contrôle avec son libellé, sa description et son message de validation, et indique explicitement qu’un contrôle est obligatoire."
slug: "experimental/fluidui/reference/components/field"
sourcePath: "experimental/fluidui/reference/components/field.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/field-dark.webp?theme=dark" alt="Trois champs : E-mail avec un astérisque indiquant qu’il est obligatoire, un champ de saisie et une description en dessous ; Nom d’utilisateur avec un champ de saisie encadré en rouge et un message rouge en dessous ; et Notifications avec un interrupteur à côté de son libellé" width="532" height="411">
<img src="/assets/fluidui/reference/field-light.webp?theme=light" alt="Trois champs : E-mail avec un astérisque indiquant qu’il est obligatoire, un champ de saisie et une description en dessous ; Nom d’utilisateur avec un champ de saisie encadré en rouge et un message rouge en dessous ; et Notifications avec un interrupteur à côté de son libellé" width="532" height="411">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func fieldExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(340)},
		fluidui.NewField(fluidui.FieldProps{
			Label:       "Email",
			Description: "We never share it.",
			Required:    true,
		}, fluidui.NewInput(fluidui.InputProps{Placeholder: "name@example.com"}).ID("email")),
		// Error shows the message and marks the control invalid.
		fluidui.NewField(fluidui.FieldProps{Label: "Username", Error: "Use at least three characters."},
			fluidui.NewInput(fluidui.InputProps{Value: "ab"})),
		fluidui.NewField(fluidui.FieldProps{Label: "Notifications", Horizontal: true},
			fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("notify")))
}
```

## API

### NewField

```go
func NewField(props FieldProps, control Element) Element
```

NewField associe un libellé à un contrôle et place sa description et son message de validation en dessous, en les reliant pour les technologies d’assistance. Appuyer sur le libellé place le focus sur le contrôle. Une valeur Error non vide marque le contrôle comme non valide et affiche le message ; Required ajoute un astérisque au libellé et réserve l’espace nécessaire au message, afin que la mise en page ne se décale pas lorsqu’il apparaît. Horizontal place le libellé à côté du contrôle.

### FieldProps

```go
type FieldProps struct {
	Label, Description, Error string
	Required, Horizontal      bool
}
```

FieldProps relie à un contrôle un libellé visible, une description et un message de validation. Le caractère obligatoire est indiqué explicitement, et pas uniquement par la couleur.

### NewFieldError

```go
func NewFieldError(message string) Element
```

NewFieldError crée un message de validation dans la couleur destructive du thème et le masque tant qu’il est vide.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewField` avec l’un des noms ci-dessus.
