---
title: "Afficher les fichiers"
description: "Les vues sont des écrans décrits dans de simples fichiers JSON. Elles sont constituées des mêmes widgets que FluidUI en Go et se mettent à jour pendant l’exécution de l’application."
slug: "experimental/constructor/views"
sourcePath: "experimental/constructor/views.md"
---

Une vue est un simple fichier qui décrit un écran. Elle est compilée en utilisant les mêmes widgets que votre code Go, et l’application en cours d’exécution la redessine à chaque enregistrement, sans compilation. Cette section utilise le projet que vous avez créé avec Constructor.

@image{light="/assets/constructor/view-json-light.webp" dark="/assets/constructor/view-json-dark.webp" alt="preferences.view.json ouvert à l’étape Code de Constructor : le JSON de la vue, avec les fichiers du projet à côté" expand}

## Les fichiers d’un projet

Parcourez le projet. Voici les fichiers avec lesquels vous allez travailler :

| Fichier | Description |
| --- | --- |
| `views/preferences.view.json` | L’interface |
| `views/preferences.go` | L’état et les actions sous-jacents |
| `main.go` | Démarre l’application et ouvre la fenêtre |
| `AGENTS.md` | Instructions destinées aux agents d’IA travaillant sur le projet |

Tout le reste dans `views/` est généré.

## Modifiez-la pendant son exécution

Laissez l’application s’exécuter. Ouvrez `views/preferences.view.json` dans votre éditeur, repérez le titre et modifiez son texte :

```json
{ "id": "title", "type": "heading", "props": { "text": "Hello from a file", "level": 2 } }
```

Enregistrez. La fenêtre se met immédiatement à jour, sans compilation, et le contenu que vous avez saisi dans le formulaire reste en place, car l’état réside dans le code Go et seule la vue a été redessinée. Une modification du code Go redémarre l’application, et la plupart des données qu’elle contenait sont restaurées, comme l’explique [Conserver l’état après une recompilation](/experimental/fluidui/rebuild-state/).

### Faites une erreur

Faites maintenant une erreur : remplacez `"heading"` par `"headng"`, puis enregistrez. La fenêtre conserve la dernière version valide et indique ce qui s’est mal passé. Corrigez l’erreur et enregistrez de nouveau.

Étape suivante : [Connecter les vues à Go](/experimental/constructor/go/).
