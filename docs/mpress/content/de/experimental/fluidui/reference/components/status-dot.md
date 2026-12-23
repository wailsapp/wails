---
title: "Statuspunkt"
description: "Ein Statuspunkt ist ein kleiner farbiger Punkt, der anzeigt, ob etwas ausgeführt wird, fehlerfrei funktioniert, fehlgeschlagen oder offline ist. Sein Label benennt den Zustand für Screenreader und wird als Tooltip angezeigt, da Farbe allein nicht ausreicht."
slug: "experimental/fluidui/reference/components/status-dot"
sourcePath: "experimental/fluidui/reference/components/status-dot.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/status-dot-dark.webp?theme=dark" alt="Vier Zeilen mit je einem farbigen Punkt und einer Beschriftung: ein bernsteinfarbener Punkt für „Build wird ausgeführt“, ein grüner für „Tests bestanden“, ein roter für „Bereitstellung fehlgeschlagen“ und ein grauer für „Agent offline“" width="191" height="191">
<img src="/assets/fluidui/reference/status-dot-light.webp?theme=light" alt="Vier Zeilen mit je einem farbigen Punkt und einer Beschriftung: ein bernsteinfarbener Punkt für „Build wird ausgeführt“, ein grüner für „Tests bestanden“, ein roter für „Bereitstellung fehlgeschlagen“ und ein grauer für „Agent offline“" width="191" height="191">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das überall verwendet werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func statusDotExample() fluidui.Element {
	dot := func(id string, props fluidui.StatusDotProps, label string) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewStatusDot(props).ID(id), fluidui.NewText(label, fluidui.TextProps{}).ID(id+"-label")).ID(id + "-row")
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 10},
		dot("running", fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}, "Build running"),
		dot("passed", fluidui.StatusDotProps{Tone: fluidui.ToneSuccess, Label: "Passed"}, "Tests passed"),
		dot("failed", fluidui.StatusDotProps{Tone: fluidui.ToneDestructive, Label: "Failed"}, "Deploy failed"),
		dot("offline", fluidui.StatusDotProps{Tone: fluidui.ToneMuted, Label: "Offline"}, "Agent offline"))
}
```

## API

### NewStatusDot

```go
func NewStatusDot(props StatusDotProps) Element
```

NewStatusDot ist ein runder, durch props.Tone eingefärbter Indikator mit einem Durchmesser von 8 px. Er zentriert sich in einer Zeile neben dem Text, auf den er sich bezieht. Verwenden Sie Into, um auf den zugehörigen \*StatusDot zuzugreifen.

	var agent *fluidui.StatusDot
	fluidui.FlexRow(
		fluidui.NewStatusDot(fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}).Into(&agent),
		fluidui.Text("Claude Code"),
	).Gap(8)
	// when it finishes
	agent.SetPulse(false)
	agent.SetTone(fluidui.ToneSuccess)

### StatusDotProps

```go
type StatusDotProps struct {
	Tone Tone
	// Pulse fades the dot in and out, for something in progress. With
	// reduced motion the dot stays solid.
	Pulse bool
	Label string
}
```

StatusDotProps konfiguriert einen StatusDot. Tone bestimmt seine Farbe: ToneWarning zusammen mit Pulse für einen laufenden Agenten, ToneSuccess für einen inaktiven Agenten, ToneDestructive für einen Fehler und ToneMuted für einen Offlinezustand. ToneNone ist ebenfalls gedämpft. Label gibt die Bedeutung des Punkts an, die der Punkt selbst nicht anzeigt: Es dient als barrierefreier Name und als Tooltip. Ein Punkt ohne Label ist rein dekorativ.

### Tone

```go
type Tone string
```

Tone ist eine benannte Farbe für eine Komponente, unabhängig von ihrer Variant: ein Success-Badge, ein Warning-Hinweis, ein Purple-Umschalter oder Muted-Text. Jeder Farbton besitzt einen hellen und einen dunklen Wert, der aus dem aktiven Theme ausgewählt wird. Verwenden Sie Element.Color für eine eigene Farbe.

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive ist die destruktive Farbe des Themes, die auch ein Destructive-Button verwendet. Sie ist in jedem Skin jeweils für den hellen und dunklen Modus definiert und eignet sich für einen Fehlerzustand, etwa den StatusDot einer fehlgeschlagenen Aufgabe. Tones führt sie nicht auf, da Variant Destructive einem Steuerelement bereits dieses Erscheinungsbild verleiht.

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted ist die zurückhaltendere Textfarbe des Themes, die in jedem Skin jeweils für den hellen und dunklen Modus definiert ist. Sie ist für Text und Typografie vorgesehen und besitzt keinen Akzent, der sich auf ein Steuerelement anwenden ließe.

```go
const ToneNone Tone = ""
```

```go
const TonePink Tone = "pink"
```

```go
const TonePurple Tone = "purple"
```

```go
const ToneSuccess Tone = "success"
```

```go
const ToneTeal Tone = "teal"
```

```go
const ToneWarning Tone = "warning"
```

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewStatusDot` mit einem beliebigen der oben genannten Namen aus.
