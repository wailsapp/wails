---
title: "Ladeindikator"
description: "Ein Ladeindikator ist ein rotierender Bogen, der anzeigt, dass ein Vorgang läuft, wenn sich dessen Fortschritt nicht beziffern lässt. Verwenden Sie bei bekanntem Fortschritt einen Fortschrittsbalken."
slug: "experimental/fluidui/reference/components/spinner"
sourcePath: "experimental/fluidui/reference/components/spinner.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/spinner-dark.webp?theme=dark" alt="Ein kleiner Ladeindikator neben dem Text „Ihre Bibliothek wird synchronisiert“" width="289" height="84">
<img src="/assets/fluidui/reference/spinner-light.webp?theme=light" alt="Ein kleiner Ladeindikator neben dem Text „Ihre Bibliothek wird synchronisiert“" width="289" height="84">
</figure>

## Beispiel

Dies ist der Code, mit dem die obige Abbildung erstellt wurde. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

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

Um diese API in einem Terminal aufzurufen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSpinner` mit einem beliebigen der obigen Namen aus.
