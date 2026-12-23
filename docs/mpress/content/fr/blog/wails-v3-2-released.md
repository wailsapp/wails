---
title: "Wails v3.2.0 : FluidUI et Constructor"
description: "FluidUI, une boîte à outils d’interface utilisateur dessinée par le GPU qui permet d’écrire toute l’application en Go, et Constructor, un éditeur visuel créé avec FluidUI. Également : la prise en charge des téléphones, la sortie de wails3 mcp du statut expérimental et 136 correctifs."
authors: ["leaanthony"]
tags: ["wails", "v3", "release", "fluidui", "constructor"]
date: "2026-12-23"
slug: "blog/wails-v3-2-released"
image: "/assets/blog-images/v3-2-share.jpg"
sourcePath: "blog/wails-v3-2-released.md"
---

@video{src="/assets/videos/fluidui-release-av1.mp4, /assets/videos/fluidui-release-h264.mp4" poster="/assets/videos/fluidui-release-poster.webp" title="Présentation de FluidUI, une expérimentation Wails" width="1280" height="720"}

Le monde des applications de bureau traverse actuellement une période folle. Chaque semaine semble apporter un nouveau framework ou un nouveau langage doté d’un framework d’interface utilisateur. Lorsque j’ai commencé à développer Wails en 2018, la sainte trinité HTML, JS et CSS constituait la meilleure option disponible pour créer des interfaces de bureau riches. Aujourd’hui, grâce aux progrès de l’IA, il est possible de créer des interfaces rapides et élégantes sans recourir aux technologies web.

Wails s’est toujours attaché à offrir la meilleure expérience possible pour le développement d’applications de bureau, et cette version poursuit cet engagement. Nous publions aujourd’hui FluidUI, un framework d’interface utilisateur rendu par le GPU pour les applications Wails. Il comprend plus de 100 composants, mais son API est suffisamment flexible pour vous permettre de migrer vos applications Wails existantes. C’est ce que nous avons fait pour `wails3 setup` : nous avons demandé à Claude de le porter vers FluidUI, et les résultats ont été incroyables. Parallèlement à FluidUI, nous publions également Constructor, un IDE destiné à faciliter la création d’applications avec FluidUI. Constructor est une tentative ambitieuse d’offrir de meilleures méthodes pour créer votre application, une meilleure compréhension de son fonctionnement et des outils de développement familiers. Il subsistera de nombreuses aspérités pendant leur phase expérimentale, mais nous espérons que vous prendrez autant de plaisir à les utiliser que nous.

## Présentation de FluidUI

FluidUI est une boîte à outils permettant de créer des interfaces utilisateur en Go. Vous décrivez la fenêtre à l’aide de fonctions Go, puis FluidUI la dessine sur le GPU. Il n’y a ni HTML, ni JavaScript, ni vue web.

FluidUI fait partie de Wails et ne le remplace pas. Une fenêtre FluidUI est une fenêtre Wails : les menus, les boîtes de dialogue, la zone de notification, les événements et les services fonctionnent donc tous comme aujourd’hui. Si votre frontend web vous convient, rien ne change pour vous. Si vous avez toujours rêvé de pouvoir rester en Go pour toute l’application, c’est désormais possible.

Voici une application complète : une ligne de texte et un bouton.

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

@columns
@column
@image{light="/assets/blog-images/v3-2-hello-light.webp" dark="/assets/blog-images/v3-2-hello-dark.webp" alt="La fenêtre Hello à son ouverture : Hello au-dessus d’un large bouton Greet" caption="À son ouverture."}
@end
@column
@image{light="/assets/blog-images/v3-2-hello-greeted-light.webp" dark="/assets/blog-images/v3-2-hello-greeted-dark.webp" alt="La fenêtre Hello après avoir appuyé sur Greet : Hello from Go au-dessus du bouton Greet" caption="Après avoir appuyé sur Greet."}
@end
@end

`greeting` est une `Property`, une valeur que la fenêtre suit. Appuyez sur le bouton : la propriété change, et le texte évolue avec elle. Voilà tout le modèle : votre état réside dans Go et la fenêtre reste synchronisée.

### Ce que FluidUI comprend

