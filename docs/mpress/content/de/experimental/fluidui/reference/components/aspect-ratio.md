---
title: "Seitenverhältnis"
description: "Ein Seitenverhältnis-Container hält seine Höhe proportional zu seiner Breite, sodass ein Video oder Bild bei jeder Größe seine Form beibehält. Sein untergeordnetes Element füllt ihn aus, wenn es .Fill() verwendet."
slug: "experimental/fluidui/reference/components/aspect-ratio"
sourcePath: "experimental/fluidui/reference/components/aspect-ratio.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/aspect-ratio-dark.webp?theme=dark" alt="Eine Karte mit dem Text 16 : 9, die breiter als hoch ist, im Verhältnis 16 zu 9" width="503" height="308">
<img src="/assets/fluidui/reference/aspect-ratio-light.webp?theme=light" alt="Eine Karte mit dem Text 16 : 9, die breiter als hoch ist, im Verhältnis 16 zu 9" width="503" height="308">
</figure>

## Beispiel

Dies ist der Code, der das obige Bild erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func aspectRatioExample() fluidui.Element {
	// The box is 16:9 whatever its width, so a picture placed in it never jumps.
	return fluidui.NewAspectRatio(16.0/9,
		fluidui.NewCard(fluidui.CardProps{},
			fluidui.NewTypography("16 : 9", fluidui.TypographyProps{Style: fluidui.Heading2})).ID("poster").Fill()).ID("video").
		WithWidth(fluidui.Px(320))
}
```

## API

### NewAspectRatio

```go
func NewAspectRatio(ratio float64, children ...Element) Element
```

Um diese API in einem Terminal nachzulesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAspectRatio` mit einem beliebigen der oben genannten Namen aus.
