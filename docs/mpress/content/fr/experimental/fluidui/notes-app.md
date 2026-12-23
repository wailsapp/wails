---
title: "Listes, formulaires et données"
description: "Des listes d’enregistrements, un formulaire pour en modifier un et un stockage sur disque ou dans une base de données, illustrés par une application de notes dans un seul fichier Go."
slug: "experimental/fluidui/notes-app"
sourcePath: "experimental/fluidui/notes-app.md"
---

Ce guide présente les éléments nécessaires à la plupart des applications : une liste d’enregistrements, un formulaire pour en modifier un et un emplacement où les conserver, sur disque ou dans une base de données. Il s’appuie sur une application complète, une application de notes dans un seul fichier, puis en explique chaque partie. Remplacez tout le contenu de `main.go` par celui-ci, puis enregistrez.

Ce guide suppose que vous connaissez [État et liaison](/experimental/fluidui/state/) ainsi que
[Événements et actions](/experimental/fluidui/events/). Si vous préférez créer progressivement une application similaire avec un stockage SQLite, suivez le tutoriel [Notes en Go avec FluidUI](/tutorials/05-notes-fluidui/).
Pour créer une application de notes sans écrire de code Go, consultez
[Une application de notes à partir d’un fichier de données](/experimental/constructor/notes-app/).

## L’application complète