- **Composants.** Boutons, champs, tableaux, grilles de données, arborescences, graphiques, boîtes de dialogue, panneaux ancrables, visionneuse PDF, vidéos, cartes et bien plus encore, avec une [page de référence pour chacun](/experimental/fluidui/reference/).
- **Deux apparences, claire et sombre.** Borealis et Australis proposent chacun un thème clair et un thème sombre, auxquels peuvent se substituer vos propres couleurs.
- **Animations.** Apparitions, disparitions, transitions et morphoses sur n’importe quel élément, ainsi que vos propres shaders, écrits en Kage, pour le reste.
- **État et actions.** Propriétés, liaisons, formulaires et listes, ainsi que `Job` pour les tâches longues avec progression et annulation, et `ReportError` pour les erreurs qui surviennent hors du thread de l’interface utilisateur.
- **Tous les environnements de bureau, ainsi que les téléphones.** La même application s’exécute sur macOS, Windows et Linux, ainsi que sur iOS et Android.
- **Conçu pour les agents.** `wails3 shot` restitue une fenêtre dans un fichier PNG sans écran et, pendant le développement, un agent d’IA peut observer votre application en cours d’exécution et l’utiliser.

@image{light="/assets/fluidui/components-light.webp" dark="/assets/fluidui/components-dark.webp" alt="La galerie de composants : une barre latérale de sections surmontée d’un champ de recherche, et un tableau de bord comprenant des tuiles de statistiques, des graphiques, un calendrier et un tableau de tâches" expand}

*La galerie de composants, tirée de `wails3 init -t fluid-components`. Chaque section est interactive et son code Go est disponible pour être copié.*

### Ce que le GPU rend possible

Comme FluidUI dessine lui-même chaque pixel, une fenêtre n’est pas obligée d’être un rectangle immobile. Voici Forma, un petit studio de dégradés. Son inspecteur se détache dans sa propre fenêtre, puis vient s’ancrer de nouveau, avec une transition dessinée par un shader :

@video{src="/assets/videos/forma-shaders-av1.mp4, /assets/videos/forma-shaders-h264.mp4" poster="/assets/videos/forma-shaders-poster.webp" title="Forma : un inspecteur qui se détache dans sa propre fenêtre, puis vient s’ancrer de nouveau, avec un rendu assuré par des shaders" width="1920" height="1202"}

Et cet exemple ne sert qu’à faire une démonstration spectaculaire. Appuyez sur le bouton : toute la fenêtre se transforme en drapeau flottant au vent. Ses contrôles continuent de fonctionner : modifiez la couleur et le tissu change avec elle.

@video{src="/assets/videos/flag-demo-av1.mp4, /assets/videos/flag-demo-h264.mp4" poster="/assets/videos/flag-demo-poster.webp" title="Une fenêtre FluidUI se transformant en drapeau flottant, qui reste cliquable pendant son mouvement" width="1920" height="1202"}

### Créé avec FluidUI

FluidUI ne se limite pas aux petits outils. Firebird est un outil permettant de porter des jeux de Windows ou de Mac Intel vers Apple silicon, et il est créé avec FluidUI : sa bibliothèque, sa recherche, ses téléchargements et la progression de ses conversions sont tous dessinés sur le GPU.

@video{src="/assets/videos/firebird-demo-av1.mp4, /assets/videos/firebird-demo-h264.mp4" poster="/assets/videos/firebird-demo-poster.webp" title="Firebird, créé avec FluidUI, recherche un jeu, le télécharge et le porte vers Apple silicon" width="1920" height="1268"}

### Partez d’une mise en page

`wails3 init` propose des modèles correspondant aux structures les plus courantes des applications de bureau :

@carousel{label="Les modèles de mise en page tels que wails3 init les crée"}
@image{light="/assets/blog-images/v3-2-fluid-sidebar-light.webp" dark="/assets/blog-images/v3-2-fluid-sidebar-dark.webp" alt="Un nouveau projet fluid-sidebar : une barre latérale comportant le nom du projet ainsi que Home, Projects et Settings, à côté de la page Home"}

**`fluid-sidebar`.** Une barre latérale de pages à côté de la page choisie.
---
@image{light="/assets/blog-images/v3-2-fluid-tray-light.webp" dark="/assets/blog-images/v3-2-fluid-tray-dark.webp" alt="Le panneau fluid-tray : le nom du projet, sa durée d’exécution, les interrupteurs Running et Notifications, ainsi que Quit"}

