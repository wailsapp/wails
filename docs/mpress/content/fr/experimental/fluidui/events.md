---
title: "Événements et actions"
description: "Réagissez aux clics, aux modifications et aux touches, exécutez les tâches lentes hors du thread d’interface utilisateur et signalez les erreurs."
slug: "experimental/fluidui/events"
sourcePath: "experimental/fluidui/events.md"
---

Il existe deux façons de répondre à l’utilisateur. Un gestionnaire tel que `OnClick` s’exécute immédiatement sur le thread d’interface utilisateur. Une action transmise à `Do` attend son tour et s’exécute hors de ce thread.

| | S’exécute sur | À utiliser pour |
| --- | --- | --- |
| `OnClick`, `OnChange`, `OnCommit` | le thread d’interface utilisateur | les modifications rapides : définir une propriété, ouvrir quelque chose |
| `Do`, `DoWith` | la file d’actions de la fenêtre | les tâches susceptibles de bloquer : enregistrer un fichier, appeler un service |

Le thread d’interface utilisateur dessine la fenêtre et gère les entrées. Un gestionnaire qui bloque fige la fenêtre.

## Gestionnaires

```go
fluidui.Button("Add one").OnClick(func() { count.Set(count.Get() + 1) })

fluidui.Input().OnChange(func(text string) { log.Println("typing:", text) })
fluidui.Input().OnCommit(func(text string) { log.Println("Enter:", text) })
fluidui.Checkbox().OnChange(func(on bool) { log.Println("ticked:", on) })
```

- `OnClick` accepte un `func()`.
- `OnChange` s’exécute chaque fois qu’une valeur change. Selon le contrôle, il accepte un `func(string)`, un `func(bool)` ou un `func(float64)`. Les onglets acceptent un `func(string)` et un accordéon, un `func([]string)`. Sur la plupart des contrôles, une fonction de tout autre type provoque une panique.
- `OnCommit` s’exécute à la fin de la modification : lorsque vous appuyez sur Entrée dans un champ monoligne ou relâchez un curseur.
- Certains éléments ont leurs propres gestionnaires, tels que `OnScroll`, `OnOpenChange` et `OnFileDrop`. Une liste possède `OnRow`. `OnFileDrop` et `OnRow` s’exécutent dans la file d’actions.

Un gestionnaire s’exécute **avant** que les liaisons n’écrivent la nouvelle valeur. Dans `OnChange`, utilisez l’argument. Une propriété liée au même contrôle contient encore l’ancienne valeur. Une action s’exécute après l’écriture et lit donc la nouvelle valeur.

## Actions

```go
fluidui.Button("Save").Do(func() error {
	return saveFile(document.Get())
})
```

`Do` exécute sa fonction lorsque le contrôle est utilisé : clic sur un bouton, appui sur Entrée dans un champ monoligne, relâchement d’un curseur ou modification d’une case à cocher, d’un interrupteur, d’une liste de sélection, etc. Un élément sur lequel aucune action n’est possible, comme une ligne de texte, constitue une erreur.

- Chaque fenêtre possède une seule file. Les actions s’exécutent une par une, dans l’ordre où elles se sont produites. Une action lente ne fige pas la fenêtre, mais les actions suivantes attendent.
- Une action qui s’exécute encore après 10 secondes affiche une notification « Toujours en cours ». Elle continue de s’exécuter.
- Lorsque 256 actions sont en attente, les nouvelles sont refusées.

Une action lit ses valeurs au moment de son exécution, potentiellement après que l’utilisateur a saisi autre chose. `DoWith` reçoit la valeur telle qu’elle était lors de l’appui sur le bouton :

```go
fluidui.Button("Save").DoWith(fluidui.With(title, func(text string) error {
	return saveFile(text)
}))
```

## Revenir à l’interface utilisateur

Pour modifier l’affichage depuis une action ou n’importe quelle goroutine, définissez une propriété. Les liaisons se chargent du reste.

Pour une opération qu’une propriété ne peut pas exprimer, comme déplacer le focus, utilisez `Post`. Cette méthode exécute une fonction sur le thread d’interface utilisateur et peut être appelée depuis n’importe quelle goroutine :

```go
ui.Post(func() { _ = ui.Focus(nameField) })
```

