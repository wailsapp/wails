---
title: "Arrière-plans"
description: "Appliquez à n’importe quel conteneur une couleur, un dégradé ou une image, depuis Go ou une vue JSON, avec des couleurs de thème qui s’adaptent aux modes clair et sombre"
slug: "experimental/fluidui/backgrounds"
sourcePath: "experimental/fluidui/backgrounds.md"
---

Tout élément peut avoir derrière lui une couleur, un dégradé ou une image, en une seule ligne :

<!-- compile: note -->
```go
func note() fluidui.Element {
	return fluidui.Card(fluidui.Text("Notes")).Background(fluidui.Solid(fluidui.ColorMuted)).Radius(12)
}
```

@image{light="/assets/fluidui/bg-note-light.webp" dark="/assets/fluidui/bg-note-dark.webp" alt="Une carte sur fond de couleur atténuée" expand}

@note{type="caution" title="Expérimental"}
FluidUI est une fonctionnalité expérimentale facultative. [Activez-la](/experimental/fluidui/#turn-it-on) avant de suivre cette page.
@end

`Background` gère le rendu, pas la mise en page : il ne modifie pas la taille d’un élément. `Fill` est le modificateur de mise en page et n’a aucun rapport avec ceci.

Sur un `Card`, `Dialog`, `Sheet`, `Popover` ou `HoverCard`, `Background` remplace uniquement le remplissage. La bordure, l’ombre et les coins de l’apparence sont conservés et s’adaptent à tout changement d’apparence ou de thème.

## Un programme complet

Voici une application complète avec deux arrière-plans, une couleur de thème sur une carte et un dégradé sur une bannière :

<!-- compile: background -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Card(fluidui.Text("A note").Weight(600)).Background(fluidui.Solid(fluidui.ColorMuted)).Radius(12),
			fluidui.FlexColumn().Height(fluidui.Px(120)).Fluid().Radius(16).
				Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.RGB(0x7c3aed))).Shadow(fluidui.Elevation(2)...),
		).Padding(24).Gap(16)
	}

	app := application.New(application.Options{
		Name: "background",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "background", Width: 420, Height: 320,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/bg-background-light.webp" dark="/assets/fluidui/bg-background-dark.webp" alt="Le programme complet en cours d’exécution : une carte dans la couleur atténuée du thème et une bannière avec un dégradé allant de la couleur principale au violet, avec une ombre" expand}

### Les fonctions de remplissage

`fluidui.Solid` définit une couleur, `fluidui.LinearFill` un dégradé selon un angle CSS et `fluidui.RadialFill` un dégradé partant du centre. `fluidui.BitmapFill` recouvre la boîte avec une image, tandis que `fluidui.TileFill` répète une image ; dans les deux cas, l’image peut être superposée à une couleur avec `Over`. `Background`, `Radius`, `Border` et `Shadow` fonctionnent dans n’importe quel ordre et aucun ne modifie la mise en page. `fluidui.ColorPrimary` et les autres couleurs de thème s’adaptent aux modes clair et sombre, y compris lorsqu’elles servent de points d’arrêt dans un dégradé. Un `Background` sur un `Card` ou un `Dialog` remplace son remplissage ; l’apparence conserve sa bordure, son ombre et ses coins, sauf si vous les définissez également. Les enfants ne sont pas découpés selon les coins arrondis, sauf si vous appelez `ClipContent`.

### Exécuter tous les exemples

Pour afficher tout le contenu de cette page dans une même fenêtre, exécutez ceci depuis `v3` :

```sh
go run ./internal/fluidui/examples/backgrounds
```

## Couleurs

`fluidui.Solid` accepte n’importe quel `color.Color` ou une couleur de thème, qui s’adapte au thème :

<!-- compile: solid -->
```go
func solid() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(80, 80).Background(fluidui.Solid(fluidui.RGB(0x1e3a8a))),
		fluidui.FlexColumn().Size(80, 80).Background(fluidui.Solid(fluidui.ColorPrimary)),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-solid-light.webp" dark="/assets/fluidui/bg-solid-dark.webp" alt="Deux boîtes, l’une avec sa propre couleur et l’autre avec la couleur principale du thème" expand}

Une couleur de thème est recherchée à chaque rendu : vous n’avez donc aucun code à écrire pour les modes clair et sombre. Il en existe une pour chacun des éléments suivants : `ColorBackground`, `ColorForeground`, `ColorCard`, `ColorPopover`, `ColorPrimary`, `ColorSecondary`, `ColorMuted`, `ColorMutedForeground`, `ColorAccent`, `ColorDestructive`, `ColorBorder` et `ColorSidebar`. Une valeur extraite d’un thème dans Go, telle que `theme.Primary`, est une couleur ordinaire qui reste inchangée.

## Dégradés

`fluidui.LinearFill` accepte un angle en degrés CSS : 0 va vers le haut, 90 vers la droite et 180 vers le bas. `fluidui.RadialFill` est l’ellipse CSS par défaut partant du centre. Les deux acceptent de deux à huit couleurs réparties uniformément, et les couleurs de thème peuvent servir de points d’arrêt :

<!-- compile: gradients -->
```go
func gradients() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(160, 80).Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.RGB(0x7c3aed))),
		fluidui.FlexColumn().Size(160, 80).Background(fluidui.RadialFill(fluidui.RGB(0xfde68a), fluidui.RGB(0xf97316))),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-gradients-light.webp" dark="/assets/fluidui/bg-gradients-dark.webp" alt="Un dégradé linéaire allant de la couleur principale au violet et un dégradé radial partant de l’ambre" expand}

