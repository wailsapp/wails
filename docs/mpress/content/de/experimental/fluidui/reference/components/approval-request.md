---
title: "Genehmigungsanfrage"
description: "Eine Genehmigungsanfrage bittet den Benutzer, etwas zuzulassen, das ein Agent tun möchte, etwa einen Befehl auszuführen, eine Datei zu ändern oder eine Berechtigung zu verwenden. Sie zeigt alle Details und den Grund an und bietet die Optionen Ablehnen, Genehmigen sowie in einem Menü Für diese Sitzung immer zulassen."
slug: "experimental/fluidui/reference/components/approval-request"
sourcePath: "experimental/fluidui/reference/components/approval-request.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/approval-request-dark.webp?theme=dark" alt="Eine Genehmigungskarte für einen Befehl, die den Befehl go test in Festbreitenschrift, den Grund und eine Zeile „Warten auf Genehmigung“ mit den Schaltflächen Ablehnen und Genehmigen sowie einem Menü Mehr zeigt; darunter befindet sich eine Statuszeile" width="828" height="217">
<img src="/assets/fluidui/reference/approval-request-light.webp?theme=light" alt="Eine Genehmigungskarte für einen Befehl, die den Befehl go test in Festbreitenschrift, den Grund und eine Zeile „Warten auf Genehmigung“ mit den Schaltflächen Ablehnen und Genehmigen sowie einem Menü Mehr zeigt; darunter befindet sich eine Statuszeile" width="828" height="217">
</figure>

## Beispiel

