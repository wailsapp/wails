---
title: "Exemples FluidUI"
description: "Six petites applications natives à consulter, exécuter et conserver : notes, tableau de tâches, tableau de bord, messagerie instantanée, galerie et paramètres avec thèmes"
slug: "tutorials/06-fluidui-examples"
sourcePath: "tutorials/06-fluidui-examples.md"
---

Chaque exemple est une petite application FluidUI complète, avec ses propres données d’exemple : elle paraît ainsi vivante dès le premier lancement, sans compte ni connexion réseau. Chacun se lit en une seule séance, et le fichier `README.md` de chaque projet indique les éléments à examiner.

@note{type="caution" title="Expérimental"}
FluidUI est une fonctionnalité expérimentale à activer explicitement. [Activez-la](/experimental/fluidui/#turn-it-on) avant de suivre cette page.

@end

## Obtenir un exemple

Dans Constructor, ouvrez l’onglet **Exemples** de l’écran de démarrage, choisissez un exemple, puis donnez-lui un nom et sélectionnez un dossier. Depuis un terminal :

```bash
wails3 init -n tasks -t demo-tasks
cd tasks
wails3 dev
```

`wails3 init -l` les répertorie tous une fois FluidUI [activé](/experimental/fluidui/#turn-it-on), et `wails3 constructor` ouvre un projet avec le graphe Connections qui indique les éléments reliés entre eux.

## Les exemples

| Modèle | Description | Fonctionnalités présentées |
| --- | --- | --- |
| `demo-notes` | Des notes avec une fonction de recherche, un éditeur et un bouton Enregistrer | Listes, texte, lignes `{row.title}`, composant personnalisé sans compilation, fichier sur le disque |
| `demo-tasks` | Un tableau de tâches à trois colonnes | Glisser-déposer à la souris ou au clavier, réorganisation, boîte de dialogue avec formulaire, code Go dans une vue, test qui effectue un glisser-déposer sans fenêtre |
| `demo-dashboard` | Un tableau de bord des ventes avec des chiffres actualisés en temps réel | Graphiques liés à Go, goroutine alimentant des propriétés, composant avec des valeurs liées, élément personnalisé qui assure son propre rendu |
| `demo-chat` | Une messagerie instantanée qui répond à partir d’un guide des oiseaux intégré | Conversation qui défile à mesure qu’elle s’allonge, réponses qui arrivent mot par mot, formulaire, animations |
| `demo-gallery` | Une galerie d’images avec des favoris | Images, grille virtuelle, panneau de détails, boîte de dialogue en taille réelle, navigation au clavier |
| `demo-settings` | Des paramètres avec changement de thème en temps réel, modes clair et sombre et couleurs d’accentuation | Formulaires avec validation, fichiers de thème sans compilation, `SetFamily` et `SetAppearance`, enregistrement sur le disque |

Chaque exemple utilise l’API publique dans `pkg/fluidui`, sous la forme d’un fichier de vue accompagné de son code Go ; copiez donc tout ce qui peut vous être utile.
