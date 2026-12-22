---
title: "Conserver l’état après une recompilation"
description: "Ce que wails3 dev transmet de la version en cours d’exécution à celle qui la remplace, ce qu’il omet et comment redémarrer sans rien conserver."
slug: "experimental/fluidui/rebuild-state"
sourcePath: "experimental/fluidui/rebuild-state.md"
---

Lorsque vous enregistrez un fichier Go, `wails3 dev` recompile l’application et lance la nouvelle version.
Avant l’arrêt de l’ancienne version, son état est transmis à la nouvelle. La nouvelle fenêtre s’ouvre avec les valeurs que vous avez saisies, l’onglet que vous consultiez, la position de défilement et la position du curseur.

Cela se produit uniquement avec `wails3 dev` et avec **Run** de Constructor, qui l’utilise. L’enregistrement d’un fichier de vue ne déclenche aucune recompilation ; rien n’est donc perdu non plus dans ce cas : consultez [Fichiers de vue](/experimental/constructor/views/). Une application compilée ne conserve rien.

## Essayez

Lancez l’application de démarrage avec `wails3 dev`, saisissez votre nom dans le champ, puis appuyez sur **Saluer**. Remplacez ensuite `"Greet"` par `"Say hello"` dans `main.go` et enregistrez. L’application redémarre en conservant votre nom dans le champ et le message de salutation affiché, tandis que le terminal indique :

```text
[backend] Kept 2 values and 2 widget states across the rebuild
```

Les deux valeurs correspondent au texte du champ et au message de salutation. Les deux états de widgets correspondent au curseur dans le champ et au focus, qui se trouve toujours sur le bouton.

## Les propriétés sont restaurées par leur nom

Une propriété est restaurée lorsqu’elle possède un nom. Elle peut en recevoir un de deux manières.

- **La liaison à un contrôle lui attribue un nom** composé de l’ID du contrôle et de ce que définit la liaison.
  `fluidui.Input().ID("name").BindValue(name)` nomme la propriété `name.value`. Les contrôles de l’application de démarrage n’ont pas d’ID ; ils sont donc nommés selon leur emplacement : la propriété de son champ est `@flex1/input1.value` et celle de son titre est `@flex1/text1.text`. Un nom fondé sur l’emplacement change lorsque le contrôle est déplacé, par exemple si un autre champ est placé au-dessus. Attribuez donc un ID au contrôle si sa valeur doit survivre à ce déplacement. Une propriété liée à plusieurs contrôles conserve le premier nom.
- **`Named` nomme une propriété qui n’est liée à rien**, par exemple un compteur conservé par votre code :

```go
count := fluidui.NewProperty(0).Named("count")
```

Une propriété sans nom reprend la valeur que lui attribue `main`.

Un `fluidui.Nav`, qui conserve la page consultée par l’utilisateur ainsi que son historique de navigation arrière et avant, est restauré de la même manière dès qu’il est lié à un contrôle.

### Modifier le code

La valeur initiale de chaque propriété est celle que lui attribue le code, comme `0` dans `fluidui.NewProperty(0)`. Une propriété n’est restaurée que si sa valeur initiale est identique dans les deux versions.

| Votre modification | Après la recompilation |
| --- | --- |
| Aucune modification de la propriété | Elle conserve la valeur qu’elle avait |
| Sa valeur initiale, par exemple de `fluidui.NewProperty(0)` à `fluidui.NewProperty(5)` | Elle prend la valeur initiale 5 ; votre modification est donc visible |
| Ajout ou suppression d’un champ de la structure qu’elle contient | Elle prend généralement sa nouvelle valeur initiale, car celle-ci a également changé |
| Son type, par exemple de `int` à `string` | Elle prend sa valeur initiale et le terminal indique `count: its type changed from int to string, so it started fresh` |
| Vous ajoutez une propriété | Elle prend sa valeur initiale |

## Les actions effectuées dans la fenêtre sont restaurées par ID

Chaque widget possède un ID : celui que vous lui attribuez avec `.ID(...)` ou, à défaut, un ID dérivé de son emplacement dans la fenêtre, tel que `@flex1/input2`. Dans chaque fenêtre, vos actions sur un widget sont restaurées sur le widget qui possède le même ID :

- la position de défilement d’une zone défilable
- le widget qui avait le focus
- le curseur et la sélection dans un champ de texte
- la valeur d’un contrôle qui n’est lié à rien, si sa valeur initiale est identique dans les deux versions

| Contrôle | Sa valeur |
| --- | --- |
| Input, Textarea | Le texte |
| Checkbox, Switch, Toggle | Coché ou non |
| Slider | Le nombre |
| Select | Le choix |
| Radio group, Pagination | Le choix |
| Tabs | L’onglet affiché |
| Collapsible, Accordion | Les éléments ouverts |