**`fluid-tray`.** Le petit panneau qu’ouvre l’icône de la zone de notification.
---
@image{light="/assets/blog-images/v3-2-fluid-navbar-light.webp" dark="/assets/blog-images/v3-2-fluid-navbar-dark.webp" alt="Un nouveau projet fluid-navbar : une barre supérieure comprenant la recherche, Help et un avatar, au-dessus d’une barre latérale de pages et d’une vue Overview comportant trois chiffres clés"}

**`fluid-navbar`.** Une barre de navigation en haut, au-dessus d’une barre latérale et de la page.
---
@image{light="/assets/blog-images/v3-2-fluid-list-detail-light.webp" dark="/assets/blog-images/v3-2-fluid-list-detail-dark.webp" alt="Un nouveau projet fluid-list-detail : une liste de contacts à gauche et les détails du contact choisi à droite, séparés par une barre de division"}

**`fluid-list-detail`.** Une liste à côté de l’entrée choisie, avec une barre de division à faire glisser.
---
@image{light="/assets/blog-images/v3-2-fluid-wizard-light.webp" dark="/assets/blog-images/v3-2-fluid-wizard-dark.webp" alt="La première étape d’un nouveau projet fluid-wizard : Step 1 of 4 avec une barre de progression, une page Welcome et les boutons Back et Next"}

**`fluid-wizard`.** Des étapes avec une barre de progression, Back et Next.
---
@image{light="/assets/blog-images/v3-2-fluid-launcher-light.webp" dark="/assets/blog-images/v3-2-fluid-launcher-dark.webp" alt="La fenêtre fluid-launcher : un champ de recherche au-dessus d’une liste de commandes et une indication précisant que Ctrl+Shift+Space la fait réapparaître"}

**`fluid-launcher`.** Un lanceur de commandes qu’un raccourci global fait réapparaître.
@end

### Sur votre téléphone

La même application s’exécute sur iPhone, iPad et Android. Sur un écran étroit, la barre latérale de la galerie devient un sélecteur et chaque section occupe toute la largeur. Aucun élément du code n’est propre à une plateforme.

@image{light="/assets/fluidui/mobile-phone-light.webp" dark="/assets/fluidui/mobile-phone-dark.webp" alt="La galerie de composants sur deux téléphones Android : l’un affiche le tableau de bord avec ses tuiles de statistiques et une fiche de profil, l’autre la section des graphiques, chacun sous le logo Wails et un sélecteur de section" expand}

## Présentation de Constructor

Constructor est un éditeur visuel pour FluidUI, lui-même créé avec FluidUI. Vous composez un écran à partir d’une bibliothèque de composants, le reliez à votre code Go, l’exécutez et observez ce qui se passe à l’intérieur.

Il accompagne une application du début à la fin :

- **Conception.** Faites glisser des composants sur le canevas, puis définissez leurs propriétés, leur style et leurs animations dans l’Inspecteur. Un écran est un simple fichier de vue JSON qui se trouve dans votre projet, à côté de votre code Go.
- **Code.** Modifiez le code Go qui sous-tend la vue, avec l’autocomplétion et les problèmes signalés par gopls.
- **Testez.** Exécutez l’application et suivez un clic à travers les actions, les modifications de propriétés et les contrôles auxquels il a conduit. Placez un point d’arrêt, puis survolez une variable pour afficher sa valeur.
- **Déployez.** Compilez, empaquetez et signez votre application pour macOS, Windows et Linux, ainsi que pour iOS et Android.

@carousel{label="Étapes de Constructor"}
@image{light="/assets/constructor/design-light.webp" dark="/assets/constructor/design-dark.webp" alt="Conception : la bibliothèque de composants à gauche, le canevas au centre avec la vue et les éléments auxquels elle est reliée, et l’Inspecteur à droite"}

**Conception.** La bibliothèque, le canevas et l’Inspecteur.
---
@image{light="/assets/constructor/test-light.webp" dark="/assets/constructor/test-dark.webp" alt="Test : la chronologie d’une application en cours d’exécution, avec un clic sur Enregistrer sélectionné, ainsi que l’action, la modification de propriété et le contrôle auxquels il a conduit"}

**Test.** La chronologie d’une application en cours d’exécution.
---
@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Déploiement : à gauche, l’identité de l’application et ce que produit Package, avec Build et Package en bas ; à droite, le pipeline, des vues jusqu’à chaque paquet Linux en passant par la compilation"}

**Déploiement.** Ce que produit Package et le pipeline qui le génère.
@end

