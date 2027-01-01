---
title: "Fonctionnement de FluidUI"
description: "Le modèle mental : les éléments, la fonction de contenu, l’état et les liaisons, les ID, les threads et ce qu’une reconstruction conserve."
slug: "experimental/fluidui/how-it-works"
sourcePath: "experimental/fluidui/how-it-works.md"
---

Cette page explique les principes d’une application FluidUI. Il ne s’agit pas d’une procédure. Lisez-la après le [Démarrage rapide](/experimental/fluidui/first-app/), lorsque vous souhaitez comprendre pourquoi le code se présente ainsi.

## Une fenêtre est une arborescence d’éléments

Vous décrivez une fenêtre sous la forme d’une arborescence. Chaque nœud est un `fluidui.Element`, que vous créez en appelant une fonction :

```go
fluidui.FlexColumn(
	fluidui.Text("Settings").FontSize(24),
	fluidui.FlexRow(
		fluidui.Button("Cancel").Variant(fluidui.Outline),
		fluidui.Button("Save"),
	).Gap(8),
).Padding(24).Gap(12)
```

Une méthode d’un élément, telle que `Padding` ou `Variant`, en définit une caractéristique et renvoie l’élément, ce qui permet de chaîner les appels. La mise en page utilise flexbox : consultez [Mise en page](/experimental/fluidui/layout/).

Un composant que vous créez est une fonction qui renvoie un élément. Consultez [Vos propres composants](/experimental/fluidui/components-in-go/).

## Deux façons de créer un élément

De nombreux widgets possèdent un nom court et un nom `New`.

```go
fluidui.Button("Save").Variant(fluidui.Outline).OnClick(save)
fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: save})
```

- Le **nom court** reçoit ce que le widget affiche, puis vous ajoutez le reste à l’aide de méthodes chaînées. Les guides utilisent ce style.
- Le nom **`New`** reçoit une structure de propriétés ou d’options. Les pages de [composants](/experimental/fluidui/reference/components/) utilisent ce style, et certains widgets plus complexes, tels que `NewDataTable`, n’existent que sous cette forme.

Les deux formes renvoient un `Element`, acceptent les mêmes méthodes et peuvent être combinées dans une même arborescence.

## La fonction de contenu ne s’exécute qu’une fois

`window.Content` reçoit une fonction qui renvoie l’arborescence. FluidUI l’appelle **une seule fois pour chaque fenêtre**, lors de son ouverture. Ce n’est pas une fonction de rendu : la modification d’une valeur ne la rappelle pas et aucune ancienne arborescence n’est comparée à une nouvelle.

Ce que la fonction renvoie devient de véritables widgets, qui restent en place. Chacun conserve son propre état, par exemple le texte d’un champ ou la position de défilement d’une liste. Pour modifier ce que la fenêtre affiche, changez une valeur à laquelle un widget est lié. Les méthodes d’un élément servent à le construire ; appelez-les donc avant de l’ajouter à la fenêtre.

Une liste est l’un des endroits où votre code s’exécute de nouveau. `fluidui.List` appelle votre fonction de ligne pour chaque ligne qui devient visible ou qui change. Consultez [Listes, formulaires et données](/experimental/fluidui/notes-app/).

## L’état réside dans les propriétés

Un `fluidui.Property` contient une valeur. Une **liaison** relie une propriété à une caractéristique d’un widget : lorsque la propriété change, ce widget se met à jour sur place.

```go
name := fluidui.NewProperty("")

fluidui.Input().BindValue(name) // both ways: typing sets name, and setting name fills the field
fluidui.Text("").BindText(name) // one way: the text follows name
```

Créez les propriétés en dehors de la fonction de contenu, ou à l’intérieur si seule cette fenêtre les utilise. Une propriété à laquelle deux fenêtres sont liées constitue une valeur unique : les deux fenêtres suivent donc ses changements.

`Set` ne fait rien si la nouvelle valeur est égale à l’ancienne. Ne modifiez donc pas la cible d’un pointeur ou le contenu d’une map avant de lui appliquer de nouveau `Set` : aucune notification ne sera envoyée. Créez une copie modifiée et appliquez-lui `Set`. Une slice obtenue avec `Get` est une copie de la slice ; vous pouvez donc y ajouter des éléments, puis appliquer `Set` au résultat.

[État et liaison](/experimental/fluidui/state/) présente les autres liaisons ainsi que les valeurs calculées à partir d’autres valeurs.

## ID

