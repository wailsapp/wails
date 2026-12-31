---
title: "Benachrichtigung"
description: "Eine Benachrichtigung ist eine Meldungskarte mit Titel, Beschreibung und einer Schaltfläche zum Schließen. Ihr Schweregrad verleiht ihr eine eigene Farbe und ein eigenes Symbol, sodass sie Informationen nicht allein durch Farbe vermittelt."
slug: "experimental/fluidui/reference/components/notification"
sourcePath: "experimental/fluidui/reference/components/notification.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/notification-dark.webp?theme=dark" alt="Drei übereinander angeordnete Benachrichtigungskarten: „Update bereit“ als Information, „Upload abgeschlossen“ als Erfolg und „Speicher fast voll“ als Warnung, jeweils mit einem Symbol und einer Schaltfläche zum Schließen" width="644" height="390">
<img src="/assets/fluidui/reference/notification-light.webp?theme=light" alt="Drei übereinander angeordnete Benachrichtigungskarten: „Update bereit“ als Information, „Upload abgeschlossen“ als Erfolg und „Speicher fast voll“ als Warnung, jeweils mit einem Symbol und einer Schaltfläche zum Schließen" width="644" height="390">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func notificationExample() fluidui.Element {
	status := fluidui.NewText("Nothing dismissed yet", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(420)},
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Update ready", Description: "Restart to finish installing version 3.2.",
			Severity:  fluidui.ToneInfo,
			OnDismiss: func() { status.Widget.Text = "Dismissed" }}),
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Upload finished", Description: "12 photos were added to Holiday.", Severity: fluidui.ToneSuccess}),
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Storage almost full", Description: "You have used 95% of your space.", Severity: fluidui.ToneWarning}),
		status)
}
```

## API

### NewNotification

```go
func NewNotification(props NotificationProps) Element
```

NewNotification ist ein eingebetteter Hinweis darauf, wie ein Vorgang verlaufen ist. Er enthält ein Symbol für seinen Schweregrad und eine Schaltfläche zum Schließen. Anders als ein Alert, der bestehen bleibt, kann er geschlossen werden. Dismiss blendet ihn aus dem Layout und der Treffertests aus und ruft OnDismiss bei normaler Aktivierung der Schaltfläche einmal auf.

### NotificationProps

```go
type NotificationProps struct {
	Title, Description string
	Severity           Tone
	OnDismiss          func()
}
```

NotificationProps legt den Inhalt einer Benachrichtigung fest. Severity ist ToneInfo (auch der Nullwert wird als Information dargestellt), ToneSuccess, ToneWarning oder ToneDestructive für einen Fehler. Der Schweregrad wird durch eine eigene Farbe und ein eigenes Symbol dargestellt, sodass die Benachrichtigung Informationen nicht allein durch Farbe vermittelt.

### Tone

```go
type Tone string
```

Tone ist eine benannte Farbe für eine Komponente, unabhängig von ihrer Variant: ein Success-Badge, ein Warning-Alert, ein Purple-Schalter oder Muted-Text. Jeder Farbton besitzt einen hellen und einen dunklen Wert, die aus dem aktiven Theme ausgewählt werden. Verwenden Sie Element.Color für eine eigene Farbe.

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive ist die destruktive Farbe des Themes, die eine Destructive-Schaltfläche in jedem hellen und dunklen Skin verwendet. Sie kennzeichnet einen Fehlerzustand, beispielsweise den StatusDot einer fehlgeschlagenen Aufgabe. Tones führt sie nicht auf, da Variant Destructive einem Steuerelement bereits dieses Erscheinungsbild verleiht.

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted ist die dezentere Textfarbe des Themes in jedem hellen und dunklen Skin. Sie ist für Text und Typografie vorgesehen und besitzt keine Akzentfarbe, die einem Steuerelement zugewiesen werden könnte.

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

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNotification` mit einem beliebigen der oben genannten Namen aus.
