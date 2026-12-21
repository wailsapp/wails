---
title: "Composer"
description: "Ein Composer ist das Feld, in das ein Benutzer eine Nachricht eingibt. Enter sendet die Nachricht, Umschalt+Enter beginnt eine neue Zeile. Das Feld kann außerdem einen Hinweis sowie einen Beschäftigt- und einen Deaktiviert-Zustand anzeigen. Es speichert keinen Verlauf und startet keinen Transport."
slug: "experimental/fluidui/reference/components/composer"
sourcePath: "experimental/fluidui/reference/components/composer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/composer-dark.webp?theme=dark" alt="Ein Nachrichtenfeld mit dem Platzhalter „Antwort schreiben“, einem Hinweis zu Enter und Umschalt+Enter, einer Schaltfläche „Senden“ und einer darunterliegenden Statuszeile" width="828" height="236">
<img src="/assets/fluidui/reference/composer-light.webp?theme=light" alt="Ein Nachrichtenfeld mit dem Platzhalter „Antwort schreiben“, einem Hinweis zu Enter und Umschalt+Enter, einer Schaltfläche „Senden“ und einer darunterliegenden Statuszeile" width="828" height="236">
</figure>

## Beispiel

Dies ist der Code, mit dem die obige Abbildung erstellt wurde. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func composerExample() fluidui.Element {
	status := fluidui.NewText("Nothing sent yet", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewComposer(fluidui.ComposerProps{
			Placeholder: "Write a reply",
			Hint:        "Enter to send, Shift+Enter for a new line",
			SubmitLabel: "Send",
			OnSubmit:    func(text string) { status.Widget.Text = fmt.Sprintf("Sent %d characters", len(text)) },
		}),
		status)
}
```

## API

### NewComposer

```go
func NewComposer(props ComposerProps) Element
```

NewComposer erstellt einen Composer. Die generierten IDs lauten „\<id>::input“, „\<id>::submit“ und „\<id>::hint“. Verwenden Sie Into, um auf dessen \*Composer zuzugreifen.

### ComposerProps

```go
type ComposerProps struct {
	Value, Placeholder string
	Disabled, Busy     bool
	Label, Hint        string
	SubmitLabel        string
	BusyLabel          string
	OnChange, OnSubmit func(string)
	OnKey              func(Key, Modifiers) bool
}
```

ComposerProps konfiguriert einen mehrzeiligen Nachrichten-Composer. Value ist der ursprüngliche Entwurf. Disabled deaktiviert die Bearbeitung und das Absenden. Busy lässt den Entwurf weiterhin bearbeitbar, deaktiviert jedoch das Absenden und kennzeichnet die Absendeaktion als beschäftigt.

Enter sendet die Nachricht ab, Umschalt+Enter fügt einen Zeilenumbruch ein, und OnKey kann andere Tasten vor diesen Standardaktionen abfangen. OnSubmit erhält den Entwurf ohne umgebende Leerzeichen und wird bei leeren oder nicht verfügbaren Composern nicht aufgerufen. Die Komponente löscht weder den Entwurf noch startet sie einen Transport.

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewComposer` mit einem beliebigen der oben genannten Namen aus.
