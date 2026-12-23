---
title: "Bouton bascule"
description: "Un bouton bascule reste enfoncé jusqu’à ce que vous appuyiez de nouveau dessus. Il convient à un choix activé ou désactivé, tel que le texte en gras, et signale chaque changement."
slug: "experimental/fluidui/reference/components/toggle"
sourcePath: "experimental/fluidui/reference/components/toggle.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toggle-dark.webp?theme=dark" alt="Trois boutons bascule à contour alignés, Gras, Italique (enfoncé) et Souligné représenté uniquement par une icône, au-dessus d’une ligne indiquant que le gras est désactivé" width="368" height="137">
<img src="/assets/fluidui/reference/toggle-light.webp?theme=light" alt="Trois boutons bascule à contour alignés, Gras, Italique (enfoncé) et Souligné représenté uniquement par une icône, au-dessus d’une ligne indiquant que le gras est désactivé" width="368" height="137">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type de valeur.

```go
func toggleExample() fluidui.Element {
	status := fluidui.NewText("Bold is off", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
			fluidui.NewToggle("Bold", fluidui.ToggleProps{
				Variant: fluidui.Outline,
				Icons:   fluidui.IconSlots{Leading: lucide.Bold},
				OnChange: func(on bool) {
					if on {
						status.Widget.Text = "Bold is on"
					} else {
						status.Widget.Text = "Bold is off"
					}
				},
			}),
			fluidui.NewToggle("Italic", fluidui.ToggleProps{Variant: fluidui.Outline, Pressed: true, Icons: fluidui.IconSlots{Leading: lucide.Italic}}),
			fluidui.NewToggle("Underline", fluidui.ToggleProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Underline}, IconOnly: true})),
		status)
}
```

## API

### NewToggle

```go
func NewToggle(text string, props ToggleProps) Element
```

### ToggleProps

```go
type ToggleProps struct {
	Pressed, Disabled bool
	Variant           Variant
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square toggle. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly bool
	OnChange func(bool)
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

### IconSlots

```go
type IconSlots struct {
	Leading, Trailing lucide.Icon
	Options           IconOptions
	// contains filtered or unexported fields
}
```

IconSlots place des icônes Lucide avant et après le texte d’un composant. Il s’agit de la méthode recommandée pour ajouter une icône à un composant : les icônes sont des valeurs lucide.Icon typées, vérifiées lors de la compilation du code. Element.Icon(name) produit le même résultat à partir d’un nom sous forme de chaîne, tandis que NewIcon crée une icône autonome. Le composant gère la taille, l’espacement, les couleurs d’état et l’opacité à l’état désactivé. Pour un contrôle qui affiche uniquement son icône, définissez IconOnly dans ButtonProps ou ToggleProps. Options remplace la couleur ou l’épaisseur du trait des icônes, mais pas l’apparence du libellé. Les icônes typées nécessitent le GPU IconBackend, tout comme Renderer.DrawIcon.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToggle` avec l’un des noms ci-dessus.
