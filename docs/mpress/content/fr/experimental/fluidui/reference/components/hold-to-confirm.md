---
title: "Maintenir pour confirmer"
description: "Un bouton à maintenir pour confirmer protège une action destructive : l’utilisateur doit appuyer dessus et le maintenir enfoncé, avec le pointeur ou à l’aide de la touche Entrée ou Espace, jusqu’à la fin du remplissage de la barre de progression. Un relâchement prématuré annule l’action."
slug: "experimental/fluidui/reference/components/hold-to-confirm"
sourcePath: "experimental/fluidui/reference/components/hold-to-confirm.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/hold-to-confirm-dark.webp?theme=dark" alt="Un bouton rouge Supprimer le projet au-dessus d’une ligne indiquant Maintenez enfoncé pour supprimer" width="263" height="137">
<img src="/assets/fluidui/reference/hold-to-confirm-light.webp?theme=light" alt="Un bouton rouge Supprimer le projet au-dessus d’une ligne indiquant Maintenez enfoncé pour supprimer" width="263" height="137">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func holdToConfirmExample() fluidui.Element {
	status := fluidui.NewText("Press and hold to delete", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewHoldToConfirm("Delete project", fluidui.HoldToConfirmProps{
			Variant:   fluidui.Destructive,
			Duration:  1500 * time.Millisecond,
			OnConfirm: func() { status.Widget.Text = "Project deleted" },
			OnCancel:  func() { status.Widget.Text = "Released too soon, nothing deleted" },
		}),
		status)
}
```

## API

### NewHoldToConfirm

```go
func NewHoldToConfirm(text string, props HoldToConfirmProps) Element
```

NewHoldToConfirm crée un bouton compact à maintenir pour confirmer. Le texte visible du bouton sert également de nom accessible, et des instructions sont ajoutées pour l’activation au moyen du pointeur, du clavier ou d’une technologie d’assistance.

L’état généré est interne ; montez Element une seule fois et appelez les méthodes du contrôleur dans la goroutine de l’interface utilisateur. Utilisez Into pour accéder à son \*HoldToConfirm.

### HoldToConfirmProps

```go
type HoldToConfirmProps struct {
	Variant     Variant
	Disabled    bool
	Duration    time.Duration
	Description string
	OnConfirm   func()
	OnCancel    func()
}
```

HoldToConfirmProps configure une action destructive ou lourde de conséquences qui ne s’exécute qu’après une pression prolongée.

La valeur par défaut de Duration est de 1.5 s. Une valeur nulle ou négative sélectionne la valeur par défaut ; une durée positive est utilisée exactement telle qu’elle est fournie. OnConfirm s’exécute une fois par maintien lorsque la durée est écoulée. OnCancel s’exécute une fois si, avant la fin, le pointeur est relâché ou quitte le contrôle, la touche correspondante est relâchée, le focus se déplace, ou le contrôle devient désactivé, masqué ou en cours de chargement.

Description remplace la description accessible. La description générée explique à la fois la durée du maintien et le comportement d’annulation.

### HoldToConfirm

```go
type HoldToConfirm struct {
	// contains filtered or unexported fields
}
```

HoldToConfirm est une action conservée. Element la monte ; Progress et Holding exposent l’état en temps réel aux applications et aux tests. Les pressions avec le pointeur et le clavier utilisent la même horloge UI.AnimationTime : elles se terminent donc exactement après la durée configurée.

Pointeur : appuyez à l’intérieur du contrôle et maintenez la pression ; quitter ses limites ou relâcher prématurément annule l’action. Clavier : placez le focus sur le contrôle et maintenez la touche Entrée ou Espace ; relâcher la touche correspondante annule l’action. La perte du focus, la désactivation et les ancêtres masqués l’annulent également.

Pendant le maintien, un retour visuel remplit le bouton de gauche à droite et affiche le pourcentage écoulé. Avec UI.ReducedMotion, le remplissage progresse par huitièmes au lieu de se déplacer en continu, mais la durée du maintien et le seuil d’exécution restent inchangés. Un bref état « Annulé » suit chaque maintien annulé. L’activation au moyen d’une technologie d’assistance démarre le même minuteur de maintien au lieu de le contourner.

#### Méthodes

```go
func (h *HoldToConfirm) Holding() bool
```

Holding indique si un maintien avec le pointeur ou le clavier est actuellement actif.

```go
func (h *HoldToConfirm) Progress() float64
```

Progress renvoie la fraction actuelle du maintien dans \[0, 1]. Elle atteint un lorsque l’action est confirmée, puis revient à zéro après le relâchement ou l’annulation.

```go
func (h *HoldToConfirm) Root() *Widget
```

Root renvoie le widget de bouton conservé.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoldToConfirm` avec l’un des noms ci-dessus.
