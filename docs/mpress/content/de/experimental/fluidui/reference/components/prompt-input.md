---
title: "Prompt-Eingabe"
description: "Eine Prompt-Eingabe ist der Eingabebereich für einen Chat mit einem Agenten. Sie wächst während der Eingabe, kann eine Fußzeile für Hinweise oder eine Modellauswahl enthalten, und während der Agent arbeitet, wird aus der Schaltfläche „Senden“ die Schaltfläche „Stopp“."
slug: "experimental/fluidui/reference/components/prompt-input"
sourcePath: "experimental/fluidui/reference/components/prompt-input.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/prompt-input-dark.webp?theme=dark" alt="Ein mehrzeiliges Prompt-Feld mit dem Platzhalter „Assistenten um eine Änderung bitten“, einem Hinweis am unteren Rand, einer Schaltfläche „Senden“ und einer darunterliegenden Statuszeile" width="828" height="237">
<img src="/assets/fluidui/reference/prompt-input-light.webp?theme=light" alt="Ein mehrzeiliges Prompt-Feld mit dem Platzhalter „Assistenten um eine Änderung bitten“, einem Hinweis am unteren Rand, einer Schaltfläche „Senden“ und einer darunterliegenden Statuszeile" width="828" height="237">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo die Baumstruktur eines Fensters ein solches Element akzeptiert.

```go
func promptInputExample() fluidui.Element {
	status := fluidui.NewText("Ask for a change", fluidui.TextProps{})
	var prompt *fluidui.PromptInput
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPromptInput(fluidui.PromptInputProps{
			Placeholder: "Ask the assistant to change something",
			Footer:      []fluidui.Element{fluidui.NewText("Enter to send, Shift+Enter for a new line", fluidui.TextProps{Size: 12, Truncate: true}).Muted()},
			OnSubmit: func(text string) {
				status.Widget.Text = "Working on: " + text
				// While busy the Send button becomes Stop.
				prompt.SetBusy(true)
			},
			OnStop: func() {
				status.Widget.Text = "Stopped"
				prompt.SetBusy(false)
			},
		}).Into(&prompt),
		status)
}
```

## API

### NewPromptInput

```go
func NewPromptInput(props PromptInputProps) Element
```

NewPromptInput ist ein Chat-Eingabebereich: ein umrahmtes Feld, das mit seinem Text wächst, über einer Zeile aus Footer-Elementen und einer Schaltfläche „Senden“ beziehungsweise „Stopp“, solange Busy gilt. BindValue bindet den Text des Feldes wie bei einer Textarea, und BindEnabled aktiviert den gesamten Eingabebereich. Verwenden Sie Into, um auf dessen \*PromptInput zuzugreifen:

	var prompt *fluidui.PromptInput
	fluidui.NewPromptInput(fluidui.PromptInputProps{
		Placeholder: "Ask Claude to change something…",
		OnSubmit:    func(text string) { prompt.SetBusy(true); go run(text) },
		OnStop:      cancel,
	}).Into(&prompt)

### PromptInputProps

```go
type PromptInputProps struct {
	Placeholder      string
	Value            string
	SubmitLabel      string
	StopLabel        string
	Busy             bool
	Disabled         bool
	MinRows, MaxRows int
	OnSubmit         func(text string)
	OnStop           func()
	OnChange         func(string)
	Footer           []Element
}
```

PromptInputProps konfiguriert einen PromptInput, den Eingabebereich für einen Chat mit einem Agenten. Value ist der anfängliche Entwurf, und Placeholder wird angezeigt, solange das Feld leer ist. SubmitLabel und StopLabel benennen die Schaltflächen; standardmäßig lauten sie „Senden“ und „Stopp“. MinRows und MaxRows begrenzen die Höhe des Feldes standardmäßig auf 2 beziehungsweise 10 Zeilen: Es wächst mit dem eingegebenen Text und wird anschließend scrollbar.

Enter sendet ab, Shift+Enter beginnt eine neue Zeile. Zum Absenden muss der Text andere Zeichen als Leerraum enthalten, der Eingabebereich darf weder Busy noch deaktiviert sein, und es darf keine Komposition einer Eingabemethode laufen. Enter bestätigt daher nur die Komposition, wenn es zu deren Bestätigung gedrückt wird. Beim Absenden wird das Feld geleert und OnSubmit erhält den Text ohne umgebenden Leerraum. Solange Busy gilt, wird statt der Schaltfläche „Senden“ die Schaltfläche „Stopp“ angezeigt, die OnStop aufruft; der Entwurf kann weiterhin bearbeitet werden. OnChange wird bei jeder Änderung des Textes aufgerufen, einschließlich des Leerens beim Absenden. Footer ist eine Zeile aus Elementen links von den Schaltflächen, etwa für Hinweise oder eine Modellauswahl.

### UI.AddPromptInput

```go
func (ui *UI) AddPromptInput(id string, props PromptInputProps) (*PromptInput, error)
```

AddPromptInput entspricht NewPromptInput gefolgt von AddTree.

### PromptInput

```go
type PromptInput struct {
	// contains filtered or unexported fields
}
```

PromptInput ist ein mehrzeiliger Eingabebereich mit den Schaltflächen „Senden“ und „Stopp“. Für die Bearbeitung verwendet er die Textarea des Toolkits, sodass Auswahl, Zwischenablage, Rückgängig-Funktion und Eingabemethoden wie in jedem anderen Textfeld funktionieren.

#### Methoden

```go
func (p *PromptInput) Busy() bool
```

Busy gibt an, ob der Agent arbeitet, sodass „Stopp“ statt „Senden“ angezeigt wird.

```go
func (p *PromptInput) Focus() error
```

Focus setzt den Tastaturfokus in das Feld und platziert den Textcursor hinter dem Entwurf, sofern das Feld nicht bereits den Tastaturfokus hatte.

```go
func (p *PromptInput) Root() *Widget
```

Root gibt den Rahmen des Eingabebereichs zurück.

```go
func (p *PromptInput) SetBusy(busy bool)
```

SetBusy zeigt während der Arbeit des Agenten „Stopp“ statt „Senden“ an und wechselt anschließend wieder zurück. Befindet sich der Tastaturfokus auf der ausgeblendeten Schaltfläche, wechselt er zu „Stopp“ beziehungsweise zurück in das Feld.

```go
func (p *PromptInput) SetValue(value string)
```

SetValue ersetzt den Entwurf und setzt den Textcursor an dessen Ende. OnChange wird aufgerufen und eine gebundene Ref aktualisiert.

```go
func (p *PromptInput) Submit() bool
```

Submit verhält sich wie Enter: Sofern der Eingabebereich weder Busy noch deaktiviert oder leer ist, leert die Methode das Feld und ruft OnSubmit mit dem von umgebendem Leerraum bereinigten Text auf. Sie gibt an, ob die Aktion ausgeführt wurde.

```go
func (p *PromptInput) Value() string
```

Value gibt den Entwurf wie eingegeben zurück, einschließlich des umgebenden Leerraums.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPromptInput` mit einem beliebigen der oben genannten Namen aus.
