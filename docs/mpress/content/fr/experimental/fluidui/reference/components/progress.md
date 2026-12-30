---
title: "Progression"
description: "Une barre de progression indique l’avancement d’une tâche sous la forme d’une fraction comprise entre 0 et 1. Modifiez sa propriété Widget.Value à mesure que le travail avance, ou liez-la à un nombre."
slug: "experimental/fluidui/reference/components/progress"
sourcePath: "experimental/fluidui/reference/components/progress.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/progress-dark.webp?theme=dark" alt="Deux barres de progression avec des légendes : Téléversement des photos à 60 %, partiellement remplie, et Sauvegarde terminée, entièrement remplie" width="560" height="184">
<img src="/assets/fluidui/reference/progress-light.webp?theme=light" alt="Deux barres de progression avec des légendes : Téléversement des photos à 60 %, partiellement remplie, et Sauvegarde terminée, entièrement remplie" width="560" height="184">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func progressExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(360)},
		fluidui.NewText("Uploading photos, 60%", fluidui.TextProps{}),
		fluidui.NewProgress(0.6),
		fluidui.NewText("Backup complete", fluidui.TextProps{}),
		fluidui.NewProgress(1))
}
```

## API

### NewProgress

```go
func NewProgress(value float64) Element
```

NewProgress indique l’avancement d’une tâche à l’aide d’une valeur comprise entre 0 (rien) et 1 (terminé). Modifiez Widget.Value à mesure que le travail avance, ou liez-le avec BindNumber.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewProgress` en utilisant n’importe quel nom ci-dessus.
