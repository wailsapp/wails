---
title: "Plan card"
description: "A plan card shows the plan an agent proposes, in Markdown, before it starts. A menu in the header holds things to do with the plan, and buttons at the foot let the user keep planning or go ahead."
slug: "experimental/fluidui/reference/components/plan-card"
sourcePath: "experimental/fluidui/reference/components/plan-card.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/plan-card-dark.webp?theme=dark" alt="A plan card with a heading, three numbered steps, a menu button in the header, and Keep planning and Implement plan buttons, with a status line below" width="828" height="362">
<img src="/assets/fluidui/reference/plan-card-light.webp?theme=light" alt="A plan card with a heading, three numbered steps, a menu button in the header, and Keep planning and Implement plan buttons, with a status line below" width="828" height="362">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func planCardExample() fluidui.Element {
	status := fluidui.NewText("plan-status", "Choose what happens to the plan", fluidui.TextProps{})
	return fluidui.NewFlex("plan-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPlanCard("plan", fluidui.PlanCardProps{
			Text:    "# Apply config defaults before decoding\n\n1. Move `applyDefaults` ahead of `json.Unmarshal` in `LoadConfig`.\n2. Add a test for an empty path.\n3. Run `go test ./pkg/config/...`.",
			Actions: []fluidui.SelectOption{{Value: "copy", Label: "Copy to clipboard"}},
			Buttons: []fluidui.PlanAction{
				{Value: "keep", Label: "Keep planning"},
				{Value: "implement", Label: "Implement plan", Primary: true},
			},
			OnAction: func(value string) { status.Widget.Text = "Chose: " + value },
		}),
		status)
}
```

## API

### NewPlanCard

```go
func NewPlanCard(id string, props PlanCardProps) Element
```

NewPlanCard is a card holding a plan written in Markdown. Its header is a "Plan" badge and a title: the plan's first heading, which is then left out of the body, or "Proposed plan" when it has none. A long plan, over 20 lines or 900 characters, starts collapsed to its first ten lines, fading into the card, with an "Expand plan" button beneath to show it all and "Collapse plan" to fold it again. The body can be selected and copied, and its links and tables work as in any MarkdownView. Use Into to reach its \*PlanCard:

	var plan *fluidui.PlanCard
	fluidui.NewPlanCard("plan-1", fluidui.PlanCardProps{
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

PlanCardProps configures a PlanCard. Text is the plan in Markdown, such as the plan an agent proposes before it starts work. Actions fill a "⋯" menu in the card's header, for things to do with the plan, such as copying it. Buttons sit at its foot, for what to do next, such as "Implement plan" and "Keep planning". OnAction receives the Value of the menu item or button the user chooses. Expanded starts a long plan open.

### PlanAction

```go
type PlanAction struct {
	Value, Label string
	Primary      bool
}
```

PlanAction is a button at the foot of a PlanCard, such as "Implement plan". Value is what OnAction receives and Label is what the user reads; both are required. Primary draws it as the default button, for the action most people take.

### PlanCard

```go
type PlanCard struct {
	// contains filtered or unexported fields
}
```

PlanCard is a plan an agent proposes, as a card in its timeline: a title, the plan in Markdown, and what the user can do with it.

#### Methods

```go
func (p *PlanCard) Expanded() bool
```

Expanded reports whether the whole plan shows. A short plan always does.

```go
func (p *PlanCard) Long() bool
```

Long reports whether the plan is long enough to collapse.

```go
func (p *PlanCard) Root() *Widget
```

Root returns the card.

```go
func (p *PlanCard) SetExpanded(expanded bool)
```

SetExpanded shows the whole plan, or collapses a long plan to its first lines.

```go
func (p *PlanCard) SetText(text string)
```

SetText replaces the plan, as a streamed plan grows or a revised one arrives. A plan that grows long collapses unless the user has expanded it.

```go
func (p *PlanCard) Text() string
```

Text returns the plan as given, title and all.

```go
func (p *PlanCard) Title() string
```

Title returns the plan's title, its first heading or "Proposed plan".

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPlanCard`, with any name above.
