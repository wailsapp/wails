---
title: "Événements et actions"
description: "Réagissez aux clics, aux modifications et aux touches, exécutez les traitements lents hors du thread de l’interface utilisateur et signalez les erreurs."
slug: "experimental/fluidui/events"
sourcePath: "experimental/fluidui/events.md"
---

Il existe deux façons de réagir aux actions de l’utilisateur. Un gestionnaire tel que `OnClick` s’exécute immédiatement sur le thread de l’interface utilisateur. Une action transmise à `Do` attend son tour et s’exécute hors de ce thread.

| | S’exécute sur | À utiliser pour |
| --- | --- | --- |
| `OnClick`, `OnChange`, `OnCommit` | le thread de l’interface utilisateur | les modifications rapides : définir une propriété, ouvrir un élément |
| `Do`, `DoWith` | la file d’attente des actions de la fenêtre | les traitements susceptibles de bloquer : enregistrer un fichier, appeler un service |

Le thread de l’interface utilisateur dessine la fenêtre et traite les entrées. Un gestionnaire qui bloque fige la fenêtre.

## Gestionnaires

```go
fluidui.Button("Add one").OnClick(func() { count.Set(count.Get() + 1) })

fluidui.Input().OnChange(func(text string) { log.Println("typing:", text) })
fluidui.Input().OnCommit(func(text string) { log.Println("Enter:", text) })
fluidui.Checkbox().OnChange(func(on bool) { log.Println("ticked:", on) })
```

- `OnClick` accepte un `func()`.
- `OnChange` s’exécute chaque fois qu’une valeur change. Selon le contrôle, il accepte un `func(string)`, un `func(bool)` ou un `func(float64)`. Les onglets acceptent un `func(string)` et un accordéon, un `func([]string)`. Sur la plupart des contrôles, une fonction de tout autre type provoque une panique.
- `OnCommit` s’exécute à la fin de la modification : lorsque l’utilisateur appuie sur Entrée dans un champ à une seule ligne ou relâche un curseur.
- Certains éléments possèdent leurs propres gestionnaires, tels que `OnScroll`, `OnOpenChange` et `OnFileDrop`. Une liste possède `OnRow`. `OnFileDrop` et `OnRow` s’exécutent dans la file d’attente des actions.

Un gestionnaire s’exécute **avant** que les liaisons écrivent la nouvelle valeur. Dans `OnChange`, utilisez l’argument. Une propriété liée au même contrôle contient encore l’ancienne valeur. Une action s’exécute après l’écriture et lit donc la nouvelle valeur.

## Actions

```go
fluidui.Button("Save").Do(func() error {
	return saveFile(document.Get())
})
```

`Do` exécute sa fonction lorsque le contrôle est utilisé : clic sur un bouton, appui sur Entrée dans un champ à une seule ligne, relâchement d’un curseur ou modification d’une case à cocher, d’un commutateur, d’une liste de sélection ou d’un contrôle similaire. L’utiliser sur un élément qui ne permet aucune action, comme une ligne de texte, constitue une erreur.

- Chaque fenêtre possède une seule file d’attente. Les actions s’exécutent une par une, dans l’ordre où elles se sont produites. Une action lente ne fige pas la fenêtre, mais les actions qui la suivent attendent.
- Une action qui s’exécute encore après 10 secondes affiche une notification « Traitement toujours en cours ». Elle continue de s’exécuter.
- Lorsque 256 actions sont en attente, les nouvelles actions sont refusées.

Une action lit ses valeurs au moment de son exécution, éventuellement après que l’utilisateur a saisi autre chose. `DoWith` capture la valeur telle qu’elle était au moment où l’utilisateur a appuyé sur le bouton :

```go
fluidui.Button("Save").DoWith(fluidui.With(title, func(text string) error {
	return saveFile(text)
}))
```

## Revenir à l’interface utilisateur

Pour modifier depuis une action ou une goroutine ce qui s’affiche à l’écran, définissez une propriété. Les liaisons se chargent du reste.

Pour une opération qu’une propriété ne peut pas exprimer, comme déplacer le focus, utilisez `Post`. Cette fonction exécute une fonction sur le thread de l’interface utilisateur et peut être appelée depuis n’importe quelle goroutine :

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