### Points d’arrêt du dégradé

`fluidui.Stop` place une couleur à une position comprise entre 0 et 1 ; les couleurs qui l’entourent sont espacées selon les règles CSS. Deux points d’arrêt au même emplacement créent une limite nette :

<!-- compile: stops -->
```go
func stops() fluidui.Element {
	return fluidui.FlexColumn().Size(240, 40).Background(fluidui.LinearFill(90,
		fluidui.RGB(0x0ea5e9), fluidui.Stop(.4, fluidui.RGB(0x0ea5e9)), fluidui.Stop(.4, fluidui.ColorAccent), fluidui.ColorAccent))
}
```

@image{light="/assets/fluidui/bg-stops-light.webp" dark="/assets/fluidui/bg-stops-dark.webp" alt="Une barre de progression dessinée avec des points d’arrêt de dégradé" expand}

Pour tout autre cas, définissez vous-même `fluidui.Paint{Gradient: &fluidui.Gradient{...}}`. `fluidui.Gradient` peut commencer et finir n’importe où dans la boîte, et son type `CircleGradient` forme un véritable cercle dans une boîte de n’importe quelle forme.

## Images

`fluidui.BitmapFill` recouvre la boîte avec une image centrée et recadrée pour conserver ses proportions, ce qui convient à une photo. `fluidui.TileFill` répète une image à sa taille naturelle, ce qui convient à un motif. Chargez une image matricielle une seule fois et partagez-la :

<!-- compile: setup -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

var photo, paper *fluidui.Bitmap

