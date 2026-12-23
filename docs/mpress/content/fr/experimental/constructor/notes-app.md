---
title: "Une application de notes à partir d’un fichier de données"
description: "Créez une application de notes à partir de vues et d’un fichier de données, sans écrire votre propre code Go."
slug: "experimental/constructor/notes-app"
sourcePath: "experimental/constructor/notes-app.md"
---

Jusqu’ici, tout partait de Go. Ce n’est pas le cas ici. Quatre commandes créent une application de notes qui enregistre ce que vous écrivez :

@image{light="/assets/constructor/notes-design-light.webp" dark="/assets/constructor/notes-design-dark.webp" alt="L’exemple Notes dans Constructor : la liste, l’éditeur et la barre d’état sur le canevas, chacun relié à sa propriété ou à son action" expand}

```sh
wails3 init -n notes -t views-blank
cd notes
wails3 edit data new note --fields 'title!,body:text,done:bool'
wails3 edit data scaffold note --view home --replace
wails3 dev
```

## Ce que vous obtenez

Vous obtenez une liste de notes à côté d’un formulaire, avec les actions Nouveau, Enregistrer et Supprimer. Les notes sont stockées dans `data.db`, dans le dossier de l’application sous `os.UserConfigDir()`, et sont toujours présentes au démarrage suivant.
Le premier objet exécute `go mod tidy`, car c’est lui qui ajoute la base de données au projet. Un projet sans fichier de données ne contient pas SQLite.

## Créer l’objet de données

`wails3 edit data new` a écrit `views/data/note.data.json`, qui constitue la source de vérité d’une note.
Il s’agit de JSON brut : un objet dans un fichier, toujours dans le même ordre :

```json
{
  "version": 1,
  "name": "Note",
  "table": "note",
  "fields": [
    { "id": "id", "name": "ID", "type": "string", "key": true },
    { "id": "title", "name": "Title", "type": "string", "required": true },
    { "id": "body", "name": "Body", "type": "text" },
    { "id": "done", "name": "Done", "type": "bool" }
  ]
}
```

## Générer la structure Go

À partir de là, `wails3 edit sync` écrit `views/note_gen.go`, une structure semblable à celle que vous écririez vous-même, et c’est cette structure qui est livrée :

```go
type Note struct {
	ID    string `data:"id,key"`
	Title string `data:"title"`
	Body  string `data:"body"`
	Done  bool   `data:"done"`
}
```

## Générer la vue initiale

`wails3 edit data scaffold` a écrit une vue ordinaire : modifiez-la comme n’importe quelle autre. C’est un nœud `data-source`, semblable au `TDataSource` de Delphi, qui établit la connexion. Il n’affiche rien :

```json
{ "id": "data", "type": "data-source", "props": { "object": "note", "name": "notes" } }
```

### Noms fournis par la source de données

Une liste et un formulaire se lient aux éléments qu’elle fournit, avec les noms qu’aurait votre propre modèle :

| Nom | Rôle |
| --- | --- |
| `notes.rows` | Le `rows` d’une liste |
| `notes.current` | Le `selected` d’une liste, ainsi que la note modifiée par un formulaire |
| `notes.current.title` | L’un de ses champs |
| `notes.new` | Commence une nouvelle note |
| `notes.save` | Enregistre `notes.current`. Affectez-le au `submit` d’un formulaire ou au `click` d’un bouton |
| `notes.delete` | Supprime `notes.current` |
| `notes.remove` | Supprime la ligne dans laquelle il est utilisé |

Ajoutez `"order": "-title"` pour trier, en séparant les champs par des virgules, et `"limit": 50` pour obtenir les cinquante premiers. Deux vues dotées du même nœud partagent les lignes.

## Modifier l’objet pendant l’exécution

Modifiez l’objet pendant l’exécution de l’application :

```sh
wails3 edit data add-field note mood
wails3 edit data scaffold note --view home --replace
```