<!-- compile: notes -->
```go
// Command notes is a notes application in one file: a list of structs, a form on a
// struct, and JSON kept under the user's config directory.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

func noteID(n Note) string { return n.ID }

// The IDs of what a test presses, types into and reads. Nothing else needs one: a
// window names the rest by their place.
const (
	newButton    = "new"
	noteList     = "notes"
	noteCount    = "count"
	hint         = "nothing"
	noteForm     = "note"
	titleField   = "title"
	titleInput   = "title-input"
	bodyInput    = "body-input"
	saveButton   = "save"
	deleteButton = "delete"
)

func load(file string) ([]Note, error) {
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var notes []Note
	return notes, json.Unmarshal(data, &notes)
}

// store replaces the file in one step, so a failed write loses nothing.
func store(file string, notes []Note) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(notes, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(file+".tmp", data, 0o644); err != nil {
		return err
	}
	return os.Rename(file+".tmp", file)
}

// notes is the window. It reads the notes first, so a file it cannot read stops here.
func notes() fluidui.Element {
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	file := filepath.Join(dir, "wails-notes", "notes.json")
	stored, err := load(file)
	if err != nil {
		log.Fatal(err)
	}
	rows := fluidui.NewProperty(stored)
	current := fluidui.NewProperty(Note{})
	fluidui.Keep(rows, func(all []Note) error { return store(file, all) })

	save := func(n Note) error {
		all := rows.Get()
		if i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID }); i >= 0 {
			all[i] = n
		} else {
			all = append(all, n)
		}
		rows.Set(all)
		return nil
	}
	remove := func(n Note) error {
		rows.Set(slices.DeleteFunc(rows.Get(), func(o Note) bool { return o.ID == n.ID }))
		return nil
	}
	row := func(n Note) fluidui.Element {
		return fluidui.FlexColumn(fluidui.Text(n.Title).Weight(600), fluidui.Text(n.Body).FontSize(12)).Gap(2)
	}
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })
	count := fluidui.Computed(rows, func(all []Note) string {
		if len(all) == 1 {
			return "1 note"
		}
		return fmt.Sprint(len(all), " notes")
	})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").ID(newButton).OnClick(func() {
				current.Set(Note{ID: strconv.FormatInt(time.Now().UnixNano(), 36)})
			}),
			fluidui.List(rows, row).ID(noteList).Key(noteID).Select(current).Grow(1),
			fluidui.Text("").ID(noteCount).BindText(count).FontSize(12),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").ID(hint).BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().ID(titleInput).BindValue(title)).ID(titleField).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().ID(bodyInput).BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save").ID(saveButton),
				fluidui.Button("Delete").ID(deleteButton).Variant(fluidui.Destructive).DoWith(fluidui.With(current, remove)),
			).Gap(8),
		).ID(noteForm).BindVisible(editing).Grow(1).Padding(24),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/notes-light.webp" dark="/assets/fluidui/notes-dark.webp" alt="L’application avec trois notes : Courses est sélectionnée dans la liste, et son titre ainsi que son contenu sont ouverts pour modification avec les boutons Enregistrer et Supprimer" expand}

## Fonctionnement de l’application de notes

### Un seul type pour tout

`Note` remplit quatre rôles : c’est une ligne de la liste, la valeur du formulaire, l’argument de l’enregistrement et ce qui est stocké sur disque. Aucun champ n’est copié d’une structure à une autre.

### Fenêtre et état

`notes` est la fenêtre, et `window.Content` la reçoit, car une fonction qui renvoie un `Element` suffit à une fenêtre. `rows` contient toutes les notes. `current` contient celle en cours de modification, qui constitue un brouillon. Toute modification apportée à celui-ci atteint `rows` lors de l’exécution de `save`.

### La liste

`fluidui.List` affiche `rows`, avec un `Element` par ligne. Seules les lignes visibles existent : dix mille notes ne coûtent donc pas plus qu’un plein écran. `Key` indique ce qui identifie une ligne. `Select` copie la ligne sélectionnée dans `current` ; appuyer sur une ligne remplit donc le formulaire. Une valeur dont la clé ne correspond à aucune ligne ne sélectionne rien. C’est ainsi que **Nouvelle note** crée une note qui ne figure pas encore dans la liste, et que la suppression d’une ligne vide `current`.

### Identifiants

Seuls les éléments sur lesquels un test appuie, dans lesquels il saisit du texte ou dont il lit le contenu possèdent un identifiant. Ces identifiants sont des constantes : une faute de frappe empêche donc la compilation. Aucun autre élément n’en a besoin : une fenêtre désigne les autres par leur emplacement, et les lignes d’une liste par leur emplacement dans la ligne.

### Champs et valeurs dérivées

`fluidui.FieldOf` présente un champ de `current` sous une forme à laquelle un contrôle peut se lier. Ainsi, saisir du texte dans **Titre** modifie `Title` sans toucher à `Body`. `fluidui.Computed` dérive une valeur qui reste à jour : ici, le nombre de notes et le choix entre l’affichage du formulaire et celui de l’indication.

### Le formulaire et ses actions

`fluidui.FormOf` est un formulaire portant sur `current`. `Required` suffit : si vous appuyez sur **Enregistrer** alors que le titre est vide, le champ en indique la raison et reçoit le focus. Le dernier bouton de sa variante par défaut envoie le formulaire, tout comme la touche Entrée dans un champ sur une seule ligne, puis `save` s’exécute avec la note telle qu’elle était à cet instant. Les actions s’exécutent une par une, dans l’ordre et hors du thread de l’interface ; `save` et `remove` peuvent donc lire et définir `rows` sans verrou. `DoWith` et `fluidui.With` appliquent le même traitement à **Supprimer**.

### Enregistrement sur disque

`fluidui.Keep` appelle `store` après chaque modification, hors du thread de l’interface, afin que celle-ci n’attende jamais le disque. Si des modifications surviennent pendant l’enregistrement, seule la plus récente est écrite. `store` écrit un nouveau fichier puis le renomme : un échec d’écriture n’entraîne donc aucune perte. Conservez vos données dans `os.UserConfigDir()`, et non à côté de l’application, qui peut se trouver dans un emplacement où elle ne peut pas écrire.

### Erreurs

Lorsqu’une action ou un `Keep` renvoie une erreur, celle-ci s’affiche dans une notification toast ; `store` doit donc seulement indiquer ce qui s’est mal passé. Ce comportement par défaut peut être remplacé. `UI.OnActionError` reçoit chaque échec.

## Listes d’enregistrements

Une liste d’enregistrements est constituée d’un `fluidui.Property` portant sur une tranche, d’une fonction qui crée une ligne et de `Key`. Remplacez `main.go` par ce qui suit, puis exécutez-le. Il contient deux notes ayant le même titre :

<!-- compile: rows -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

type Note struct {
	ID, Title, Body string
}

func main() {
	notes := fluidui.NewProperty([]Note{
		{"1", "Shopping list", "Milk and eggs"},
		{"2", "Shopping list", "Flour and butter"},
	})
	current, opened := fluidui.NewProperty(Note{}), fluidui.NewProperty("Nothing opened yet")
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	records := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.List(notes, func(n Note) fluidui.Element { return fluidui.Text(n.Title) }).
				Key(func(n Note) string { return n.ID }).
				Select(current).
				OnRow(func(n Note) error {
					opened.Set("Opened note " + n.ID)
					return nil
				}).Height(fluidui.Px(120)),
			fluidui.Input().BindValue(body).Fluid(),
			fluidui.Text("").BindText(opened).Muted(),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "Records",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Records", Width: 420, Height: 300,
		Content: window.Content(records),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

@image{light="/assets/fluidui/rows-light.webp" dark="/assets/fluidui/rows-dark.webp" alt="Deux enregistrements portant le même titre, le second étant sélectionné, et le champ situé en dessous affichant son contenu ainsi que la note qui a été ouverte" expand}

### Pourquoi les lignes ont besoin de clés

Appuyez sur la deuxième ligne : **Farine et beurre** apparaît, car `Key` indique qu’une ligne est définie par son `ID`, quel que soit son contenu affiché. C’est ce qui permet d’enregistrer ou de supprimer la ligne sélectionnée en toute sécurité. Les clés doivent être uniques, ne doivent pas être vides et ne doivent pas changer lors de la modification d’un enregistrement. Utilisez donc un identifiant, jamais un titre. `Select` exige `Key` et refuse de démarrer sans lui.

### Sélection et ouverture des lignes

`Select` conserve dans `current` une copie de la ligne entière, que le formulaire modifie. `OnRow` s’exécute dans la file d’attente des actions avec la ligne sélectionnée ; il peut donc être lent et reçoit la ligne telle qu’elle était à cet instant.

### Hauteur de la liste

Une liste remplit son parent, sauf si vous lui attribuez une hauteur. Dans un élément défilable, aucune hauteur n’est disponible à remplir : la liste est donc aussi haute que ses lignes, dans la limite de la hauteur de la fenêtre, puis fait elle-même défiler le reste.

## Stockage dans une base de données

### Définir la table

`pkg/data` conserve des structures dans SQLite, entièrement en Go, et n’ajoute donc aucune bibliothèque C à la compilation. La structure constitue le schéma et aucun SQL n’est nécessaire : le formulaire, la ligne et l’enregistrement forment ainsi une seule valeur :

```go
type Note struct {
	ID    string
	Title string
	Body  string
}

