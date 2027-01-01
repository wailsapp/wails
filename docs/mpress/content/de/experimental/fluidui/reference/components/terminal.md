---
title: "Terminal"
description: "Ein Terminal zeigt die Ausgabe eines Befehlszeilenprogramms mit Farben, Cursorbewegungen und Rückwärtsspeicher an und leitet die Tastenanschläge des Benutzers an deinen Code weiter. Es startet keinen Prozess: Du verbindest es mit einem eigenen Pseudoterminal."
slug: "experimental/fluidui/reference/components/terminal"
sourcePath: "experimental/fluidui/reference/components/terminal.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/terminal-dark.webp?theme=dark" alt="Eine Schaltfläche „Tests ausführen“ über einem Terminal mit einer grünen Eingabeaufforderung, dem Befehl go test, einer Zeile für ein erfolgreich getestetes Paket, einer Zeile mit rotem FAIL und einer neuen Eingabeaufforderung" width="408" height="399">
<img src="/assets/fluidui/reference/terminal-light.webp?theme=light" alt="Eine Schaltfläche „Tests ausführen“ über einem Terminal mit einer grünen Eingabeaufforderung, dem Befehl go test, einer Zeile für ein erfolgreich getestetes Paket, einer Zeile mit rotem FAIL und einer neuen Eingabeaufforderung" width="408" height="399">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das du überall dort einsetzen kannst, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func terminalExample() fluidui.Element {
	var term *fluidui.Terminal
	run := func() {
		// A terminal takes the bytes a program prints, escape codes included.
		// Write only works once the terminal is on screen, so do it from an event.
		_ = term.Clear()
		_, _ = term.Write([]byte("\x1b[32m$\x1b[0m go test ./...\r\n" +
			"ok    app/config  0.012s\r\n" +
			"\x1b[31mFAIL\x1b[0m  app/server  0.140s\r\n" +
			"\x1b[32m$\x1b[0m "))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Run tests", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: run}).ID("run"),
		fluidui.NewTerminal(fluidui.TerminalOptions{
			Columns: 44,
			Rows:    5,
			// Connect OnInput to your own process or PTY.
			OnInput: func(keys string) { _, _ = term.Write([]byte(keys)) },
		}).Into(&term))
}
```

## API

### NewTerminal

```go
func NewTerminal(options TerminalOptions) Element
```

NewTerminal ist ein scrollbares Terminal. Das über Into erreichbare \*Terminal implementiert io.Writer und akzeptiert ANSI-Escapesequenzen, die auf mehrere Schreibvorgänge verteilt sind. Options.ID wird durch id ersetzt.

### TerminalOptions

```go
type TerminalOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Columns    int
	Rows       int
	Scrollback int
	FontSize   float64
	// PauseFollow keeps the current scroll position when new output arrives.
	// By default output follows the newest line.
	PauseFollow bool
	// OnInput receives typed characters and terminal key sequences when the
	// terminal is focused. Connect it to the input side of an application-owned
	// PTY or process session.
	OnInput func(string)
	// OnLocalEchoChanged tells the PTY owner whether typed characters should be
	// echoed locally. Apply the value to the PTY's echo setting so SRM mode 12
	// does not display each input character twice.
	OnLocalEchoChanged func(enabled bool)
	// OnResponse receives replies to terminal capability and cursor-position
	// queries from the connected application.
	OnResponse func(string)
	// OnResize is called when a terminal control sequence changes the cell
	// geometry, such as DEC private mode 3 (80/132-column mode). Applications
	// connected to a PTY should apply the reported size to the PTY.
	OnResize func(columns, rows int)
	// Answerback is sent to the host when it transmits ENQ (Ctrl-E). The
	// default is empty, matching terminals without a configured answerback.
	Answerback string
	// OnTitle receives window-title changes requested with OSC 0 or OSC 2.
	OnTitle func(string)
	// OnLink receives a URI when the user clicks text marked with OSC 8. The
	// application decides whether and how to open the URI.
	OnLink func(string)
	// Theme overrides the inherited UI palette. The value is copied.
	Theme *TerminalTheme
}
```

TerminalOptions konfiguriert ein scrollbares natives Terminal. Die Komponente stellt die über Terminal.Write geschriebene Ausgabe dar; sie startet weder einen Prozess noch verwaltet sie ein PTY. Rufe Resize auf, wenn sich die Geometrie des verbundenen PTY ändert.

### UI.AddTerminal

```go
func (ui *UI) AddTerminal(options TerminalOptions) (*Terminal, error)
```

AddTerminal fügt der zustandsbehafteten Benutzeroberfläche ein scrollbares Terminal hinzu. Die zurückgegebene Komponente implementiert io.Writer und kann beliebige Datenblöcke empfangen, einschließlich ANSI-Escapesequenzen, die auf aufeinanderfolgende Write-Aufrufe verteilt sind.

### Terminal

```go
type Terminal struct {
	// contains filtered or unexported fields
}
```

Terminal ist eine zustandsbehaftete ANSI-Terminalkomponente. Rufe Write und SendInput aus der UI-Goroutine auf. Bildschirminhalt, Cursorposition und Scrollposition bleiben bei Neudarstellungen und Änderungen des aktiven Themes erhalten.

#### Methoden

```go
func (t *Terminal) Clear() error
```

Clear leert den Rückwärtsspeicher und setzt den Cursor auf die Ausgangsposition, ohne dessen SGR-Stil zu ändern. Dies entspricht der üblichen Terminalsequenz CSI 2J mit anschließender Rückkehr zur Ausgangsposition.

```go
func (t *Terminal) CopySelection() bool
```

CopySelection kopiert die ausgewählten Terminalzellen in die Zwischenablage des Hostsystems. Die Methode gibt false zurück, wenn keine nicht leere Auswahl vorhanden ist oder die Zwischenablage nicht unterstützt wird.

```go
func (t *Terminal) Resize(columns, rows int) error
```

Resize ändert die Zellengeometrie des Terminals und behält dabei den sichtbaren Text bei. Die Anzahl der Spalten und Zeilen muss positiv sein und innerhalb der Speicherobergrenze der Komponente bleiben.

```go
func (t *Terminal) Root() *Widget
```

Root gibt das Scrollbereich-Widget des Terminals zur Komposition und Suche zurück.

```go
func (t *Terminal) SendInput(data string) error
```

SendInput schreibt Bytes in den Eingabe-Handler der Anwendung. Die Methode eignet sich zum Weiterleiten eingefügter Inhalte, von Mausmeldungen oder anderer Eingaben, die keine Tastenereignisse sind.

```go
func (t *Terminal) SendPaste(text string) error
```

SendPaste leitet eingefügten Text mit Markierungen für den Bracketed-Paste-Modus weiter, wenn die verbundene Anwendung diesen Terminalmodus aktiviert hat.

```go
func (t *Terminal) SetFollowOutput(follow bool) error
```

SetFollowOutput steuert, ob eingehende Ausgaben die Ansicht am Ende halten.

```go
func (t *Terminal) SetTheme(theme *TerminalTheme) error
```

SetTheme ersetzt die benutzerdefinierte Farbpalette. Übergib nil, um das aktive UI-Theme zu übernehmen. Der übergebene Wert wird kopiert, sodass spätere Änderungen durch den Aufrufer das Terminal nicht beeinflussen.

```go
func (t *Terminal) Write(p []byte) (int, error)
```

Write verarbeitet UTF-8-Text und ANSI-Steuersequenzen. ISO-2022 ESC %@ und ESC % G wechseln die Eingabecodierung zwischen ISO-8859-1 und UTF-8. Die SGR-Darstellung unterstützt Standardfarben und helle Farben, 256-Farben und Truecolor für Vorder- und Hintergrund sowie Fett-, Blass-, Kursiv-, Unterstrichen-, Invers- und Durchgestrichen-Darstellung. Sequenzen für Cursorbewegungen, das Löschen von Zeilen oder des Bildschirms, das Einfügen und Löschen sowie das Scrollen aktualisieren den Puffer.

```go
func (t *Terminal) WriteImage(bitmap *Bitmap) error
```

WriteImage fügt an der aktuellen Ausgabeposition ein Bild ein und reserviert dafür Zeilen im Rückwärtsspeicher, sodass nachfolgender Text unterhalb des Bildes fortgesetzt wird.

Um diese API in einem Terminal zu lesen, führe `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTerminal` mit einem beliebigen der obigen Namen aus.