`Post` renvoie `false` une fois la fenêtre fermée.

### Accéder à la fenêtre depuis votre code

`ui` est le `*fluidui.UI` de la fenêtre. `window.WithView` vous le transmet avant l’affichage de la fenêtre :

```go
var ui *fluidui.UI

content := window.Content(form, window.WithView(func(v *window.View) {
	ui = v.UI
}))
```

Chaque fenêtre possède le sien ; utilisez donc une variable distincte pour chaque fenêtre.

## Erreurs

Renvoyez une erreur depuis une action : l’utilisateur voit alors une notification intitulée « Échec de l’opération » contenant le texte de l’erreur. Les actions suivantes continuent de s’exécuter. Une action qui provoque une panique est signalée de la même manière.

Pour gérer vous-même les échecs, définissez `OnActionError` et renvoyez `true` pour indiquer que vous avez informé l’utilisateur. Renvoyez `false` pour conserver la notification. Définissez-le avant l’affichage de la fenêtre :

```go
window.Content(form, window.WithView(func(v *window.View) {
	v.UI.OnActionError = func(failure *fluidui.ActionError) bool {
		log.Print(failure)
		status.Set("Could not save: " + failure.Err.Error())
		return true
	}
}))
```

Il peut s’exécuter sur n’importe quelle goroutine ; n’y définissez donc que des propriétés ou `Post`. Il reçoit également le signalement après 10 secondes : `errors.Is(failure, fluidui.ErrActionStalled)` vous indique de quel cas il s’agit.

Les gestionnaires tels que `OnClick` ne renvoient rien. Affichez leurs échecs au moyen d’une propriété.

