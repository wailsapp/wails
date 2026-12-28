---
title: "Boîte de dialogue"
description: "Une boîte de dialogue est une fenêtre qui s’affiche par-dessus l’application et conserve le focus jusqu’à sa fermeture. Un bouton l’ouvre en la désignant comme son Trigger. La touche Échap, le bouton de fermeture ou un bouton qui la désigne comme son CloseTarget la ferme. Une pression à l’extérieur la ferme également, sauf si StayOpen est défini."
slug: "experimental/fluidui/reference/components/dialog"
sourcePath: "experimental/fluidui/reference/components/dialog.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/dialog-dark.webp?theme=dark" alt="Une boîte de dialogue ouverte intitulée Modifier le profil, avec une description, un champ de saisie de texte et un bouton Terminé, par-dessus une fenêtre assombrie contenant le bouton Ouvrir la boîte de dialogue qui l’a ouverte" width="840" height="319">
<img src="/assets/fluidui/reference/dialog-light.webp?theme=light" alt="Une boîte de dialogue ouverte intitulée Modifier le profil, avec une description, un champ de saisie de texte et un bouton Terminé, par-dessus une fenêtre assombrie contenant le bouton Ouvrir la boîte de dialogue qui l’a ouverte" width="840" height="319">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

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

NewDialog centre la boîte de dialogue dans la zone d’affichage. Ses enfants ordinaires forment une pile verticale de contenu avec un espacement de 16 px. ContentID sélectionne un conteneur de contenu personnalisé ; FooterID maintient un pied de page nommé hors de cette pile. En l’absence de FooterID, le dernier enfant constitue le pied de page s’il s’agit d’une ligne de boutons. ManualPosition utilise les enfants et les Bounds fournis tels quels.

La boîte de dialogue est aussi haute que son titre, son contenu et son pied de page, dans la limite de la hauteur de la fenêtre diminuée d’une marge de 16 px. Au-delà, le contenu défile dans une zone de défilement ID::scroll, qui devient Options.ContentID, tandis que le titre et le pied de page restent fixes. Si la boîte de dialogue possède une Height, celle-ci définit sa hauteur à la place.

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

DialogOptions utilise le positionnement centré de shadcn, relatif à la zone d’affichage. La largeur par défaut est plafonnée à 512 px à partir du point de rupture de 640 px et, en dessous, conserve des marges latérales de 16 px. Height englobe l’en-tête, les enfants et l’éventuel enfant flexible FooterID. ContentID peut désigner un enfant direct qui est un conteneur flexible ou une zone de défilement ; il occupe l’espace entre l’en-tête et le pied de page, avec un remplissage latéral de 24 px et des espacements de 16 px. Une zone de défilement sans Height propre adopte la hauteur de son contenu, et la boîte de dialogue grandit avec elle dans la limite de la hauteur de la fenêtre diminuée de marges de 16 px. Au-delà, la zone de défilement défile tandis que l’en-tête et le pied de page restent fixes. La hauteur définie par Height, MinHeight, MaxHeight ou la hauteur de Bounds pour une boîte de dialogue s’applique à la place. Tant qu’elle est ouverte, une modification de la hauteur de son contenu l’anime en douceur vers sa nouvelle taille autour de son centre. Les coordonnées des enfants commencent à l’intérieur de la bordure, comme pour les panneaux et les boîtes de dialogue d’alerte. ManualPosition conserve les Bounds fournis et les coordonnées relatives à l’ancêtre.

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay affiche une boîte de dialogue ou une fenêtre contextuelle, émet OpenChange et place le focus sur son premier enfant activé. La fermeture rétablit le focus précédent. Les boîtes de dialogue confinent le focus clavier.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDialog` avec l’un des noms ci-dessus.
