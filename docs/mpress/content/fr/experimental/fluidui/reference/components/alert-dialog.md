---
title: "Boîte de dialogue d’alerte"
description: "Une boîte de dialogue d’alerte demande à l’utilisateur de confirmer une action irréversible. Elle est modale, ignore les clics effectués à l’extérieur et, lorsque CancelID désigne son bouton Annuler, place le focus sur celui-ci afin que la touche Entrée ne confirme jamais l’action par inadvertance."
slug: "experimental/fluidui/reference/components/alert-dialog"
sourcePath: "experimental/fluidui/reference/components/alert-dialog.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/alert-dialog-dark.webp?theme=dark" alt="Une boîte de dialogue d’alerte ouverte demande « Supprimer ce projet ? », avertit que cette action est irréversible et affiche les boutons Annuler et Supprimer, par-dessus une fenêtre assombrie comportant un bouton Supprimer le projet" width="840" height="324">
<img src="/assets/fluidui/reference/alert-dialog-light.webp?theme=light" alt="Une boîte de dialogue d’alerte ouverte demande « Supprimer ce projet ? », avertit que cette action est irréversible et affiche les boutons Annuler et Supprimer, par-dessus une fenêtre assombrie comportant un bouton Supprimer le projet" width="840" height="324">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func alertDialogExample() fluidui.Element {
	status := fluidui.NewText("Project kept", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Delete project", fluidui.ButtonProps{Variant: fluidui.Destructive, Trigger: "confirm"}),
		status,
		// Cancel gets the focus first, so Enter never confirms by accident.
		fluidui.NewAlertDialog(fluidui.AlertDialogProps{
			Title:       "Delete this project?",
			Description: "This removes all 14 files and cannot be undone.",
			Options:     fluidui.AlertDialogOptions{CancelID: "cancel", FooterID: "confirm-footer"},
		},
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("Cancel", fluidui.ButtonProps{Variant: fluidui.Outline, CloseTarget: "confirm"}).ID("cancel"),
				fluidui.NewButton("Delete", fluidui.ButtonProps{Variant: fluidui.Destructive, CloseTarget: "confirm",
					OnClick: func() { status.Widget.Text = "Project deleted" }})).ID("confirm-footer")).ID("confirm"))
}
```

## API

### NewAlertDialog

```go
func NewAlertDialog(props AlertDialogProps, children ...Element) Element
```

NewAlertDialog est une boîte de dialogue de confirmation composée d’un titre, d’une description et de boutons. En l’absence de FooterID, une ligne unique sert de pied de page, tout comme une dernière ligne de boutons ; les boutons sans ligne en reçoivent une. Consultez AlertDialog.

### AlertDialogProps

```go
type AlertDialogProps struct {
	Title, Description string
	Options            AlertDialogOptions
	Open               bool
	OnOpenChange       func(bool)
}
```

### AlertDialogOptions

```go
type AlertDialogOptions struct {
	Small    bool
	CancelID string
	FooterID string
}
```

AlertDialogOptions configure une boîte de dialogue modale de confirmation. CancelID identifie le descendant activé qui reçoit le focus initial, indépendamment de l’ordre d’insertion. Si aucun contrôle d’annulation n’est disponible, la boîte de dialogue modale elle-même reçoit le focus. Les boutons peuvent utiliser CloseTarget pour la fermer. Les pressions du pointeur à l’extérieur ne la ferment jamais. FooterID peut éventuellement désigner un enfant direct de type FlexKind ; son agencement adaptatif correspond à celui d’AlertDialogFooter. Small utilise la variante compacte et centrée de shadcn, d’une taille de 320 px.

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay affiche une boîte de dialogue ou une fenêtre contextuelle, émet OpenChange et place le focus sur son premier enfant activé. À la fermeture, le focus précédent est restauré. Les boîtes de dialogue retiennent le focus clavier.

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay ferme une superposition ainsi que toutes les superpositions et listes de sélection imbriquées, sans activer de contrôle situé en dessous.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAlertDialog` en indiquant l’un des noms ci-dessus.
