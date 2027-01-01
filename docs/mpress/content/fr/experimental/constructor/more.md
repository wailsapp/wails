---
title: "Arrière-plans, importation de shadcn, animations, fenêtres et builds"
description: "Arrière-plans, conversion d’un frontend shadcn/ui, animations, ajout de fenêtres et création d’un build d’un projet avec des vues."
slug: "experimental/constructor/more"
sourcePath: "experimental/constructor/more.md"
---

## Arrière-plans dans une vue

`background` accepte les mêmes éléments que la propriété CSS correspondante : des couleurs, `linear-gradient(...)`, `radial-gradient(...)`,
`url(file)` et des calques qui les combinent, ainsi que `background-size`, `background-repeat` et
`background-position`. Les jetons `var(--w-accent)` servent de points d’arrêt et suivent les
changements de thème :

<!-- view: background -->
```json
{ "id": "hero", "type": "column", "style": {
  "height": "200px", "border-radius": "16px",
  "background": "#102030 url(photo.jpg)",
  "background-size": "cover", "background-repeat": "no-repeat", "background-position": "center"
} }
```

Le fichier d’une image est trouvé, intégré au bundle et suivi comme l’est l’attribut `src` d’un composant `image` ;
s’il manque, il est signalé dans `background`. Une image se comporte comme en CSS : sans
`background-size`, elle conserve sa taille naturelle et se répète. Un contrôle remplit lui-même son espace ; placez donc
un dégradé ou une image sur le conteneur qui l’entoure et indiquez-le dans une vue. Sur un `card` ou un `dialog`,
`background` remplace uniquement le remplissage. L’apparence conserve sa bordure, son ombre et ses coins.
`"overflow": "hidden"` maintient les enfants à l’intérieur du cadre arrondi.

## Convertir un frontend shadcn/ui

