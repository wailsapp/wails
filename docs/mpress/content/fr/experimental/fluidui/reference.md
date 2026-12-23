---
title: "Référence des commandes"
description: "Toutes les commandes wails3 pour les projets FluidUI, ainsi que la procédure de mise à jour."
slug: "experimental/fluidui/reference"
sourcePath: "experimental/fluidui/reference.md"
---

## Commandes

| Commande | Fonction |
| --- | --- |
| `wails3 init -n <name> -t fluid-starter` | Créez un projet en Go, comme dans [Créer une application](/experimental/fluidui/#create-an-application). Ajoutez `--look australis` pour obtenir l’autre apparence, ou `--no-git` pour ne pas créer le dépôt |
| `wails3 init -n <name> -t fluid-sidebar` | Créez un projet à partir d’une disposition : `fluid-sidebar`, `fluid-tray`, `fluid-navbar`, `fluid-list-detail`, `fluid-wizard` ou `fluid-launcher`, comme dans [Partir d’une disposition](#partir-dune-disposition) |
| `wails3 init -n <name> -t fluid-motion` | Créez la visite guidée des animations, un seul `main.go` qui regroupe tous les types d’animations |
| `wails3 init -n <name> -t fluid-components` | Créez la galerie de composants : [une galerie de composants](/experimental/fluidui/components/) interactive, écrite en Go, dont vous pouvez copier le code |
| `wails3 init -n <name> -t demo-notes` | Créez un exemple : `demo-notes`, `demo-tasks`, `demo-dashboard`, `demo-chat`, `demo-gallery` ou `demo-settings`. Chacun contient des exemples de données et un README qui indique les éléments à examiner |
| `wails3 init -l --json` | Répertoriez les modèles au format JSON |
| `wails3 docs` | Ouvrez la documentation de Wails dans un navigateur, à la page du guide de création d’une première application |
| `wails3 dev` | Exécutez le projet avec rechargement à chaud, comme le fait Run. Une seule exécution est autorisée par projet. Une recompilation conserve l’état de l’application ; `--fresh` ne conserve rien, tandis que `n` suivi d’Entrée redémarre une fois sans rien conserver : consultez [Conserver l’état lors d’une recompilation](/experimental/fluidui/rebuild-state/) |
| `wails3 build` | Compilez l’application |
| `wails3 package` | Créez un `.app`, un programme d’installation ou des paquets Linux |
| `wails3 shot` | Effectuez le rendu de la première fenêtre dans `shot.png` sans afficher de fenêtre : une véritable fenêtre hors écran prend l’image à l’échelle de l’affichage, sur le périphérique graphique disponible. `--out`, `--dark`, `--width` et `--height` sont facultatifs, et `--view <file>` effectue le rendu d’une vue sans exécuter le projet |
| `wails3 mcp` | Exécutez le serveur MCP du projet : des outils 34, notamment les outils de vue et les outils `wails_data_*`, qui remplissent la même fonction que `wails3 edit data` |

Les commandes relatives aux vues et à Constructor figurent dans [Commandes de Constructor](/experimental/constructor/commands/).

## Partir d’une disposition

Ces modèles sont également des `main.go`. Chacun fournit une structure d’application courante déjà mise en page et prête à être complétée. Utilisez-en un à la place de `fluid-starter`, comme dans `wails3 init -n hello -t fluid-sidebar` :

| Modèle | Description |
| --- | --- |
| `fluid-sidebar` | Une fenêtre standard : une barre latérale contenant les pages sur l’arrière-plan translucide du système, à côté d’une zone de contenu opaque |
| `fluid-tray` | Une application dans la zone de notification du système, ou dans la barre des menus sous macOS, dont l’icône ouvre un petit panneau |
| `fluid-navbar` | Une barre de navigation en haut, au-dessus d’une barre latérale contenant les pages et de la page sélectionnée |
| `fluid-list-detail` | Une liste à côté des détails de l’entrée sélectionnée, avec un séparateur que vous pouvez faire glisser |
| `fluid-wizard` | Un assistant de configuration : des étapes, une barre de progression, Précédent et Suivant |
| `fluid-launcher` | Un lanceur de commandes sans cadre, à la manière de Spotlight, qu’un raccourci clavier global permet de faire réapparaître |

@carousel{label="Les modèles de mise en page, tels que wails3 init les génère"}
@image{light="/assets/fluidui/templates/fluid-sidebar-light.webp" dark="/assets/fluidui/templates/fluid-sidebar-dark.webp" alt="Un nouveau projet fluid-sidebar : une barre latérale affichant le nom du projet ainsi que les entrées Accueil, Projets et Paramètres, à côté de la page Accueil"}

**`fluid-sidebar`.** Une barre latérale de pages à côté de la page choisie.
---
@image{light="/assets/fluidui/templates/fluid-tray-light.webp" dark="/assets/fluidui/templates/fluid-tray-dark.webp" alt="Le panneau fluid-tray : le nom du projet, sa durée d’exécution, les interrupteurs En cours d’exécution et Notifications, ainsi que Quitter"}

**`fluid-tray`.** Le petit panneau ouvert par l’icône de la zone de notification.
---
@image{light="/assets/fluidui/templates/fluid-navbar-light.webp" dark="/assets/fluidui/templates/fluid-navbar-dark.webp" alt="Un nouveau projet fluid-navbar : une barre supérieure avec un champ de recherche, l’entrée Aide et un avatar, au-dessus d’une barre latérale de pages et d’une vue d’ensemble comprenant trois chiffres clés"}

**`fluid-navbar`.** Une barre de navigation en haut, au-dessus d’une barre latérale et de la page.
---
@image{light="/assets/fluidui/templates/fluid-list-detail-light.webp" dark="/assets/fluidui/templates/fluid-list-detail-dark.webp" alt="Un nouveau projet fluid-list-detail : une liste de contacts à gauche et les détails du contact choisi à droite, séparés par une barre de redimensionnement"}

**`fluid-list-detail`.** Une liste à côté de l’entrée choisie, avec une barre de séparation à faire glisser.
---
@image{light="/assets/fluidui/templates/fluid-wizard-light.webp" dark="/assets/fluidui/templates/fluid-wizard-dark.webp" alt="La première étape d’un nouveau projet fluid-wizard : Étape 1 sur 4, avec une barre de progression, une page de bienvenue et les boutons Précédent et Suivant"}

**`fluid-wizard`.** Des étapes avec une barre de progression, Précédent et Suivant.
---
@image{light="/assets/fluidui/templates/fluid-launcher-light.webp" dark="/assets/fluidui/templates/fluid-launcher-dark.webp" alt="La fenêtre fluid-launcher : un champ de recherche au-dessus d’une liste de commandes et une indication précisant que Ctrl+Shift+Space la fait réapparaître"}

**`fluid-launcher`.** Un lanceur de commandes qu’un raccourci global fait réapparaître.
@end

Le README de chaque projet indique où se trouve chaque élément et ce qu’il faut modifier en premier.

## Mettre à jour FluidUI

Pour effectuer la mise à jour, exécutez de nouveau `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`. Le moteur de rendu est fourni avec la version, comme le reste de la boîte à outils.

Étape suivante : [État lors d’une recompilation](/experimental/fluidui/rebuild-state/).
