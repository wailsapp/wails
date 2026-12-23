---
title: "Groupe de boutons"
description: "Un groupe de boutons réunit des boutons associés dans un même contrôle segmenté, avec des séparateurs facultatifs et des libellés de texte entre eux."
slug: "experimental/fluidui/reference/components/button-group"
sourcePath: "experimental/fluidui/reference/components/button-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/button-group-dark.webp?theme=dark" alt="Une rangée continue de trois boutons secondaires, Liste, Grille et Tableau, séparés par de fines lignes, un second groupe continu contenant le libellé Zoom et deux boutons composés uniquement d’une icône, ainsi qu’une ligne indiquant Choisissez une disposition" width="322" height="214">
<img src="/assets/fluidui/reference/button-group-light.webp?theme=light" alt="Une rangée continue de trois boutons secondaires, Liste, Grille et Tableau, séparés par de fines lignes, un second groupe continu contenant le libellé Zoom et deux boutons composés uniquement d’une icône, ainsi qu’une ligne indiquant Choisissez une disposition" width="322" height="214">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func buttonGroupExample() fluidui.Element {
	status := fluidui.NewText("Choose a layout", fluidui.TextProps{})
	pick := func(name string) func() { return func() { status.Widget.Text = name + " layout" } }
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		fluidui.NewButtonGroup(fluidui.ButtonGroupOptions{},
			fluidui.NewButton("List", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("List")}),
			fluidui.NewButtonGroupSeparator(fluidui.ButtonGroupSeparatorOptions{}),
			fluidui.NewButton("Grid", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("Grid")}).ID("grid"),
			fluidui.NewButtonGroupSeparator(fluidui.ButtonGroupSeparatorOptions{}),
			fluidui.NewButton("Board", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("Board")})),
		// A group can also hold plain text, and stack its buttons.
		fluidui.NewButtonGroup(fluidui.ButtonGroupOptions{},
			fluidui.NewButtonGroupText("Zoom"),
			fluidui.NewButton("Zoom out", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Minus}, IconOnly: true}),
			fluidui.NewButton("Zoom in", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, IconOnly: true})).ID("zoom"),
		status)
}
```

## API

### NewButtonGroup

```go
func NewButtonGroup(options ButtonGroupOptions, children ...Element) Element
```

NewButtonGroup réunit des boutons associés dans un même contrôle : les enfants partagent leurs bordures et seuls les angles extérieurs du groupe sont arrondis. Chaque bouton reste un point d’arrêt Tab distinct, avec ses propres événements. Les enfants peuvent être des boutons, des boutons à bascule, des libellés NewButtonGroupText et des séparateurs NewButtonGroupSeparator ; un groupe imbriqué conserve ses propres jonctions. Vertical les empile verticalement.

### ButtonGroupOptions

```go
type ButtonGroupOptions struct {
	Vertical bool
}
```

ButtonGroupOptions joint les angles et les bordures des enfants directs. Les groupes imbriqués sont séparés de huit pixels et conservent la jonction de leurs propres enfants. Les boutons restent des points d’arrêt Tab distincts, avec les événements ordinaires de clic et de clavier.

### NewButtonGroupSeparator

```go
func NewButtonGroupSeparator(options ButtonGroupSeparatorOptions) Element
```

NewButtonGroupSeparator est une fine ligne de séparation entre les boutons d’un groupe, destinée aux boutons dont la variante ne possède aucune bordure propre permettant de les séparer.

### ButtonGroupSeparatorOptions

```go
type ButtonGroupSeparatorOptions struct {
	Horizontal bool
}
```

Par défaut, ButtonGroupSeparatorOptions utilise un séparateur vertical, indépendamment de l’orientation de son groupe. Définissez Horizontal pour obtenir un séparateur horizontal dans un groupe vertical.

### NewButtonGroupText

```go
func NewButtonGroupText(text string) Element
```

NewButtonGroupText est un libellé placé dans un groupe de boutons, par exemple une unité ou une légende pour les boutons adjacents.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewButtonGroup` avec l’un des noms ci-dessus.
