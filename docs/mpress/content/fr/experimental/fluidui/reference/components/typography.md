---
title: "Typographie"
description: "La typographie désigne du texte doté d’un rôle : titre, paragraphe d’introduction, corps de texte, citation ou note en retrait. Chaque rôle reçoit de l’habillage sa taille, sa graisse et sa couleur, ce qui permet à la page de conserver un rythme uniforme sans choisir les tailles manuellement."
slug: "experimental/fluidui/reference/components/typography"
sourcePath: "experimental/fluidui/reference/components/typography.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/typography-dark.webp?theme=dark" alt="Un grand titre, un titre de section plus petit, un paragraphe d’introduction, du corps de texte, une citation en retrait et une note en retrait, du plus grand au plus petit" width="814" height="430">
<img src="/assets/fluidui/reference/typography-light.webp?theme=light" alt="Un grand titre, un titre de section plus petit, un paragraphe d’introduction, du corps de texte, une citation en retrait et une note en retrait, du plus grand au plus petit" width="814" height="430">
</figure>

## Exemple

Voici le code qui a produit l’illustration ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func typographyExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewTypography("Project FluidUI", fluidui.TypographyProps{Style: fluidui.Heading1}),
		fluidui.NewTypography("Getting started", fluidui.TypographyProps{Style: fluidui.Heading3}),
		fluidui.NewTypography("Build a desktop app with one codebase and a native look.", fluidui.TypographyProps{Style: fluidui.Lead}),
		fluidui.NewTypography("Typography picks the size, weight and colour for a role, so a page keeps one rhythm.", fluidui.TypographyProps{}),
		fluidui.NewTypography("Simplicity is the ultimate sophistication.", fluidui.TypographyProps{Style: fluidui.Blockquote}),
		fluidui.NewTypography("Last edited two days ago", fluidui.TypographyProps{Style: fluidui.MutedText}))
}
```

## API

### NewTypography

```go
func NewTypography(text string, props TypographyProps) Element
```

NewTypography crée du texte en prose avec retour à la ligne sous forme de feuille de mise en page conservée. BindText affiche une Ref et Tone en modifie la couleur. Utilisez un Input ou un Textarea lorsque les utilisateurs doivent pouvoir modifier et sélectionner le texte.

### TypographyProps

```go
type TypographyProps struct{ Style TypographyStyle }
```

TypographyProps sélectionne le traitement sémantique du texte. Le texte revient à la ligne selon la largeur allouée et sa hauteur mesurée contribue à la mise en page flex.

### TypographyStyle

```go
type TypographyStyle string
```

```go
const (
	Paragraph  TypographyStyle = ""
	Heading1   TypographyStyle = "h1"
	Heading2   TypographyStyle = "h2"
	Heading3   TypographyStyle = "h3"
	Heading4   TypographyStyle = "h4"
	Lead       TypographyStyle = "lead"
	SmallText  TypographyStyle = "small"
	MutedText  TypographyStyle = "muted"
	Blockquote TypographyStyle = "blockquote"
	InlineCode TypographyStyle = "code"
	CodeBlock  TypographyStyle = "pre"
)
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTypography` avec l’un des noms ci-dessus.
