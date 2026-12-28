---
title: "Denkprozess"
description: "Eine Denkprozesszeile zeigt, was ein Modell vor seiner Antwort gedacht hat. Sie lässt sich einklappen. Solange das Modell noch denkt, zeigt sie „Denkt nach“ an und schimmert."
slug: "experimental/fluidui/reference/components/reasoning"
sourcePath: "experimental/fluidui/reference/components/reasoning.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/reasoning-dark.webp?theme=dark" alt="Zwei Denkprozesszeilen: eine geöffnete „Gedanke“-Zeile mit zwei Markdown-Absätzen und eine noch laufende „Denkt nach“-Zeile" width="796" height="249">
<img src="/assets/fluidui/reference/reasoning-light.webp?theme=light" alt="Zwei Denkprozesszeilen: eine geöffnete „Gedanke“-Zeile mit zwei Markdown-Absätzen und eine noch laufende „Denkt nach“-Zeile" width="796" height="249">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das überall eingefügt werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func reasoningExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewReasoning(fluidui.ReasoningProps{
			Open: true,
			Text: "The user wants the **defaults** applied before the file is read.\n\nThe loader zeroes the struct, so the defaults are lost. I'll apply them first, then decode.",
		}),
		// An active row says "Thinking" and shimmers until you set it inactive.
		fluidui.NewReasoning(fluidui.ReasoningProps{Active: true, Text: "Let me check the tests"}))
}
```

## API

### NewReasoning

```go
func NewReasoning(props ReasoningProps) Element
```

NewReasoning ist eine Zeile für den Denkprozess eines Modells in der Zeitleiste eines Agenten. Im geschlossenen Zustand ist sie einzeilig: ein Gehirnsymbol, während Active entweder „Denkt nach“ mit einem Schimmereffekt oder nach Abschluss „Gedanke“, danach der Anfang des Denkprozesses als unformatierter, dezent dargestellter und auf den verfügbaren Platz gekürzter Text sowie ein Chevron-Symbol. Mit dem Mauszeiger, der Eingabetaste oder der Leertaste lässt sie sich öffnen. Dann wird der Denkprozess unterhalb der Beschriftung als Markdown in dezenter Farbe angezeigt. Lange Denkprozesse können innerhalb einer begrenzten Höhe gescrollt werden. Solange die Zeile Active und geöffnet ist, bleibt der neueste Text sichtbar, es sei denn, der Leser hat zum Lesen nach oben gescrollt. BindOpen öffnet und schließt die Zeile. Mit Into greifst du auf ihr \*Reasoning zu:

	var thought *fluidui.Reasoning
	fluidui.NewReasoning(fluidui.ReasoningProps{Active: true}).Into(&thought)
	// as deltas stream in
	thought.AppendText(delta)
	// when the model stops thinking
	thought.SetActive(false)

### ReasoningProps

```go
type ReasoningProps struct {
	Text         string
	Active, Open bool
	OnOpenChange func(bool)
}
```

ReasoningProps konfiguriert eine Reasoning-Zeile. Text enthält den Denkprozess des Modells in Markdown. Active bedeutet, dass das Modell noch denkt: Die Zeile zeigt „Denkt nach“ an und schimmert; andernfalls zeigt sie „Gedanke“ an. Open legt fest, dass sie anfangs geöffnet ist. OnOpenChange wird aufgerufen, wenn der Benutzer sie öffnet oder schließt.

### Reasoning

```go
type Reasoning struct {
	// contains filtered or unexported fields
}
```

Reasoning stellt den Denkprozess eines Modells in der Zeitleiste eines Agenten als eine unaufdringliche Zeile dar, die sich öffnen lässt, um ihn vollständig anzuzeigen.

#### Methoden

```go
func (c *Reasoning) Active() bool
```

Active gibt an, ob das Modell noch denkt.

```go
func (c *Reasoning) AppendText(delta string)
```

AppendText fügt beim Streaming durch ein Modell ein Delta am Ende des Denkprozesses hinzu.

```go
func (c *Reasoning) Open() bool
```

Open gibt an, ob die Zeile den vollständigen Denkprozess anzeigt.

```go
func (c *Reasoning) Root() *Widget
```

Root gibt das einklappbare Widget der Zeile zurück.

```go
func (c *Reasoning) SetActive(active bool)
```

SetActive legt fest, ob das Modell noch denkt: „Denkt nach“ mit einem Schimmereffekt oder „Gedanke“. Eine nicht aktive Zeile fordert keine Frames an.

```go
func (c *Reasoning) SetOpen(open bool)
```

SetOpen öffnet oder schließt die Zeile wie bei einer Benutzeraktion, sodass OnOpenChange aufgerufen wird.

```go
func (c *Reasoning) SetText(text string)
```

SetText ersetzt den Denkprozess.

```go
func (c *Reasoning) Text() string
```

Text gibt den Denkprozess in Markdown zurück.

Um diese API in einem Terminal zu lesen, führe `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewReasoning` mit einem beliebigen der obigen Namen aus.