La plupart des éléments n’ont pas besoin d’ID. FluidUI nomme chaque widget d’après sa position dans l’arborescence. Attribuez un ID à un élément avec `.ID(...)` lorsqu’un acteur doit pouvoir le retrouver : votre code, un autre élément (par exemple un bouton qui ouvre une boîte de dialogue), un test ou un agent d’IA.

```go
const nameField = "name"

fluidui.Input().ID(nameField).Placeholder("Your name")
```

Les ID sont uniques au sein d’une fenêtre.

## Actions et threads

Une fenêtre possède un **thread d’interface utilisateur**, qui assure l’affichage et traite les entrées. Il existe deux façons de réagir à un widget, et elles s’exécutent dans des contextes différents.

| Ce que vous écrivez | Où cela s’exécute | Utilisation |
| --- | --- | --- |
| `OnClick`, `OnChange` | Sur le thread d’interface utilisateur | Opérations rapides, telles que définir une propriété ou déplacer le focus |
| `Do`, `DoWith` | En dehors du thread d’interface utilisateur, une action à la fois pour chaque fenêtre, dans l’ordre | Toute opération susceptible d’être lente ou d’échouer : accès aux fichiers, au réseau ou à une base de données |

Un `OnClick` lent bloque la fenêtre. Une action lente ne la bloque pas, mais les actions suivantes attendent. Toute erreur renvoyée par une action est présentée à l’utilisateur.

```go
fluidui.Button("Clear").OnClick(func() { name.Set("") })
fluidui.Button("Save").DoWith(fluidui.With(name, save))
```

`DoWith` transmet à votre fonction la valeur telle qu’elle était au moment où l’utilisateur a appuyé sur le bouton. Ici, `save` est un `func(string) error`.

La définition d’une propriété est sûre depuis n’importe quelle goroutine : une action ou l’une de vos propres goroutines peut donc simplement appeler `Set`. Les appels portant sur la fenêtre elle-même, tels que `Focus`, doivent s’exécuter sur le thread d’interface utilisateur. Depuis tout autre contexte, transmettez-les à `Post`, comme l’illustre la section suivante. Consultez [Événements et actions](/experimental/fluidui/events/).

## Element, Widget et UI

Trois noms apparaissent dans l’API. Vous aurez principalement besoin du premier.

- Un **`Element`** décrit ce qui doit être créé. Vous construisez l’arborescence à partir de ces objets.
- Un **`Widget`** est le contrôle actif qui se trouve derrière un élément. Il est public, mais pas stable ; préférez donc les liaisons.
- Une **`UI`** est l’ensemble des widgets actifs d’une fenêtre. Utilisez-la pour agir sur un widget par son ID ou pour exécuter une opération sur le thread d’interface utilisateur.

`window.WithView` vous fournit l’`UI` d’une fenêtre lors de son ouverture :

```go
var ui *fluidui.UI

content := window.Content(build, window.WithView(func(v *window.View) { ui = v.UI }))
```

Plus tard, depuis une action :

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

## Lors d’une reconstruction

Sous `wails3 dev`, l’enregistrement d’un fichier Go construit un nouveau programme et le redémarre. La fonction de contenu s’exécute de nouveau dans ce nouveau programme. Avant de s’arrêter, l’ancien programme transmet son état : les propriétés nommées ainsi que ce qui a été saisi, sélectionné et fait défiler. Lier une propriété lui attribue un nom. Consultez [Conserver l’état entre les reconstructions](/experimental/fluidui/rebuild-state/) pour savoir ce qui est restauré ou non.

## Si vous venez de React, Flutter ou SwiftUI

Le code semble familier — une arborescence construite par des fonctions — mais son comportement est différent.

| Ce à quoi vous pourriez vous attendre | Dans FluidUI |
| --- | --- |
| Une fonction de rendu, `build` ou `body`, qui s’exécute de nouveau lorsque l’état change | La fonction de contenu ne s’exécute qu’une fois pour chaque fenêtre |
| Le framework compare les arborescences et met à jour ce qui diffère | Une liaison met directement à jour son widget |
| Un état déclaré dans un composant | Un `Property` est une valeur Go ordinaire : conservez-la où vous le souhaitez et transmettez-la |
| Des valeurs dérivées recalculées lors d’un rendu | `fluidui.Computed` suit les valeurs qu’il lit |
| Afficher un élément avec un `if` dans l’arborescence | Construisez-le, puis affichez-le ou masquez-le avec `BindVisible` |

Un `if` ou une boucle dans la fonction de contenu fonctionne tout de même. Il détermine le contenu initial de la fenêtre et ne s’exécute pas de nouveau.

Étape suivante : [Mise en page](/experimental/fluidui/layout/).
