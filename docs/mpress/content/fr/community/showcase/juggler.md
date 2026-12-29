---
title: "Juggler"
description: "Une interface graphique pour agents de code locaux et distants"
slug: "community/showcase/juggler"
sourcePath: "community/showcase/juggler.md"
---

![Capture d’écran de Juggler](/assets/showcase-images/juggler.webp)

[Juggler](https://juggler.studio) est un agent de code avec Git, un terminal et des aperçus en direct à côté de la conversation. Il fonctionne sur votre ordinateur portable ou sur une machine Linux sans écran. Il est construit avec Wails v3 pour macOS, Windows et Linux, et il utilise une grande partie de ce que propose Wails :

- **De nombreuses fenêtres dans un seul processus.** Chaque fenêtre est une vue sans cadre d’un serveur d’agent local ou distant. Juggler gère leur géométrie sur plusieurs écrans, ainsi que le zoom et le passage du relais à une instance unique.
- **Intégration native.** Juggler utilise les menus d’application et les raccourcis clavier, les boîtes de dialogue de fichiers, le dépôt natif de fichiers activable et désactivable à l’exécution, et le système de mise à jour automatique.
- **Une webview sans fenêtre.** Le serveur d’agent est une application d’arrière-plan sans fenêtre, et ses outils s’exécutent dans une webview masquée qui reste active lorsqu’elle est cachée.
- **Des tests dans des webviews Wails.** La suite de tests navigateur s’exécute dans un ensemble de webviews Wails hors écran, sur les trois plateformes.

Les fonctionnalités dont Juggler avait besoin et que Wails n’offrait pas encore sont proposées en amont sous forme de propositions et de pull requests.

[Site web](https://juggler.studio) | [Voir sur GitHub](https://github.com/juggler-ai/juggler)
