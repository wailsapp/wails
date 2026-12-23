---
title: "Connecter les vues à Go"
description: "Liez une vue aux propriétés et aux actions Go, avec des formulaires, des listes et des données chargées au démarrage, combinez Go et les vues, puis abandonnez JSON."
slug: "experimental/constructor/go"
sourcePath: "experimental/constructor/go.md"
---

Les vues ne contiennent jamais de logique. Elles nomment l’état et les actions Go, et Wails les connecte.

@image{light="/assets/constructor/events-light.webp" dark="/assets/constructor/events-dark.webp" alt="Les propriétés du bouton Enregistrer : son libellé, sa variante et ses liaisons, ainsi que son événement Clic, qui appelle preferences.save" expand}

## Ajouter une propriété et une action

Ajoutez un compteur à `views/preferences.go`. La structure comporte deux nouveaux champs, ainsi qu’une nouvelle méthode en dessous :

```go
type Preferences struct {
	Name       fluidui.Property[string]
	Updates    fluidui.Property[bool]
	Appearance fluidui.Property[string]
	Status     fluidui.Property[string]
	Count      fluidui.Property[string]
	taps       int
}

// Tap counts presses of the Tap button.
func (p *Preferences) Tap() error {
	p.taps++
	p.Count.Set(fmt.Sprintf("Tapped %d times", p.taps))
	return nil
}
```

Une vue peut se lier aux champs exportés ; les champs non exportés vous appartiennent. Le `Get()` d’une propriété la lit et son `Set()` la modifie, puis la vue se met à jour. Enregistrez : l’exécution régénère les liaisons, reconstruit l’application et la redémarre.

### Utiliser les nouveaux noms dans la vue

Les nouveaux noms sont maintenant disponibles, y compris dans Constructor. Ajoutez ces deux nœuds à la liste `children` de la page dans votre vue, après le bouton Enregistrer :

```json
{
  "id": "tap",
  "type": "button",
  "props": { "label": "Tap" },
  "events": { "click": "preferences.tap" }
},
{
  "id": "count",
  "type": "text",
  "props": { "text": "" },
  "bindings": { "text": { "source": "preferences.count", "mode": "oneWay" } }
}
```

`preferences.tap` désigne la méthode `Tap` du type `Preferences`, et `preferences.count` son champ `Count`. La modification du code Go nécessitait une compilation. La modification ultérieure de la vue n’en a pas nécessité.

## Formulaires, listes et données

### Formulaires

Un formulaire nécessite une action. Placez les champs et les boutons dans un `form` et connectez son événement `submit` :

```json
{
  "id": "note",
  "type": "form",
  "props": { "reset": true },
  "events": { "submit": "notes.save" },
  "children": [
    {
      "id": "title",
      "type": "input",
      "props": { "label": "Title", "required": true },
      "bindings": {
        "value": { "source": "notes.title", "mode": "twoWay" },
        "error": { "source": "notes.titleError", "mode": "oneWay" }
      }
    },
    { "id": "save", "type": "button", "props": { "label": "Save" } }
  ]
}
```

`submit` se déclenche lorsque vous appuyez sur Entrée dans un champ d’une seule ligne, ainsi que depuis le dernier bouton principal du formulaire. Les règles telles que `required`, `pattern`, `minlength` et `inputType` s’exécutent à la sortie d’un champ et lors de l’envoi : un champ non valide indique la raison de l’échec et l’action ne s’exécute pas. Depuis l’action, définissez la propriété liée à `error` pour afficher votre propre message sur un champ. `reset` efface le formulaire après un envoi réussi. Le fichier `AGENTS.md` de chaque projet contient la liste complète.

### Listes

