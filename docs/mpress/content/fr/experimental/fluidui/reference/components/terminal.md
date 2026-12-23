---
title: "Terminal"
description: "Un terminal affiche la sortie d’un programme en ligne de commande, avec les couleurs, le déplacement du curseur et l’historique de défilement, puis transmet les frappes de l’utilisateur à votre code. Il ne démarre aucun processus : vous devez le connecter à votre propre pseudo-terminal."
slug: "experimental/fluidui/reference/components/terminal"
sourcePath: "experimental/fluidui/reference/components/terminal.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/terminal-dark.webp?theme=dark" alt="Un bouton Exécuter les tests au-dessus d’un terminal affichant une invite verte, la commande go test, une ligne indiquant la réussite d’un paquet, une ligne contenant FAIL en rouge, puis une nouvelle invite" width="408" height="399">
<img src="/assets/fluidui/reference/terminal-light.webp?theme=light" alt="Un bouton Exécuter les tests au-dessus d’un terminal affichant une invite verte, la commande go test, une ligne indiquant la réussite d’un paquet, une ligne contenant FAIL en rouge, puis une nouvelle invite" width="408" height="399">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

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

NewTerminal est un terminal avec défilement. Son \*Terminal, accessible avec Into, implémente io.Writer et accepte les séquences d’échappement ANSI réparties entre plusieurs écritures. Options.ID est remplacé par id.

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

TerminalOptions configure un terminal natif avec défilement. Le composant affiche la sortie écrite au moyen de Terminal.Write ; il ne lance aucun processus et ne possède aucun PTY. Appelez Resize lorsque la géométrie du PTY connecté change.

### UI.AddTerminal

```go
func (ui *UI) AddTerminal(options TerminalOptions) (*Terminal, error)
```

AddTerminal ajoute un terminal avec défilement à l’interface utilisateur conservée. Le composant renvoyé implémente io.Writer et peut recevoir des fragments arbitraires, notamment des séquences d’échappement ANSI réparties entre plusieurs appels successifs à Write.

### Terminal

```go
type Terminal struct {
	// contains filtered or unexported fields
}
```

Terminal est un composant de terminal ANSI conservé. Appelez Write et SendInput depuis la goroutine de l’interface utilisateur. Son écran, la position de son curseur et son décalage de défilement persistent lors des réaffichages et des changements de thème actif.

#### Méthodes

```go
func (t *Terminal) Clear() error
```

Clear vide l’historique de défilement et ramène le curseur à sa position initiale sans modifier son style SGR, conformément à la séquence de terminal courante CSI 2J + retour à la position initiale.

```go
func (t *Terminal) CopySelection() bool
```

CopySelection copie les cellules sélectionnées du terminal dans le presse-papiers du système hôte. Cette méthode renvoie false lorsqu’il n’existe aucune sélection non vide ou que le presse-papiers n’est pas pris en charge.

```go
func (t *Terminal) Resize(columns, rows int) error
```

Resize modifie la géométrie du terminal en cellules tout en conservant le texte visible. Le nombre de colonnes et de lignes doit être positif et respecter la limite de mémoire du composant.

```go
func (t *Terminal) Root() *Widget
```

Root renvoie le widget de zone de défilement du terminal à des fins de composition et de recherche.

```go
func (t *Terminal) SendInput(data string) error
```

SendInput écrit des octets dans le gestionnaire d’entrée de l’application. Cette méthode permet de transmettre un collage, des rapports de souris ou d’autres entrées qui ne sont pas des événements de touche.

```go
func (t *Terminal) SendPaste(text string) error
```

SendPaste transmet le texte collé à l’aide de marqueurs de collage encadré lorsque l’application connectée a activé ce mode de terminal.

```go
func (t *Terminal) SetFollowOutput(follow bool) error
```

SetFollowOutput détermine si l’arrivée de nouvelles données maintient la vue à la fin de la sortie.

```go
func (t *Terminal) SetTheme(theme *TerminalTheme) error
```

SetTheme remplace la palette personnalisée. Transmettez nil pour hériter du thème actif de l’interface utilisateur. La valeur fournie est copiée : les modifications ultérieures effectuées par l’appelant n’affectent donc pas le terminal.

```go
func (t *Terminal) Write(p []byte) (int, error)
```

Write traite du texte UTF-8 et des séquences de contrôle ANSI. ISO-2022 ESC %@ et ESC % G font basculer l’encodage d’entrée entre ISO-8859-1 et UTF-8. Le rendu SGR prend en charge les couleurs standard et vives, les couleurs 256 et vraies couleurs au premier plan et en arrière-plan, ainsi que le gras, l’atténué, l’italique, le souligné, l’inversion et le barré. Les séquences de déplacement du curseur, d’effacement de ligne ou d’écran, d’insertion, de suppression et de défilement mettent à jour le tampon.

```go
func (t *Terminal) WriteImage(bitmap *Bitmap) error
```

WriteImage insère une image à la position de sortie actuelle et lui réserve des lignes dans l’historique de défilement, afin que le texte suivant continue sous l’image.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTerminal` avec l’un des noms ci-dessus.
