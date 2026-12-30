---
title: "Image"
description: "Une image affiche un bitmap ou un SVG, provenant de la mémoire ou chargé en arrière-plan depuis un chemin ou une URL data:image. Par défaut, seuls les fichiers situés sous le répertoire de travail peuvent être chargés et aucun contenu n’est téléchargé ; UI.SetImageLoader modifie ce comportement. Un SVG est rendu sous forme vectorielle à n’importe quelle taille et, lorsqu’il est affiché, exécute ses animations CSS, en répétant celles configurées pour se répéter. Fit détermine comment l’image remplit son cadre, tandis que Radius en arrondit les angles."
slug: "experimental/fluidui/reference/components/image"
sourcePath: "experimental/fluidui/reference/components/image.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/image-dark.webp?theme=dark" alt="Une image en dégradé bleu, violet et turquoise dessinée deux fois avec des angles arrondis, une fois dans un large rectangle 16:9 et une fois dans un carré, toutes deux recadrées pour remplir leur cadre, avec à côté un SVG représentant un cercle violet contenant une coche blanche" width="722" height="244">
<img src="/assets/fluidui/reference/image-light.webp?theme=light" alt="Une image en dégradé bleu, violet et turquoise dessinée deux fois avec des angles arrondis, une fois dans un large rectangle 16:9 et une fois dans un carré, toutes deux recadrées pour remplir leur cadre, avec à côté un SVG représentant un cercle violet contenant une coche blanche" width="722" height="244">
</figure>

## Exemple

Voici le code qui a dessiné l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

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

NewImage affiche une image : un bitmap ou un SVG, rendu sous forme vectorielle et exécutant ses animations CSS. Fournissez-lui Image, ou une Source à charger en arrière-plan, puis dimensionnez-la avec son style flex ; Fit détermine comment l’image remplit ce cadre.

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

ImageProps définit ce qu’affiche une image. Un SVG (voir DecodeSVG, ou une Source se terminant par .svg ou contenant une URL data:image/svg+xml) est rendu sous forme vectorielle à n’importe quelle taille et exécute ses animations CSS dès son premier affichage, chacune autant de fois qu’elle le spécifie ; lorsque les animations sont réduites, il affiche leur état final. La valeur currentColor qu’il contient correspond à la couleur de premier plan du thème.

### ImageFit

```go
type ImageFit string
```

ImageFit suit le comportement de la propriété CSS object-fit avec une propriété object-position centrée.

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

DecodeBitmap prend en charge les formats PNG, JPEG, GIF (sa première image) et SVG (voir DecodeSVG), ainsi que les formats enregistrés par l’application avec image.RegisterFormat.

### DecodeSVG

```go
func DecodeSVG(data []byte) (*Bitmap, error)
```

DecodeSVG lit un SVG dans une image matricielle qui est dessinée sous forme vectorielle quelle que soit sa taille et exécute ses animations CSS lorsqu’une image l’affiche. Sa propriété Size correspond à la largeur et à la hauteur du SVG, ou à celles de son viewBox. Sa propriété Pixels contient l’image finale à cette taille.

### Bitmap

```go
type Bitmap struct {
	// contains filtered or unexported fields
}
```

Bitmap est une copie immuable des pixels décodés. Partagez-la entre les widgets et les moteurs de rendu ; elle ne possède aucune ressource native et ne nécessite aucun appel à Close.

#### Méthodes

```go
func (b *Bitmap) Pixels() *image.RGBA
```

Pixels est l’image décodée de l’image matricielle, destinée à un moteur de dessin. Elle est partagée et ne doit pas être modifiée.

```go
func (b *Bitmap) Size() (width, height int)
```


Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewImage` avec l’un des noms ci-dessus.
