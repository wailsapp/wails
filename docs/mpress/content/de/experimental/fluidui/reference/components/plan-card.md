---
title: "Plankarte"
description: "Eine Plankarte zeigt vor Arbeitsbeginn den von einem Agenten vorgeschlagenen Plan in Markdown. Ein Menü in der Kopfzeile enthält Aktionen für den Plan, und über Schaltflächen am unteren Rand kann der Benutzer weiterplanen oder fortfahren."
slug: "experimental/fluidui/reference/components/plan-card"
sourcePath: "experimental/fluidui/reference/components/plan-card.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/plan-card-dark.webp?theme=dark" alt="Eine Plankarte mit einer Überschrift, drei nummerierten Schritten, einer Menüschaltfläche in der Kopfzeile sowie den Schaltflächen „Weiterplanen“ und „Plan umsetzen“ und einer darunterliegenden Statuszeile" width="828" height="362">
<img src="/assets/fluidui/reference/plan-card-light.webp?theme=light" alt="Eine Plankarte mit einer Überschrift, drei nummerierten Schritten, einer Menüschaltfläche in der Kopfzeile sowie den Schaltflächen „Weiterplanen“ und „Plan umsetzen“ und einer darunterliegenden Statuszeile" width="828" height="362">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das überall eingesetzt werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func planCardExample() fluidui.Element {
	status := fluidui.NewText("Choose what happens to the plan", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPlanCard(fluidui.PlanCardProps{
			Text:    "# Apply config defaults before decoding\n\n1. Move `applyDefaults` ahead of `json.Unmarshal` in `LoadConfig`.\n2. Add a test for an empty path.\n3. Run `go test ./pkg/config/...`.",
			Actions: []fluidui.SelectOption{{Value: "copy", Label: "Copy to clipboard"}},
			Buttons: []fluidui.PlanAction{
				{Value: "keep", Label: "Keep planning"},
				{Value: "implement", Label: "Implement plan", Primary: true},
			},
			OnAction: func(value string) { status.Widget.Text = "Chose: " + value },
		}).ID("plan"),
		status)
}
```

## API

### NewPlanCard

```go
func NewPlanCard(props PlanCardProps) Element
```

NewPlanCard ist eine Karte, die einen in Markdown verfassten Plan enthält. Ihre Kopfzeile besteht aus einem „Plan“-Badge und einem Titel: der ersten Überschrift des Plans, die anschließend im Textkörper ausgelassen wird, oder „Vorgeschlagener Plan“, wenn keine Überschrift vorhanden ist. Ein langer Plan mit mehr als 20 Zeilen oder 900 Zeichen wird zunächst eingeklappt dargestellt: Nur die ersten zehn Zeilen sind sichtbar und werden zur Karte hin ausgeblendet. Darunter befindet sich die Schaltfläche „Plan erweitern“, über die der gesamte Plan angezeigt wird, sowie anschließend „Plan einklappen“, um ihn wieder einzuklappen. Der Textkörper kann ausgewählt und kopiert werden; Links und Tabellen funktionieren wie in jeder MarkdownView. Verwende Into, um auf die zugehörige \*PlanCard zuzugreifen:

	var plan *fluidui.PlanCard
	fluidui.NewPlanCard(fluidui.PlanCardProps{
		Text:    proposal,
		Actions: []fluidui.SelectOption{{Value: "copy", Label: "Copy to clipboard"}},
		Buttons: []fluidui.PlanAction{{Value: "implement", Label: "Implement plan", Primary: true}, {Value: "revise", Label: "Keep planning"}},
		OnAction: func(value string) {
			if value == "copy" {
				_ = view.Clipboard.WriteText(plan.Text())
			}
		},
	}).Into(&plan)

### PlanCardProps

```go
type PlanCardProps struct {
	Text     string
	Actions  []SelectOption
	Buttons  []PlanAction
	Expanded bool
	OnAction func(value string)
}
```

PlanCardProps konfiguriert eine PlanCard. Text ist der Plan in Markdown, beispielsweise der Plan, den ein Agent vor Arbeitsbeginn vorschlägt. Actions füllt ein „⋯“-Menü in der Kopfzeile der Karte mit Aktionen für den Plan, etwa zum Kopieren. Buttons werden am unteren Rand angezeigt und bestimmen das weitere Vorgehen, beispielsweise „Plan umsetzen“ und „Weiterplanen“. OnAction empfängt den Value des Menüeintrags oder der Schaltfläche, die der Benutzer auswählt. Mit Expanded wird ein langer Plan anfangs ausgeklappt dargestellt.

### PlanAction

```go
type PlanAction struct {
	Value, Label string
	Primary      bool
}
```

PlanAction ist eine Schaltfläche am unteren Rand einer PlanCard, beispielsweise „Plan umsetzen“. Value ist der Wert, den OnAction empfängt, und Label ist der vom Benutzer gelesene Text; beide Angaben sind erforderlich. Primary stellt sie als Standardschaltfläche für die Aktion dar, die die meisten Benutzer wählen.

### PlanCard

```go
type PlanCard struct {
	// contains filtered or unexported fields
}
```

PlanCard stellt einen von einem Agenten vorgeschlagenen Plan als Karte in dessen Zeitleiste dar: mit einem Titel, dem Plan in Markdown und den dafür verfügbaren Benutzeraktionen.

#### Methoden

```go
func (p *PlanCard) Expanded() bool
```

Expanded gibt an, ob der gesamte Plan angezeigt wird. Ein kurzer Plan wird immer vollständig angezeigt.

```go
func (p *PlanCard) Long() bool
```

Long gibt an, ob der Plan lang genug ist, um eingeklappt zu werden.

```go
func (p *PlanCard) Root() *Widget
```

Root gibt die Karte zurück.

```go
func (p *PlanCard) SetExpanded(expanded bool)
```

SetExpanded zeigt den gesamten Plan an oder klappt einen langen Plan auf seine ersten Zeilen ein.

```go
func (p *PlanCard) SetText(text string)
```

SetText ersetzt den Plan, wenn ein gestreamter Plan wächst oder eine überarbeitete Version eintrifft. Ein Plan, der lang wird, klappt sich ein, sofern der Benutzer ihn nicht erweitert hat.

```go
func (p *PlanCard) Text() string
```

Text gibt den Plan wie übergeben zurück, einschließlich des Titels.

```go
func (p *PlanCard) Title() string
```

Title gibt den Titel des Plans zurück: seine erste Überschrift oder „Vorgeschlagener Plan“.

Um diese API in einem Terminal zu lesen, führe `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPlanCard` mit einem beliebigen der oben genannten Namen aus.
