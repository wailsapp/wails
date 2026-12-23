---
title: "Démarrage rapide"
description: "Construisez l’application fluid-starter étape par étape : une application Wails, une fenêtre FluidUI, une disposition, un état et une action."
slug: "experimental/fluidui/first-app"
sourcePath: "experimental/fluidui/first-app.md"
---

Si vous avez déjà écrit une application Wails, vous connaissez l’essentiel. FluidUI change ce qui se trouve dans la fenêtre, pas l’application qui l’entoure. Cette page construit l’application `fluid-starter` étape par étape et explique le rôle de chaque ligne.

`wails3 init -n hello -t fluid-starter` vous fournit le fichier `main.go` terminé. Pour suivre les étapes, videz `main` et ajoutez chaque partie au fil de votre lecture.

## L’application

```go
app := application.New(application.Options{
	Name: "hello",
	Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
})
if err := app.Run(); err != nil {
	log.Fatal(err)
}
```

- `application.New` et `app.Run` sont identiques à ceux de toute application Wails. Les menus, boîtes de dialogue, services et événements fonctionnent comme d’habitude.
- `Assets` n’est pas défini. Une fenêtre FluidUI dessine elle-même ses widgets ; il n’y a donc aucune interface web à servir.
- La ligne `Mac` demande à macOS de quitter lorsque la dernière fenêtre se ferme. Windows et Linux le font déjà.

## Une fenêtre

Avant `app.Run`, demandez une fenêtre :

```go
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "hello", Width: 420, Height: 220,
	Content: window.Content(func() fluidui.Element {
		return fluidui.Text("Who are you?")
	}),
})
```

- `NewFluidUIWindow` remplace `NewWithOptions`. Ses options sont celles que vous connaissez dans `WebviewWindowOptions`, à l’exception de celles qui n’ont de sens que pour une page web.
- `Content` remplace `URL`. Cette fonction renvoie ce que la fenêtre affiche. `window.Content` l’exécute une fois pour chaque fenêtre, avant la première image.
- `fluidui.Text` est un élément : un widget unique, ici une ligne de texte.

Exécutez `wails3 dev` : la fenêtre s’ouvre et affiche la question.

## Une disposition

Remplacez le `Text` par une colonne de trois widgets :

```go
return fluidui.FlexColumn(
	fluidui.Text("Who are you?").FontSize(24).Weight(600),
	fluidui.Input().Placeholder("Your name").Fluid(),
	fluidui.Button("Greet"),
).Padding(24).Gap(12)
```

- Chaque constructeur reçoit ce que le widget affiche et renvoie un `Element`.
- Les méthodes d’un élément définissent son apparence et son comportement, puis le renvoient afin de pouvoir les chaîner. `FontSize` et `Weight` mettent le texte en forme, `Placeholder` fournit l’indication du champ vide et `Fluid` donne au champ la même largeur que la colonne.
- La disposition repose sur flexbox. `FlexColumn` empile ses enfants, `Padding` les éloigne des bords et `Gap` les espace.

Enregistrez : `wails3 dev` reconstruit l’application avec le champ et le bouton.

## État

Le champ ne fait encore rien. En haut de `main`, créez deux propriétés :

```go
name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
```

Liez ensuite le titre et le champ à ces propriétés :

```go
fluidui.Text("").BindText(greeting).FontSize(24).Weight(600),
fluidui.Input().Placeholder("Your name").BindValue(name).Fluid(),
```

- Un `fluidui.Property` contient une valeur, et tout ce qui lui est lié suit cette valeur. Vous pouvez l’utiliser en toute sécurité depuis n’importe quelle goroutine. Votre état reste en Go : il n’y a ni liaisons générées ni code JavaScript à maintenir synchronisé.
- `BindText` est unidirectionnel : lorsque `greeting` change, le titre change aussi. Le texte propre au titre est désormais vide, car la propriété lui en fournit un.
- `BindValue` est bidirectionnel : la saisie modifie `name`, et la définition de `name` modifie le champ.

## Une action

Donnez une action au bouton :

