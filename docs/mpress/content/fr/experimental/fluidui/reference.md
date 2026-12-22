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
| `wails3 init -n <name> -t fluid-components` | Créez la galerie de composants : [tous les composants](/experimental/fluidui/components/), fonctionnels et écrits en Go, que vous pouvez copier |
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

Le README de chaque projet indique où se trouve chaque élément et ce qu’il faut modifier en premier.

## Mettre à jour FluidUI

Pour effectuer la mise à jour, exécutez de nouveau `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`. Le moteur de rendu est fourni avec la version, comme le reste de la boîte à outils.

Étape suivante : [État lors d’une recompilation](/experimental/fluidui/rebuild-state/).
