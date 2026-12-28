---
title: "État et liaison"
description: "Propriétés, valeurs dérivées et liaisons : comment une fenêtre FluidUI reste à jour."
slug: "experimental/fluidui/state"
sourcePath: "experimental/fluidui/state.md"
---

La fonction que vous fournissez à `window.Content` s’exécute une fois pour chaque fenêtre, avant la première image. FluidUI ne la réexécute pas lorsqu’un élément change. À la place, vous liez un widget à une valeur ; lorsque cette valeur change, la liaison modifie le widget là où il se trouve.

Une valeur lue pendant la construction de l’arborescence reste donc inchangée. `fluidui.Text(name.Get())` affiche le nom tel qu’il était à l’ouverture de la fenêtre. `fluidui.Text("").BindText(name)` suit ses changements.

## Propriété

Une `fluidui.Property` contient une valeur de n’importe quel type :

```go
count := fluidui.NewProperty(0)

count.Set(5)
n := count.Get() // 5
```

- `Set` stocke la valeur et avertit tous les observateurs. Définir une valeur égale à la valeur actuelle ne produit aucun effet.
- Vous pouvez l’utiliser en toute sécurité depuis n’importe quelle goroutine. Une liaison transfère le changement vers le thread de l’interface utilisateur pour vous.
- Une tranche est copiée par `NewProperty`, `Set` et `Get`. Modifier ensuite votre tranche ne modifie pas la propriété.
- La copie est superficielle. Une map, un pointeur et tout ce vers quoi pointent les éléments d’une tranche sont partagés avec la propriété.

`Get` suivi de `Set` constitue deux étapes. Si deux goroutines ajoutent chacune un à un compteur de cette manière, une des additions peut être perdue. `Update` effectue la lecture et l’écriture en une seule étape, de façon sûre depuis n’importe quelle goroutine :

```go
count.Update(func(n int) int { return n + 1 })
```

La fonction s’exécute pendant que la propriété est verrouillée : veillez donc à ce qu’elle soit rapide et n’y utilisez pas cette même propriété.

### Observer une propriété

`Watch` appelle votre fonction après chaque changement. Cette méthode renvoie une fonction qui met fin à l’observation :

```go
cancel := count.Watch(func(n int) {
	log.Println("count is now", n)
})
defer cancel()
```

- La fonction n’est pas appelée pour la valeur que possède la propriété lorsque vous commencez à l’observer.
- Elle s’exécute sur la goroutine qui a appelé `Set`. Si un contrôle a écrit la valeur, il s’agit du thread de l’interface utilisateur. Exécutez-la rapidement et n’y manipulez aucun widget.
- Si plusieurs goroutines définissent la propriété, les appels peuvent arriver dans le désordre. Appelez `Get` lorsque vous avez besoin de la valeur la plus récente.

Vous n’avez pas besoin de `Watch` pour afficher une valeur à l’écran. Liez-la.

## Référence

`fluidui.Ref[T]` désigne tout ce qui peut être lié :

```go
type Ref[T any] interface {
	Get() T
	Set(T)
	Watch(func(T)) (cancel func())
}
```

Une `*fluidui.Property` est le cas habituel. Les valeurs renvoyées par `Computed`, `Mapped`, `FieldOf` et `Lens` sont également des `Ref`, tout comme une `fluidui.Nav`. Vous pouvez écrire votre propre implémentation, par exemple pour une valeur conservée dans une base de données. Sa méthode `Set` ne doit pas avertir les observateurs lorsqu’elle reçoit une valeur égale.

## Valeurs dérivées

`fluidui.Computed` calcule une valeur à partir d’une autre. `Computed2` fait de même à partir de deux valeurs :

```go
summary := fluidui.Computed(count, func(n int) string {
	return fmt.Sprintf("%d items", n)
})
greeting := fluidui.Computed2(first, last, func(a, b string) string {
	return "Hello, " + a + " " + b
})
```

