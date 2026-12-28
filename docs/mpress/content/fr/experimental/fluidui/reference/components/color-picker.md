---
title: "Sélecteur de couleur"
description: "Un sélecteur de couleur permet de choisir une couleur dans un carré de saturation et de luminosité ainsi qu’avec un curseur de teinte, avec un champ hexadécimal et un canal alpha facultatif. NewColorPicker renvoie un contrôleur à convertir en élément."
slug: "experimental/fluidui/reference/components/color-picker"
sourcePath: "experimental/fluidui/reference/components/color-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/color-picker-dark.webp?theme=dark" alt="Un sélecteur de couleur avec un carré de saturation violet, un curseur de teinte et un champ hexadécimal affichant 7C3AED, au-dessus de la ligne Accent #7C3AED" width="403" height="408">
<img src="/assets/fluidui/reference/color-picker-light.webp?theme=light" alt="Un sélecteur de couleur avec un carré de saturation violet, un curseur de teinte et un champ hexadécimal affichant 7C3AED, au-dessus de la ligne Accent #7C3AED" width="403" height="408">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

```go
func colorPickerExample() fluidui.Element {
	status := fluidui.NewText("Accent #7C3AED", fluidui.TextProps{})
	picker := fluidui.NewColorPicker(fluidui.ColorPickerOptions{
		Color: color.NRGBA{R: 0x7c, G: 0x3a, B: 0xed, A: 0xff},
		OnCommit: func(c color.NRGBA) {
			status.Widget.Text = fmt.Sprintf("Accent #%02X%02X%02X", c.R, c.G, c.B)
		},
	})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		picker.Element("accent"),
		status)
}
```

## API

### NewColorPicker

```go
func NewColorPicker(options ColorPickerOptions) *ColorPicker
```

NewColorPicker est un sélecteur de teinte, de saturation et de valeur doté d’un champ hexadécimal, initialisé avec options.Color. Placez-le dans une arborescence avec Element, ou avec Widgets pour AddTree, puis lisez ou définissez sa couleur avec Color et SetColor.

### ColorPickerOptions

```go
type ColorPickerOptions struct {
	Color              color.NRGBA
	Alpha, Compact     bool
	OnChange, OnCommit func(color.NRGBA)
}
```

ColorPickerOptions configure un sélecteur HSV dessiné par le GPU. Alpha active un dégradé d’opacité et les valeurs hexadécimales à huit chiffres. Compact affiche un échantillon et un champ hexadécimal qui ouvrent le sélecteur dans une fenêtre contextuelle. OnChange signale les modifications en temps réel ; OnCommit signale la fin d’un geste de pointeur, une étape effectuée au clavier ou une modification hexadécimale valide. L’annulation du pointeur rétablit la couleur initiale du geste sans la valider.

### ColorPicker

```go
type ColorPicker struct {
	// contains filtered or unexported fields
}
```

ColorPicker représente l’état indépendant du moteur de rendu d’un sélecteur monté. Widgets le lie à une seule arborescence d’interface utilisateur. Toutes les méthodes et tous les rappels utilisent la goroutine de cette interface.

#### Méthodes

```go
func (p *ColorPicker) BindValue(r Ref[string]) (unbind func(), err error)
```

BindValue établit une liaison bidirectionnelle entre le sélecteur et r sous forme de couleur hexadécimale, comme Element.BindValue le fait pour un contrôle. Un sélecteur n’est pas un Element : il accède à l’arborescence par l’intermédiaire de Widgets ; appelez donc cette méthode après leur enregistrement, sur le thread de l’interface utilisateur. Une valeur vide laisse la couleur inchangée.

```go
func (p *ColorPicker) Color() color.NRGBA
```

```go
func (p *ColorPicker) Element(id string) Element
```

Element représente le sélecteur sous forme d’élément à placer dans une arborescence comme n’importe quel autre, avec id comme ID ; le sélecteur se lie à l’interface utilisateur à laquelle l’arborescence est ajoutée. Comme Widgets, il ne peut être associé qu’à une seule arborescence montée à la fois.

```go
func (p *ColorPicker) Open()
```

Open affiche la fenêtre contextuelle d’un sélecteur Compact sous son échantillon, ou la ferme.

```go
func (p *ColorPicker) SetColor(value color.NRGBA)
```

SetColor met à jour le sélecteur sans appeler les rappels. Les couleurs achromatiques conservent la dernière teinte, si bien qu’un glissement passant par le blanc ou le noir ne la réinitialise pas.

```go
func (p *ColorPicker) Widgets(app *UI, id, parent string) []*Widget
```

Widgets renvoie des définitions dans lesquelles les parents précèdent les enfants pour AddTree ou Replace. Le premier widget est un conteneur flexible dont l’appelant peut modifier la position ou la largeur. Ne liez chaque instance de ColorPicker qu’à une seule arborescence montée à la fois.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewColorPicker` avec l’un des noms ci-dessus.
