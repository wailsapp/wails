---
title: "Vos propres composants"
description: "Réutilisez des parties d’une interface FluidUI en écrivant des fonctions Go qui renvoient un élément."
slug: "experimental/fluidui/components-in-go"
sourcePath: "experimental/fluidui/components-in-go.md"
---

Un composant personnalisé est une fonction Go qui renvoie un `fluidui.Element`. Il n’y a rien à enregistrer ni à générer.

## Une fonction qui renvoie un élément

```go
// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}
```

Les paramètres sont ce qui varie d’une utilisation à l’autre. `caption` est un texte fixe. `value` est une `fluidui.Ref`, tout comme un `fluidui.Property` ; le nombre suit donc ses changements. `Grow(1).Basis(fluidui.Px(0))` donne aux tuiles d’une ligne des [largeurs égales](/experimental/fluidui/layout/#growing-and-shrinking).

La fonction renvoie un élément ordinaire : le code qui l’appelle peut donc continuer à chaîner les appels, comme dans `statTile("Visits", visits).Width(fluidui.Px(200))`. S’il y a de nombreux paramètres, acceptez plutôt une structure.

Appelez la fonction chaque fois que vous voulez un composant. Un `Element` ne peut apparaître qu’une seule fois dans une fenêtre : ne le conservez donc pas dans une variable pour l’utiliser deux fois.

## État

L’endroit où vous créez une propriété détermine qui la partage.

- **Transmise en argument**, comme `value` ci-dessus : elle appartient au code appelant, qui peut la lire et la modifier. Utilisez cette approche lorsque sa valeur intéresse un élément extérieur au composant.
- **Créée dans** la fonction : chaque appel obtient la sienne et rien d’autre ne peut y accéder. Utilisez cette approche pour un état qui relève uniquement du composant.

```go
// tally counts presses. Each tally has a count of its own.
func tally(label string) fluidui.Element {
	count := fluidui.NewProperty(0)
	shown := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("%s: %d", label, n)
	})
	return fluidui.Button("").BindText(shown).Variant(fluidui.Outline).OnClick(func() {
		count.Set(count.Get() + 1)
	})
}
```

La fonction de contenu de la fenêtre ne s’exécute qu’une fois : `tally` n’est donc pas rappelée lorsque le compteur change, et celui-ci n’est pas réinitialisé.

## Le programme complet

Une tuile utilisée trois fois et deux compteurs :

<!-- compile: components -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// statTile is a caption over a large number.
func statTile(caption string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(caption).FontSize(12).Muted(),
		fluidui.Text("").BindText(value).FontSize(28).Weight(700),
	).Gap(4).Padding(16).Grow(1).Basis(fluidui.Px(0))
}

// tally counts presses. Each tally has a count of its own.
func tally(label string) fluidui.Element {
	count := fluidui.NewProperty(0)
	shown := fluidui.Computed(count, func(n int) string {
		return fmt.Sprintf("%s: %d", label, n)
	})
	return fluidui.Button("").BindText(shown).Variant(fluidui.Outline).OnClick(func() {
		count.Set(count.Get() + 1)
	})
}