Une liste d’enregistrements est le `fluidui.List` des [listes d’enregistrements](/experimental/fluidui/notes-app/#lists-of-records), écrit sous forme de vue. Créez-en une dans Constructor, dans le projet issu du modèle **Vide** ou de tout autre modèle :

1. Ajoutez une **Liste** depuis la bibliothèque, cliquez dessus avec le bouton droit et choisissez **Lier les lignes (enregistrements)…**.
2. Saisissez un nom tel que `notes` et appuyez sur Entrée. `views/home.go` reçoit une propriété contenant les lignes et, s’il n’en existe aucune, une structure pour les représenter :

   ```go
   type Home struct {
   	Message fluidui.Property[string]
   	Notes   fluidui.Property[[]Note]
   }

   // Note is one record. ID identifies it, so keep it unique and unchanging: a list
   // follows its rows, and finds the chosen one, by this and never by what they say.
   type Note struct {
   	ID    string
   	Title string
   }
   ```

   Le nom de la structure provient de celui de la propriété. Si le projet en contient déjà une, la fenêtre contextuelle propose également **Nouvelles lignes de** pour chaque structure. La liste est connectée au cours de la même étape : `id` devient sa clé de ligne, et un élément Row contenant un élément Text qui affiche `{row.title}` devient la ligne répétée. Une seule commande Annuler supprime l’ensemble, y compris le code Go, sauf si vous avez entre-temps modifié la structure. Le canevas et l’aperçu affichent trois exemples de lignes ; la première est celle à modifier.
3. Cliquez sur la liste avec le bouton droit, choisissez **Lier la sélection (l’enregistrement choisi)…**, puis appuyez sur Entrée. Cela ajoute `Selected fluidui.Property[Note]`, qui conserve la valeur de la ligne choisie.
4. Ajoutez un champ à `Note` : il sera proposé partout où il peut être utilisé. Cliquez avec le bouton droit sur un contrôle de la ligne et choisissez **Afficher un champ de ligne…** pour utiliser `{row.title}` sans le saisir, ou utilisez **Champ de ligne** dans l’inspecteur. Cliquez avec le bouton droit sur un élément Input ailleurs, puis choisissez **Lier la valeur…** : `home.selected.title` vous est proposé pour modifier ce champ de l’enregistrement choisi.
5. L’option **Au clic…** de la liste crée une action qui reçoit la ligne : `func (h *Home)
   Opened(row Note) error`. Il en va de même pour un bouton placé dans la ligne, ce qui permet d’ajouter à celle-ci une action Supprimer.

#### Choisir une clé de ligne

Dans l’inspecteur, **Clé de ligne** permet de choisir parmi les champs de la structure. Constructor choisit `id`, puis `uuid` ou `guid`, puis un champ propre à la structure tel que `noteID`, puis un champ se terminant par `ID`, et enfin `key` ou `slug`. Si aucun de ces champs n’existe, il ne choisit rien et le signale ; il n’utilisera pas un titre, car deux notes portant le même titre deviendraient alors une seule ligne.

#### La liste dans un fichier de vue

Voici la même liste dans un fichier de vue :

```json
{
  "id": "notes",
  "type": "list",
  "props": { "rowKey": "id" },
  "bindings": {
    "rows": { "source": "home.notes", "mode": "oneWay" },
    "selected": { "source": "home.selected", "mode": "twoWay" }
  },
  "events": { "click": "home.opened" },
  "children": [
    {
      "id": "row",
      "type": "row",
      "children": [{ "id": "title", "type": "text", "props": { "text": "{row.title}" } }]
    }
  ]
}
```

- L’unique enfant constitue la ligne. Pour y placer plusieurs contrôles, utilisez un `row` ou un `card`.
- Dans n’importe lequel de ses textes, `{row.title}` correspond au `Title` de la ligne, et `ID` à `{row.id}`. Une ligne est construite à partir de sa valeur : elle dispose donc de ces éléments, mais pas de `bindings`. Lors du chargement de la vue, l’application signale tout champ nommé qui n’existe pas dans la structure. `wails3 edit check` ne peut pas voir la structure ; il émet donc seulement un avertissement lorsqu’aucun exemple de ligne ne contient le champ.
- Une ligne choisit son apparence de la même manière : avec `"variant": "{row.tone}"` sur un badge, ou `"background": "{row.colour}"` dans son `style`. Si le composant ne peut pas accepter une valeur, il affiche sa valeur par défaut et l’erreur est signalée une fois. En dehors d’une ligne, liez plutôt `variant` ou `style.background` à une propriété de type chaîne.
- `rows` est unidirectionnel, et `selected` nécessite `rowKey`. Un champ de `selected` qui est un `string`, `bool`, `float64` ou `[]string` peut être lié par son nom, comme dans `home.selected.title`.
- Une action qui accepte une structure reçoit la ligne, depuis le `click` de la liste ou depuis un contrôle de la ligne. Partout ailleurs, indiquez la provenance de sa valeur avec `"with": { "click": "home.selected" }`.

#### Une liste de texte brut

Une liste qui ne contient que du texte peut tout de même être une `fluidui.Property[[]string]`, avec `items` pour les lignes, `value` pour une `fluidui.Property[string]` qui contient l’élément choisi, et l’option **Sélectionnable** activée. Constructor active Sélectionnable lorsque vous liez `value`. Les `items` de `props` sont des exemples de lignes destinés au canevas ; l’application affiche la propriété à la place :

```json
{
  "id": "tags",
  "type": "list",
  "props": { "selectable": true, "items": ["Home", "Work"] },
  "bindings": {
    "items": { "source": "home.tags", "mode": "oneWay" },
    "value": { "source": "home.tag", "mode": "twoWay" }
  }
}
```

Une ligne de texte n’est identifiée que par son contenu. Deux lignes contenant le même texte constituent un seul choix : `value` contient le texte, de sorte que rien ne permet de déterminer laquelle a été activée, et toutes deux sont marquées pour l’indiquer. N’utilisez pas cette forme pour un élément qu’une personne peut enregistrer ou supprimer. Si deux lignes sont identiques, `wails3 edit check` émet un avertissement à propos des exemples de lignes ; lorsque les lignes proviennent de Go, une exécution de développement affiche un avertissement dans le terminal et la console.

Définir `value` depuis Go déplace la marque, tout comme définir `selected` ; effacer cette valeur ne sélectionne rien.

### Charger les données au démarrage de l’application

Faites un clic droit sur la page, puis choisissez **Au chargement…**. Cela ajoute une méthode vide au type de votre vue :

```go
// Load is an action home.view.json can call.
func (h *Home) Load() error {
	return nil
}
```

Complétez-la avec les données à charger, par exemple
`h.Notes.Set([]Note{{ID: "1", Title: "First note"}})`.

Elle s’exécute une seule fois, hors du thread d’interface utilisateur, lors de la première ouverture de la vue. Un enregistrement qui recharge la vue ne la réexécute pas, pas plus que la fermeture puis la réouverture d’une fenêtre. Vous pouvez également effectuer cette opération dans `main.go` avant `LoadView` ; c’est ainsi que Settings appelle `preferences.Open()`.

Conservez ce que vous enregistrez dans `os.UserConfigDir()`, et non à côté de l’application, qui peut se trouver dans un emplacement où elle ne peut pas écrire. `views/preferences.go` dans Settings procède ainsi.

## Combiner Go et les vues

### Placer du code Go dans une vue

Une vue peut contenir du code Go. Ajoutez au type de la vue une méthode qui renvoie un `fluidui.Element` :

```go
// Stamp is Go inside the view.
func (h *Home) Stamp() fluidui.Element {
	return fluidui.Button("Drawn by Go").Do(func() error {
		h.Message.Set("Pressed in Go")
		return nil
	})
}
```

Ajoutez un **Élément Go** depuis la bibliothèque, puis choisissez `home.stamp` pour l’**Emplacement** dans l’inspecteur. Constructor n’exécute pas votre code Go : le canevas et l’aperçu affichent donc un espace réservé indiquant `Go element · home.stamp`, tandis que l’application en cours d’exécution affiche le bouton. Dans un fichier de vue, il s’agit d’un seul nœud :

```json
{ "id": "stamp", "type": "go-element", "props": { "slot": "home.stamp" } }
```

`views.Register` connecte la méthode pour vous. Pour une fonction qui n’appartient pas au type de la vue, appelez `bindings.Slot("home.stamp", build)` avant `LoadView`.

### Placer une vue dans du code Go

Go peut également contenir une vue. `Element` place une vue chargée dans une arborescence que vous avez construite ; elle adopte alors l’apparence de son environnement, et ses liaisons et actions fonctionnent comme dans une fenêtre :

```go
home := &views.Home{}
bindings := view.NewBindings()
views.Register(bindings, home)
page, err := view.LoadView(views.Files, "home.view.json", bindings)
if err != nil {
	log.Fatal(err)
}
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "Notes", Width: 760, Height: 640,
	Content: window.Content(func() fluidui.Element {
		return fluidui.FlexRow(
			fluidui.Button("From Go").Do(func() error {
				home.Message.Set("Set by the Go around it")
				return nil
			}),
			page.Element("home"),
		).Gap(12).Padding(12)
	}),
})
```

## Convertir une vue en Go (éjection)

Lorsqu’un écran est devenu trop complexe pour sa vue, écrivez-le une fois en Go :

```sh
wails3 edit eject --view home.view.json
```

Cette commande écrit `views/home_view.go` avec `func HomeView(home *Home) fluidui.Element`, à l’aide des constructeurs que vous auriez saisis. Une liste de lignes devient un `fluidui.List` avec ses `Key`, `Select` et `OnRow`. Le fichier vous appartient : il ne comporte aucun en-tête indiquant qu’il a été généré et rien ne le relit. La conversion est donc à sens unique, et la commande d’éjection refuse de l’écraser. Affichez-le depuis `main.go` :

```go
home := &views.Home{}
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "Notes", Width: 560, Height: 620,
	Content: window.Content(func() fluidui.Element { return views.HomeView(home) }),
})
```

### Ce qui n’est pas conservé

La commande d’éjection affiche les éléments qui n’ont pas été conservés, chacun étant signalé par un `TODO` dans le code. Un texte lié est le cas habituel : une vue affiche son propre texte tant que la propriété n’a pas de valeur, tandis que le code Go affiche la propriété ; définissez-la donc depuis Go. Constructor ne propose aucun bouton pour cette opération : exécutez-la dans un terminal.

Suite : [Une application de prise de notes alimentée par un fichier de données](/experimental/constructor/notes-app/).
