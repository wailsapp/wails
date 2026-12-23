---
title: "Zum Bestätigen gedrückt halten"
description: "Eine Schaltfläche, die zur Bestätigung gedrückt gehalten werden muss, schützt eine destruktive Aktion: Der Benutzer muss sie mit dem Zeiger oder mit der Eingabe- bzw. Leertaste so lange gedrückt halten, bis sich die Fortschrittsanzeige vollständig gefüllt hat. Vorzeitiges Loslassen bricht den Vorgang ab."
slug: "experimental/fluidui/reference/components/hold-to-confirm"
sourcePath: "experimental/fluidui/reference/components/hold-to-confirm.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/hold-to-confirm-dark.webp?theme=dark" alt="Eine rote Schaltfläche „Projekt löschen“ über einer Zeile mit dem Text „Zum Löschen gedrückt halten“" width="263" height="137">
<img src="/assets/fluidui/reference/hold-to-confirm-light.webp?theme=light" alt="Eine rote Schaltfläche „Projekt löschen“ über einer Zeile mit dem Text „Zum Löschen gedrückt halten“" width="263" height="137">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func holdToConfirmExample() fluidui.Element {
	status := fluidui.NewText("Press and hold to delete", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewHoldToConfirm("Delete project", fluidui.HoldToConfirmProps{
			Variant:   fluidui.Destructive,
			Duration:  1500 * time.Millisecond,
			OnConfirm: func() { status.Widget.Text = "Project deleted" },
			OnCancel:  func() { status.Widget.Text = "Released too soon, nothing deleted" },
		}),
		status)
}
```

## API

### NewHoldToConfirm

```go
func NewHoldToConfirm(text string, props HoldToConfirmProps) Element
```

NewHoldToConfirm erstellt eine kompakte Schaltfläche mit Bestätigung durch Gedrückthalten. Der sichtbare Text der Schaltfläche bleibt ihr barrierefreier Name; außerdem werden Anweisungen für die Aktivierung per Zeiger, Tastatur und Hilfstechnologie hinzugefügt.

Der generierte Zustand ist intern. Binden Sie Element einmal ein und rufen Sie Controller-Methoden in der UI-Goroutine auf. Mit Into greifen Sie auf das zugehörige \*HoldToConfirm zu.

### HoldToConfirmProps

```go
type HoldToConfirmProps struct {
	Variant     Variant
	Disabled    bool
	Duration    time.Duration
	Description string
	OnConfirm   func()
	OnCancel    func()
}
```

HoldToConfirmProps konfiguriert eine destruktive oder folgenschwere Aktion, die erst nach anhaltendem Drücken abgeschlossen wird.

Duration ist standardmäßig auf 1.5 s festgelegt. Null oder ein negativer Wert wählt den Standardwert; eine positive Dauer wird exakt wie angegeben verwendet. OnConfirm wird nach Ablauf der Dauer einmal pro Gedrückthalten ausgeführt. OnCancel wird einmal ausgeführt, wenn der Zeiger losgelassen wird oder das Steuerelement verlässt, die entsprechende Taste losgelassen wird, der Fokus wechselt oder das Steuerelement vor Abschluss deaktiviert, ausgeblendet oder in den Ladezustand versetzt wird.

Description überschreibt die barrierefreie Beschreibung. Die generierte Beschreibung erläutert sowohl die Dauer des Gedrückthaltens als auch das Abbruchverhalten.

### HoldToConfirm

```go
type HoldToConfirm struct {
	// contains filtered or unexported fields
}
```

HoldToConfirm ist eine beibehaltene Aktion. Element bindet sie ein; Progress und Holding stellen Anwendungen und Tests den aktuellen Zustand bereit. Das Drücken mit Zeiger und Tastatur verwendet dieselbe UI.AnimationTime-Uhr, sodass beide exakt nach der konfigurierten Dauer abgeschlossen werden.

Zeiger: Drücken und halten Sie innerhalb des Steuerelements; das Verlassen seiner Grenzen oder vorzeitiges Loslassen bricht den Vorgang ab. Tastatur: Fokussieren Sie das Steuerelement und halten Sie die Eingabe- oder Leertaste gedrückt; das Loslassen der entsprechenden Taste bricht den Vorgang ab. Fokusverlust, Deaktivierung und ausgeblendete Vorfahren führen ebenfalls zum Abbruch.

Während des Gedrückthaltens füllt sich die Schaltfläche als sichtbare Rückmeldung von links nach rechts und zeigt den abgelaufenen Prozentsatz an. Mit UI.ReducedMotion springt die Füllung in Achtelschritten, anstatt sich kontinuierlich zu bewegen; die Dauer des Gedrückthaltens und der Schwellenwert für den Abschluss bleiben jedoch unverändert. Nach jedem abgebrochenen Gedrückthalten wird kurz der Zustand „Abgebrochen“ angezeigt. Eine Aktivierung per Hilfstechnologie startet denselben Timer für das Gedrückthalten, anstatt ihn zu umgehen.

#### Methoden

```go
func (h *HoldToConfirm) Holding() bool
```

Holding gibt an, ob derzeit ein Gedrückthalten per Zeiger oder Tastatur aktiv ist.

```go
func (h *HoldToConfirm) Progress() float64
```

Progress gibt den aktuellen Anteil des Gedrückthaltens im Bereich \[0, 1] zurück. Bei Bestätigung der Aktion erreicht er eins und kehrt nach dem Loslassen oder Abbruch zu null zurück.

```go
func (h *HoldToConfirm) Root() *Widget
```

Root gibt das beibehaltene Schaltflächen-Widget zurück.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoldToConfirm` mit einem beliebigen der oben genannten Namen aus.