func main() {
	var err error
	if photo, err = fluidui.LoadBitmap("photo.jpg"); err != nil {
		log.Fatal(err)
	}
	if paper, err = fluidui.LoadBitmap("paper.png"); err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Backgrounds",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Backgrounds", Width: 720, Height: 480,
		Content: window.Content(images),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

<!-- compile: images -->
```go
func images() fluidui.Element {
	return fluidui.FlexRow(
		fluidui.FlexColumn().Size(240, 160).Background(fluidui.BitmapFill(photo)).Radius(16),
		fluidui.FlexColumn().Size(240, 160).Background(fluidui.TileFill(paper)),
	).Gap(8)
}
```

@image{light="/assets/fluidui/bg-images-light.webp" dark="/assets/fluidui/bg-images-dark.webp" alt="Une photo recouvrant une boîte aux coins arrondis et un motif de papier répété dans une autre boîte" expand}

### Ajustement, répétition et position

`Fit` accepte le même `fluidui.ImageFit` qu’une image, `Repeat` accepte `fluidui.Repeat`, `fluidui.RepeatX`, `fluidui.RepeatY` ou `fluidui.NoRepeat`, et `Position` positionne l’image comme le font les pourcentages CSS, de 0,0 en haut à gauche à 1,1 en bas à droite. Chacune renvoie un nouveau rendu, ce qui permet d’utiliser une même image matricielle de nombreuses façons :

<!-- compile: placed -->
```go
func placed() fluidui.Element {
	return fluidui.FlexColumn().Size(320, 80).Background(fluidui.BitmapFill(photo).Position(.5, 0))
}
```

@image{light="/assets/fluidui/bg-placed-light.webp" dark="/assets/fluidui/bg-placed-dark.webp" alt="Une bannière montrant le haut de la photo" expand}

<!-- compile: band -->
```go
func band() fluidui.Element {
	return fluidui.FlexColumn().Size(320, 80).Background(fluidui.TileFill(paper).Repeat(fluidui.RepeatX))
}
```

@image{light="/assets/fluidui/bg-band-light.webp" dark="/assets/fluidui/bg-band-dark.webp" alt="Le motif de papier répété uniquement sur une bande" expand}

### Images intégrées à l’application

`fluidui.LoadBitmap` lit un fichier lors de l’exécution de l’application ; ce fichier doit donc être distribué à ses côtés. Pour intégrer plutôt les images à l’application, incorporez-les avec le paquet Go `embed` et décodez-les avec `fluidui.DecodeBitmap`, qui accepte tout lecteur. Les images se trouvent alors dans le binaire, où qu’il soit déplacé :

<!-- compile: embedded -->
```go
package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// pictures is the images folder beside this file, built into the application.
//
//go:embed images
var pictures embed.FS

// picture decodes one of them. PNG, JPEG and GIF need nothing more.
func picture(name string) *fluidui.Bitmap {
	file, err := pictures.Open("images/" + name)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	bitmap, err := fluidui.DecodeBitmap(file)
	if err != nil {
		log.Fatalf("%s: %v", name, err)
	}
	return bitmap
}

func main() {
	photo, paper := picture("photo.jpg"), picture("paper.png")
	content := func() fluidui.Element {
		return fluidui.FlexRow(
			fluidui.FlexColumn().Size(240, 160).Background(fluidui.BitmapFill(photo)).Radius(16),
			fluidui.FlexColumn().Size(240, 160).Background(fluidui.TileFill(paper)),
		).Gap(8).Padding(24)
	}
	app := application.New(application.Options{
		Name: "Embedded",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Embedded", Width: 560, Height: 240,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Décodez chaque image une seule fois, comme ici, puis partagez l’image matricielle. Un `Background` qui la désigne n’entraîne aucun coût supplémentaire. Les images d’une vue sont intégrées pour vous. Consultez [Dans une vue](#dans-une-vue).

### Mode de rendu des images

Avec `fluidui.ImageNone`, qu’utilise `TileFill`, un pixel logique correspond à un pixel de l’image. Lorsqu’une grande image est placée dans une petite boîte, seule la réduction nécessaire à cette boîte est téléversée, une seule fois : l’image reste donc stable et son coût correspond à celui de la boîte. Une image matricielle est rendue à la taille à laquelle la boîte l’affiche. Les réductions sont créées lors de leur première utilisation, puis conservées.

## Calques

Comme en CSS, un rendu contient une couleur, un dégradé par-dessus et une image au-dessus des deux. `Over` superpose un rendu à un autre, de sorte qu’une image ou un point d’arrêt transparent laisse apparaître ce qui se trouve dessous :

<!-- compile: layers -->
```go
func layers() fluidui.Element {
	scrim := fluidui.LinearFill(180, color.NRGBA{}, color.NRGBA{A: 180})
	return fluidui.FlexColumn(fluidui.Text("Welcome")).Size(320, 120).Padding(16).
		Background(fluidui.BitmapFill(paper).Over(scrim.Over(fluidui.Solid(fluidui.ColorCard)))).Radius(16)
}
```

@image{light="/assets/fluidui/bg-layers-light.webp" dark="/assets/fluidui/bg-layers-dark.webp" alt="Une image superposée à une couleur, sur plusieurs calques" expand}

## Bordure, ombre et rayon

`Border` et `Shadow` s’emploient avec `Background` et `Radius`, dans n’importe quel ordre. Une bordure accepte un rendu : elle peut donc utiliser un dégradé, mais pas une image. Si une image est fournie, `AddTree` renvoie une erreur qui l’indique. `fluidui.Elevation` crée une ombre à partir d’un niveau. Sur un widget qui dessine un panneau, chacun remplace la partie correspondante du panneau et laisse le reste à l’apparence.

<!-- compile: framed -->
```go
func framed() fluidui.Element {
	return fluidui.FlexColumn().Size(200, 120).
		Radius(14).
		Background(fluidui.Solid(fluidui.ColorCard)).
		Border(1, fluidui.Solid(fluidui.ColorBorder)).
		Shadow(fluidui.Elevation(2)...)
}
```

@image{light="/assets/fluidui/bg-framed-light.webp" dark="/assets/fluidui/bg-framed-dark.webp" alt="Une carte avec sa propre bordure, sa propre ombre et ses propres coins arrondis" expand}

`WithSurface` définit un `fluidui.SurfaceStyle` entier en une seule fois et remplace ce qui s’y trouvait, y compris le panneau de l’apparence.

## Découper les enfants selon les coins

Rien n’est découpé sans demande explicite. `ClipContent` maintient les enfants d’un élément à l’intérieur de sa boîte arrondie, afin qu’une image ou un enfant bord à bord s’arrête aux coins :

<!-- compile: clipped -->
```go
func clipped() fluidui.Element {
	return fluidui.Card(
		fluidui.Image(photo).Fit(fluidui.ImageCover).Fluid().Height(fluidui.Px(120)),
		fluidui.Text("A long way down"),
	).Padding(0).ClipContent()
}
```

@image{light="/assets/fluidui/bg-clipped-light.webp" dark="/assets/fluidui/bg-clipped-dark.webp" alt="Une photo découpée selon les coins arrondis de sa carte, au-dessus d’une légende" expand}

Les coins sont ceux définis par le `Radius` de l’élément ou ceux du panneau dessiné par son apparence. Les enfants s’arrêtent à l’intérieur de la bordure, qui reste ainsi intacte, tandis que l’ombre propre à l’élément reste à l’extérieur de la zone de découpe. Un clic dans la partie découpée n’atteint pas l’enfant. La mise en page ne change pas et un enfant qui ouvre une superposition continue de l’ouvrir au-dessus de tout le reste.

## Dans une vue

Dans une vue JSON, `background` accepte les mêmes valeurs que son équivalent CSS pour les couleurs, `linear-gradient(...)`, `radial-gradient(...)` et `url(file)` :

<!-- view: gradient -->
```json
{ "id": "banner", "type": "column", "style": {
  "height": "120px", "border-radius": "12px",
  "background": "linear-gradient(135deg, var(--w-accent), #7c3aed)"
} }
```

### Images dans une vue

`url(file)` désigne un fichier du dossier de la vue. Placez les images dans le dossier
`views/assets` du projet et référencez-les sous la forme `url(assets/photo.jpg)`. Ce dossier est intégré avec
les vues, de sorte que les images figurent également dans l’application compilée. Les fichiers PNG, JPEG et GIF placés directement à côté des
vues sont eux aussi inclus. Une image située ailleurs peut s’afficher pendant que vous travaillez sur la vue, mais elle
n’est pas incluse dans le binaire.

### Taille, répétition et position

Une image se comporte comme en CSS : elle est placée à sa taille naturelle depuis le coin supérieur gauche et se répète. Une photo nécessite donc `background-size` :

<!-- view: photo -->
```json
{ "id": "hero", "type": "column", "style": {
  "height": "200px",
  "background": "url(assets/photo.jpg)",
  "background-size": "cover",
  "background-repeat": "no-repeat",
  "background-position": "center"
} }
```

| Propriété | Valeurs |
| --- | --- |
| `background` | Une couleur, un dégradé, `url(file)` ou plusieurs couches de ces éléments |
| `background-color` | Une couleur, sous le contenu de `background` |
| `background-size` | `auto`, `cover`, `contain` ou `100% 100%` |
| `background-repeat` | `repeat`, `no-repeat`, `repeat-x` ou `repeat-y` |
| `background-position` | Des mots-clés ou des pourcentages, comme `center`, `top left` ou `50% 25%` |
| `overflow` | `hidden` ou `clip` maintient les enfants à l’intérieur de la boîte arrondie, comme le fait `ClipContent`. La valeur par défaut est `visible` |

### Couches et dégradés

Les couches sont interprétées comme en CSS, avec une couleur dans la dernière. Une image se place au-dessus d’un dégradé :

<!-- view: layers -->
```json
{ "id": "layered", "type": "column", "style": {
  "height": "120px",
  "background": "url(assets/leaf.png), var(--w-surface) linear-gradient(90deg, #7c3aed88, #7c3aed00)"
} }
```

Les angles des dégradés utilisent `deg`, `grad`, `rad` ou `turn`, ou encore `to right`, `to top left` et autres valeurs similaires. Les positions des points d’arrêt sont des pourcentages compris entre 0 % et 100 %. Les dégradés radiaux acceptent `circle` ou `ellipse`, ainsi que `at` avec une position. `conic-gradient`, `repeating-linear-gradient`, les points d’arrêt en pixels et les tailles comme `closest-side` ne sont pas dessinés, et toute vue qui en utilise un le signale.

### Jetons de thème

Les jetons de thème sont utilisables partout où une couleur l’est et suivent les changements de thème, y compris dans les points d’arrêt des dégradés. Ils fonctionnent aussi bien depuis une ligne de liste ou une liaison que depuis le fichier :

| Jeton | Couleurs |
| --- | --- |
| `--w-bg` | l’arrière-plan de la page |
| `--w-surface` | l’arrière-plan d’une carte ou d’un panneau |
| `--w-surface-2` | l’arrière-plan plus discret d’un panneau, l’arrière-plan atténué |
| `--w-text` | texte |
| `--w-muted`, `--w-muted-foreground` | texte plus discret, tel que le dessine la propriété `muted` d’un texte |
| `--w-accent` | la couleur de la marque |
| `--w-border` | bordures et traits de séparation |
| `--w-danger` | erreurs et actions irréversibles |

`--w-muted` est une couleur de texte : un arrière-plan de cette couleur ne se distingue donc pas du texte qui le recouvre. Utilisez plutôt `--w-surface-2`, comme le suggère `wails3 edit check`.

### Cartes et fichiers image

Une vue suit la même règle sur un `card`, un `dialog` ou un `sheet` : `background` remplace le remplissage, tandis que la bordure, l’ombre et les coins proviennent du thème visuel, sauf indication contraire de `border`, `box-shadow` ou `border-radius`. Pour faire défiler ce qui dépasse, utilisez un composant `scroll` : `overflow` se contente de découper.

Un `url` trouve son fichier comme le fait la propriété `src` d’un composant image : à côté de la vue ou dans `assets/`. Il est intégré à l’application de la même manière, un `wails3 dev` en cours d’exécution affiche immédiatement toute sauvegarde du fichier, et un fichier introuvable est signalé avec le même message, sur `background`. Ce qui se trouve sous une image manquante est tout de même dessiné.

## Ce qu’un arrière-plan ne fait pas

- **Les enfants ne sont pas découpés.** Un enfant qui atteint un coin arrondi se dessine par-dessus, sauf si l’élément possède `ClipContent`.
- **Les contrôles acceptent des couleurs.** Un bouton, un champ de saisie ou un contrôle similaire dessine son propre remplissage ; une vue signale donc tout dégradé ou toute image appliqué à un tel contrôle et demande de l’entourer d’un conteneur. En Go, un `Background` placé sur un tel contrôle se trouve sous le remplissage qu’il dessine.
- **Une image par rendu.** Une interpolation entre deux images fait disparaître progressivement la première, affiche à mi-parcours la couleur et le dégradé situés sous les images, puis fait apparaître progressivement la suivante. Un instantané enregistré de l’interpolation conserve l’ajustement et la position d’une image, mais pas ses pixels.
- **Les fenêtres FluidUI dessinent l’ensemble.** Avec le moteur de rendu CPU de FluidUI, un dégradé est entièrement dessiné, mais une image ne l’est qu’une seule fois, sans répétition.

Suite : [Mouvement](/experimental/fluidui/motion/).