Une tâche qui n’est pas une action, comme une goroutine que vous avez créée, peut signaler ses erreurs de la même manière avec `ReportError`, qui peut être appelé sans risque depuis n’importe quelle goroutine. `ui` est l’interface utilisateur de la fenêtre, obtenue comme décrit dans [Accéder à la fenêtre depuis votre code](#accder--la-fentre-depuis-votre-code) :

```go
go func() {
	if err := syncNow(); err != nil {
		ui.ReportError("sync", err) // OnActionError hears it, or a toast shows it
	}
}()
```

## Raccourcis clavier

Pour créer un raccourci qui exécute votre propre code, ajoutez `KeyBindings` aux options de la fenêtre :

```go
app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title: "form", Width: 420, Height: 220,
	Content: content,
	KeyBindings: map[string]func(application.Window){
		"CmdOrCtrl+S": func(application.Window) {
			ui.Post(func() {
				ui.Enqueue(fluidui.Action{Name: "save", Run: save})
			})
		},
	},
})
```

Une liaison de touche s’exécute dans sa propre goroutine, et non sur le thread d’interface utilisateur. `Enqueue` place une tâche dans la même file que `Do` et doit être appelé sur le thread d’interface utilisateur, d’où `Post`. `app.KeyBinding` et les raccourcis de menu fonctionnent également. Une touche saisie dans un champ est laissée au champ.

`UI.OnKey` reçoit les touches sur le thread d’interface utilisateur, avant les liaisons de touches de la fenêtre. Renvoyez `true` lorsque vous en avez traité une. Définissez-le dans `window.WithView` :

```go
v.UI.OnKey = func(key fluidui.Key, mods fluidui.Modifiers) bool {
	if key == fluidui.KeyF5 {
		refresh.Set(true)
		return true
	}
	return false
}
```

Un menu ou une boîte de dialogue ouverte reçoit la touche en premier, tout comme un widget qui a le focus et qui la gère. Renvoyer `true` pour une touche telle qu’Entrée ou Retour arrière la soustrait au champ qui a le focus.

## Événements Wails

Une fenêtre FluidUI n’a pas besoin d’événements pour modifier ce qu’elle affiche : une propriété s’en charge. Les événements Wails restent disponibles pour ce qui se passe hors de la fenêtre, comme dans toute application Wails. `app.Event.On` reçoit un événement personnalisé provenant d’un service, d’une autre fenêtre ou d’une page web, et `OnWindowEvent` reçoit les propres événements d’une fenêtre, comme la prise de focus :

```go
status := fluidui.NewProperty("Waiting")

app.Event.On("sync-finished", func(e *application.CustomEvent) {
	status.Set("Synced")
})

w := app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
	Title:   "events",
	Content: window.Content(func() fluidui.Element { return fluidui.Text("").BindText(status) }),
})
w.OnWindowEvent(events.Common.WindowFocus, func(*application.WindowEvent) {
	status.Set("Focused")
})
```

Une fonction de rappel s’exécute dans sa propre goroutine, et non sur le thread d’interface utilisateur ; définissez-y donc une propriété, comme ici, ou utilisez `Post`. Pour prévenir les autres, appelez `app.Event.Emit("name", data)` depuis une action ou un gestionnaire. Une fenêtre web de la même application le reçoit également : consultez [Fenêtres web et FluidUI ensemble](/experimental/fluidui/windows/#web-and-fluidui-windows-together).

## Tâches longues, progression et annulation

Un `fluidui.Job` exécute une tâche longue sous forme d’action annulable et indique sa progression. `job.Run` crée l’action pour `Do`. Votre tâche reçoit un `context.Context` que `job.Cancel` termine, ainsi qu’une fonction qui définit `job.Progress`, de 0 à 1. `job.Running` vaut true pendant son exécution. Liez les deux.

Le bouton d’annulation doit utiliser `OnClick`. Une action attendrait dans la file derrière la tâche qu’elle est censée arrêter. Une tâche interrompue parce qu’elle a été annulée, en renvoyant l’erreur du contexte, n’est pas un échec ; aucune notification ne s’affiche donc.

Ce programme simule l’exportation d’un fichier. Cochez d’abord la case pour voir l’opération échouer.

<!-- compile: events -->
```go
package main

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

const failBox = "fail"

func main() {
	job := fluidui.NewJob()
	fail := fluidui.NewProperty(false)
	status := fluidui.NewProperty("Ready")
	idle := fluidui.Computed(job.Running, func(b bool) bool { return !b })

	export := job.Run(func(ctx context.Context, progress func(float64)) error {
		status.Set("Exporting")
		const steps = 20
		for step := 1; step <= steps; step++ {
			select {
			case <-ctx.Done():
				status.Set("Cancelled")
				return ctx.Err()
			case <-time.After(200 * time.Millisecond): // the slow part
			}
			if step == steps/2 && fail.Get() {
				status.Set("Failed")
				return errors.New("the disk is full")
			}
			progress(float64(step) / steps)
		}
		status.Set("Exported")
		return nil
	})

	exporter := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").BindText(status).FontSize(24),
			fluidui.NewProgress(0).BindNumber(job.Progress).Fluid(),
			fluidui.FlexRow(
				fluidui.Button("Export").BindEnabled(idle).Do(export),
				fluidui.Button("Cancel").Variant(fluidui.Outline).BindEnabled(job.Running).
					OnClick(job.Cancel),
			).Gap(8),
			fluidui.FlexRow(
				fluidui.Checkbox().ID(failBox).BindChecked(fail),
				fluidui.NewLabel("Make it fail").For(failBox),
			).Gap(8),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "export",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "export", Width: 420, Height: 260,
		Content: window.Content(exporter),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- La tâche s’exécute hors du thread d’interface utilisateur ; elle peut donc attendre sans bloquer la fenêtre.
- `job.Running` active **Annuler** pendant l’exécution, et `idle` désactive **Exporter**.
- La tâche attend avec `select` ; elle détecte donc immédiatement une annulation au lieu d’attendre l’étape suivante.
- L’erreur renvoyée devient une notification. Une annulation, non.

Une tâche est une action : les actions suivantes de la fenêtre attendent donc pendant son exécution et, au bout de dix secondes, une notification « Toujours en cours » l’indique. C’est pourquoi `idle` désactive **Exporter** : un deuxième appui attendrait dans la file, puis relancerait l’exportation une fois la première terminée. Fermer la fenêtre n’annule pas la tâche : appelez `job.Cancel` à la fermeture de la fenêtre si elle doit s’arrêter.

Une tâche qui ne doit pas retarder les autres actions peut être placée dans votre propre goroutine, lancée depuis `OnClick`. Signalez ses erreurs avec `ReportError`, comme ci-dessus.

Suite : [Listes, formulaires et données](/experimental/fluidui/notes-app/)
