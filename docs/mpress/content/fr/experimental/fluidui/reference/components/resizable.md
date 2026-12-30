---
title: "Resizable"
description: "Les panneaux redimensionnables sont disposés côte à côte ou les uns au-dessus des autres, avec des séparateurs déplaçables entre eux. Les panneaux peuvent avoir des limites de taille et être réduits. Le séparateur fonctionne également au clavier."
slug: "experimental/fluidui/reference/components/resizable"
sourcePath: "experimental/fluidui/reference/components/resizable.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/resizable-dark.webp?theme=dark" alt="Deux cartes côte à côte, Dossiers à gauche et Message à droite, séparées par un séparateur doté d’une poignée de préhension" width="828" height="308">
<img src="/assets/fluidui/reference/resizable-light.webp?theme=light" alt="Deux cartes côte à côte, Dossiers à gauche et Message à droite, séparées par un séparateur doté d’une poignée de préhension" width="828" height="308">
</figure>

## Exemple

Voici le code qui a généré l’illustration ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func resizableExample() fluidui.Element {
	return fluidui.NewResizable(fluidui.ResizableProps{
		Options: fluidui.ResizableOptions{
			WithHandle: true,
			// Sizes are percentages, keyed by the panel's ID.
			Panels: map[string]fluidui.ResizablePanelOptions{
				"folders": {Size: 35, MinSize: 20, MaxSize: 60},
			},
		},
	},
		fluidui.NewCard(fluidui.CardProps{Title: "Folders", Description: "Drag the divider."},
			fluidui.NewText("Inbox, Sent, Drafts", fluidui.TextProps{})),
		fluidui.NewCard(fluidui.CardProps{Title: "Message", Description: "Or focus it and use the arrow keys."},
			fluidui.NewText("Hello, the new build is ready for review.", fluidui.TextProps{})).ID("message")).
		WithFlex(fluidui.FlexStyle{Height: fluidui.Px(180)})
}
```

## API

### NewResizable

```go
func NewResizable(props ResizableProps, panels ...Element) Element
```

### ResizableProps

```go
type ResizableProps struct {
	Options            ResizableOptions
	OnChange, OnCommit func([]ResizablePanelSize)
}
```

### ResizableOptions

```go
type ResizableOptions struct {
	Vertical, WithHandle bool
	KeyboardStep         float64
	Panels               map[string]ResizablePanelOptions
	// contains filtered or unexported fields
}
```

ResizableOptions dispose les enfants directs du groupe sous forme de panneaux dont le contenu est rogné. Panels est indexé par l’identifiant de l’enfant ; les enfants omis ont des tailles automatiques égales et aucune contrainte. Lors du redimensionnement du groupe ou de la fenêtre, les tailles sont conservées sous forme de pourcentages. Les séparateurs prennent en charge le déplacement au pointeur, les touches fléchées (KeyboardStep %, valeur par défaut : 5), les touches Home/End et la touche Entrée pour réduire ou restaurer le panneau précédent. La touche Échap annule un déplacement en cours.

### ResizablePanelOptions

```go
type ResizablePanelOptions struct {
	Size, MinSize, MaxSize float64
	Collapsible, Collapsed bool
	CollapsedSize          float64
}
```

ResizablePanelOptions décrit les parts en pourcentage de l’espace du groupe disponible après déduction de ses séparateurs d’un pixel. Size=0 indique une taille automatique ; MaxSize=0 signifie 100. Un panneau réduit utilise CollapsedSize ; sinon, sa taille reste comprise entre MinSize et MaxSize.

### ResizablePanelSize

```go
type ResizablePanelSize struct {
	ID        string
	Size      float64
	Collapsed bool
}
```

ResizablePanelSize est une entrée de la copie de \[]ResizablePanelSize transmise par les événements Change et Commit. Change suit une nouvelle disposition ; Commit termine un redimensionnement au pointeur ou au clavier. CancelPointer/Échap restaure la disposition d’origine du déplacement.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewResizable` avec l’un des noms ci-dessus.
