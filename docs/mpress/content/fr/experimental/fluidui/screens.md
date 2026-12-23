---
title: "Écrans et navigation"
description: "Plusieurs écrans dans une même fenêtre FluidUI, avec une barre latérale, des boutons Précédent et Suivant, et l’état de chaque écran conservé."
slug: "experimental/fluidui/screens"
sourcePath: "experimental/fluidui/screens.md"
---

Une application FluidUI comportant plusieurs écrans n’a pas besoin de plusieurs fenêtres. `fluidui.Pages`
contient les écrans et les affiche un par un, tandis qu’un `fluidui.Nav` indique lequel afficher.

## Pages et Nav

```go
nav := fluidui.NewNav("home")

fluidui.Pages(nav).
	Page("home", fluidui.Text("Welcome back.")).
	Page("settings", fluidui.Input().Placeholder("Your name"))
```

- `NewNav("home")` démarre sur la page appelée `"home"`. Ce nom n’est pas l’ID d’un élément. Il
  correspond au premier argument d’un `Page`.
- `Page` ajoute un écran : d’abord son nom, puis ce qu’il affiche.
- Un nom qui ne correspond à aucune page est signalé comme une erreur, et l’écran reste inchangé.

## Accéder à un écran

Appelez `Set` avec le nom d’une page, depuis un gestionnaire ou une action :

```go
fluidui.Button("Settings").OnClick(func() { nav.Set("settings") })
```

Un `Nav` conserve un historique, comme un navigateur web. `Back` et `Forward` permettent de le parcourir, tandis que
`CanBack` et `CanForward` indiquent si ces opérations auraient un effet. Définir la page sur laquelle vous vous trouvez
déjà n’ajoute rien à l’historique.

`CanBack` est une méthode qui renvoie un `bool`. Pour désactiver un bouton lorsqu’il n’y a nulle part où
aller, transformez-le avec `fluidui.Computed` en une valeur qui suit le `Nav` :

```go
canBack := fluidui.Computed(nav, func(string) bool { return nav.CanBack() })

fluidui.Button("Back").OnClick(nav.Back).BindEnabled(canBack)
```

## Une barre latérale ou des onglets

Un `Nav` contient une chaîne ; un widget qui sélectionne une chaîne peut donc le piloter. Liez-y une barre latérale
avec `BindValue` et attribuez à chaque élément le nom d’une page :

```go
fluidui.NewSidebar(fluidui.SidebarOptions{
	Items: []fluidui.SidebarItem{
		{Value: "home", Text: "Home"},
		{Value: "settings", Text: "Settings"},
	},
	Active: "home",
}).BindValue(nav)
```

La liaison fonctionne dans les deux sens : sélectionner un élément change la page, et `nav.Back` déplace
la surbrillance.

Pour les onglets, `fluidui.Tabs` contient lui-même les écrans et n’a donc pas besoin de `Pages` :

```go
fluidui.Tabs().
	Tab("home", "Home", fluidui.Text("Welcome back.")).
	Tab("settings", "Settings", fluidui.Input().Placeholder("Your name")).
	BindValue(nav)
```

## Ce que conserve un écran

`Pages` construit tous les écrans à l’ouverture de la fenêtre et masque ceux qui ne sont pas actifs. Ainsi,
ce qu’une personne a saisi, sélectionné ou fait défiler est toujours là à son retour, et le focus
revient à son emplacement précédent. Il n’y a rien à enregistrer ni à restaurer.

## Revenir en haut

