---
title: "Groupe de travail"
description: "Un groupe de travail replie une série d’appels d’outils sur une seule ligne, par exemple « A exécuté 2 commandes et lu 2 fichiers », et se déplie pour les afficher. Tant que le travail est en cours, la ligne scintille."
slug: "experimental/fluidui/reference/components/work-group"
sourcePath: "experimental/fluidui/reference/components/work-group.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/work-group-dark.webp?theme=dark" alt="Un groupe de travail replié affichant « A exécuté 2 commandes et lu 2 fichiers », au-dessus d’un groupe ouvert en cours d’exécution qui montre une lecture terminée et une commande go test en cours d’exécution" width="794" height="222">
<img src="/assets/fluidui/reference/work-group-light.webp?theme=light" alt="Un groupe de travail replié affichant « A exécuté 2 commandes et lu 2 fichiers », au-dessus d’un groupe ouvert en cours d’exécution qui montre une lecture terminée et une commande go test en cours d’exécution" width="794" height="222">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

```go
func workGroupExample() fluidui.Element {
	step := func(id, name, summary string) fluidui.Element {
		return fluidui.NewToolCall(fluidui.ToolCallProps{Name: name, Summary: summary, Status: fluidui.ToolCallSucceeded, Quiet: true}).ID(id)
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewWorkGroup(fluidui.WorkGroupProps{Summary: "Ran 2 commands and read 2 files"},
			step("d1", "Read", "config.go"), step("d2", "Read", "config_test.go"),
			step("d3", "Bash", "go test ./..."), step("d4", "Bash", "go vet ./...")),
		fluidui.NewWorkGroup(fluidui.WorkGroupProps{Summary: "Running go test ./...", Active: true, Open: true},
			step("l1", "Read", "main.go"),
			fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...", Status: fluidui.ToolCallRunning, Quiet: true})))
}
```

## API

### NewWorkGroup

```go
func NewWorkGroup(props WorkGroupProps, entries ...Element) Element
```

NewWorkGroup replie des entrées, c’est-à-dire les étapes d’un agent telles que les lignes ToolCall, sous un résumé d’une ligne accompagné d’un chevron. Un clic, la touche Entrée ou la barre d’espace le déplie pour les répertorier. Un groupe qui ne contient qu’une entrée n’a rien à replier : il affiche donc uniquement cette entrée. La ligne de résumé apparaît dès l’arrivée d’une deuxième entrée. Append ajoute des entrées à mesure que l’agent travaille. Utilisez Into pour accéder à son \*WorkGroup :

	var work *fluidui.WorkGroup
	fluidui.NewWorkGroup(fluidui.WorkGroupProps{Summary: "Running go test", Active: true}, read, test).Into(&work)
	// when the run ends
	work.SetActive(false)
	work.SetSummary("Ran 1 command and read 1 file")

### WorkGroupProps

```go
type WorkGroupProps struct {
	Summary              string
	Active, Failed, Open bool
	OnOpenChange         func(bool)
}
```

WorkGroupProps configure un WorkGroup. Summary est la ligne qui représente les entrées repliées, par exemple « A exécuté 3 commandes et lu 2 fichiers » lorsqu’elles sont terminées, ou l’étape en cours, par exemple « Exécution de go test », lorsque Active est activé. Active fait parcourir le résumé par un scintillement. Failed lui applique la couleur d’une erreur lorsque la dernière étape du groupe a échoué. Open l’affiche initialement ouvert. OnOpenChange est appelée lorsque l’utilisateur l’ouvre ou le ferme.

### WorkGroup

```go
type WorkGroup struct {
	// contains filtered or unexported fields
}
```

WorkGroup replie les étapes consécutives d’un agent, généralement des lignes ToolCall, sous une seule ligne discrète, afin qu’une longue séquence se lise comme quelques phrases.

#### Méthodes

```go
func (g *WorkGroup) Active() bool
```

Active indique si le groupe affiche un travail en cours.

```go
func (g *WorkGroup) Append(entries ...Element) error
```

Append ajoute des entrées à la fin du groupe à mesure qu’un agent effectue de nouvelles étapes.

```go
func (g *WorkGroup) Len() int
```

Len indique le nombre d’entrées que contient le groupe.

```go
func (g *WorkGroup) Open() bool
```

Open indique si le groupe répertorie ses entrées. Un groupe qui ne contient qu’une entrée l’affiche toujours.

```go
func (g *WorkGroup) Root() *Widget
```

Root renvoie le widget repliable du groupe.

```go
func (g *WorkGroup) SetActive(active bool)
```

SetActive démarre ou arrête le scintillement du résumé. Un groupe inactif ne demande aucune trame.

```go
func (g *WorkGroup) SetFailed(failed bool)
```

SetFailed applique au résumé la couleur d’une erreur ou rétablit sa couleur précédente.

```go
func (g *WorkGroup) SetOpen(open bool)
```

SetOpen ouvre ou ferme le groupe comme le ferait l’utilisateur, de sorte que OnOpenChange est appelée.

```go
func (g *WorkGroup) SetSummary(summary string)
```

SetSummary remplace la ligne de résumé.

```go
func (g *WorkGroup) Summary() string
```

Summary renvoie la ligne qui représente les entrées repliées.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewWorkGroup` avec l’un des noms ci-dessus.
