---
title: "Bild"
description: "Ein Bild zeigt eine Bitmap oder eine SVG-Grafik aus dem Speicher oder lädt sie im Hintergrund über einen Pfad oder eine data:image-URL. Standardmäßig können nur Dateien unterhalb des Arbeitsverzeichnisses geladen werden, und es wird nichts heruntergeladen; UI.SetImageLoader ändert dieses Verhalten. Eine SVG-Grafik wird bei jeder Größe als Vektorgrafik gezeichnet und gibt beim Anzeigen ihre CSS-Animationen wieder; als wiederholend definierte Animationen werden wiederholt. Fit legt fest, wie das Bild seinen Rahmen ausfüllt, und Radius rundet die Ecken ab."
slug: "experimental/fluidui/reference/components/image"
sourcePath: "experimental/fluidui/reference/components/image.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/image-dark.webp?theme=dark" alt="Ein blau-violett-petrolfarbenes Verlaufsbild, das zweimal mit abgerundeten Ecken dargestellt wird: einmal als breites 16:9-Rechteck und einmal als Quadrat, jeweils zugeschnitten, um den Rahmen auszufüllen; daneben eine SVG-Grafik mit einem violetten Kreis und einem weißen Häkchen" width="722" height="244">
<img src="/assets/fluidui/reference/image-light.webp?theme=light" alt="Ein blau-violett-petrolfarbenes Verlaufsbild, das zweimal mit abgerundeten Ecken dargestellt wird: einmal als breites 16:9-Rechteck und einmal als Quadrat, jeweils zugeschnitten, um den Rahmen auszufüllen; daneben eine SVG-Grafik mit einem violetten Kreis und einem weißen Häkchen" width="722" height="244">
</figure>

## Beispiel

Dies ist der Code, der das obige Bild gezeichnet hat. Er gibt ein `Element` zurück, das überall verwendet werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func imageExample() fluidui.Element {
	// Any image.Image becomes a Bitmap. fluidui.LoadBitmap reads one from a file, and
	// ImageProps.Source loads one in the background by path or data:image URL.
	canvas := image.NewRGBA(image.Rect(0, 0, 320, 180))
	for y := range 180 {
		for x := range 320 {
			canvas.Set(x, y, color.NRGBA{R: uint8(40 + x/3), G: uint8(90 + y/2), B: 200, A: 255})
		}
	}
	photo, _ := fluidui.NewBitmap(canvas)
	// An SVG draws as a vector, so it stays sharp at any size.
	tick, _ := fluidui.DecodeSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 48 48">
		<circle cx="24" cy="24" r="22" fill="#6d4aff"/>
		<path d="M14 25l7 7 13-15" fill="none" stroke="#fff" stroke-width="4"/>
	</svg>`))
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 16, AlignItems: fluidui.AlignCenter},
		fluidui.NewImage(fluidui.ImageProps{Image: photo, Fit: fluidui.ImageCover, Radius: 12}).
			WithWidth(fluidui.Px(240)).WithHeight(fluidui.Px(135)),
		fluidui.NewImage(fluidui.ImageProps{Image: photo, Fit: fluidui.ImageCover, Radius: 12}).
			WithWidth(fluidui.Px(135)).WithHeight(fluidui.Px(135)),
		fluidui.NewImage(fluidui.ImageProps{Image: tick, Fit: fluidui.ImageContain}).
			WithWidth(fluidui.Px(72)).WithHeight(fluidui.Px(72)))
}
```

## API

### NewImage

```go
func NewImage(props ImageProps) Element
```

NewImage zeigt ein Bild an: eine Bitmap oder eine SVG-Grafik, die als Vektorgrafik gezeichnet wird und ihre CSS-Animationen wiedergibt. Übergib das Bild mit Image oder eine im Hintergrund zu ladende Quelle mit Source und lege seine Größe über den Flex-Stil fest; Fit bestimmt, wie das Bild diesen Rahmen ausfüllt.

### ImageProps

```go
type ImageProps struct {
	Image *Bitmap
	// Source names a picture to load, off the UI thread, as Widget.ImageSource does.
	// Image shows until it has loaded, and a placeholder if there is none.
	Source string
	Fit    ImageFit
	Radius float64
}
```

ImageProps legt fest, was ein Bild zeigt. Eine SVG-Grafik (siehe DecodeSVG oder eine Source, die auf .svg endet oder eine data:image/svg+xml-URL enthält) wird bei jeder Größe als Vektorgrafik gezeichnet und gibt ihre CSS-Animationen ab dem ersten Anzeigen so oft wieder, wie jeweils festgelegt; bei reduzierter Bewegung zeigt sie stattdessen deren Endzustände. currentColor entspricht darin der Vordergrundfarbe des Themes.

### ImageFit

```go
type ImageFit string
```

ImageFit entspricht CSS object-fit mit zentrierter object-position.

```go
const (
	ImageFill      ImageFit = "fill"
	ImageContain   ImageFit = "contain"
	ImageCover     ImageFit = "cover"
	ImageNone      ImageFit = "none"
	ImageScaleDown ImageFit = "scale-down"
)
```

### NewBitmap

```go
func NewBitmap(source image.Image) (*Bitmap, error)
```

### LoadBitmap

```go
func LoadBitmap(path string) (*Bitmap, error)
```

### DecodeBitmap

```go
func DecodeBitmap(reader io.Reader) (*Bitmap, error)
```

DecodeBitmap unterstützt PNG, JPEG, GIF (dessen erstes Einzelbild) und SVG (siehe DecodeSVG) sowie Formate, die die Anwendung mit image.RegisterFormat registriert.

### DecodeSVG

```go
func DecodeSVG(data []byte) (*Bitmap, error)
```

DecodeSVG liest eine SVG-Grafik in eine Bitmap ein, die bei jeder Größe als Vektorgrafik gezeichnet wird und ihre CSS-Animationen abspielt, wenn ein Bild sie anzeigt. Ihre Size entspricht der Breite und Höhe der SVG-Grafik oder ihrer viewBox. Ihre Pixels enthalten das fertig gerenderte Bild in dieser Größe.

### Bitmap

```go
type Bitmap struct {
	// contains filtered or unexported fields
}
```

Bitmap ist eine unveränderliche Kopie decodierter Pixel. Sie kann von mehreren Widgets und Renderern gemeinsam verwendet werden, besitzt keine nativen Ressourcen und erfordert keinen Aufruf von Close.

#### Methoden

```go
func (b *Bitmap) Pixels() *image.RGBA
```

Pixels ist das decodierte Bild der Bitmap für ein Zeichen-Backend. Es wird gemeinsam verwendet und darf nicht verändert werden.

```go
func (b *Bitmap) Size() (width, height int)
```


Um diese API in einem Terminal zu lesen, führe `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewImage` mit einem beliebigen der oben genannten Namen aus.
