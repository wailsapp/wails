---
title: "Notes en Go avec FluidUI"
description: "Écrivez manuellement une application de notes dans un seul fichier Go, dessinée par le GPU et stockée dans SQLite, sans interface web"
slug: "tutorials/05-notes-fluidui"
sourcePath: "tutorials/05-notes-fluidui.md"
---

Dans ce tutoriel, vous écrirez une application de notes dans un seul fichier Go. Il n’y a ni HTML, ni JavaScript, ni vue web : le GPU dessine chaque widget et votre code Go constitue toute l’interface.

![L’application de notes terminée](/assets/tutorials/notes-fluidui/finished.png)

@note{type="caution" title="Expérimental"}
FluidUI est une fonctionnalité expérimentale facultative. [Activez-la](/experimental/fluidui/#turn-it-on) avant de suivre ce tutoriel.

@end

@note{type="tip"}
Pour créer en une seule étape une application similaire qui enregistre les données dans un fichier JSON, consultez [Listes, formulaires et données](/experimental/fluidui/notes-app/). Pour en créer une sans écrire de code Go, consultez [Une application de notes à partir d’un fichier de données](/experimental/constructor/notes-app/).

@end

## Ce que vous allez créer

- Une liste de notes à gauche et un formulaire pour en modifier une à droite
- Créer, enregistrer et supprimer
- Un stockage dans SQLite, sans SQL
- Une application empaquetée que vous pouvez remettre à quelqu’un
- La même application sur iOS et Android

## Ce que vous allez apprendre

- Pourquoi une seule structure suffit pour la ligne, le formulaire et l’enregistrement stocké
- Comment les propriétés relient l’état aux widgets
- Comment les actions tiennent les opérations lentes à l’écart de l’interface
- Comment une application Wails est constituée : `application.New`, les fenêtres provenant de `app.Window` et `app.Run`
- Comment une même mise en page s’adapte à une fenêtre et à un téléphone
- Comment examiner votre application depuis le terminal, comme le fait un agent

## Installer FluidUI

Vous avez besoin de [Go 1.26](https://go.dev/dl/) ou version ultérieure et de Git, ainsi que des composants requis par votre système. Installez `wails3`. À l’étape suivante, la création du projet à partir d’un modèle FluidUI active FluidUI pour ce projet, comme l’explique [Activez-la](/experimental/fluidui/#turn-it-on) :

@tabs{sync-key="platform"}
[macOS]
Vous avez également besoin des outils de ligne de commande Xcode, disponibles depuis `xcode-select --install`.

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

[Windows]
Dans PowerShell :

```powershell
$env:Path = "$(go env GOPATH)\bin;$env:Path"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

[Linux]
Vous avez également besoin d’un compilateur C ainsi que des paquets de développement GTK 4 et WebKitGTK 6.0. Sous Ubuntu ou Debian : `sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev`.

```bash
export PATH="$(go env GOPATH)/bin:$PATH"
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
wails3 version
```

@end

Si `wails3` affiche un résultat inattendu, il se peut qu’un ancien `wails3` précède le nouveau dans votre `PATH`. `which -a wails3` (`where.exe wails3` dans PowerShell) affiche alors chaque copie dans l’ordre où elles sont essayées.

@note{type="tip" title="Dans une machine virtuelle sans GPU"}
Sous Windows ou Linux, exécutez `export WAILS_FLUIDUI_SOFTWARE=1` dans chaque terminal que vous utilisez, faute de quoi l’application s’arrête et vous en indique la raison. Dans PowerShell, utilisez `$env:WAILS_FLUIDUI_SOFTWARE = "1"`.

@end

## Créer l’application

@steps
### Créer le projet

Demandez explicitement le modèle Go. Sans `-t`, `wails3 init` crée une interface web.

```bash
wails3 init -n notes -t fluid-starter
cd notes
wails3 dev
```

La première fois, cette opération prépare le moteur de rendu et compile la boîte à outils ; elle prend donc une à deux minutes. Une fenêtre s’ouvre ensuite et vous demande votre nom. Saisissez un nom et appuyez sur **Saluer**.

![L’application de démarrage](/assets/tutorials/notes-fluidui/hello.png)

Laissez `wails3 dev` s’exécuter. Chaque fois que vous enregistrez un fichier `.go`, il recompile et redémarre l’application. Si votre code ne compile pas, l’erreur apparaît dans le terminal et l’application reste ouverte jusqu’à ce que vous la corrigiez.

Ouvrez `main.go`. Ce fichier unique constitue toute l’application.

### Afficher une liste de notes

Remplacez tout le contenu de `main.go` par ce qui suit, puis enregistrez :

<!-- compile: list -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.List(rows, noteRow).Key(noteID).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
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

![Trois notes dans une liste](/assets/tutorials/notes-fluidui/list.png)

Commencez par `main`, car cette partie est identique dans toutes les applications Wails. `application.New` crée l’application, qui gère tout ce qui ne relève pas du contenu d’une fenêtre : son nom, ses menus, ses boîtes de dialogue, ses services et ses événements. `app.Window` permet de créer des fenêtres, et `NewFluidUIWindow` en crée une avec un titre et des dimensions. `app.Run` démarre l’application et s’exécute jusqu’à ce qu’elle se ferme ; sous macOS, cet appel ne retourne pas. Sous macOS, une application continue de s’exécuter après la fermeture de sa dernière fenêtre, sauf si elle demande le contraire, ce que fait la ligne `Mac`. Sous Windows et Linux, l’application se ferme d’elle-même.

`window.Content` correspond à ce que la fenêtre affiche. Il reçoit votre fonction, qui s’exécute avant la première image et renvoie tout le contenu de la fenêtre.

Un `fluidui.Property` représente un état et peut être utilisé sans risque depuis n’importe quelle goroutine. Chaque widget est un `Element` : un constructeur suivi de modificateurs chaînés. La mise en page repose sur flexbox ; `FlexRow` place donc ses enfants côte à côte et `Grow(1)` attribue à la liste la hauteur disponible.

`fluidui.List` dessine un `Element` par note. Seules les lignes visibles existent : dix mille notes ne coûtent donc pas plus que celles qui tiennent sur un écran. `Key` indique ce qui identifie une ligne. Deux notes peuvent ainsi partager le titre « Shopping » tout en restant deux notes distinctes.

### Modifier une note dans un formulaire

Remplacez à nouveau `main.go`. Le code suivant ajoute `current`, la note en cours de modification, ainsi qu’un formulaire associé :

<!-- compile: form -->
```go
package main

import (
	"log"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })

	save := func(n Note) error {
		all := slices.Clone(rows.Get())
		i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID })
		if i < 0 {
			all = append(all, n)
		} else {
			all[i] = n
		}
		rows.Set(all)
		return nil
	}

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(fluidui.Button("Save")),
		).Grow(1).Padding(24),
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