- Le résultat est une `Ref` que vous pouvez lire, mais pas modifier. Sa méthode `Set` ne produit aucun effet.
- Tant qu’un élément lui est lié ou l’observe, elle recalcule la valeur chaque fois qu’une source change et ne la transmet que si elle est différente. En l’absence d’observateur, elle calcule la valeur lorsque vous appelez `Get`.
- La fonction s’exécute sur la goroutine qui a défini la source ou demandé la valeur. Elle ne doit effectuer que le calcul. N’y définissez aucune propriété et n’y manipulez aucun widget.

## Afficher une valeur sous un autre type

`fluidui.Mapped` présente une `Ref` sous un autre type, dans les deux sens et sans conserver de copie. C’est ainsi que votre propre type est transmis à un contrôle :

```go
type Mode string

mode := fluidui.NewProperty(Mode("light"))
choice := fluidui.Mapped(mode,
	func(m Mode) string { return string(m) },
	func(s string) Mode { return Mode(s) })
```

Liez `choice` à une `Select` : sélectionner une entrée définit alors `mode`. Passez `nil` comme dernier argument pour obtenir une valeur en lecture seule.

Pour modifier un champ d’une structure, utilisez `fluidui.FieldOf`. `fluidui.Lens` fait de même lorsque vous ne pouvez pas prendre l’adresse du champ : fournissez-lui une fonction qui lit cette partie et une autre qui renvoie la structure entière avec cette partie modifiée.

## Lier aux éléments

Chacune des méthodes suivantes appartient à un élément. Elle accepte une `Ref` du type indiqué.

| Méthode | Valeur | Éléments | Sens |
| --- | --- | --- | --- |
| `BindText` | `string` | texte et typographie, libellé, badge, bouton, bouton à bascule, touche de clavier, alerte, bouton de liste déroulante, zone de texte, vue texte, vue Markdown | affichage |
| `BindValue` | `string` | champ de saisie, zone de texte, saisie d’invite, liste de sélection, groupe de boutons radio, groupe de boutons à bascule, onglets, liste combinée, commande, saisie OTP, pagination, fil d’Ariane, vue arborescente, barre latérale, sélecteur de date, calendrier, sélecteur d’heure, accordéon | bidirectionnel |
| `BindValue` | `string` | menu déroulant, menu contextuel | écrit chaque sélection |
| `BindChecked` | `bool` | case à cocher, interrupteur, bouton à bascule | bidirectionnel |
| `BindNumber` | `float64` | curseur, carrousel | bidirectionnel |
| `BindNumber` | `float64` de 0 à 1 | barre de progression | affichage |
| `BindItems` | `[]string` | liste de sélection, menu déroulant, menu contextuel, liste combinée, commande | affichage |
| `BindItems` | `[]string` | champ de saisie d’étiquettes | bidirectionnel |
| `BindOptions` | `[]fluidui.SelectOption` | liste de sélection, menu déroulant, menu contextuel | affichage |
| `BindEnabled` | `bool` | tout élément | affichage |
| `BindVisible` | `bool` | tout élément ; une boîte de dialogue ou une autre superposition s’ouvre et se ferme | affichage |
| `BindOpen` | `bool` | boîte de dialogue, boîte de dialogue d’alerte, panneau, tiroir, fenêtre contextuelle, carte au survol, élément réductible, accordéon | bidirectionnel |
| `BindTitle` | `string` | boîte de dialogue, boîte de dialogue d’alerte, feuille, fenêtre contextuelle, carte au survol (un tiroir reprend le titre de `DrawerOptions`) | affichage |
| `BindDescription` | `string` | boîte de dialogue, boîte de dialogue d’alerte, feuille, fenêtre contextuelle, carte au survol | affichage |
| `BindError` | `string` | champ de saisie, zone de texte, sélecteur de date ou sélecteur d’heure appartenant à un formulaire ; une valeur vide l’efface | affichage |
| `BindImage` | `string`, une source d’image | image, avatar | affichage |
| `BindMorphState` | `string` | un élément doté d’états de morphing | affichage |
| `BindMotionVariant` | `string` | un élément doté de `WithMotion` ; appelez cette méthode après `WithMotion` | affichage |

