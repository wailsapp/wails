---
title: "Fortschritt"
description: "Ein Fortschrittsbalken zeigt den Fortschritt einer Aufgabe als Anteil von 0 bis 1 an. Ändern Sie Widget.Value im Verlauf der Arbeit oder binden Sie den Wert an eine Zahl."
slug: "experimental/fluidui/reference/components/progress"
sourcePath: "experimental/fluidui/reference/components/progress.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/progress-dark.webp?theme=dark" alt="Zwei Fortschrittsbalken mit Beschriftungen: Fotos werden hochgeladen bei 60 Prozent, teilweise gefüllt, und Sicherung abgeschlossen, vollständig gefüllt" width="560" height="184">
<img src="/assets/fluidui/reference/progress-light.webp?theme=light" alt="Zwei Fortschrittsbalken mit Beschriftungen: Fotos werden hochgeladen bei 60 Prozent, teilweise gefüllt, und Sicherung abgeschlossen, vollständig gefüllt" width="560" height="184">
</figure>

## Beispiel

Dies ist der Code, mit dem die Abbildung oben erstellt wurde. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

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

NewProgress zeigt den Fortschritt einer Aufgabe als Wert von 0 (nichts) bis 1 (abgeschlossen) an. Ändern Sie Widget.Value im Verlauf der Arbeit oder binden Sie den Wert mit BindNumber.

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewProgress` mit einem beliebigen der oben genannten Namen aus.
