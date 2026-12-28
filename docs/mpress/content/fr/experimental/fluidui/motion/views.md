---
title: "Mouvement dans les vues"
description: "Ajoutez aux vues JSON FluidUI des animations d’entrée, de sortie et de survol, ainsi que des préréglages, des effets et des états de morphing"
slug: "experimental/fluidui/motion/views"
sourcePath: "experimental/fluidui/motion/views.md"
---

Un fichier de vue permet de réaliser sans Go l’essentiel de ce qui est présenté dans ce guide. Chaque nœud peut avoir une clé `motion`, qui produit les mêmes `MotionSpec`, transitions de composant et états de morphing qu’en Go, sur les mêmes widgets. Comme le reste du fichier, il est rechargé pendant l’exécution de l’application.

## Entrée et sortie

`enter` indique comment un nœud apparaît dans la vue, et `exit` comment il en disparaît. Chacun désigne l’une des animations 97 de `preset`, avec ses propres `duration` et `delay` en secondes :

<!-- view: title -->
```json
{
  "id": "title",
  "type": "heading",
  "props": { "text": "Welcome", "level": 2 },
  "motion": {
    "enter": { "preset": "fadeInUp", "duration": 0.3, "delay": 0.1 },
    "exit": { "preset": "fadeOutDown", "duration": 0.2 }
  }
}
```

`exit` s’exécute lorsqu’une liaison `visible` masque le nœud ; lorsque celui-ci réapparaît, l’animation d’entrée est rejouée.

Si vous omettez une durée, `transition` la fournit ; à défaut, celle du préréglage est utilisée s’il en définit une. Une animation de sortie n’attend que si `exit.delay` l’indique.

Au lieu d’un préréglage, `enter` peut indiquer l’état initial du nœud, et `exit` son état final. L’animation s’effectue entre cet état et la disposition du nœud :

<!-- view: card -->
```json
{
  "id": "card",
  "type": "card",
  "motion": {
    "enter": { "opacity": 0, "y": 24 },
    "exit": { "opacity": 0, "scale": 0.9 },
    "hover": { "scale": 1.03 },
    "tap": { "scale": 0.97 },
    "transition": { "duration": 0.3, "ease": "easeOut" }
  },
  "bindings": { "visible": { "source": "home.shown", "mode": "oneWay" } }
}
```

`hover`, `tap` et `focus` s’appliquent tant que leur valeur est vraie.

Les propriétés suivantes peuvent être animées : `opacity`, `x`, `y`, `xPercent`, `yPercent`, `scale`, `scaleX`, `scaleY`, `rotate`, `blur`, `brightness`, `saturation`, `contrast`, `grayscale` et `sepia`.

Un fichier peut également définir `"preset": "fadeInUp"` et `"exitPreset": "fadeOutDown"` à côté de `enter` et `exit`. Il s’agit de l’ancienne syntaxe pour exprimer la même chose. Elle fonctionne toujours, et Constructor la convertit lors de la modification suivante.

## Transition

`transition` accepte `duration` et `delay` en secondes, `ease` et `repeat`, où -1 indique une répétition indéfinie. Il définit la durée des valeurs omises par `enter` et `exit`, ainsi que celle du survol, de l’appui, des effets et des états. Pour un ressort, utilisez uniquement `spring` : `default`, `gentle`, `wobbly`, `stiff`, `slow`, `snappy` ou `molasses`.

`ease` peut être `linear`, `easeIn`, `easeOut`, `easeInOut`, `sineOut`, `sineInOut`, `cubicOut`, `cubicInOut`, `expoOut`, `circOut`, `backOut`, `elasticOut` ou `bounceOut`. Un effet ou un état se déplace avec `linear`, `easeOut` ou `easeInOut`, ou avec un ressort.

## Effets

