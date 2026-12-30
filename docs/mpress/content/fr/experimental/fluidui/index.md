---
title: "FluidUI"
description: "Une boîte à outils Go pour créer des interfaces utilisateur natives, dessinées par le GPU, sans HTML ni JavaScript, sur ordinateurs et téléphones."
slug: "experimental/fluidui"
sourcePath: "experimental/fluidui/index.md"
---

@image{light="/assets/fluidui/dashboard-light.webp" dark="/assets/fluidui/dashboard-dark.webp" alt="Un tableau de bord commercial dessiné par FluidUI dans le thème sombre, avec des tuiles de statistiques, un graphique linéaire, un graphique en anneau, un histogramme et un tableau des commandes récentes" expand}

*L’exemple `demo-dashboard`, dessiné par le GPU.*

@note{type="caution" title="Expérimental"}
FluidUI est une fonctionnalité expérimentale à activer explicitement. Elle reste désactivée jusqu’à ce que vous [l’activiez](#activer-fluidui), et ses API ainsi que ses formats de fichiers peuvent changer d’une version à l’autre.

@end

FluidUI est une boîte à outils permettant de créer des interfaces utilisateur en Go. Vous décrivez la fenêtre avec des fonctions Go, puis FluidUI la dessine sur le GPU. Il n’y a ni HTML, ni JavaScript, ni vue web.

Elle fait partie de Wails v3. Une fenêtre FluidUI est une fenêtre Wails. Les menus, les boîtes de dialogue, la zone de notification, les événements et les services fonctionnent donc comme dans toute application Wails. Utilisez-la lorsque vous souhaitez écrire l’intégralité de l’application en Go.

## Un petit programme

Voici une application complète : une fenêtre contenant une ligne de texte et un bouton.

```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	greeting := fluidui.NewProperty("Hello")
	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(greeting).FontSize(24),
			fluidui.Button("Greet").Do(func() error {
				greeting.Set("Hello from Go")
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
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`greeting` est une `Property` : une valeur que la fenêtre suit. Appuyez sur le bouton : la propriété change, et le texte est mis à jour en conséquence.

## Ce que vous obtenez

- **Composants :** boutons, champs, tableaux, listes, graphiques, boîtes de dialogue et bien plus encore. Consultez la [galerie de composants](/experimental/fluidui/components/).
- **Thèmes :** deux apparences, chacune disponible en mode clair et sombre, ainsi que vos propres couleurs.
- **Animations :** apparitions, disparitions, transitions et transformations pour n’importe quel élément.
- **Constructor :** un [éditeur visuel](/experimental/constructor/) facultatif pour les écrans écrits sous forme de fichiers de vue.
- **Agents :** un agent d’IA peut prendre une capture de votre application et l’utiliser pendant que vous la développez.

FluidUI fonctionne sous macOS, Windows et Linux, ainsi que sous iOS et Android, dont la prise en charge est [plus récente que celle des ordinateurs](/experimental/fluidui/mobile/).

## Activer FluidUI

[Installez](/experimental/fluidui/install/) Go et `wails3`. La création d’un projet à partir d’un modèle FluidUI active FluidUI pour ce projet ; aucun autre réglage n’est nécessaire. Pour la variable d’environnement, consultez [Activer FluidUI](/experimental/fluidui/install/#turn-fluidui-on).

## Créer une application

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

Lors de la première exécution, cette commande résout les modules Go et compile la boîte à outils ; cela prend donc une à deux minutes. Une fenêtre s’ouvre ensuite et vous demande qui vous êtes. Saisissez un nom, puis appuyez sur **Saluer**.

@image{light="/assets/fluidui/starter-light.webp" dark="/assets/fluidui/starter-dark.webp" alt="L’application de démarrage : un titre qui vous demande qui vous êtes, un champ de saisie du nom et un bouton Saluer" expand}

Le projet contient les fichiers suivants :

| Fichier | Rôle |
| --- | --- |
| `main.go` | L’intégralité de l’application |
| `AGENTS.md` | Instructions destinées aux agents d’IA qui travaillent sur le projet |
| `wails.yaml`, `build/` | La méthode de compilation et de création des paquets, ainsi que les images utilisées |

Il contient également un dépôt Git et un premier commit. Ajoutez `--no-git` pour ne pas les créer, ou `--look australis` pour partir de l’autre apparence.

### Partir d’une mise en page

Il existe aussi des modèles comprenant une barre latérale, un panneau de la zone de notification, un assistant et d’autres structures courantes. Consultez [Partir d’une mise en page](/experimental/fluidui/reference/#start-from-a-layout).

## Par où commencer

Lisez ces pages dans l’ordre.

**Bien démarrer**

1. [Installation](/experimental/fluidui/install/)
2. [Démarrage rapide](/experimental/fluidui/first-app/)
3. [Tutoriel : une application de notes](/tutorials/05-notes-fluidui/)
4. [Fonctionnement de FluidUI](/experimental/fluidui/how-it-works/)

**Créer l’interface**

- [Mise en page](/experimental/fluidui/layout/)
- [État et liaison de données](/experimental/fluidui/state/)
- [Événements et actions](/experimental/fluidui/events/)
- [Listes, formulaires et données](/experimental/fluidui/notes-app/)
- [Écrans et navigation](/experimental/fluidui/screens/)
- [Vos propres composants](/experimental/fluidui/components-in-go/)
- [Fenêtres](/experimental/fluidui/windows/)

**Apparence**

- [Thèmes et habillages](/experimental/fluidui/themes/)
- [Arrière-plans](/experimental/fluidui/backgrounds/)
- [Animations](/experimental/fluidui/motion/)

**Tester et distribuer**

- [Captures d’écran et agents d’IA](/experimental/fluidui/agents/)
- [Tutoriel : développer avec un agent d’IA](/experimental/fluidui/agent-tutorial/)
- [Compiler et créer un paquet](/experimental/fluidui/build/)
- [Téléphones et tablettes](/experimental/fluidui/mobile/)

**Référence**

- [Galerie de composants](/experimental/fluidui/components/)
- [Composants](/experimental/fluidui/reference/components/)
- [Commandes](/experimental/fluidui/reference/)
- [Conserver l’état lors d’une recompilation](/experimental/fluidui/rebuild-state/)
- [Limites connues](/experimental/fluidui/what-to-expect/)

## Faites-nous part de vos observations

FluidUI est une fonctionnalité expérimentale ; nous souhaitons donc savoir comment se passe son utilisation. Publiez un message dans la [catégorie Experiments de GitHub Discussions](https://github.com/wailsapp/wails/discussions/categories/experiments). Indiquez ce que vous avez essayé, ce qui s’est produit et votre plateforme. Les captures d’écran sont utiles. Nous souhaitons tout particulièrement savoir à quel endroit ces pages ont cessé de fonctionner pour vous, ainsi que ce que vous avez tenté de créer sans y parvenir.

Étape suivante : [Installation](/experimental/fluidui/install/).