Vous souhaitez parfois le comportement inverse : un écran doit alors revenir en haut à chaque affichage. Attribuez à chaque
écran une [zone de défilement](/experimental/fluidui/layout/#scrolling) dotée d’un ID, observez le `Nav`,
puis appelez `ScrollTo` sur le `*fluidui.UI` de la fenêtre.

`window.WithView` vous fournit le `UI` à l’ouverture de la fenêtre :

```go
var screen *fluidui.UI

window.Content(content, window.WithView(func(v *window.View) { screen = v.UI }))
```

`Watch` s’exécute sur la goroutine qui a changé la page, quelle qu’elle soit, tandis que les widgets appartiennent au thread de l’interface utilisateur.
`Post` y exécute l’appel :

```go
nav.Watch(func(place string) {
	if screen != nil {
		screen.Post(func() { _ = screen.ScrollTo(place+"-scroll", 0, 0) })
	}
})
```

`screen` est défini une fois les widgets de la fenêtre construits, mais le `Nav` peut changer auparavant,
par exemple lorsque `wails3 dev` vous replace sur la page que vous consultiez. D’où cette vérification.

`ScrollToSmooth` accepte les mêmes arguments, mais effectue à la place un défilement fluide jusqu’à cette position.

## Le programme complet

Trois écrans, une barre latérale et des boutons Précédent et Suivant. Chaque écran revient en haut :

<!-- compile: screens -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// The names of the pages. A scroll area's ID is its page's name and "-scroll".
const (
	homePage     = "home"
	booksPage    = "books"
	settingsPage = "settings"
)

// screen is the window's UI, which ScrollTo is called on.
var screen *fluidui.UI

// page is one screen: a title over its content, in a scroll area of its own.
func page(name, title string, children ...fluidui.Element) fluidui.Element {
	body := append([]fluidui.Element{fluidui.Text(title).FontSize(24).Weight(600)}, children...)
	return fluidui.ScrollArea(
		fluidui.FlexColumn(body...).Gap(12).Padding(24).Fluid(),
	).ID(name + "-scroll").Fill()
}

func content() fluidui.Element {
	nav := fluidui.NewNav(homePage)
	nav.Watch(func(place string) {
		if screen != nil { // not yet set while the window is being built
			screen.Post(func() { _ = screen.ScrollTo(place+"-scroll", 0, 0) })
		}
	})
	canBack := fluidui.Computed(nav, func(string) bool { return nav.CanBack() })
	canForward := fluidui.Computed(nav, func(string) bool { return nav.CanForward() })

	var books []fluidui.Element
	for i := range 30 {
		books = append(books, fluidui.Text(fmt.Sprintf("Book %d", i+1)))
	}

	home := page(homePage, "Home",
		fluidui.Text("Welcome back."),
		fluidui.Button("Browse books").OnClick(func() { nav.Set(booksPage) }),
	)
	library := page(booksPage, "Books", books...)
	settings := page(settingsPage, "Settings",
		fluidui.Input().Placeholder("Your name").Fluid(),
	)

	return fluidui.FlexRow(
		fluidui.NewSidebar(fluidui.SidebarOptions{
			Items: []fluidui.SidebarItem{
				{Value: homePage, Text: "Home"},
				{Value: booksPage, Text: "Books"},
				{Value: settingsPage, Text: "Settings"},
			},
			Active: homePage,
		}).BindValue(nav),
		fluidui.FlexColumn(
			fluidui.FlexRow(
				fluidui.Button("Back").Variant(fluidui.Outline).OnClick(nav.Back).BindEnabled(canBack),
				fluidui.Button("Forward").Variant(fluidui.Outline).OnClick(nav.Forward).BindEnabled(canForward),
			).Gap(8).Padding(12),
			fluidui.Pages(nav).
				Page(homePage, home).
				Page(booksPage, library).
				Page(settingsPage, settings),
		).Grow(1),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Screens",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Screens", Width: 800, Height: 500,
		Content: window.Content(content, window.WithView(func(v *window.View) { screen = v.UI })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Le `Nav` est créé dans `content`, qui s’exécute une fois pour chaque fenêtre ; chaque fenêtre possède donc son
propre historique. `screen` contient le `UI` d’une fenêtre : si vous en ouvrez plusieurs, conservez-en un pour chacune.

Pour passer d’un écran à l’autre avec une animation dans laquelle une carte d’un écran s’agrandit pour devenir un en-tête
sur le suivant, consultez [Passer d’un écran à l’autre](/experimental/fluidui/motion/scenes/). Pour conserver
l’écran actuel pendant que vous travaillez sur le code, consultez
[Conserver l’état après une reconstruction](/experimental/fluidui/rebuild-state/).

Suivant : [Vos propres composants](/experimental/fluidui/components-in-go/).