Appuyez sur la deuxième ligne « Shopping ». Le formulaire affiche « Bread ». Modifiez ce texte et appuyez sur **Enregistrer** : la ligne est mise à jour. Effacez le titre et appuyez sur **Enregistrer** : le champ indique pourquoi l’enregistrement est impossible.

![Une note ouverte dans le formulaire](/assets/tutorials/notes-fluidui/form.png)

`Select` copie la ligne choisie dans `current`. `current` est un brouillon : votre saisie le modifie, tandis que la liste reste intacte jusqu’à l’exécution de `save`.

`fluidui.FieldOf` présente un champ d’une structure sous une forme à laquelle un contrôle peut se lier. Ainsi, saisir du texte dans **Titre** modifie `Title` sans toucher à `Body`. `BindValue` établit une liaison bidirectionnelle avec le contrôle.

`fluidui.FormOf` est un formulaire associé à `current`. `Required` suffit pour toute la validation. Le dernier bouton par défaut du formulaire le soumet, tout comme la touche Entrée dans un champ monoligne, et `save` reçoit la note telle qu’elle était à cet instant.

### Créer et supprimer

Remplacez encore une fois `main.go` :

<!-- compile: actions -->
```go
package main

import (
	"log"
	"slices"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the only shape in this application.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	rows := fluidui.NewProperty([]Note{
		{ID: "1", Title: "Shopping", Body: "Milk and eggs"},
		{ID: "2", Title: "Shopping", Body: "Bread"},
		{ID: "3", Title: "Ideas", Body: "Write a notes app"},
	})
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	save := func(n Note) error {
		all := slices.Clone(rows.Get())
		i := slices.IndexFunc(all, func(o Note) bool { return o.ID == n.ID })
		if i < 0 {
			all = append(all, n)
		} else {
			all[i] = n
		}
		rows.Set(all)
		return nil
	}
	remove := func(n Note) error {
		rows.Set(slices.DeleteFunc(slices.Clone(rows.Get()), func(o Note) bool { return o.ID == n.ID }))
		return nil
	}

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: strconv.FormatInt(time.Now().UnixNano(), 36)})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, save,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, remove)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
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

Appuyez sur **Nouvelle note**, remplissez-la et enregistrez-la. Sélectionnez-la ensuite et appuyez sur **Supprimer**.

![L’application sans élément sélectionné](/assets/tutorials/notes-fluidui/actions.png)

`fluidui.Computed` dérive une valeur et la tient à jour. Ici, il détermine si vous voyez le formulaire ou l’indication. Une nouvelle note reçoit immédiatement son identifiant, mais ne figure pas encore dans la liste, car une valeur dont la clé ne correspond à aucune ligne ne sélectionne rien. La suppression de la ligne sélectionnée vide `current`, ce qui fait réapparaître l’indication.

Les actions s’exécutent une par une, dans l’ordre et hors du thread de l’interface utilisateur. C’est pourquoi `save` et `remove` peuvent lire `rows` et le définir sans verrou, et pourquoi leur durée d’exécution peut être arbitrairement longue. `DoWith` et `fluidui.With` transmettent à **Supprimer** la note telle qu’elle était lorsque vous avez appuyé sur le bouton.

Si une action renvoie une erreur, l’application l’affiche dans une notification temporaire.

### Stocker les notes dans une base de données

Fermez l’application : vos notes disparaissent. Pour résoudre ce problème, remplacez `main.go` par ce qui suit :

<!-- compile: data -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes() fluidui.Element {
	db, err := data.OpenApp("notes")
	if err != nil {
		log.Fatal(err)
	}
	store, err := data.Open[Note](db)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := store.Rows(data.OrderBy("Title"))
	if err != nil {
		log.Fatal(err)
	}

	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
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

`pkg/data` est un nouvel import ; `go.mod` a donc besoin de son pilote. Dans un deuxième terminal ouvert dans le même dossier, exécutez une fois la commande suivante :

```bash
go mod tidy
```

`wails3 dev` détecte la modification de `go.mod` et recompile. Dans un projet créé avec un ancien `wails3`, il surveille uniquement les fichiers Go ; enregistrez donc à nouveau `main.go`. L’application démarre avec une liste vide. Ajoutez une note, fermez la fenêtre, puis relancez l’application : la note est toujours présente.

Comparez ceci à l’étape précédente. `save` et `remove` ont disparu, tout comme les exemples de données. La structure définit le schéma : `data.Open` crée la table ou y ajoute les nouveaux éléments, sans aucune instruction SQL. `store.Rows` est une liste dynamique qui se lie comme n’importe quelle propriété ; elle reflète donc chaque écriture. `store.Put` et `store.Delete` ont la forme attendue par `FormOf` et `With`, ce qui permet de les utiliser directement.

`data.OpenApp("notes")` conserve un fichier `data.db` dans votre dossier de configuration utilisateur, et non à côté de l’application, qui peut se trouver dans un emplacement où elle ne peut pas écrire. Il s’agit de SQLite en Go pur : aucune bibliothèque C n’est donc ajoutée à la compilation, et un projet qui n’importe jamais `pkg/data` ne l’inclut pas.

### Modifier l’apparence

Il n’existe qu’un seul ensemble de widgets. Un habillage modifie leur apparence et leurs animations, jamais leur comportement. L’apparence appartient au contenu, et non à la fenêtre ; elle se configure donc dans les options de `window.Content`. Ajoutez `"github.com/wailsapp/wails/v3/pkg/fluidui/skins"` à vos importations, puis remplacez `main` par ceci :

<!-- compile: theme -->
```go
func main() {
	brand, err := skins.ParseTheme("brand", []byte(`{
		"extends": "australis",
		"tokens": { "primary": "#6d28d9", "ring": "{primary}", "radius": "14px" },
		"dark": { "primary": "#a78bfa" }
	}`))
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(notes, window.Theme(brand)),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Tous les contrôles s’adaptent, car un thème modifie les mêmes widgets au lieu de les remplacer. Si un jeton est mal orthographié, les noms utilisables sont indiqués. La fenêtre adopte l’apparence claire ou sombre de votre système.

### Ouvrir une deuxième fenêtre

Pour créer une deuxième fenêtre, effectuez un deuxième appel. Celle-ci affiche le nombre de notes à partir de la même liste dynamique ; elle se met donc à jour à chaque enregistrement. La base de données est déplacée dans `main` afin que les deux fenêtres puissent la partager, et `OnShutdown` la ferme. Sous macOS, `app.Run` ne rend pas la main lorsque l’application se ferme ; un `defer` dans `main` risque donc de ne jamais s’exécuter. Les enregistrements en cours sont terminés lorsque `OnShutdown` s’exécute. Remplacez `main.go` par ceci :

<!-- compile: windows -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/data"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// Note is the form, the row, the action's argument and the stored record.
type Note struct {
	ID    string
	Title string
	Body  string
}

func noteID(n Note) string { return n.ID }

func noteRow(n Note) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(n.Title).Weight(600),
		fluidui.Text(n.Body).FontSize(12),
	).Gap(2)
}