À la première ouverture, l’écran de démarrage propose six courts tutoriels de deux à quatre minutes chacun, depuis la création de votre premier écran jusqu’à son empaquetage pour quelqu’un d’autre. Constructor peut également confier un composant à un agent d’IA : décrivez ce que vous voulez, puis regardez l’agent le construire dans Constructor.

```sh
wails3 constructor
```

## Essayez-le

FluidUI et Constructor sont **expérimentaux**. Leurs API et leurs formats de fichiers peuvent changer d’une version à l’autre, et certaines finitions restent imparfaites ; elles sont recensées en toute transparence dans les [limitations connues](/experimental/fluidui/what-to-expect/). C’est précisément pour cela que nous voulons que vous les essayiez dès maintenant.

[Installez Go et `wails3`](/experimental/fluidui/install/), puis :

```sh
wails3 init -n hello -t fluid-starter
cd hello
wails3 dev
```

Remplacez `fluid-starter` par `fluid-components` pour obtenir la galerie complète. Sous macOS, les outils de ligne de commande Xcode sont nécessaires ; sous Windows, rien d’autre n’est requis, pas même un compilateur C. Les builds utilisent cgo sous macOS et Linux, comme les projets web, et un projet peut passer au backend exclusivement en Go, qui permet de compiler pour macOS et Linux depuis n’importe quel ordinateur, sans conteneur.

Poursuivez ensuite avec :

- [Démarrage rapide](/experimental/fluidui/first-app/), pour votre première application.
- [Notes en Go avec FluidUI](/tutorials/05-notes-fluidui/), un tutoriel qui construit pas à pas une véritable application.
- [Constructor](/experimental/constructor/), pour l’éditeur visuel.

## Également dans v3.2.0