func main() {
	visits := fluidui.NewProperty("1,204")
	signups := fluidui.NewProperty("87")
	revenue := fluidui.NewProperty("£3,420")

	dashboard := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.FlexRow(
				statTile("Visits", visits),
				statTile("Sign-ups", signups),
				statTile("Revenue", revenue),
			).Gap(12),
			fluidui.FlexRow(tally("Coffee"), tally("Tea")).Gap(8),
			fluidui.Button("Refresh").OnClick(func() {
				visits.Set("1,311")
				signups.Set("92")
				revenue.Set("£3,610")
			}),
		).Padding(24).Gap(16)
	}

	app := application.New(application.Options{
		Name: "Dashboard",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Dashboard", Width: 600, Height: 280,
		Content: window.Content(dashboard),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## Identifiants dans un composant

Un composant n’a besoin d’aucun identifiant propre : vous pouvez donc l’utiliser aussi souvent que vous le souhaitez. Une fenêtre nomme chaque widget selon sa position.

N’attribuez un identifiant à un widget que si quelque chose doit le retrouver : votre code, un agent d’IA, un test ou un autre élément par l’intermédiaire de `Trigger`, `CloseTarget` ou `For`. Un identifiant est unique dans une fenêtre : n’en écrivez donc jamais un en dur dans une fonction appelée deux fois. Acceptez-le comme paramètre :

```go
// setting is a switch with a caption. Pressing the caption flips the switch.
func setting(id, label string, on fluidui.Ref[bool]) fluidui.Element {
	return fluidui.FlexRow(
		fluidui.Switch().ID(id).BindChecked(on),
		fluidui.NewLabel(label).For(id),
	).Gap(8).Align(fluidui.AlignCenter)
}
```

Pour nommer l’ensemble du composant, appelez `ID` sur la valeur renvoyée par la fonction.

## Contrôler un widget ultérieurement

Certains widgets qui contiennent des données, comme une table ou un système de notifications éphémères, disposent d’un contrôleur. `Into` le stocke dans une variable, et vous pouvez renvoyer quelque chose qui l’utilise :

```go
// notices returns a place for toasts, and a function that shows one.
func notices() (fluidui.Element, func()) {
	var toasts *fluidui.Toaster
	element := fluidui.NewToaster(fluidui.ToasterOptions{}).Into(&toasts)
	return element, func() { toasts.Add(fluidui.ToastOptions{Title: "Saved"}) }
}
```

Placez l’élément dans l’arbre, puis appelez la fonction depuis un gestionnaire tel que `OnClick`, qui s’exécute sur le thread de l’interface utilisateur. `Into` provoque une panique avec un widget dépourvu de contrôleur.

## Dessiner vous-même

La plupart des composants sont construits à partir d’autres widgets. Lorsque vous avez besoin d’une forme qu’aucun d’eux ne dessine, `fluidui.NewCustom` accepte une fonction qui s’en charge :

```go
// meter is a bar filled to share, from 0 to 1.
func meter(share float64) fluidui.Element {
	return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 4, r.Theme.Muted)
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W * share, H: b.H}, 4, r.Theme.Primary)
	}).Height(fluidui.Px(8))
}
```

`b` est l’espace que la mise en page a attribué à l’élément ; dessinez donc à partir de `b.X` et `b.Y`. Un élément personnalisé n’a aucune taille propre : donnez-lui-en une. Prenez les couleurs dans `r.Theme` pour qu’il suive les thèmes clair et sombre. `Renderer` est public, mais [pas encore stable](/experimental/fluidui/what-to-expect/) : attendez-vous donc à devoir modifier le code de dessin.

## Points d’extension avancés

Ces trois points d’extension sont publics et couvrent les cas qui ne le sont pas ci-dessus. Ceux qui dessinent utilisent `Renderer`, qui est susceptible de changer.

**Un élément personnalisé.** `fluidui.NewCustomElement` accepte l’un de vos types doté des méthodes `Measure`, `Layout` et `Paint`, ce qui lui permet de demander sa propre taille. Ce type peut aussi implémenter des interfaces facultatives afin de recevoir les entrées du pointeur et du clavier, de se mettre à jour au fil du temps et d’être averti de sa suppression. Créez une valeur de ce type pour chaque élément. Un élément qui reçoit le focus doit également se décrire aux lecteurs d’écran au moyen de `CustomElementOptions`. Consultez `go doc github.com/wailsapp/wails/v3/pkg/fluidui CustomElement`.

**Une surface intégrée.** `fluidui.NewEmbeddedSurface` héberge un autre moteur de rendu dans une mise en page FluidUI. Vous lui fournissez des fonctions de rappel pour dessiner et recevoir les entrées du pointeur, de la molette, du clavier et de texte ; FluidUI gère sa position, son rognage et son focus. Les fonctions de rappel s’exécutent sur le thread de l’interface utilisateur.

**Une vue Web système.** `fluidui.NewSystemWebView` place le navigateur du système d’exploitation dans la mise en page et affiche soit une `URL`, soit du `HTML`, mais pas les deux. JavaScript est désactivé tant que vous ne l’activez pas, et la page n’accède à aucun de vos services ni fichiers. Cette vue est dessinée séparément des autres widgets : les effets de verre et de filtre ne s’y appliquent donc pas, et elle est masquée lorsqu’elle subit une rotation, qu’elle est translucide ou qu’un filtre lui est appliqué. Elle ne s’affiche pas encore sur les téléphones.

Suite : [Fenêtres](/experimental/fluidui/windows/).