Renvoyez une erreur depuis une action : l’utilisateur verra une notification intitulée « Échec de l’opération » contenant le texte de l’erreur. Les actions suivantes continuent de s’exécuter. Une action qui provoque une panique est signalée de la même manière.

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

Il peut s’exécuter dans n’importe quelle goroutine ; n’y définissez donc que des propriétés ou `Post`. Il reçoit également le signalement après 10 secondes : `errors.Is(failure, fluidui.ErrActionStalled)` vous indique de quel cas il s’agit.

Les gestionnaires tels que `OnClick` ne renvoient rien. Affichez leurs échecs au moyen d’une propriété.

Une tâche qui n’est pas une action, comme une goroutine que vous avez créée, peut signaler ses erreurs de la même manière avec `ReportError`, qui peut être appelé en toute sécurité depuis n’importe quelle goroutine. `ui` est l’interface utilisateur de la fenêtre, accessible depuis [Accéder à la fenêtre depuis votre code](#accder--la-fentre-depuis-votre-code) :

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

Une liaison de touche s’exécute dans sa propre goroutine, et non sur le thread de l’interface utilisateur. `Enqueue` place le traitement dans la même file d’attente que `Do` et doit être appelé sur le thread de l’interface utilisateur, d’où l’emploi de `Post`. `app.KeyBinding` et les accélérateurs de menu fonctionnent également. Lorsqu’une touche sert à saisir du texte dans un champ, elle est laissée au champ.

`UI.OnKey` reçoit les touches sur le thread de l’interface utilisateur, avant les liaisons de touches de la fenêtre. Renvoyez `true` lorsque vous avez traité une touche. Définissez-le dans `window.WithView` :

```go
v.UI.OnKey = func(key fluidui.Key, mods fluidui.Modifiers) bool {
	if key == fluidui.KeyF5 {
		refresh.Set(true)
		return true
	}
	return false
}
```

Un menu ou une boîte de dialogue ouvert reçoit la touche en premier, tout comme un widget actif qui la traite. Renvoyer `true` pour une touche telle qu’Entrée ou Retour arrière empêche le champ actif de la recevoir.

## Traitements longs, progression et annulation

Un `fluidui.Job` exécute une tâche longue sous la forme d’une action annulable et affiche son avancement. `job.Run` crée l’action pour `Do`. Votre tâche reçoit un `context.Context` que `job.Cancel` termine, ainsi qu’une fonction qui définit `job.Progress`, de 0 à 1. `job.Running` vaut true pendant son exécution. Liez les deux.

Le bouton d’annulation doit utiliser `OnClick`. Une action attendrait dans la file derrière la tâche qu’elle est censée arrêter. Une tâche qui s’arrête parce qu’elle a été annulée, en renvoyant l’erreur du contexte, n’est pas un échec : aucune notification toast ne s’affiche donc.

Ce programme simule l’exportation d’un fichier. Cochez d’abord la case pour observer son échec.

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

- La tâche s’exécute hors du thread de l’interface utilisateur ; elle peut donc attendre sans bloquer la fenêtre.
- `job.Running` active **Annuler** pendant l’exécution, tandis que `idle` désactive **Exporter**.
- La tâche attend avec `select` ; elle détecte donc immédiatement une annulation au lieu d’attendre l’étape suivante.
- L’erreur renvoyée devient une notification toast. Une annulation, non.

Une tâche est une action : les actions suivantes de la fenêtre attendent donc pendant son exécution et, au bout de dix secondes, une notification « Traitement toujours en cours » l’indique. C’est pourquoi `idle` désactive **Exporter** : un deuxième clic serait placé dans la file d’attente, puis relancerait l’exportation une fois la première terminée. Fermer la fenêtre n’annule pas la tâche : appelez `job.Cancel` lors de la fermeture de la fenêtre si elle doit s’arrêter.

Une tâche qui ne doit pas retarder les autres actions peut être placée dans une goroutine que vous avez créée, lancée depuis `OnClick`. Signalez ses erreurs avec `ReportError`, comme ci-dessus.

Suivant : [Listes, formulaires et données](/experimental/fluidui/notes-app/)
