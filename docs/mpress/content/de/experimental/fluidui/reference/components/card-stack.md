---
title: "Kartenstapel"
description: "Ein Kartenstapel zeigt vorne eine Karte, hinter der die nächsten Karten hervorschauen. Mit seinen Schaltflächen, der Tastatur oder einer Wischgeste kann zwischen den Karten gewechselt werden. Er eignet sich für kurze Abfolgen, etwa die Schritte einer Einrichtung."
slug: "experimental/fluidui/reference/components/card-stack"
sourcePath: "experimental/fluidui/reference/components/card-stack.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/card-stack-dark.webp?theme=dark" alt="Eine Karte mit dem Titel „Konto erstellen“, Schritt 1 von 3, hinter der die Ränder zweier weiterer Karten zu sehen sind, sowie unten rechts ein Zähler 1 / 3 mit Pfeilen für „Zurück“ und „Weiter“" width="833" height="345">
<img src="/assets/fluidui/reference/card-stack-light.webp?theme=light" alt="Eine Karte mit dem Titel „Konto erstellen“, Schritt 1 von 3, hinter der die Ränder zweier weiterer Karten zu sehen sind, sowie unten rechts ein Zähler 1 / 3 mit Pfeilen für „Zurück“ und „Weiter“" width="833" height="345">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func cardStackExample() fluidui.Element {
	return fluidui.NewCardStack(fluidui.CardStackProps{Label: "Setup steps", Height: 200},
		fluidui.CardStackCard{Title: "Create an account", Description: "Step 1 of 3",
			Content: []fluidui.Element{fluidui.NewText("Choose a name and a password.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Verify your email", Description: "Step 2 of 3",
			Content: []fluidui.Element{fluidui.NewText("Follow the link we sent you.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Invite your team", Description: "Step 3 of 3",
			Content: []fluidui.Element{fluidui.NewText("Add colleagues by email address.", fluidui.TextProps{})}})
}
```

## API

### NewCardStack

```go
func NewCardStack(props CardStackProps, cards ...CardStackCard) Element
```

NewCardStack setzt beibehaltene Flex-Karten mit einem fokussierbaren Stammelement des Stapels zusammen. Das Stammelement stellt die aktive Position und deren Beschriftung als Gruppe bereit. Jede sichtbare Karte ist eine beschriftete Gruppe; ihr Titel- und Beschreibungstext wird aus dem Barrierefreiheitsbaum ausgelassen, damit Beschriftungen nicht wiederholt werden.

Tastatur: Links/Oben und Rechts/Unten wechseln zwischen den Karten, Pos1/Ende springen zu einem Ende. Zeiger: Durch horizontales Ziehen der aktiven Karte wird zu einer anderen Karte gewechselt; durch Drücken einer Karte hinter der aktiven Karte wird sie nach vorne geholt. Die generierten Steuerelemente „Zurück“ und „Weiter“ unterstützen die gewöhnliche Aktivierung von Schaltflächen einschließlich Barrierefreiheitsaktionen. Generierte IDs sind „\<id>::card:\<index>“, „\<id>::previous“, „\<id>::next“, „\<id>::position“, „\<id>::controls“ und „\<id>::focus-ring“. Verwenden Sie Into, um auf den zugehörigen \*CardStack zuzugreifen.

### CardStackProps

```go
type CardStackProps struct {
	Label         string
	Active        int
	Depth         int
	Height        float64
	Loop          bool
	HideControls  bool
	ReducedMotion bool
	Motion        *Transition
	OnChange      func(CardStackState)
}
```

CardStackProps konfiguriert einen Stapel geordneter Karten. Nur die aktive Karte ist interaktiv; ihre benachbarten Karten bleiben zur Orientierung dahinter sichtbar.

Depth gibt die Anzahl der Karten an, die hinter der aktiven Karte sichtbar sind. Null verwendet den Standardwert 3; bei einem negativen Wert wird nur die aktive Karte angezeigt. Die Anzahl der Karten wird auf die verfügbare Anzahl begrenzt. Height ist standardmäßig auf 240 logische Pixel festgelegt.

Mit Loop springt die Navigation am Ende wieder zum Anfang und umgekehrt. Ohne Loop halten Next und Previous an den Enden an. Für Motion wird standardmäßig eine Ease-out-Transformation von 220 ms verwendet; ReducedMotion wechselt stattdessen ohne Übergang. Die Steuerelemente können ausgeblendet werden, während die Navigation per Tastatur und Wischgeste verfügbar bleibt.

### CardStackCard

```go
type CardStackCard struct {
	ID, Title, Description string
	Content                []Element
}
```

CardStackCard ist eine einzelne beibehaltene Karte. ID ist optional; eine leere ID wird zu „\<stack-id>::card:\<index>“. Title und Description werden oberhalb von Content dargestellt und bilden außerdem die barrierefreie Beschriftung und Beschreibung der Karte.

### CardStackState

```go
type CardStackState struct {
	Index, Count         int
	ActiveID, Title      string
	CanPrevious, CanNext bool
}
```

CardStackState beschreibt die aktive Position und die Verfügbarkeit der Navigation.

### CardStack

```go
type CardStack struct {
	// contains filtered or unexported fields
}
```

#### Methoden

```go
func (s *CardStack) Active() int
```

Active gibt den nullbasierten Index der aktiven Karte zurück.

```go
func (s *CardStack) Next() bool
```

Next wählt die folgende Karte aus. Die Methode meldet, ob sich die Position geändert hat.

```go
func (s *CardStack) Previous() bool
```

Previous wählt die vorherige Karte aus. Die Methode meldet, ob sich die Position geändert hat.

```go
func (s *CardStack) SetActive(index int) bool
```

SetActive wählt eine Karte aus und meldet, ob sich die aktive Position geändert hat. Ohne Loop wird der Index auf den verfügbaren Bereich begrenzt.

```go
func (s *CardStack) State() CardStackState
```

State gibt die aktuelle Position und die Verfügbarkeit der Navigation zurück.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCardStack` mit einem beliebigen der oben genannten Namen aus.