db, err := data.OpenApp("notes") // data.db in the user's config folder
if err != nil {
	log.Fatal(err)
}
store, err := data.Open[Note](db) // makes the table, or adds what is new
if err != nil {
	log.Fatal(err)
}
all, err := store.Rows(data.OrderBy("Title")) // a live list, loaded before the window opens
if err != nil {
	log.Fatal(err)
}
```

### Lier la base à l’interface

`all` se lie comme n’importe quel `Ref`, tandis que `store.Put` et `store.Delete` sont directement les fonctions reçues par un formulaire et une action. `fields` représente les champs du formulaire, comme dans l’application complète ci-dessus :

```go
fluidui.List(all, row).ID(noteList).Key(noteID).Select(current)
fluidui.FormOf(current, store.Put, fields...).ID(noteForm)
fluidui.Button("Delete").ID(deleteButton).DoWith(fluidui.With(current, store.Delete))
fluidui.Button("New note").ID(newButton).OnClick(func() { current.Set(Note{ID: data.NewID()}) })
```

Comme toute action, une écriture s’exécute hors du thread de l’interface, et la liste est à jour lorsqu’elle se termine. Un échec devient l’erreur de l’action. Attribuez son identifiant au brouillon lors de sa création afin que deux enregistrements successifs mettent à jour le même enregistrement.

### Dépendances et renommages

Exécutez `go mod tidy` après la première importation afin d’ajouter le pilote à `go.mod`. Un projet qui n’importe jamais `pkg/data` ne contient pas SQLite. Pour renommer un champ, conservez son identifiant au moyen d’une balise contenant l’ancien nom, comme dans ``Heading string `data:"Title"` `` : la colonne et ses valeurs sont alors préservées. `go doc github.com/wailsapp/wails/v3/pkg/data` contient le reste.

Suite : [Écrans et navigation](/experimental/fluidui/screens/).