`effect` est une [transition de composant](/experimental/fluidui/motion/transitions/) qui s’exécute lorsqu’une liaison `visible` change, tandis que le nœud conserve sa place dans la disposition. Il peut être `fade`, `slide`, `scale`, `blur`, `wipe`, `iris`, `dissolve`, `pixelate`, `ripple` ou `none` :

<!-- view: details -->
```json
{
  "id": "details",
  "type": "card",
  "motion": { "effect": "iris", "transition": { "duration": 0.6, "ease": "easeInOut" } },
  "bindings": { "visible": { "source": "home.shown", "mode": "oneWay" } }
}
```

Un shader personnalisé n’est disponible que depuis Go, dans `fluidui.TransitionShader`. Il s’agit d’un programme que `wails3 edit check` ne peut pas compiler en l’absence de GPU, tandis qu’un fichier de vue peut être écrit par tout outil capable d’écrire un fichier.

## États

`states` nomme les apparences d’un nœud, et `state` indique celle dans laquelle il démarre. Une liaison `state` en choisit une, et le changement constitue un [morphing](/experimental/fluidui/motion/morphing/). Le champ `style` d’un état contient ce qui diffère du style propre au nœud, avec les mêmes propriétés de style que dans le reste du fichier, et `parts` fait de même pour les nœuds qu’il contient :

<!-- view: panel -->
```json
{
  "id": "panel",
  "type": "card",
  "style": { "width": "220px", "height": "90px", "background": "#3b4cca", "border-radius": "10px" },
  "motion": {
    "state": "small",
    "states": {
      "small": {},
      "large": {
        "style": { "width": "460px", "height": "170px", "background": "#d64678", "border-radius": "40px" },
        "parts": { "panel-text": { "style": { "opacity": "0.6" } } }
      }
    },
    "transition": { "duration": 0.6, "ease": "easeInOut" }
  },
  "bindings": { "state": { "source": "home.look", "mode": "oneWay" } },
  "children": [
    { "id": "panel-text", "type": "text", "props": { "text": "A morph between view states" } }
  ]
}
```

@image{src="/assets/guides/motion/view-morph.gif" alt="Une vue passant par morphing d’un état à un autre" expand}

Ajoutez `Look fluidui.Property[string]` au type Go sous-jacent à la vue ; lui attribuer `large` exécute le morphing. Une valeur vide désigne l’état initial. Dans un fichier de composant, un état ne peut modifier que le style de la racine du composant, car les nœuds qu’il contient sont renommés à chaque utilisation.

## Pages et scènes

Un nœud `pages` affiche un seul de ses enfants à la fois, comme les écrans d’une application. Sa liaison `value` désigne la page à afficher par son ID ou son nom ; un groupe de boutons bascule ou les éléments de premier niveau d’un menu de navigation liés à la même propriété permettent ainsi de passer d’une page à l’autre. `motion.scene` est une [transition de scène](/experimental/fluidui/motion/scenes/) : elle définit le comportement des pages et la manière dont les nœuds correspondants de deux pages passent de l’une à l’autre :

<!-- view: screens -->
```json
{
  "id": "pages_1",
  "type": "pages",
  "bindings": { "value": { "source": "home.page", "mode": "oneWay" } },
  "motion": {
    "scene": {
      "effect": "slide",
      "angle": 90,
      "transition": { "duration": 0.5, "ease": "easeInOut" },
      "links": [ { "from": "text_1", "to": "text_2", "fade": "through" } ],
      "parts": [ { "id": "text_3", "effect": "slide", "delay": 0.15 } ]
    }
  },
  "children": [
    { "id": "column_1", "type": "column", "name": "Home", "children": [
      { "id": "heading_1", "type": "heading", "props": { "text": "Good morning" } },
      { "id": "card_1", "type": "card", "children": [ { "id": "text_1", "type": "text", "props": { "text": "Recent project" } } ] }
    ] },
    { "id": "column_2", "type": "column", "name": "Projects", "children": [
      { "id": "heading_2", "type": "heading", "props": { "text": "Projects" } },
      { "id": "card_2", "type": "card", "children": [ { "id": "text_2", "type": "text", "props": { "text": "Open project" } } ] },
      { "id": "text_3", "type": "text", "props": { "text": "Website · Mobile app · Brand" } }
    ] }
  ]
}
```