Dies ist der Code, mit dem die obige Abbildung erstellt wurde. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func approvalRequestExample() fluidui.Element {
	status := fluidui.NewText("Waiting for a decision", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewApprovalRequest(fluidui.ApprovalRequestProps{
			Kind:           fluidui.ApprovalCommand,
			Detail:         "go test ./pkg/config/... -run TestParseConfig -count=1",
			DetailLanguage: syntax.Shell,
			Reason:         "Run the config tests after the change",
			OnDecide:       func(value string) { status.Widget.Text = "Decision: " + value },
		}),
		status)
}
```

## API

### NewApprovalRequest

```go
func NewApprovalRequest(props ApprovalRequestProps) Element
```

NewApprovalRequest ist eine Karte in der Zeitleiste eines Agenten, die den Benutzer bittet, etwas zuzulassen: Neben Detail steht das Symbol der Art. Detail wird umgebrochen, lässt sich über eine begrenzte Höhe hinaus scrollen sowie auswählen und kopieren. Darunter folgen App und Reason sowie eine Statuszeile mit „Warten auf Genehmigung“ und den Antworten als kompakte Schaltflächen. Eine dezente Warnfärbung hebt die Karte von den umgebenden Tool-Aufrufen ab.

Wird eine Antwort mit dem Zeiger, der Eingabetaste oder der Leertaste ausgewählt, wechselt die Anfrage in den Beschäftigt-Zustand, sodass sie nicht zweimal beantwortet werden kann, und ruft OnDecide auf. Sobald der Agent die Antwort erhalten hat, schließt SetDecision die Karte ab: Die Schaltflächen verschwinden und die Statuszeile zeigt das Ergebnis an, beispielsweise „Genehmigt“. Schlägt das Senden der Antwort fehl, kann der Benutzer nach SetBusy(false) erneut wählen. Verwenden Sie Into, um auf die zugehörige \*ApprovalRequest zuzugreifen:

	var request *fluidui.ApprovalRequest
	fluidui.NewApprovalRequest(fluidui.ApprovalRequestProps{
		Kind: fluidui.ApprovalCommand, Detail: "rm -rf ./build", DetailLanguage: syntax.Shell,
		Reason: "Clean the build folder before rebuilding",
		OnDecide: func(value string) {
			go func() {
				err := agent.Respond(id, value)
				view.Post(func() { // back on the UI thread
					if err != nil {
						request.SetBusy(false)
						return
					}
					request.SetDecision(value, "")
				})
			}()
		},
	}).Into(&request)

### ApprovalRequestProps

```go
type ApprovalRequestProps struct {
	Kind           ApprovalKind
	Detail         string
	DetailLanguage syntax.Language
	App, Reason    string
	Options        []ApprovalOption
	OnDecide       func(value string)
}
```

ApprovalRequestProps konfiguriert eine ApprovalRequest. Detail beschreibt, was der Agent tun möchte: den Befehl, den Pfad oder die Anfrage. Der Inhalt wird vollständig in Festbreitenschrift angezeigt und entsprechend DetailLanguage hervorgehoben, beispielsweise mit syntax.Shell für einen Befehl. App bezeichnet das anfragende Programm oder Tool, Reason enthält die Erklärung des Agenten; beide werden nur angezeigt, wenn sie gesetzt sind. Options enthält die Antworten; bei nil sind dies Ablehnen, „Für diese Sitzung immer zulassen“ und Genehmigen. OnDecide erhält den Value der vom Benutzer gewählten Antwort.

### ApprovalKind

```go
type ApprovalKind string
```

ApprovalKind gibt an, wofür ein Agent um Erlaubnis bittet. Sie bestimmt das Symbol der Anfrage und die Bezeichnung, die Hilfstechnologien dafür verwenden.

```go
const (
	// ApprovalCommand asks to run a command. Its Detail is the command line.
	ApprovalCommand ApprovalKind = "command"
	// ApprovalFileChange asks to write a file. Its Detail is the path or a patch.
	ApprovalFileChange ApprovalKind = "file-change"
	// ApprovalFileRead asks to read a file. Its Detail is the path.
	ApprovalFileRead ApprovalKind = "file-read"
	// ApprovalPermission asks for anything else, such as access to a tool.
	ApprovalPermission ApprovalKind = "permission"
)
```

Die leere Art entspricht ApprovalPermission, einer allgemeinen Anfrage.

### ApprovalOption

```go
type ApprovalOption struct {
	Value, Label string
	Primary      bool
	Warning      string
}
```

ApprovalOption ist eine mögliche Antwort auf eine ApprovalRequest. Value ist der Wert, den OnDecide erhält, und Label ist der für den Benutzer sichtbare Text. Beide sind erforderlich, und jeder Value wird genau einmal verwendet. Primary kennzeichnet die von den meisten Benutzern gewählte Antwort, üblicherweise Genehmigen: Sie wird als Standardschaltfläche dargestellt, und höchstens eine Option darf primär sein. Warning erläutert ein Risiko, beispielsweise „Erlaubt jeden Befehl, bis Sie das Programm beenden“: Die Option zeigt ein Warnsymbol und verwendet den Text als Tooltip und barrierefreie Beschreibung.

Eine Option, deren Value „decline“, „deny“, „reject“ oder „cancel“ lautet, ist eine Ablehnung. Ablehnungen und die primäre Option werden als Schaltflächen in der Statuszeile der Anfrage angezeigt. Bei mehr als zwei Optionen werden die übrigen unter Mehr aufgeführt. Eine abgelehnte Anfrage wird mit einem Kreuz abgeschlossen.

### ApprovalRequest

```go
type ApprovalRequest struct {
	// contains filtered or unexported fields
}
```

ApprovalRequest stellt in der Zeitleiste eines Agenten eine eingebettete Bitte um Erlaubnis dar: Sie zeigt, was der Agent tun möchte und welche Antworten der Benutzer geben kann.

#### Methoden

```go
func (a *ApprovalRequest) Busy() bool
```

Busy gibt an, ob gerade eine Antwort übermittelt wird und die Schaltflächen daher deaktiviert sind.

```go
func (a *ApprovalRequest) Decision() string
```

Decision gibt den Wert zurück, mit dem die Anfrage abgeschlossen wurde, oder während des Wartens „“.

```go
func (a *ApprovalRequest) Kind() ApprovalKind
```

Kind gibt zurück, wofür die Anfrage um Erlaubnis bittet.

```go
func (a *ApprovalRequest) Root() *Widget
```

Root gibt die Karte der Anfrage zurück.

```go
func (a *ApprovalRequest) SetBusy(busy bool)
```

SetBusy deaktiviert die Antworten, während eine davon übermittelt wird, und zeigt anstelle des Schilds einen Spinner an. Nach einer Auswahl wechselt die Anfrage selbstständig in den Beschäftigt-Zustand. Ist das Senden einer Antwort fehlgeschlagen, kann der Benutzer nach SetBusy(false) erneut wählen.

```go
func (a *ApprovalRequest) SetDecision(value, label string)
```

SetDecision schließt die Anfrage mit einer Antwort ab: Die Schaltflächen verschwinden, und die Statuszeile zeigt label neben einem Häkchen oder bei einer Ablehnung neben einem Kreuz an (siehe ApprovalOption). Bei einem leeren label wird für die Standardantworten „Genehmigt“, „Abgelehnt“ oder „Für diese Sitzung immer zugelassen“ angezeigt, andernfalls das Label der gewählten Option. Die Anfrage muss nicht hier beantwortet worden sein: Eine in einem Composer gegebene oder aus dem Verlauf wiederhergestellte Antwort schließt sie auf dieselbe Weise ab. SetDecision("", "") versetzt sie wieder in den Wartezustand. Befindet sich der Tastaturfokus auf einer Schaltfläche, die verschwindet, wird er auf Detail verschoben.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewApprovalRequest` mit einem beliebigen der oben genannten Namen aus.
