---
title: "Composants et thèmes"
description: "Créez vos propres composants à partir de vues, ainsi que vos propres thèmes."
slug: "experimental/constructor/components-themes"
sourcePath: "experimental/constructor/components-themes.md"
---

## Créer votre propre composant

Un composant est un fichier qui combine d’autres composants. Pour en créer un dans Constructor, ouvrez l’onglet **Projet** de l’Inspecteur et choisissez **Nouveau composant…**. Il s’ouvre à côté de la conception. Pour le rouvrir ultérieurement, choisissez **Modifier stat-tile** dans le même onglet. Vous pouvez aussi utiliser un terminal :

@image{light="/assets/constructor/component-wizard-light.webp" dark="/assets/constructor/component-wizard-dark.webp" alt="Première étape de la création d’un composant : partir de zéro, cloner un composant existant ou demander à un agent de le créer" expand}

```sh
wails3 edit new component stat-tile
```

### Écrire le fichier du composant

Remplacez tout le contenu de `views/components/stat-tile.component.json` par ce qui suit, puis enregistrez :

```json
{
  "version": 1,
  "description": "A number with a caption",
  "props": [
    { "name": "caption", "default": "Total" },
    { "name": "value", "default": "0" }
  ],
  "events": ["press"],
  "root": {
    "id": "tile",
    "type": "card",
    "children": [
      { "id": "caption", "type": "text", "props": { "text": "{caption}", "muted": true } },
      { "id": "value", "type": "heading", "props": { "text": "{value}", "level": 3 } },
      { "id": "open", "type": "button", "props": { "label": "Open" }, "events": { "click": "{press}" } }
    ]
  }
}
```

### L’utiliser dans une vue

Ajoutez-le à la liste `children` de votre vue, comme n’importe quel autre composant. Vous pouvez définir `value` directement ou le lier ; la liaison atteint chaque propriété interne qui correspond exactement à `{value}` :

```json
{
  "id": "taps",
  "type": "stat-tile",
  "props": { "caption": "Taps" },
  "bindings": { "value": { "source": "preferences.count", "mode": "oneWay" } }
}
```

Il apparaît dès que vous enregistrez et rejoint la bibliothèque de Constructor sous Projet. Il fonctionne avec tous les thèmes, car il utilise uniquement des contrôles standard. Un nœud `{ "type": "slot" }` indique où placer les enfants. Pour le réutiliser dans un autre projet, copiez le fichier.

### Événements de composant

Les événements d’un composant fonctionnent avant même qu’il existe du code Go. `events` déclare `press`, et le bouton le déclenche avec `{press}`. Appuyez sur Ouvrir : `component event` apparaît dans la console. Lorsque vous êtes prêt, associez-le à une action avec `"events": { "press": "preferences.tap" }`. Pour écouter tous les composants, ajoutez ce qui suit à `main.go`, après `LoadView` :

```go
page.OnComponentEvent(func(event view.ComponentEvent) {
	log.Printf("%s %q raised %s", event.Component, event.Node, event.Event)
})
```

### Ajouter un composant pendant l’exécution

Les composants sont des données : une application peut donc aussi en accepter un pendant son exécution, quelle qu’en soit la provenance, par exemple un fichier choisi par l’utilisateur ou une réponse d’un serveur. Dans `main.go`, avec `bindings` déjà présent et `data` contenant le contenu d’un fichier de composant sous forme de `[]byte` :

```go
err := bindings.RegisterComponent("stat-tile", data)
```

Dès lors, il s’agit d’un composant comme les autres, et les vues ouvertes qui l’utilisent sont redessinées. Cela fonctionne aussi dans les applications compilées ; c’est ainsi qu’un plug-in ou un LLM peut y ajouter des éléments.

## Créer votre propre thème

### Comparer les apparences intégrées

Deux apparences sont intégrées : `borealis` et `australis`. Pour les comparer, choisissez-en une sous **Apparence** dans l’onglet **Projet** de l’Inspecteur. Le canevas change immédiatement, tandis que les panneaux de Constructor restent inchangés. Appuyez sur **Tout enregistrer** pour l’inscrire dans le fichier de la vue ; l’application en cours d’exécution l’adopte alors. Manuellement, il s’agit de `theme.family` en haut de votre vue. Les modes clair et sombre passent progressivement de l’un à l’autre : essayez **Apparence** dans l’application en cours d’exécution.

@image{light="/assets/constructor/project-tab-light.webp" dark="/assets/constructor/project-tab-dark.webp" alt="Onglet Projet de l’Inspecteur : l’apparence, la couleur principale et le rayon des angles du thème, ainsi que les nouvelles vues, les nouveaux composants et les nouveaux thèmes" expand}

### Écrire votre propre thème

Pour créer votre propre thème, choisissez **Nouveau thème…** dans l’onglet Projet, ce qui ouvre le fichier à côté de la conception, ou créez un fichier de thème. En Go, `skins.ParseTheme` lit le même format et `window.Theme` accepte la valeur renvoyée. Pour créer le fichier depuis un terminal :

```sh
wails3 edit new theme brand
```

Remplacez tout le contenu de `views/themes/brand.theme.json` par ce qui suit :

```json
{
  "extends": "australis",
  "tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
  "dark": { "primary": "#a78bfa" },
  "metrics": { "buttonHeight": 40 }
}
```

### Appliquer le thème

Choisissez **Marque** sous Apparence, ou définissez `"theme": { "family": "brand" }` dans votre vue, puis enregistrez. Tous les contrôles suivent le thème, car celui-ci modifie les mêmes widgets au lieu de les remplacer. Si un jeton est mal orthographié, une erreur indique les noms que vous pouvez utiliser.

Une application peut également changer de thème pendant son exécution, par exemple depuis un écran de paramètres, avec `page.SetFamily("brand")` sur la vue chargée. Les contrôles conservent leur état.

Étape suivante : [Travailler avec un agent d’IA](/experimental/constructor/agents/).
