---
title: "Référence des commandes"
description: "Toutes les commandes wails3 pour les projets FluidUI et la procédure de mise à jour."
slug: "experimental/fluidui/reference"
sourcePath: "experimental/fluidui/reference.md"
---

## Commandes

| Commande | Fonction |
| --- | --- |
| `wails3 init -n <name> -t fluid-starter` | Créez un projet en Go, comme dans [Créer une application](/experimental/fluidui/#create-an-application). Ajoutez `--look australis` pour obtenir l’autre apparence, ou `--no-git` pour ne pas créer le dépôt |
| `wails3 init -n <name> -t fluid-sidebar` | Créez un projet à partir d’une mise en page : `fluid-sidebar`, `fluid-tray`, `fluid-navbar`, `fluid-list-detail`, `fluid-wizard` ou `fluid-launcher`, comme dans [Partir d’une mise en page](/experimental/fluidui/#start-from-a-layout) |
| `wails3 init -n <name> -t fluid-motion` | Créez la visite guidée des mouvements, un seul `main.go` qui regroupe tous les types d’animation |
| `wails3 init -n <name> -t fluid-components` | Créez la galerie de composants : [tous les composants](/experimental/fluidui/components/), exécutés en direct, avec du code Go que vous pouvez copier |
| `wails3 init -n <name> -t demo-notes` | Créez un exemple : `demo-notes`, `demo-tasks`, `demo-dashboard`, `demo-chat`, `demo-gallery` ou `demo-settings`. Chacun comprend des données d’exemple et un fichier README indiquant les éléments à examiner |
| `wails3 init -l --json` | Répertoriez les modèles au format JSON |
| `wails3 docs` | Ouvrez dans un navigateur la documentation de Wails à la page du guide de création d’une première application |
| `wails3 dev` | Exécutez le projet avec rechargement à chaud, comme le fait Run. Une seule exécution est autorisée par projet. Une reconstruction conserve l’état de l’application ; `--fresh` ne conserve rien, tandis que `n` puis Entrée redémarre une fois sans rien conserver : consultez [Conserver l’état lors d’une reconstruction](/experimental/fluidui/rebuild-state/) |
| `wails3 build` | Compilez l’application |
| `wails3 package` | Créez un `.app`, un programme d’installation ou des paquets Linux |
| `wails3 shot` | Effectuez le rendu de la première fenêtre dans `shot.png` sans afficher de fenêtre : une vraie fenêtre placée hors écran produit l’image à l’échelle d’affichage, sur le périphérique graphique disponible. `--out`, `--dark`, `--width` et `--height` sont facultatifs, et `--view <file>` effectue le rendu d’une vue sans exécuter le projet |
| `wails3 mcp` | Exécutez le serveur MCP du projet : outils 34, notamment les outils de vue et les outils `wails_data_*`, qui remplissent la même fonction que `wails3 edit data` |

Les commandes pour les vues et Constructor figurent dans [Commandes de Constructor](/experimental/constructor/commands/).

## Mettre à jour FluidUI

Pour effectuer la mise à jour, exécutez de nouveau `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`. Le moteur de rendu
est fourni avec la version, comme le reste de la boîte à outils.

Suite : [Limitations connues](/experimental/fluidui/what-to-expect/).
