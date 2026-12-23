---
title: "Barre de chemin"
description: "Une barre de chemin représente le fil d’un chemin de fichier ou d’un autre emplacement profond, comme dans un gestionnaire de fichiers. Elle maintient son extrémité visible lorsque le chemin dépasse l’espace disponible, et chaque étape peut être sélectionnée."
slug: "experimental/fluidui/reference/components/path-bar"
sourcePath: "experimental/fluidui/reference/components/path-bar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/path-bar-dark.webp?theme=dark" alt="Un fil de cinq étapes — Accueil, Projets, website, assets et images — séparées par des chevrons, avec la dernière étape mise en évidence, au-dessus d’une ligne invitant à cliquer sur un dossier" width="505" height="122">
<img src="/assets/fluidui/reference/path-bar-light.webp?theme=light" alt="Un fil de cinq étapes — Accueil, Projets, website, assets et images — séparées par des chevrons, avec la dernière étape mise en évidence, au-dessus d’une ligne invitant à cliquer sur un dossier" width="505" height="122">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func pathBarExample() fluidui.Element {
	status := fluidui.NewText("Click a folder", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPathBar(&fluidui.PathBar{
			Items: []fluidui.PathStep{
				{ID: "home", Text: "Home"},
				{ID: "projects", Text: "Projects"},
				{ID: "website", Text: "website"},
				{ID: "assets", Text: "assets"},
				{ID: "images", Text: "images"},
			},
			Active:   "images",
			OnSelect: func(id string) { status.Widget.Text = "Open " + id },
		}),
		status)
}
```

## API

### NewPathBar

```go
func NewPathBar(b *PathBar) Element
```

NewPathBar fournit un seul point d’arrêt de tabulation. Les touches Gauche/Droite et Début/Fin déplacent le curseur clavier ; Entrée/Espace l’activent par l’intermédiaire de OnSelect. Chaque étape expose également les actions natives de prise de focus et d’activation pour l’accessibilité.

### PathBar

```go
type PathBar struct {
	Items    []PathStep
	Active   string
	OnSelect func(id string)
	// contains filtered or unexported fields
}
```

PathBar représente l’état d’un fil : l’application modifie Items et Active sur place, puis invalide l’hôte. Le fil maintient son extrémité visible lorsqu’il dépasse sa largeur. Le focus clavier révèle l’étape qui le détient.

### PathStep

```go
type PathStep struct{ ID, Text string }
```

PathStep représente une étape d’un fil d’Ariane. Les identifiants désignent les étapes logiques et doivent être uniques au sein du fil.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPathBar` avec l’un des noms ci-dessus.