```go
fluidui.Button("Greet").Do(func() error {
	greeting.Set("Hello, " + name.Get())
	return nil
}),
```

- `Do` exécute sa fonction lorsque vous appuyez sur le bouton. Elle s’exécute hors du thread de l’interface utilisateur, une action à la fois dans leur ordre de déclenchement ; elle peut donc être lente sans figer la fenêtre.
- Définir une propriété met à jour tout ce qui lui est lié, depuis une action ou n’importe où ailleurs.
- Toute erreur que vous renvoyez est affichée à l’utilisateur.

Saisissez un nom et appuyez sur **Greet**.

## Le fichier complet

Voici `main.go` tel que `wails3 init` le crée. La fonction qui construit le contenu porte un nom, `hello`, et est transmise à `window.Content` :

<!-- compile: hello -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
	hello := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24).Weight(600),
			fluidui.Input().Placeholder("Your name").BindValue(name).Fluid(),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello, " + name.Get())
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "hello",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hello", Width: 420, Height: 220,
		Content: window.Content(hello),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/greeted-light.webp" dark="/assets/fluidui/greeted-dark.webp" alt="L’application de démarrage après avoir saisi Ada Lovelace et appuyé sur Greet : le titre affiche Hello, Ada Lovelace" expand}

## Modifiez et reconstruisez

Saisissez votre nom, puis remplacez `"Greet"` par `"Say hello"` et enregistrez. `wails3 dev` reconstruit et redémarre l’application, mais votre nom reste dans le champ : la version en cours d’exécution transmet son état à celle qui la remplace. Si la compilation échoue, l’erreur apparaît dans le terminal et l’application reste ouverte jusqu’à ce que vous la corrigiez.

Votre nom est réapparu, car la liaison du champ a donné un nom à sa propriété, et une propriété nommée est conservée. Nommez avec `Named` une propriété à laquelle rien n’est lié, comme dans `fluidui.NewProperty(0).Named("count")`, et elle réapparaîtra également. Si vous modifiez dans le code la valeur initiale d’une propriété, par exemple `""` dans `fluidui.NewProperty("")`, la nouvelle valeur s’affiche à la place. Pour redémarrer sans rien conserver, saisissez `n` et appuyez sur Entrée dans le terminal `wails3 dev`. [Conserver l’état après une reconstruction](/experimental/fluidui/rebuild-state/) fournit le reste des informations.

## Attribuer un ID à un élément

Rien dans cette application ne possède d’ID, et aucun n’est nécessaire. Une fenêtre nomme chaque widget d’après son emplacement, par exemple `@flex1/input1` pour le premier champ de la première colonne. Attribuez un ID à un élément avec `ID` lorsqu’il doit pouvoir être retrouvé :

- par votre code, au moyen de `Focus`, `Lookup`, `ScrollTo` et des autres méthodes de `UI` ;
- par un autre élément : `Trigger`, `CloseTarget` et `For` nomment ce qu’ils ouvrent, ferment ou étiquettent ;
- par un agent d’IA ou un test, qui agit sur les widgets à l’aide de leur ID ;
- après une reconstruction, lorsque vous déplacez l’élément. L’emplacement d’un champ change si vous ajoutez un autre champ au-dessus, et son texte ne réapparaît que s’il possède un ID.

Déclarez les ID comme constantes, afin qu’une faute de frappe provoque un échec de compilation au lieu de ne rien trouver :

```go
const nameField = "name"

fluidui.Input().ID(nameField).Placeholder("Your name").BindValue(name).Fluid()
```

Un ID est unique dans sa fenêtre ; il ne peut être vide ni commencer par `@`.

## Découvrir les autres possibilités

Demandez à Go :

```sh
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.BindValue
go doc github.com/wailsapp/wails/v3/pkg/fluidui/window
```

Ensuite : [Tutoriel : une application de prise de notes](/tutorials/05-notes-fluidui/) ou, pour découvrir d’abord les concepts, [Fonctionnement de FluidUI](/experimental/fluidui/how-it-works/).