- Une date est une `YYYY-MM-DD` et une heure une `HH:MM:SS`. Plusieurs dates, boutons à bascule ou sections d’accordéon sont représentés par une seule chaîne, dont les valeurs sont séparées par des virgules.
- Un champ de texte actif conserve ce que l’utilisateur est en train de saisir. Il prend en compte une nouvelle valeur lorsqu’il perd le focus ou lors de la modification suivante.
- Lier une valeur qu’un élément ne peut pas afficher constitue une erreur et empêche l’ouverture de la fenêtre.
- Un sélecteur de couleur n’est pas un élément. Il possède sa propre méthode `BindValue`.

## Effectuer une liaison après l’ouverture de la fenêtre

`fluidui.Bind` connecte un widget qui se trouve déjà dans une fenêtre. Cette méthode requiert le `*fluidui.UI` de la fenêtre, l’ID du widget, une `Ref` et une `Target` qui nomme ce qu’il faut modifier. Appelez-la sur le thread de l’interface utilisateur :

```go
_, err := fluidui.Bind(ui, "status", status, fluidui.Target[string]{Name: "text"})
```

Elle renvoie une fonction qui supprime la liaison, ainsi qu’une erreur si l’ID est inconnu ou si le widget ne peut pas afficher la cible. [Événements et actions](/experimental/fluidui/events/#reach-the-window-from-your-code) explique comment obtenir `ui`.

## Formulaires

Pour modifier une structure, liez chaque contrôle à une `fluidui.FieldOf` de l’une de ses propriétés, puis placez-les dans un `fluidui.FormOf`, qui vérifie et envoie la valeur entière. Consultez [Listes, formulaires et données](/experimental/fluidui/notes-app/).

## Noms et secrets

`Named` conserve la valeur d’une propriété lors d’une reconstruction sous `wails3 dev`, tandis que `MarkSecret` l’exclut des enregistrements de développement. Consultez [Conserver l’état lors d’une reconstruction](/experimental/fluidui/rebuild-state/).

## Un programme complet

Appuyez sur le bouton pour incrémenter le compteur. Décochez la case pour masquer le compteur.

<!-- compile: state -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const showBox = "show"

func main() {
	count, show := fluidui.NewProperty(0), fluidui.NewProperty(true)
	label := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("Pressed %d times", n)
	})
	counter := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(label).BindVisible(show).FontSize(24),
			fluidui.Button("Add one").OnClick(func() {
				count.Set(count.Get() + 1)
			}),
			fluidui.FlexRow(
				fluidui.Checkbox().ID(showBox).BindChecked(show),
				fluidui.NewLabel("Show the count").For(showBox),
			).Gap(8),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "counter",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "counter", Width: 420, Height: 220,
		Content: window.Content(counter),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- `count` et `show` constituent l’état. `label` est dérivé de `count` : rien n’a donc besoin de maintenir les deux synchronisés.
- Le bouton modifie uniquement `count`. Le texte se met à jour en conséquence.
- La case à cocher écrit dans `show` lorsqu’on appuie dessus, et `BindVisible` masque ou affiche le texte.
- `NewLabel` avec `For` intègre les mots à la case à cocher : appuyer dessus coche la case.

## Erreurs courantes

- **Lire une valeur pendant la construction de l’arbre.** `.Disabled(busy.Get())` n’est déterminé qu’une seule fois. Utilisez `BindEnabled` avec un `Ref`.
- **Modifier ce que `Get` a renvoyé et s’arrêter là.** La propriété n’a pas été informée. Appelez `Set`.
- **Modifier sur place une map ou une structure référencée par un pointeur, puis appeler `Set` avec cette valeur.** La propriété contient déjà cette map ou ce pointeur : les deux valeurs sont donc égales et personne n’est informé. Il en va de même pour un slice de pointeurs. Créez plutôt une nouvelle valeur :

  ```go
  next := maps.Clone(scores.Get())
  next["Ada"] = 10
  scores.Set(next)
  ```

- **Effectuer une opération lente dans `Watch` ou dans une fonction `Computed`.** Ces opérations s’exécutent dans la goroutine qui a appelé `Set`, laquelle peut être le thread de l’interface utilisateur, et la fenêtre se fige.

Suite : [Événements et actions](/experimental/fluidui/events/)