### Comment un contrôle est restauré

Un contrôle restauré est défini comme le ferait une personne, de sorte que votre code en est informé : un gestionnaire `OnChange` ou `OnOpenChange` s’exécute et une zone de recherche applique de nouveau son filtre. En revanche, un contrôle alimenté par une liaison reçoit sa valeur de sa propriété, qui est restaurée par son nom.

### Widgets ajoutés ultérieurement et noms des fenêtres

Un widget ajouté par la fenêtre après son ouverture, comme une ligne ajoutée par une liste à mesure que ses données arrivent, récupère son état lorsque la nouvelle version l’ajoute.

Les fenêtres sont distinguées d’abord par leur nom, puis par leur titre. Deux fenêtres ouvertes portant le même nom sont conservées dans leur ordre d’ouverture, sous les noms `Notes` et `Notes (2)`.

## Ce qui n’est jamais conservé

- Une propriété sans nom. Donnez-lui un nom avec `Named`.
- Un secret : une propriété liée à un champ de mot de passe ou marquée avec `MarkSecret`. Un champ de mot de passe ne conserve pas non plus le curseur ni la sélection.
- Une valeur calculée, créée avec `fluidui.Computed`. Elle est recalculée à partir des valeurs dont elle dépend.
- Une valeur qui n’est pas identique après sa sérialisation en JSON, par exemple une valeur contenant un pointeur ou une fonction. L’état est transmis entre les versions sous forme de JSON, en mémoire, et n’est jamais écrit sur le disque.
- Deux propriétés portant le même nom, par exemple une propriété que chacune de deux fenêtres crée pour elle-même et lie à un contrôle doté du même ID. Aucune des deux n’est conservée et le terminal indique `count: two properties have this name, so neither was kept; give one its own with Named`.
- Tout ce qui n’est pas une valeur : fichiers ouverts, connexions réseau et goroutines.
- L’état d’une page web. Le rechargement propre au serveur de développement frontend s’en charge.

Le terminal indique ce qui n’a pas pu être conservé une seule fois par session, et non à chaque enregistrement.

## Lorsqu’une valeur n’est pas restaurée

Commencez par consulter le terminal : tout ce qui n’a pas pu être conservé y est signalé la première fois. Vérifiez ensuite les points suivants :

1. **La propriété possède-t-elle un nom ?** Liez-la à un contrôle ou appelez `Named`.
2. **Sa valeur initiale a-t-elle changé ?** Dans ce cas, la nouvelle valeur initiale doit s’afficher.
3. **Le widget possède-t-il le même ID dans les deux versions ?** Un ID construit à partir d’un compteur ou d’une valeur aléatoire change à chaque compilation.
4. **S’agit-il d’un secret ?** Les secrets ne sont jamais restaurés.

### Lorsque l’ancienne version tarde à répondre

Lorsque la version en cours d’exécution ne répond pas dans un délai de 1.5 secondes, la nouvelle démarre sans rien conserver et le terminal indique
`the build that was running did not answer in time (paused in a debugger?), so this one started fresh`.
Cela se produit lorsque l’application est arrêtée à un point d’arrêt ou trop occupée pour répondre. Constructor laisse une application arrêtée à un point d’arrêt reprendre son exécution avant de la recompiler, afin que son état soit conservé.

### Windows et appareils mobiles

Sous Windows, la version en cours d’exécution s’arrête avant le démarrage de la nouvelle. Son état est donc récupéré juste avant son arrêt, puis restauré de la même manière.

Sur les téléphones et les tablettes, rien n’est conservé : l’application s’exécute sur l’appareil, hors de portée de `wails3 dev`.

## Redémarrer sans rien conserver

| Objectif | Action |
| --- | --- |
| Redémarrer une fois sans rien conserver | Saisissez `n` et appuyez sur Entrée dans le terminal `wails3 dev` |
| Ne rien conserver pendant toute une session | Exécutez `wails3 dev --fresh` |
| Redémarrer dans Constructor sans rien conserver | Cliquez sur **Redémarrer à neuf**, à côté d’Arrêter |

## Afficher et modifier les valeurs pendant l’exécution

Ces mêmes noms vous permettent d’afficher et de modifier les propriétés d’une application en cours d’exécution sans la reconstruire. Le panneau **État** de Constructor les répertorie : consultez [Le panneau État](/experimental/constructor/visual-editor/#the-state-panel). Un agent d’IA peut faire de même au moyen des outils de l’application : consultez [Captures d’écran et agents d’IA](/experimental/fluidui/agents/).

Suite : [Limites connues](/experimental/fluidui/what-to-expect/).
