---
title: "Arbeitsgruppe"
description: "Eine Arbeitsgruppe fasst eine Folge von Werkzeugaufrufen in einer Zeile zusammen, etwa „2 Befehle ausgeführt und 2 Dateien gelesen“, und lässt sich öffnen, um diese Aufrufe anzuzeigen. Während die Arbeit läuft, schimmert die Zeile."
slug: "experimental/fluidui/reference/components/work-group"
sourcePath: "experimental/fluidui/reference/components/work-group.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/work-group-dark.webp?theme=dark" alt="Eine zusammengeklappte Arbeitsgruppe mit dem Text „2 Befehle ausgeführt und 2 Dateien gelesen“ über einer geöffneten, laufenden Gruppe, die einen abgeschlossenen Read-Schritt und einen laufenden go-test-Schritt zeigt" width="794" height="222">
<img src="/assets/fluidui/reference/work-group-light.webp?theme=light" alt="Eine zusammengeklappte Arbeitsgruppe mit dem Text „2 Befehle ausgeführt und 2 Dateien gelesen“ über einer geöffneten, laufenden Gruppe, die einen abgeschlossenen Read-Schritt und einen laufenden go-test-Schritt zeigt" width="794" height="222">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo die Baumstruktur eines Fensters ein solches Element akzeptiert.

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

NewWorkGroup fasst Einträge – Schritte eines Agenten wie ToolCall-Zeilen – unter einer einzeiligen Zusammenfassung mit einem Pfeilsymbol zusammen. Per Zeiger sowie mit Enter oder Space lässt sich die Gruppe öffnen, um die Einträge aufzulisten. Bei einer Gruppe mit nur einem Eintrag gibt es nichts zusammenzuklappen, daher wird nur dieser Eintrag angezeigt; die Zusammenfassungszeile erscheint, sobald ein zweiter Eintrag hinzukommt. Append fügt Einträge hinzu, während der Agent arbeitet. Verwenden Sie Into, um auf die zugehörige \*WorkGroup zuzugreifen:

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

WorkGroupProps konfiguriert eine WorkGroup. Summary ist die Zeile, die für die zusammengeklappten Einträge steht, beispielsweise „3 Befehle ausgeführt und 2 Dateien gelesen“, sobald sie abgeschlossen sind, oder während Active der aktuell ausgeführte Schritt, etwa „go test wird ausgeführt“. Active lässt einen Schimmereffekt über die Zusammenfassung laufen. Failed färbt sie als Fehler ein, wenn der letzte Schritt der Gruppe fehlgeschlagen ist. Open öffnet die Gruppe anfänglich. OnOpenChange wird aufgerufen, wenn der Benutzer sie öffnet oder schließt.

### WorkGroup

```go
type WorkGroup struct {
	// contains filtered or unexported fields
}
```

WorkGroup fasst aufeinanderfolgende Schritte eines Agenten, üblicherweise ToolCall-Zeilen, unter einer unaufdringlichen Zeile zusammen, sodass eine lange Abfolge wie wenige Sätze wirkt.

#### Methoden

```go
func (g *WorkGroup) Active() bool
```

Active gibt an, ob die Gruppe laufende Arbeit anzeigt.

```go
func (g *WorkGroup) Append(entries ...Element) error
```

Append fügt Einträge am Ende der Gruppe hinzu, wenn ein Agent weitere Schritte ausführt.

```go
func (g *WorkGroup) Len() int
```

Len gibt an, wie viele Einträge die Gruppe enthält.

```go
func (g *WorkGroup) Open() bool
```

Open gibt an, ob die Gruppe ihre Einträge auflistet. Eine Gruppe mit nur einem Eintrag zeigt diesen immer an.

```go
func (g *WorkGroup) Root() *Widget
```

Root gibt das zusammenklappbare Widget der Gruppe zurück.

```go
func (g *WorkGroup) SetActive(active bool)
```

SetActive startet oder stoppt den Schimmereffekt auf der Zusammenfassung. Eine nicht aktive Gruppe fordert keine Frames an.

```go
func (g *WorkGroup) SetFailed(failed bool)
```

SetFailed färbt die Zusammenfassung als Fehler ein oder setzt die Färbung zurück.

```go
func (g *WorkGroup) SetOpen(open bool)
```

SetOpen öffnet oder schließt die Gruppe wie bei einer Benutzeraktion, sodass OnOpenChange aufgerufen wird.

```go
func (g *WorkGroup) SetSummary(summary string)
```

SetSummary ersetzt die Zusammenfassungszeile.

```go
func (g *WorkGroup) Summary() string
```

Summary gibt die Zeile zurück, die für die zusammengeklappten Einträge steht.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewWorkGroup` mit einem beliebigen der oben genannten Namen aus.
