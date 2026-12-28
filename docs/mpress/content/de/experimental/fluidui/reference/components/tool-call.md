---
title: "Werkzeugaufruf"
description: "Ein Werkzeugaufruf stellt eine Arbeitszeile eines Agenten dar: den Namen des Werkzeugs, eine einzeilige Zusammenfassung und einen Status. Beim Öffnen werden die Ein- und Ausgabe angezeigt, farblich hervorgehoben als JSON, Diff oder Code."
slug: "experimental/fluidui/reference/components/tool-call"
sourcePath: "experimental/fluidui/reference/components/tool-call.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tool-call-dark.webp?theme=dark" alt="Vier Zeilen mit Werkzeugaufrufen: ein abgeschlossener Read-Aufruf, ein geöffneter Edit-Aufruf mit farblich hervorgehobenem Diff, ein laufender Bash-Aufruf und ein fehlgeschlagener Bash-Aufruf" width="828" height="488">
<img src="/assets/fluidui/reference/tool-call-light.webp?theme=light" alt="Vier Zeilen mit Werkzeugaufrufen: ein abgeschlossener Read-Aufruf, ein geöffneter Edit-Aufruf mit farblich hervorgehobenem Diff, ein laufender Bash-Aufruf und ein fehlgeschlagener Bash-Aufruf" width="828" height="488">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func toolCallExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Read", Summary: "pkg/config/config.go", Status: fluidui.ToolCallSucceeded}),
		fluidui.NewToolCall(fluidui.ToolCallProps{
			Name: "Edit", Summary: "config.go, +2 -1", Status: fluidui.ToolCallSucceeded, Open: true,
			Output:         "@@ -10,3 +10,4 @@\n-\tcfg, err := load(path)\n+\tcfg := defaults()\n+\terr := load(path, &cfg)\n \treturn cfg, err",
			OutputLanguage: syntax.Diff,
		}).ID("edit"),
		fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...", Status: fluidui.ToolCallRunning}),
		fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go vet ./...", Status: fluidui.ToolCallFailed}))
}
```

## API

### NewToolCall

```go
func NewToolCall(props ToolCallProps) Element
```

NewToolCall ist eine Zeile für einen einzelnen Werkzeugaufruf eines Agenten. Im geschlossenen Zustand besteht sie aus einer Zeile: Während der Aufruf läuft, wird ein Spinner angezeigt, nach Erfolg oder Fehlschlag ein Häkchen beziehungsweise ein Kreuz. Darauf folgen der Werkzeugname in Festbreitenschrift, die dezent dargestellte Zusammenfassung und ein Chevron-Symbol. Mit Zeiger, Eingabetaste oder Leertaste lässt sie sich öffnen. Dann werden Eingabe und Ausgabe in schreibgeschützten Blöcken mit Festbreitenschrift angezeigt, die bei Überschreiten einer begrenzten Höhe scrollbar sind. Die Ausgabe eines fehlgeschlagenen Aufrufs wird in der Farbe für destruktive Aktionen umrahmt. BindOpen öffnet und schließt die Zeile, BindEnabled deaktiviert sie. Mit Into greifen Sie auf das zugehörige \*ToolCall zu:

	var call *fluidui.ToolCall
	fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...",
		Input: `{"command": "go test ./..."}`, InputLanguage: syntax.JSON}).Into(&call)
	// when the result arrives
	call.SetOutput(result)
	call.SetStatus(fluidui.ToolCallSucceeded)

### ToolCallProps

```go
type ToolCallProps struct {
	Name, Summary                 string
	Status                        ToolCallStatus
	Input, Output                 string
	InputLanguage, OutputLanguage syntax.Language
	Open, Quiet                   bool
	OnOpenChange                  func(bool)
}
```

ToolCallProps konfiguriert einen ToolCall. Name bezeichnet das Werkzeug, etwa Bash oder Edit, und ist erforderlich. Summary ist eine einzeilige Beschreibung dieses Aufrufs, etwa der Befehl oder die Datei, und wird passend gekürzt. Input und Output werden bei geöffneter Zeile jeweils nur angezeigt, wenn sie Text enthalten, und gemäß InputLanguage beziehungsweise OutputLanguage hervorgehoben: syntax.JSON für Argumente, syntax.Diff für eine Bearbeitung. Open öffnet die Zeile anfänglich. OnOpenChange wird aufgerufen, wenn der Benutzer sie öffnet oder schließt. Quiet entfernt bei einer geschlossenen Zeile die Karte und belässt die Zeile samt Hover-Effekt; dies eignet sich für Zeitleisten mit vielen Aufrufen. Eine geöffnete Zeile ist in beiden Fällen umrahmt.

### ToolCallStatus

```go
type ToolCallStatus string
```

ToolCallStatus gibt den Fortschrittszustand eines Werkzeugaufrufs eines Agenten an.

```go
const (
	ToolCallRunning   ToolCallStatus = "running"
	ToolCallSucceeded ToolCallStatus = "succeeded"
	ToolCallFailed    ToolCallStatus = "failed"
)
```

Der leere Status ist ToolCallRunning: Ein Aufruf läuft, bis er einen Status meldet.

### ToolCall

```go
type ToolCall struct {
	// contains filtered or unexported fields
}
```

ToolCall stellt einen einzelnen Werkzeugaufruf in der Zeitleiste eines Agenten dar: eine kompakte Zeile, die sich öffnen lässt, um Eingabe und Ausgabe anzuzeigen.

#### Methoden

```go
func (c *ToolCall) Open() bool
```

Open gibt an, ob die Zeile geöffnet ist.

```go
func (c *ToolCall) Output() string
```

Output gibt die Ausgabe des Aufrufs zurück.

```go
func (c *ToolCall) Root() *Widget
```

Root gibt das einklappbare Widget der Zeile zurück.

```go
func (c *ToolCall) SetOpen(open bool)
```

SetOpen öffnet oder schließt die Zeile wie bei einer Benutzeraktion, sodass OnOpenChange aufgerufen wird.

```go
func (c *ToolCall) SetOutput(output string)
```

SetOutput ersetzt die Ausgabe, die angezeigt wird, sobald sie Text enthält, während ein Ergebnis fortlaufend eintrifft. Die Scrollposition des Lesers bleibt erhalten.

```go
func (c *ToolCall) SetStatus(status ToolCallStatus)
```

SetStatus ändert das Statussymbol und den barrierefreien Namen. Ein unbekannter Status wird ignoriert.

```go
func (c *ToolCall) SetSummary(summary string)
```

SetSummary ersetzt die einzeilige Zusammenfassung, beispielsweise nach Abschluss eines Aufrufs durch „3 Dateien geändert“.

```go
func (c *ToolCall) Status() ToolCallStatus
```

Status gibt den Fortschrittszustand des Aufrufs zurück.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToolCall` mit einem beliebigen der oben genannten Namen aus.