- **La prise en charge des téléphones n’est plus expérimentale.** À compter de cette version, iOS et Android sont des plateformes prises en charge. Les applications iOS utilisent désormais le cycle de vie UIScene : elles démarrent donc sous iOS 27 [#6636](https://github.com/wailsapp/wails/pull/6636), et les pages avec `viewport-fit=cover` occupent tout l’écran [#6738](https://github.com/wailsapp/wails/pull/6738). Consultez le [guide du développement mobile](/guides/mobile/).
- **`wails3 mcp` n’est plus expérimental.** Il propose désormais aussi les outils de FluidUI : un agent peut créer un projet, ajouter des composants et prendre des captures d’écran. Consultez [Contrôle par LLM](/guides/mcp-service/).
- **`wails3 update` se met à jour automatiquement.** Il remplace de lui-même la CLI en cours d’exécution et reste sur votre canal, stable ou nightly [#6702](https://github.com/wailsapp/wails/pull/6702).
- **Un appel depuis le frontend qui déclenche une panique ne fait plus planter l’application.** Il renvoie désormais une erreur [#6716](https://github.com/wailsapp/wails/pull/6716).

## Correctifs et améliorations de cette version

Depuis v3.1.0, cette version apporte **136 correctifs, 25 nouvelles fonctionnalités, six améliorations des performances et deux changements de renforcement de la sécurité**. Parmi les points marquants :

- **Linux.** Un clic gauche sur une icône de zone de notification dotée d’un menu, mais dépourvue d’action de clic, ouvre désormais ce menu [#6687](https://github.com/wailsapp/wails/pull/6687), et les menus de la zone de notification sont actualisés lors de `Menu.Update` [#6314](https://github.com/wailsapp/wails/pull/6314). Les applications s’exécutent désormais sans bus de session au lieu de se fermer [#6281](https://github.com/wailsapp/wails/pull/6281), un bac à sable WebKit bloqué est détecté et expliqué par `wails3 doctor` [#6310](https://github.com/wailsapp/wails/pull/6310), et une position définie sur une fenêtre GTK4 masquée est appliquée lorsque celle-ci s’affiche [#6736](https://github.com/wailsapp/wails/pull/6736).
- **Windows.** WebView2 peut se connecter avec le compte Windows [#6612](https://github.com/wailsapp/wails/pull/6612), `app.SetIcon` fonctionne [#6502](https://github.com/wailsapp/wails/pull/6502), les hooks d’arrêt s’exécutent à la fermeture de la dernière fenêtre [#6507](https://github.com/wailsapp/wails/pull/6507), et les menus contextuels s’ouvrent sous le pointeur [#6335](https://github.com/wailsapp/wails/pull/6335).
- **macOS.** Choisissez le matériau d’un arrière-plan translucide avec `Mac.TranslucentMaterial` [#6648](https://github.com/wailsapp/wails/pull/6648). La touche Fn/Globe atteint désormais les méthodes de saisie, ce qui permet d’utiliser la dictée par appui prolongé [#6035](https://github.com/wailsapp/wails/pull/6035).
- **Android.** Les bindings incluent vos services [#6642](https://github.com/wailsapp/wails/pull/6642), et les dossiers de configuration et de données utilisateur de Go fonctionnent.
- **Arrêt.** Quitter détruit toutes les fenêtres [#6615](https://github.com/wailsapp/wails/pull/6615). En mode serveur, les hooks d’arrêt s’exécutent lorsqu’un signal arrête le serveur [#6379](https://github.com/wailsapp/wails/pull/6379).
- **Ressources de build.** `wails3 update build-assets` conserve vos propres fichiers plist [#6740](https://github.com/wailsapp/wails/pull/6740) ainsi que le niveau d’exécution du manifeste Windows [#6731](https://github.com/wailsapp/wails/pull/6731).
- **Sécurité.** Le programme de mise à jour supprime les informations d’identification lorsqu’une redirection quitte HTTPS [#6715](https://github.com/wailsapp/wails/pull/6715), et les dépendances ont été mises à jour en réponse à des alertes de sécurité [#6684](https://github.com/wailsapp/wails/pull/6684).

Le [journal des modifications](/changelog/) répertorie tous les changements.

## Mise à niveau

Cette version ne comporte aucune modification incompatible de l’API, mais certains comportements ont changé :

- **Les projets iOS nécessitent de nouvelles ressources de build pour démarrer sous iOS 27.** Exécutez `wails3 update build-assets` pour ajouter l’entrée de scène à `Info.plist`.
- **L’application du simulateur iOS est désormais `bin/<name>-ios.app`** ; elle n’écrase donc plus l’application macOS. Mettez à jour tout script qui attend `bin/<name>.app`.
- **`wails3 generate icons` écrit désormais `build/darwin/icons.icns`** par défaut, et non `icon.icns` [#6180](https://github.com/wailsapp/wails/pull/6180).
- **Sous Linux, un clic gauche sur une icône de zone de notification dépourvue d’action de clic ouvre son menu**, et la touche Retour arrière ne déclenche plus l’élément Supprimer du menu Édition [#6735](https://github.com/wailsapp/wails/pull/6735).
- **Sans bus de session, une application à instance unique s’exécute sans son verrou**, si bien que deux exemplaires peuvent s’exécuter simultanément [#6281](https://github.com/wailsapp/wails/pull/6281).
- **Les hooks d’arrêt s’exécutent désormais dans des cas où ils étaient auparavant ignorés** [#6507](https://github.com/wailsapp/wails/pull/6507), [#6379](https://github.com/wailsapp/wails/pull/6379). Vérifiez que les vôtres peuvent s’y exécuter sans risque.

## Merci

Un grand merci à toutes les personnes qui ont contribué à cette version : Damon Blais, Grant Martin, DangTAnh, Julian Storer, Aloneangel20, Anguel, Caleb Jasik, catinkayak, Cyril Tovena, GeiserX, gilad-ch, HypherionSA, Ivan Mercedes, John Maguire, lethusang, Melon, Stefan et Yuval Meshorer. Damon, dix pull requests dans une seule version, c’est remarquable. Merci !

Merci également aux premiers testeurs qui ont essayé FluidUI alors que le projet était encore en pièces détachées et nous ont indiqué ce qui posait problème. Et merci aux sponsors qui nous donnent le temps de construire des choses comme celle-ci.

## Le mot de la fin

FluidUI est le projet le plus ambitieux que nous ayons jamais conçu pour Wails. Essayez-le, créez quelque chose, poussez-le dans ses retranchements et dites-nous ce que vous en pensez. Venez nous saluer sur [Discord](https://discord.gg/JDdSxwjhGf), dans les [discussions GitHub](https://github.com/wailsapp/wails/discussions) ou sur le [subreddit](https://www.reddit.com/r/wails/).

Amusez-vous bien !

&dash;&nbsp;Lea

P.-S. : Si vous ou votre entreprise trouvez Wails utile, pensez à [soutenir financièrement le projet](https://github.com/sponsors/leaanthony). Merci !
