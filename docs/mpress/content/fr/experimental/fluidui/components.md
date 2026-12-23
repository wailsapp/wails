---
title: "Galerie de composants"
description: "Créez un projet comportant une galerie interactive de composants FluidUI, notamment des boutons, des graphiques, une carte et une visionneuse PDF, puis copiez le code Go de n’importe lequel d’entre eux."
slug: "experimental/fluidui/components"
sourcePath: "experimental/fluidui/components.md"
---

Un modèle présente de nombreux composants, tous fonctionnels. Créez un projet à partir de ce modèle :

```sh
wails3 init -n components -t fluid-components
cd components
wails3 dev
```

## Parcourir la galerie

@carousel{label="La galerie de composants"}
@image{light="/assets/fluidui/components-light.webp" dark="/assets/fluidui/components-dark.webp" alt="La galerie de composants : une barre latérale répertoriant les sections, surmontée d’un champ de recherche, et un tableau de bord comprenant des tuiles statistiques, des graphiques, un calendrier et un tableau de tâches" expand}

**Tableau de bord.** La barre latérale répertorie chaque section. Saisissez un terme dans **Rechercher un composant** pour filtrer la liste, puis sélectionnez une section pour y accéder.
---
@image{light="/assets/fluidui/components-buttons-light.webp" dark="/assets/fluidui/components-buttons-dark.webp" alt="Des boutons en quatre variantes, un bouton à maintenir pour confirmer, des groupes d’avatars, une comparaison d’images avec un séparateur, des champs de saisie, un champ de saisie d’étiquettes, des sélecteurs de date et d’heure, des curseurs et un cadran" expand}

**Contrôles.** Des boutons, un bouton qui ne confirme qu’après avoir été maintenu, des avatars, une comparaison d’images, des champs de saisie, des étiquettes, la date et l’heure, des curseurs et un cadran.
---
@image{light="/assets/fluidui/components-charts-light.webp" dark="/assets/fluidui/components-charts-dark.webp" alt="Un graphique à barres de l’activité hebdomadaire par région, un graphique en anneau affichant un total et une carte proportionnelle de l’espace de stockage" expand}

**Graphiques.** Des barres, un anneau et une carte proportionnelle, avec survol, sélection et légendes.
---
@image{light="/assets/fluidui/components-data-grid-light.webp" dark="/assets/fluidui/components-data-grid-dark.webp" alt="Une grille de données contenant 800 fichiers, avec des colonnes redimensionnables et une pagination, une grille de pixels dessinant un cœur et un éditeur de texte enrichi avec sa barre d’outils" expand}

**Grille de données et texte enrichi.** Tri, redimensionnement, réorganisation et pagination, grille de pixels et texte enrichi modifiable.
---
@image{light="/assets/fluidui/components-graph-light.webp" dark="/assets/fluidui/components-graph-dark.webp" alt="Un graphe de relations, un concepteur de flux de travail avec des nœuds reliés et une minicarte, une grille virtuelle de cartes et une grille modifiable" expand}

**Graphes et grilles.** Un graphe de relations, un concepteur de flux de travail, une grille virtuelle de 1,200 cartes et une grille dont vous pouvez modifier les cellules.
---
@image{light="/assets/fluidui/components-inspectors-light.webp" dark="/assets/fluidui/components-inspectors-dark.webp" alt="Un inspecteur comprenant un champ de recherche, une barre de chemin, une arborescence, une liste de propriétés et un modèle de boîte, au-dessus d’un espace de travail ancrable" expand}

**Inspecteurs et ancrage.** Recherche, arborescence, liste de propriétés et modèle de boîte, puis panneaux que vous pouvez détacher et réancrer.
---
@image{light="/assets/fluidui/components-terminal-light.webp" dark="/assets/fluidui/components-terminal-dark.webp" alt="Un terminal avec des couleurs ANSI, des boutons d’icône et des commutateurs, un lanceur de boîtes de dialogue, des notifications dans trois tonalités, un indicateur de progression et une pile de cartes" expand}

**Terminal et retour d’information.** Un terminal, des outils à icônes, des boîtes de dialogue, des notifications, un indicateur de progression et une pile de cartes.
---
@image{light="/assets/fluidui/components-conversation-light.webp" dark="/assets/fluidui/components-conversation-dark.webp" alt="Des notifications, un indicateur de progression, une pile de cartes, des exemples typographiques et une conversation comprenant des messages, une ligne d’activité et un éditeur de message" expand}

**Conversation.** Des messages avec des avatars et une activité, ainsi qu’un éditeur pour rédiger le suivant.
---
@image{light="/assets/fluidui/components-map-light.webp" dark="/assets/fluidui/components-map-dark.webp" alt="La section de la carte : un champ de recherche de ville au-dessus de tuiles OpenStreetMap de Sydney, avec un repère sur la ville et des boutons de zoom" expand}

**Carte.** Elle charge les tuiles OpenStreetMap au fil de vos déplacements, et son champ de recherche permet de trouver une ville.
---
@image{light="/assets/fluidui/components-pdf-light.webp" dark="/assets/fluidui/components-pdf-dark.webp" alt="La visionneuse PDF affichant la brochure This is Wales : à gauche, les miniatures des pages au format portrait, numérotées en dessous, et à côté, la couverture à 173 %, sous les commandes de navigation et de zoom" expand}

**Visionneuse PDF.** Elle lit et affiche un document en Go, avec des miniatures de pages et des commandes de navigation et de zoom.
@end

### Basculer entre les thèmes clair et sombre

Le commutateur dans l’en-tête permet de basculer entre les thèmes clair et sombre, tandis que la fenêtre suit le choix de votre environnement de bureau. Après utilisation, le commutateur conserve votre choix jusqu’au prochain changement du paramètre de l’environnement de bureau.

## Ce que contient le modèle

- Contrôles : boutons, bouton qui ne confirme qu’après avoir été maintenu, commutateurs, curseurs, cadran, champs de saisie, étiquettes, date et heure, couleur, menus et menus contextuels.
- Données : des grilles de données avec tri, redimensionnement, réorganisation et pagination, dont une avec des cellules modifiables, une grille virtuelle de
  1,200 cartes, une arborescence, une liste de propriétés et un plan.
- Graphiques : barres, anneau et carte proportionnelle, courbe de tonalité et graphe de relations.
- Documents : texte enrichi modifiable, Markdown, diff unifié, terminal et visionneuse PDF.
- Disposition : panneaux ancrables que vous pouvez détacher et réancrer, disposition en grille, piles de cartes et boîtes de dialogue.
- Conversation : messages avec des avatars et une activité, ainsi qu’un éditeur pour rédiger le suivant.
- Médias : comparaison d’images avec un curseur, avatars et icônes.

## Trouver le code

`main.go` ouvre la fenêtre. Tout son contenu appartient au paquet `gallery`, construit uniquement avec `github.com/wailsapp/wails/v3/pkg/fluidui`, sans aucun autre composant de Wails. Chaque section correspond à une méthode de `Demo` qui renvoie sa partie de la fenêtre. Pour voir comment l’une d’elles est créée, trouvez sa méthode, par exemple `func (d *Demo) maps()` dans `gallery/maps.go`, puis copiez ce dont vous avez besoin dans votre propre projet.

La galerie utilise partout les propres widgets de la boîte à outils : tout widget présenté ici est donc disponible dans vos projets. `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDataGrid` et les éléments similaires décrivent chacun d’eux.

À suivre : [Composants](/experimental/fluidui/reference/components/), avec une page pour chacun, comprenant une illustration, un exemple et son API.
