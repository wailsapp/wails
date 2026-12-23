---
title: "Comparaison d’images"
description: "Une comparaison d’images superpose deux images de même taille et comporte un séparateur que l’utilisateur fait glisser pour révéler l’une ou l’autre. Elle convient aux images avant/après, et le séparateur peut également être déplacé à l’aide des touches fléchées."
slug: "experimental/fluidui/reference/components/image-comparison"
sourcePath: "experimental/fluidui/reference/components/image-comparison.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/image-comparison-dark.webp?theme=dark" alt="Un paysage dessiné deux fois, dans des couleurs froides à gauche d’un séparateur vertical et dans des couleurs chaudes à droite, avec les libellés Original et Graded dans les coins et une poignée ronde sur le séparateur" width="828" height="364">
<img src="/assets/fluidui/reference/image-comparison-light.webp?theme=light" alt="Un paysage dessiné deux fois, dans des couleurs froides à gauche d’un séparateur vertical et dans des couleurs chaudes à droite, avec les libellés Original et Graded dans les coins et une poignée ronde sur le séparateur" width="828" height="364">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// sampleScene draws a sky, a sun and a hill, in cool or warm colours.
func sampleScene(warm bool) *fluidui.Bitmap {
	sky, sun, hill := color.NRGBA{R: 0x7f, G: 0x9c, B: 0xb8, A: 255}, color.NRGBA{R: 0xf6, G: 0xd8, B: 0xa8, A: 255}, color.NRGBA{R: 0x32, G: 0x4b, B: 0x64, A: 255}
	if warm {
		sky, sun, hill = color.NRGBA{R: 0xe1, G: 0x9a, B: 0x68, A: 255}, color.NRGBA{R: 0xff, G: 0xe4, B: 0xaa, A: 255}, color.NRGBA{R: 0x7c, G: 0x45, B: 0x40, A: 255}
	}
	img := image.NewNRGBA(image.Rect(0, 0, 320, 180))
	draw.Draw(img, img.Bounds(), image.NewUniform(sky), image.Point{}, draw.Src)
	for y := 0; y < 180; y++ {
		for x := 0; x < 320; x++ {
			dx, dy := x-238, y-48
			switch {
			case dx*dx+dy*dy < 23*23:
				img.SetNRGBA(x, y, sun)
			case y > 120+abs(x-96)/3:
				img.SetNRGBA(x, y, hill)
			}
		}
	}
	bitmap, err := fluidui.NewBitmap(img)
	if err != nil {
		panic(fmt.Sprint("sample scene: ", err))
	}
	return bitmap
}

func imageComparisonExample() fluidui.Element {
	// In an app, load photos with fluidui.LoadBitmap; here two drawings stand in for them.
	original, graded := sampleScene(false), sampleScene(true)
	return fluidui.NewImageComparison(fluidui.ImageComparisonProps{
		Label:    "Colour grade",
		Before:   fluidui.ImageComparisonImage{Bitmap: original, Label: "Original"},
		After:    fluidui.ImageComparisonImage{Bitmap: graded, Label: "Graded"},
		Position: 45,
		Height:   220,
	})
}
```

## API

### NewImageComparison

```go
func NewImageComparison(props ImageComparisonProps) Element
```

NewImageComparison compose deux vues bitmap alignées derrière un séparateur contrôlé par un curseur. Les deux images sont rognées selon le même rectangle de destination, de sorte qu’elles restent alignées lorsque le composant ou ses images présentent des proportions différentes. Si l’un des côtés est absent, en cours de chargement ou en échec, l’image disponible s’affiche en entier et le séparateur est désactivé. Utilisez Into pour accéder à son \*ImageComparison.

### ImageComparisonProps

```go
type ImageComparisonProps struct {
	Label    string
	Before   ImageComparisonImage
	After    ImageComparisonImage
	Position float64
	Step     float64
	Fit      ImageFit
	Height   float64
	OnChange func(float64)
}
```

ImageComparisonProps configure une comparaison d’images avant/après conservée. Before et After sont dessinées avec une géométrie identique et le mode ImageFit sélectionné.

Position correspond au pourcentage de la comparaison affiché par Before, limité à \[0, 100]. Sa valeur zéro commence à 0 (seule l’image After est affichée) ; utilisez 50 pour une répartition égale. Vous pouvez la modifier avec le pointeur, les touches fléchées, Home, End, le contrôleur renvoyé ou les actions d’accessibilité d’incrémentation et de décrémentation. Par défaut, Step vaut 1 point de pourcentage.

Fit vaut ImageCover par défaut. Height vaut par défaut 220 pixels logiques. Label est le nom accessible du groupe et sert de préfixe au nom du séparateur. Le séparateur est un véritable curseur ; son nœud accessible expose donc la plage 0..100 et une valeur mise en forme telle que « 40% Before / 60% After ».

OnChange s’exécute sur la goroutine de l’interface utilisateur chaque fois que Position change.

### ImageComparisonImage

```go
type ImageComparisonImage struct {
	Bitmap  *Bitmap
	Label   string
	Loading bool
	Error   string
}
```

ImageComparisonImage représente un côté d’une comparaison d’images. Bitmap est une ressource immuable appartenant à l’application. Label nomme le côté et vaut par défaut « Before » ou « After » selon sa position.

Loading et Error décrivent l’état de chargement géré par l’application. Loading a priorité sur Bitmap ; une valeur Error non vide a priorité sur les deux. Lorsqu’un côté n’est pas prêt, l’image disponible s’affiche en entier et le séparateur est désactivé, au lieu de comparer une image à un espace réservé.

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

### ImageComparison

```go
type ImageComparison struct {
	// contains filtered or unexported fields
}
```

ImageComparison est une comparaison d’images conservée pouvant recevoir le focus. Element la monte. Modifiez-la au moyen de ses méthodes sur la goroutine de l’interface utilisateur.

Pointeur : appuyez ou faites glisser n’importe où dans l’image pour déplacer le séparateur. La capture est conservée lorsque le pointeur quitte le composant et prend fin au relâchement, à l’annulation, à la perte du focus ou à la suppression. Clavier : placez le focus sur le séparateur et utilisez Left/Down, Right/Up, Home ou End. Les technologies d’assistance reçoivent la même plage et les mêmes actions d’incrémentation et de décrémentation que pour un curseur natif.

La géométrie est calculée à partir des limites actuelles à chaque événement de rendu et de saisie ; la séparation suit donc le redimensionnement sans coordonnées mises en cache. L’identifiant de curseur généré est « \<id>::divider » ; les libellés des côtés sont dessinés et ne constituent pas des widgets distincts.

#### Méthodes

```go
func (c *ImageComparison) Position() float64
```

Position renvoie le pourcentage actuel de Before dans l’intervalle \[0, 100].

```go
func (c *ImageComparison) Root() *Widget
```

Root renvoie le groupe de comparaison conservé.

```go
func (c *ImageComparison) SetImages(before, after ImageComparisonImage)
```

SetImages remplace les deux sources ainsi que leur état de chargement ou d’échec. Une paire prête réactive le séparateur. Le passage d’une source dont le bitmap est nil, dont Loading est défini ou dont Error est défini maintient la comparaison dans sa présentation indisponible.

```go
func (c *ImageComparison) SetPosition(position float64) bool
```

SetPosition déplace le séparateur en alignant la position sur Step et en la limitant à \[0, 100]. Elle indique si la position a changé et appelle OnChange sur la goroutine de l’interface utilisateur.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewImageComparison` avec l’un des noms ci-dessus.