FluidUI a commencé comme un portage de [shadcn/ui](https://ui.shadcn.com) ; la conversion d’un frontend shadcn
reste donc très proche de l’original. Si vous en avez un, deux commandes effectuent la partie mécanique. Elles utilisent un
projet situé dans `../my-app` ; faites-les donc pointer vers le vôtre :

```sh
# Colours and radius, including oklch values, for light and dark
wails3 edit import theme ../my-app/src/index.css my-app

# A JSON work list: every component, icon, Tailwind class and hook, and what each becomes
wails3 edit import shadcn ../my-app/src > conversion.json
```

Transmettez ensuite `conversion.json` à un agent avec `AGENTS.md`. Tout ce qu’il répertorie sous
`missing` n’a pas encore d’équivalent ; `useState`, `useEffect` et les gestionnaires doivent
être convertis en Go.

## Animer une vue

Tout nœud peut avoir une clé `motion`, qui produit la même animation qu’en Go sur les mêmes widgets :

@image{light="/assets/constructor/motion-tab-light.webp" dark="/assets/constructor/motion-tab-dark.webp" alt="Onglet Motion de l’Inspector pour le bouton Save : son entrée et sa sortie, son comportement au survol et à l’appui, ainsi que sa temporisation" expand}

```json
{
  "id": "card", "type": "card",
  "motion": {
    "preset": "fadeInUp",
    "exit": { "opacity": 0 },
    "hover": { "scale": 1.03 },
    "transition": { "duration": 0.4, "ease": "easeOut" }
  }
}
```

Il accepte également `enter`, `tap`, `focus`, `exitPreset`, des `effect` tels que `iris`, ainsi que `states`
avec une liaison `state` permettant de passer progressivement d’une apparence à une autre. `wails3 edit check` le valide, et
`wails3 edit list` affiche les valeurs acceptées sous `motion`. Un shader personnalisé ne peut être défini qu’en Go.

### Passer d’un écran à l’autre

Un nœud **Pages**, dans le groupe Layout de la Library, affiche une seule de ses pages à la fois. Liez sa
valeur à la même propriété qu’un menu de navigation ou qu’un groupe de boutons bascule : la sélection d’un élément
change alors de page. Sélectionnez le nœud des pages dans Layers et ouvrez **Motion**. Sa section **Scene**
joue la transition sur le canevas ; les éléments correspondants des deux pages passent en volant de l’une à
l’autre.

@image{light="/assets/constructor/scene-section-light.webp" dark="/assets/constructor/scene-section-dark.webp" alt="Section Scene d’un nœud de pages : transition de Home vers Projects, commandes Play et Back, barre de défilement temporel, pages glissant depuis le bas et deux paires suggérées, les titres et les cartes" expand}

Il suggère les paires d’après la nature et l’emplacement des composants, et n’écrit rien
tant que vous ne modifiez rien. Désactivez une paire, appliquez-lui un ajustement, un fondu ou un délai, ajoutez-en une
à partir d’un composant de chaque page, ou attribuez à n’importe quel composant sa propre animation d’entrée. Faites glisser la
barre de défilement temporel pour figer la scène à un instant donné. Sélectionnez un composant sur une page : son onglet Motion
indique vers quel élément il vole et accepte une clé de scène pour l’associer par son nom. Consultez
[Passer d’un écran à l’autre](/experimental/fluidui/motion/scenes/).

## Ajouter une autre fenêtre

Chaque vue est une fenêtre. Choisissez **Nouvelle vue…** dans l’onglet Project de Constructor, ou exécutez
`wails3 edit new view billing`. Les deux méthodes créent `views/billing.view.json` et
`views/billing.go`, sans nécessiter de modification de `main.go`. Le nouveau type doit être compilé ; une
application en cours d’exécution est donc reconstruite.

Pour l’afficher, reliez un bouton à l’action intégrée `open:billing`. L’option **Au clic…**
d’un bouton propose toutes les autres vues. Vous pouvez aussi l’écrire dans le fichier :

```json
{ "id": "billing", "type": "button", "props": { "label": "Billing" },
  "events": { "click": "open:billing" } }
```

La vue s’ouvre dans sa propre fenêtre ; si elle est déjà affichée, elle revient au premier plan. Depuis Go, appelez
`OpenView("billing")` sur une vue placée dans une fenêtre. `main.go` affiche la première vue comme
n’importe quelle autre fenêtre, avec `Content: view.Content(page)` dans `app.Window.NewFluidUIWindow`. Tout
titre ou toute taille que vous omettez à cet endroit provient du fichier de la vue.

`wails3 edit --view billing.view.json` l’ouvre dans Constructor.

## Créer un build d’un projet avec des vues

Build et Package, en bas du panneau Deploy, correspondent à `wails3 build` et `wails3 package`. Vos
vues, composants et thèmes sont intégrés à l’application : elle n’a donc besoin d’aucun autre fichier
et ne surveille pas les modifications. La Pipeline de la page Deploy représente les étapes du plan de
[Wake](/experimental/wake/), le système de build configuré par `wails.yaml`,
et suit leur exécution : cliquez sur une étape terminée pour afficher ce qu’elle a produit, ou sur une étape ayant échoué
pour en connaître la raison.

@image{light="/assets/constructor/deploy-light.webp" dark="/assets/constructor/deploy-dark.webp" alt="Page Deploy : ce que produit Package, avec Build et Package en bas du panneau, ainsi que la Pipeline" expand}

Lorsqu’une opération se termine, la console propose **Ouvrir l’application compilée** pour l’exécuter, et la ligne d’état indique de quel fichier il s’agit : après l’empaquetage, c’est l’AppImage sous Linux, le `.app` sous macOS et le `.exe` sous Windows. Si cette session utilise le rendu logiciel, l’application en bénéficie également ; un ordinateur déjà identifié comme dépourvu de GPU n’affiche donc pas une nouvelle demande. Sinon, elle s’exécute comme le ferait la copie d’un client. **Afficher** sélectionne le fichier dans un gestionnaire de fichiers. L’empaquetage répertorie également tous les fichiers qu’il a produits, avec les actions **Ouvrir** et **Afficher** pour chacun. L’action Ouvrir sur un fichier `.deb` ou `.rpm` le transmet au programme chargé d’installer ce type de fichier. Ce que l’exécution compile reste dans `.wails/` et ne figure pas dans la liste. Une seule commande s’exécute à la fois : tant que l’application fonctionne, les actions Compiler et Empaqueter proposent donc de l’arrêter au préalable.

Suite : [Commandes de Constructor](/experimental/constructor/commands/).
