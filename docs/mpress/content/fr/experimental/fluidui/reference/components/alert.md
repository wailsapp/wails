---
title: "Alerte"
description: "Une alerte est une bannière affichée dans la page qui transmet une information au lecteur au moyen d’un titre, d’une description et d’une icône. La variante destructive est destinée aux erreurs."
slug: "experimental/fluidui/reference/components/alert"
sourcePath: "experimental/fluidui/reference/components/alert.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/alert-dark.webp?theme=dark" alt="Deux bannières avec bordure : « Modifications enregistrées » avec une description, et « Connexion impossible » dans le style destructif rouge" width="828" height="296">
<img src="/assets/fluidui/reference/alert-light.webp?theme=light" alt="Deux bannières avec bordure : « Modifications enregistrées » avec une description, et « Connexion impossible » dans le style destructif rouge" width="828" height="296">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func alertExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewAlert("Changes saved", fluidui.AlertProps{Description: "Your profile is up to date.", Icon: "info"}),
		fluidui.NewAlert("Could not connect", fluidui.AlertProps{
			Description: "Check your network and try again.", Icon: "info", Variant: fluidui.Destructive}))
}
```

## API

### NewAlert

```go
func NewAlert(title string, props AlertProps) Element
```

### AlertProps

```go
type AlertProps struct {
	Description, Icon string
	Variant           Variant
}
```

### Variant

```go
type Variant string
```

Variant sélectionne l’apparence d’un contrôle. Sa valeur zéro équivaut à Default.

```go
const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAlert` avec l’un des noms ci-dessus.