Les paires sont déduites du fichier, jamais des déclarations des nœuds : d’abord deux nœuds ayant le même `motion.sceneKey`, puis deux instances du même composant du projet, puis deux instances du même composant du catalogue occupant, parmi les composants de leur type, la même position sur chaque page. Ici, les titres sont appariés parce qu’ils sont les premiers de chaque page, tout comme les cartes. Les titres, cartes, images, avatars, statistiques, graphiques, tableaux, listes, barres de progression, badges et icônes sont appariés selon leur position ; la mise en page et le texte courant ne le sont pas. Tout nœud contenu dans une paire se déplace avec elle.

Le fichier ne conserve que ce qui modifie la suggestion. Un lien avec `"off": true` exclut une paire, tandis qu’un lien entre deux nœuds qui ne seraient pas appariés l’ajoute. Un lien peut aussi spécifier `fit` (`stretch`, `width` ou `position`), `fade` (`through`, ou `across` pour traverser toute la scène ; le texte la traverse par défaut), `delay` et `transition`. Une partie attribue à un nœud sa propre entrée : `effect`, `delay` et `transition`, avec `distance`, `angle`, `scale` et `blur` comme pour un effet. Dans la scène, `effect` vaut `fade`, `slide`, `scale`, `blur` ou `none`, et `noMorph` exclut les suggestions.

Dans Constructor, sélectionnez le nœud de pages, puis ouvrez **Mouvement** pour afficher et modifier tous ces paramètres, ainsi que lire l’animation sur le canevas.

## Vérification

`wails3 edit check` valide le mouvement comme le reste du fichier, indique ce qui est incorrect et suggère ce que vous vouliez peut-être spécifier :

```text
home.view.json node card property motion.enter.opcity: unknown property; did you mean opacity?
```

`wails3 edit list` affiche, sous `motion`, ce qu’accepte `motion` : ses clés, ses propriétés, ses préréglages, les entrées et sorties courantes, les fonctions d’accélération, les ressorts et les effets. L’outil `wails_view_catalog` de `wails3 mcp` fournit les mêmes informations aux agents, et `wails_view_check` les valide.

Le canevas de Constructor affiche un nœud au repos afin que les animations ne gênent pas la modification, et conserve la clé `motion` lors de l’enregistrement. Son inspecteur comporte un onglet Mouvement, avec les sections Entrée et Sortie ; la fonction Lire affiche les deux animations sur le canevas sans modifier le fichier. `wails3 shot` et `wails_view_shot` indiquent où se termine l’animation. La réduction des animations fonctionne comme [dans Go](/experimental/fluidui/motion/#reduced-motion).

`wails3 edit eject` écrit le mouvement en Go sous la forme `WithMotion` et `WithAnimationPreset`, et un nœud de pages sous la forme `fluidui.Pages`, avec les paires de sa scène développées explicitement. Les états de morphing nécessitent du code Go indiquant ce qui change ; il laisse donc un `TODO` qui les nomme.

Les vues peuvent animer des filtres tels que `blur` et `brightness`, et disposent d’un effet `wipe` décrit ci-dessus. Certaines fonctionnalités ne sont disponibles que dans Go : animation de texte, `WithWipe`, variantes, glisser-déposer, chronologies, particules, verre et nuanceurs. Un nœud `go-element` peut intégrer n’importe laquelle de ces fonctionnalités dans une vue : consultez le guide des vues dans le fichier `AGENTS.md` de votre projet.

Suite : [Captures d’écran et agents d’IA](/experimental/fluidui/agents/).
