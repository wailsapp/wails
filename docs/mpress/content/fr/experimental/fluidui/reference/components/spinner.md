---
title: "Indicateur d’activité"
description: "Un indicateur d’activité est un arc tournant qui signale qu’une opération est en cours lorsque vous ne pouvez pas en indiquer l’avancement. Pour une progression connue, utilisez une barre de progression."
slug: "experimental/fluidui/reference/components/spinner"
sourcePath: "experimental/fluidui/reference/components/spinner.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/spinner-dark.webp?theme=dark" alt="Un petit indicateur d’activité à côté du texte Synchronisation de votre bibliothèque" width="289" height="84">
<img src="/assets/fluidui/reference/spinner-light.webp?theme=light" alt="Un petit indicateur d’activité à côté du texte Synchronisation de votre bibliothèque" width="289" height="84">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func spinnerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewSpinner().WithWidth(fluidui.Px(24)).WithHeight(fluidui.Px(24)),
		fluidui.NewText("Syncing your library…", fluidui.TextProps{}))
}
```

## API

### NewSpinner

```go
func NewSpinner() Element
```

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSpinner` avec l’un des noms ci-dessus.
