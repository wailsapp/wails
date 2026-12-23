---
title: "État vide"
description: "Un état vide occupe un espace qui ne contient encore rien, indique ce qui manque et explique comment y remédier. Associez-le à un bouton qui lance la première action."
slug: "experimental/fluidui/reference/components/empty"
sourcePath: "experimental/fluidui/reference/components/empty.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/empty-dark.webp?theme=dark" alt="Une icône de dossier au-dessus du titre Aucun projet pour le moment, une ligne de description et un bouton Créer un projet, le tout centré" width="337" height="340">
<img src="/assets/fluidui/reference/empty-light.webp?theme=light" alt="Une icône de dossier au-dessus du titre Aucun projet pour le moment, une ligne de description et un bouton Créer un projet, le tout centré" width="337" height="340">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func emptyExample() fluidui.Element {
	status := fluidui.NewText("", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewEmpty("No projects yet", fluidui.EmptyProps{Description: "Create a project to get started.", Icon: "folder"}),
		fluidui.NewButton("Create project", fluidui.ButtonProps{OnClick: func() { status.Widget.Text = "Creating a project…" }}),
		status)
}
```

## API

### NewEmpty

```go
func NewEmpty(title string, props EmptyProps) Element
```

### EmptyProps

```go
type EmptyProps struct{ Description, Icon string }
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewEmpty` avec l’un des noms ci-dessus.
