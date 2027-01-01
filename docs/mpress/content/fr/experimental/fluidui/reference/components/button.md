---
title: "Bouton"
description: "Un bouton exécute une action lorsqu’il est activé avec le pointeur, la touche Entrée ou la barre d’espace. Il existe en six variantes, peut comporter des icônes ou se limiter à une seule icône."
slug: "experimental/fluidui/reference/components/button"
sourcePath: "experimental/fluidui/reference/components/button.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/button-dark.webp?theme=dark" alt="Sept boutons : Par défaut, Secondaire, Contour, Fantôme, Destructif, un Lien affiché sous forme de texte coloré et un bouton Désactivé estompé, suivis d’une rangée de boutons avec des icônes et d’une ligne indiquant combien de fois l’un d’eux a été activé" width="772" height="270">
<img src="/assets/fluidui/reference/button-light.webp?theme=light" alt="Sept boutons : Par défaut, Secondaire, Contour, Fantôme, Destructif, un Lien affiché sous forme de texte coloré et un bouton Désactivé estompé, suivis d’une rangée de boutons avec des icônes et d’une ligne indiquant combien de fois l’un d’eux a été activé" width="772" height="270">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func buttonExample() fluidui.Element {
	presses := 0
	status := fluidui.NewText("Press any button", fluidui.TextProps{})
	press := func() {
		presses++
		status.Widget.Text = fmt.Sprintf("Pressed %d times", presses)
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("Default", fluidui.ButtonProps{OnClick: press}),
			fluidui.NewButton("Secondary", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: press}),
			fluidui.NewButton("Outline", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: press}),
			fluidui.NewButton("Ghost", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: press}),
			fluidui.NewButton("Destructive", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: press}),
			fluidui.NewButton("Link", fluidui.ButtonProps{Variant: fluidui.Link, OnClick: press}),
			fluidui.NewButton("Disabled", fluidui.ButtonProps{Disabled: true})),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("Download", fluidui.ButtonProps{Icons: fluidui.IconSlots{Leading: lucide.Download}, OnClick: press}),
			fluidui.NewButton("Next", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Trailing: lucide.ChevronRight}, OnClick: press}),
			// An icon-only button keeps its text as its tooltip and accessible name.
			fluidui.NewButton("Add", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, IconOnly: true, OnClick: press})),
		status)
}
```

## API

### NewButton

```go
func NewButton(text string, props ButtonProps) Element
```

NewButton est un bouton portant le libellé text qui exécute props.OnClick lorsqu’il est activé avec le pointeur, la touche Entrée ou la barre d’espace. Avec IconOnly, text sert d’infobulle et de nom annoncé par un lecteur d’écran.

### ButtonProps

```go
type ButtonProps struct {
	Variant  Variant
	Disabled bool
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square button. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly             bool
	Trigger, CloseTarget string
	OnClick              func()
}
```

ButtonProps configure une action. Trigger ouvre une superposition ou bascule l’état d’un élément repliable ; CloseTarget ferme une superposition. OnClick s’exécute après l’activation.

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

### IconSlots

```go
type IconSlots struct {
	Leading, Trailing lucide.Icon
	Options           IconOptions
	// contains filtered or unexported fields
}
```

IconSlots compose des icônes Lucide avant et après le texte d’un composant. C’est la méthode recommandée pour ajouter une icône à un composant : les icônes sont des valeurs lucide.Icon typées, vérifiées lors de la compilation du code. Element.Icon(name) produit le même résultat à partir d’un nom sous forme de chaîne, tandis que NewIcon crée une icône autonome. Le composant gère la taille, l’espacement, les couleurs d’état et l’opacité à l’état désactivé. Pour un contrôle qui affiche uniquement son icône, définissez IconOnly dans ButtonProps ou ToggleProps. Options remplace la couleur ou le trait des icônes, sans modifier l’apparence du libellé. Les icônes typées nécessitent le GPU IconBackend, tout comme Renderer.DrawIcon.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewButton` avec l’un des noms ci-dessus.