Le champ apparaît dans la fenêtre en cours d’exécution en moins d’une seconde, sans aucune compilation, tandis que `wails3 dev` reconstruit l’application en arrière-plan. Jusqu’à la fin de cette opération, la fenêtre utilise un type créé à partir du fichier et le journal le signale. Chaque commande indique si une application en cours d’exécution peut afficher la modification et pourquoi, au moyen de `rebuild` et `why`. Le premier objet indique qu’une compilation est nécessaire, car l’application ne contenait pas encore de base de données.

### Renommer un champ

Pour renommer un champ :

```sh
wails3 edit data rename-field note title heading
```

L’ID reste identique : la colonne et ses valeurs sont donc conservées, et le fichier de données mémorise l’ancien nom.
Les vues qui l’utilisent sont mises à jour en conséquence, mais uniquement là où elles nomment le champ : le libellé d’un contrôle, tel que **Titre** au-dessus du champ de saisie, est un texte que vous pouvez adapter. Vous devez modifier vous-même une vue qui contient des listes d’autres éléments en plus des notes, car `{row.title}` n’indique pas à quelle liste il fait référence ; la commande vous le signale.

`wails3 edit sync` lit votre code Go pour trouver les noms de champs dans `data.Where`, `data.OrderBy`, `data.Condition` et `data.Query` ; un ancien nom interrompt la compilation en indiquant le nom actuel du champ.
Il ne peut être certain que d’une requête qu’il peut rattacher à un magasin de données : une requête créée ailleurs n’est signalée que si aucune structure ne porte ce nom.

### Supprimer un champ

`wails3 edit data remove-field` refuse de supprimer un champ qu’une vue utilise ou pour lequel des enregistrements contiennent une valeur. Avec `--force`, le champ disparaît de la structure, mais sa colonne et ses valeurs restent dans la base de données. `add-field`, avec le même nom et le même type, le rétablit avec toutes ses valeurs.

## Ajouter un hook

Pour ce que l’approche sans code ne permet pas, ajoutez un hook. Il s’agit d’une méthode sur la structure générée, placée dans votre propre fichier à côté de celle-ci :

```sh
wails3 edit data hook note BeforeSave
```

```go
func (n *Note) BeforeSave() error {
	n.Mood = "checked by a hook"
	return nil
}
```

Un hook est du code Go : celui-ci nécessite donc bien une compilation. `BeforeSave` peut modifier la note ou renvoyer une erreur pour empêcher l’enregistrement, et `BeforeDelete` est son équivalent pour la suppression. Un type créé à partir d’un fichier ne possède aucune méthode : tant que le fichier est en avance sur la compilation, aucun hook ne s’exécute, et le journal comme la commande le signalent.

## Quitter l’approche sans code

Pour abandonner entièrement l’approche sans code, écrivez un modèle portant les mêmes noms. Un type `Notes` placé à côté de `note_gen.go`, avec les propriétés `Rows` et `Current` ainsi que `New`, `Save`, `Delete` et `Remove`, prend le relais de la source de données sans que la vue ne change. Une action en Go ne remplace que cette action. `datasource.New` et `datasource.Bind` dans `pkg/fluidui/view/datasource` vous fournissent un `data-source` en Go ordinaire, et `fluidui.List` et `fluidui.FormOf` utilisent directement ses différentes parties.

## Quand une compilation ne correspond pas à ses fichiers

Une compilation `production` dépourvue de `note_gen.go` pour un fichier de données ne se compile pas, car rien ne définit ce que les vues utilisent. Si son `note_gen.go` est antérieur au fichier de données, elle refuse de démarrer et en indique la raison. `wails3 build` les génère d’abord : vous ne rencontrez donc ce cas qu’avec un simple `go build` qui ne l’a pas fait.
La synchronisation refuse deux objets portant le même nom, deux champs partageant le même ID, une structure que vous avez également écrite à la main et un champ supprimé d’un fichier de données sans `remove-field`.

La même application écrite en Go est présentée dans [Écrire une application de notes](/experimental/fluidui/notes-app/), dans un seul fichier, et expliquée pas à pas dans [Notes en Go avec FluidUI](/tutorials/05-notes-fluidui/).

Suite : [Composants et thèmes](/experimental/constructor/components-themes/).