func notes(store *data.Store[Note], rows fluidui.Ref[[]Note]) fluidui.Element {
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Width(fluidui.Px(280)).NoShrink().Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Grow(1).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Grow(1).Padding(24),
	)
}

func stats(rows fluidui.Ref[[]Note]) fluidui.Element {
	count := fluidui.Computed(rows, func(all []Note) string {
		if len(all) == 1 {
			return "1 note"
		}
		return fmt.Sprint(len(all), " notes")
	})
	return fluidui.Text("").BindText(count).FontSize(24).Weight(600).Padding(24)
}

func main() {
	db, err := data.OpenApp("notes")
	if err != nil {
		log.Fatal(err)
	}
	store, err := data.Open[Note](db)
	if err != nil {
		log.Fatal(err)
	}
	rows, err := store.Rows(data.OrderBy("Title"))
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name:       "Notes",
		Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		OnShutdown: func() { db.Close() },
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Notes", Width: 900, Height: 600,
		Content: window.Content(func() fluidui.Element { return notes(store, rows) }),
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Name: "stats", Title: "Stats", Width: 260, Height: 120,
		Content: window.Content(func() fluidui.Element { return stats(rows) }),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Les deux fenêtres s’ouvrent au centre de l’écran, la dernière créée au premier plan ; déplacez donc Stats sur le côté. Enregistrez une note dans une fenêtre : le compteur change dans l’autre. Chaque fenêtre possède ses propres widgets, mais une valeur liée dans les deux reste une seule et même valeur.

`NewFluidUIWindow` fonctionne à tout moment : le `Do` d’un bouton peut donc également ouvrir une fenêtre. Au lieu de définir un `Width` et un `Height`, une petite fenêtre comme celle-ci peut définir `SizeToContent: true` ; elle s’ouvre alors aux dimensions de son contenu. Si vous fournissez un `Width`, celui-ci reste fixe et la hauteur est calculée : le texte de `fluidui.Text` ou `fluidui.NewTypography` revient donc à la ligne à cette largeur, sauf si `.Truncate()` le maintient sur une seule ligne. La valeur renvoyée est une fenêtre Wails : `SetTitle`, `Close` et le reste de l’API des fenêtres sont donc disponibles, et `app.Window.GetByName("stats")` permet de la retrouver. Les options portent les mêmes noms que celles d’une fenêtre web, notamment `MinWidth`, `X`, `Frameless` et `Mac`. Une fenêtre web peut coexister avec celles-ci dans la même application grâce à `app.Window.NewWithOptions`.

Il s’agit d’une application Wails normale : toutes les autres fonctionnalités de Wails sont donc également disponibles. Un menu se place dans `app.Menu.Set`, avec `UseApplicationMenu: true` sur une fenêtre qui l’affiche sous Windows et Linux. Un service se place dans `application.Options`, et les événements transitent par `app.Event`, comme dans les autres tutoriels.

### L’examiner depuis le terminal

Arrêtez `wails3 dev` avec Ctrl+C. Un agent vérifie son travail de cette manière, et vous pouvez en faire autant :

```bash
wails3 shot --out notes.png
wails3 shot --dark --width 800 --height 600 --out dark.png
```

`wails3 shot` compile et exécute le projet, dessine sa première fenêtre dans une fenêtre située hors de l’écran, puis s’arrête. Toute erreur de compilation est renvoyée sous forme de texte. `go doc` constitue la référence et décrit chaque widget :

```bash
go doc github.com/wailsapp/wails/v3/pkg/fluidui
go doc github.com/wailsapp/wails/v3/pkg/fluidui Element
go doc github.com/wailsapp/wails/v3/pkg/data Store
```

Le fichier `AGENTS.md` du projet fournit les mêmes informations à un agent ; vous pouvez donc lui demander une modification, par exemple « ajoute un compteur de mots sous la note ». Pour lui permettre également de piloter l’application en cours d’exécution, démarrez-la avec une adresse :

@tabs{sync-key="platform"}
[macOS]
```bash
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

[Windows]
Dans PowerShell :

```powershell
$env:WAILS_FLUIDUI_MCP = "127.0.0.1:8765"; wails3 dev
```

[Linux]
```bash
WAILS_FLUIDUI_MCP=127.0.0.1:8765 wails3 dev
```

@end

Cela expose le service [MCP](https://modelcontextprotocol.io) à l’adresse `http://127.0.0.1:8765/mcp`, avec des outils permettant de répertorier tous les widgets, de cliquer, de saisir du texte, de prendre une capture d’écran et de consulter ce qui s’est passé. Le service reste désactivé tant que vous ne définissez pas l’adresse, et une application compilée ne peut en aucun cas l’exposer.

### Exécuter l’application sur un téléphone

Le même fichier s’exécute sur iOS et Android. Deux éléments diffèrent sur un téléphone : l’écran est étroit et le téléphone n’affiche que la première fenêtre d’une application ; Stats n’apparaît donc pas.

La liste fait 280 pixels de large et le formulaire occupe le reste de l’espace, ce qui ne lui laisse presque aucune place sur un téléphone. Autorisez plutôt le retour à la ligne. `Basis` correspond à la largeur souhaitée par un élément, `Grow` à sa part de l’espace restant, et `Wrap` place sur une nouvelle ligne tout élément qui ne tient pas sur la ligne actuelle. Dans une fenêtre large, la liste et le formulaire restent côte à côte comme auparavant ; sur un téléphone, la liste passe au-dessus du formulaire. Remplacez la fonction `notes` par celle-ci :

<!-- compile: phone -->
```go
func notes(store *data.Store[Note], rows fluidui.Ref[[]Note]) fluidui.Element {
	current := fluidui.NewProperty(Note{})
	title := fluidui.FieldOf(current, func(n *Note) *string { return &n.Title })
	body := fluidui.FieldOf(current, func(n *Note) *string { return &n.Body })
	editing := fluidui.Computed(current, func(n Note) bool { return n.ID != "" })
	idle := fluidui.Computed(current, func(n Note) bool { return n.ID == "" })

	return fluidui.FlexRow(
		fluidui.FlexColumn(
			fluidui.Button("New note").OnClick(func() {
				current.Set(Note{ID: data.NewID()})
			}),
			fluidui.List(rows, noteRow).Key(noteID).Select(current).Grow(1),
		).Basis(fluidui.Px(280)).Grow(1).Gap(8).Padding(12),
		fluidui.Text("Choose a note, or start a new one.").BindVisible(idle).Basis(fluidui.Px(320)).Grow(2).Padding(24),
		fluidui.FormOf(current, store.Put,
			fluidui.Field(fluidui.Input().BindValue(title)).Label("Title").Required(),
			fluidui.Field(fluidui.Textarea().BindValue(body).Height(fluidui.Px(320))).Label("Note"),
			fluidui.FlexRow(
				fluidui.Button("Save"),
				fluidui.Button("Delete").Variant(fluidui.Destructive).DoWith(fluidui.With(current, store.Delete)),
			).Gap(8),
		).BindVisible(editing).Basis(fluidui.Px(320)).Grow(2).Padding(24),
	).Wrap()
}
```

Quatre éléments ont changé : `.Width(fluidui.Px(280)).NoShrink()` sur la liste vaut désormais `.Basis(fluidui.Px(280)).Grow(1)`, le texte et le formulaire utilisent `.Basis(fluidui.Px(320)).Grow(2)` à la place de `.Grow(1)`, et la ligne se termine par `.Wrap()`. Exécutez `wails3 dev`, puis réduisez la largeur de la fenêtre : le formulaire passe sous la liste.

Pour installer l’application sur un téléphone, installez les éléments indiqués dans [Téléphones et tablettes](/experimental/fluidui/mobile/#what-you-need) : Xcode sur un Mac pour un iPhone, ou le SDK Android avec son NDK pour Android. Ensuite, depuis le projet :

```bash
# The iOS Simulator
wails3 run --target ios/arm64
# The Android Emulator on a Mac with Apple silicon, or an Android phone (not yet tried)
wails3 run --target android/arm64
# The Android Emulator on a Linux or Windows PC, or an Intel Mac
wails3 run --target android/amd64
```

Chaque commande compile l’application, l’installe et la démarre. Les notes sont conservées sur le téléphone, dans le stockage propre à l’application.

L’émulateur Android sur un PC exécute Android x86_64, qui arrête toute application effectuant certains appels système x86_64 conservés d’avant l’introduction des plus récents. Or, la version de SQLite utilisée par `data` effectue ces appels. En attendant que ce problème soit corrigé en amont, configurez le projet pour utiliser une copie corrigée avant d’exécuter `android/amd64` :

```bash
go mod edit -replace modernc.org/libc=github.com/wailsapp/libc@v1.67.6-wails.1
go mod tidy
```

Un téléphone, ainsi que l’émulateur sur un Mac avec puce Apple, exécute Android arm64 et ne nécessite aucune de ces étapes.

@video{src="/assets/videos/notes-phones-av1.mp4, /assets/videos/notes-phones-h264.mp4" poster="/assets/videos/notes-phones-poster.webp" title="L’application de notes dans le simulateur iOS et l’émulateur Android : deux notes sont ajoutées et ouvertes, puis l’une d’elles est supprimée" width="1248" height="1320"}

@image{light="/assets/tutorials/notes-fluidui/phones-light.webp" dark="/assets/tutorials/notes-fluidui/phones-dark.webp" alt="L’application de notes dans le simulateur iOS et l’émulateur Android, avec deux notes dans la liste au-dessus du formulaire, qui affiche la première"}

Sur un iPhone, touchez une zone vide de l’écran pour masquer le clavier ; le clavier Android comporte une touche prévue à cet effet. `wails3 shot` et l’adresse MCP sont réservés à la version de bureau : une version pour téléphone ne possède ni l’un ni l’autre.

### Compiler l’application et la distribuer

```bash
wails3 build
wails3 package
```

`wails3 build` place l’application dans `bin/`, sans qu’aucun autre fichier soit nécessaire. `wails3 package` ajoute les éléments à remettre à quelqu’un : un `.dmg` sous macOS, un programme d’installation sous Windows qui ne nécessite aucun autre logiciel installé, ainsi que des paquets `.deb`, `.rpm`, Arch et AppImage sous Linux, tous dans `bin/`. Cette commande crée ce que `wails.yaml` répertorie sous `formats` et ignore, en indiquant la raison, tout élément que cet ordinateur ne peut pas créer.

Ouvrez l’application empaquetée depuis votre gestionnaire de fichiers, ajoutez une note, fermez-la, puis ouvrez-la de nouveau.

@end

## En cas de problème

| Ce que vous voyez | Ce que cela signifie |
| --- | --- |
| `invalid remote git URL` provenant de `wails3 init` | Votre `wails3` ne reconnaît pas `fluid-starter` : il s’agit donc d’une ancienne copie. Vérifiez `wails3 version` |
| `wails3` affiche son aide et ne fait rien | Il s’agit de la même ancienne copie, qui ne reconnaît pas la commande |
| `no required module provides package` ou `missing go.sum entry` pour `pkg/data` | Exécutez `go mod tidy` dans le projet. La ligne `go get` suggérée par Go n’est pas celle dont vous avez besoin ici |
| L’application s’ouvre puis se ferme immédiatement dans l’émulateur Android, et son journal indique `hardware GPU required` | L’émulateur effectue le rendu logiciellement. Démarrez-le avec le GPU de votre ordinateur : `emulator -avd <name> -gpu host` |
| `requires an Android NDK` depuis `wails3 run` | Installez le NDK comme indiqué dans [Téléphones et tablettes](/experimental/fluidui/mobile/#android-tools), puis définissez `ANDROID_HOME` |
| L’application refuse de démarrer et mentionne le rendu | Cet ordinateur ne dispose d’aucun GPU utilisable par la boîte à outils. Sous Windows ou Linux, définissez `WAILS_FLUIDUI_SOFTWARE=1` pour l’exécuter une fois ; macOS nécessite un GPU |

## Étapes suivantes

- [Fonctionnement de FluidUI](/experimental/fluidui/how-it-works/) explique les concepts utilisés dans ce tutoriel, et les guides suivants approfondissent chacun d’eux
- Exécutez `wails3 docs` pour ouvrir le site de documentation dans votre navigateur
- Le [guide Windows](/experimental/fluidui/windows/) présente les menus, les boîtes de dialogue et la zone de notification, qui fonctionnent comme dans toute application Wails
- Constructor, l’éditeur visuel, crée les mêmes widgets par glisser-déposer : exécutez `wails3 constructor`
- [Dites-nous ce que vous découvrez](https://github.com/wailsapp/wails/discussions/categories/experiments), notamment tous les passages de ce tutoriel qui vous ont obligé à deviner
