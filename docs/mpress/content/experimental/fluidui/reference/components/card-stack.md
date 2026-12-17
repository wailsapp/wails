---
title: "Card stack"
description: "A card stack shows one card in front with the next ones peeking out behind it, and moves through them with its buttons, the keyboard or a swipe. It suits a short sequence, such as the steps of a setup."
slug: "experimental/fluidui/reference/components/card-stack"
sourcePath: "experimental/fluidui/reference/components/card-stack.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/card-stack-dark.webp?theme=dark" alt="A card titled Create an account, Step 1 of 3, with the edges of two more cards showing behind it, and a 1 / 3 counter with previous and next arrows at its bottom right" width="833" height="345">
<img src="/assets/fluidui/reference/card-stack-light.webp?theme=light" alt="A card titled Create an account, Step 1 of 3, with the edges of two more cards showing behind it, and a 1 / 3 counter with previous and next arrows at its bottom right" width="833" height="345">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func cardStackExample() fluidui.Element {
	return fluidui.NewCardStack("steps", fluidui.CardStackProps{Label: "Setup steps", Height: 200},
		fluidui.CardStackCard{Title: "Create an account", Description: "Step 1 of 3",
			Content: []fluidui.Element{fluidui.NewText("step-1", "Choose a name and a password.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Verify your email", Description: "Step 2 of 3",
			Content: []fluidui.Element{fluidui.NewText("step-2", "Follow the link we sent you.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Invite your team", Description: "Step 3 of 3",
			Content: []fluidui.Element{fluidui.NewText("step-3", "Add colleagues by email address.", fluidui.TextProps{})}})
}
```

## API

### NewCardStack

```go
func NewCardStack(id string, props CardStackProps, cards ...CardStackCard) Element
```

NewCardStack composes retained flex cards with a focusable stack root. The root exposes the active position and label as a group. Each visible card is a labelled group; its title and description text are omitted from the accessibility tree so labels are not repeated.

Keyboard: Left/Up and Right/Down move between cards, Home/End jump to an end. Pointer: dragging the active card horizontally switches cards, and pressing a card behind the active one brings it forward. The generated previous and next controls provide ordinary button activation, including accessibility actions. Generated IDs are "\<id>::card:\<index>", "\<id>::previous", "\<id>::next", "\<id>::position", "\<id>::controls" and "\<id>::focus-ring". Use Into to reach its \*CardStack.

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

CardStackProps configures a stack of ordered cards. The active card is the only interactive card; its neighbours remain visible behind it for context.

Depth is the number of cards visible behind the active card. Zero uses the default of 3; a negative value shows only the active card. Cards are clamped to the available count. Height defaults to 240 logical pixels.

Navigation wraps with Loop. Without it, Next and Previous stop at the ends. Motion defaults to a 220ms ease-out transform; ReducedMotion snaps instead. Controls can be hidden while keyboard and swipe navigation remain available.

### CardStackCard

```go
type CardStackCard struct {
	ID, Title, Description string
	Content                []Element
}
```

CardStackCard is one retained card. ID is optional; an empty ID becomes "\<stack-id>::card:\<index>". Title and Description are painted above Content and also form the card's accessible label and description.

### CardStackState

```go
type CardStackState struct {
	Index, Count         int
	ActiveID, Title      string
	CanPrevious, CanNext bool
}
```

CardStackState describes the active position and navigation availability.

### CardStack

```go
type CardStack struct {
	// contains filtered or unexported fields
}
```

#### Methods

```go
func (s *CardStack) Active() int
```

Active returns the zero-based active card index.

```go
func (s *CardStack) Next() bool
```

Next selects the following card. It reports whether the position changed.

```go
func (s *CardStack) Previous() bool
```

Previous selects the preceding card. It reports whether the position changed.

```go
func (s *CardStack) SetActive(index int) bool
```

SetActive selects a card and reports whether the active position changed. Without Loop, the index is clamped to the available range.

```go
func (s *CardStack) State() CardStackState
```

State returns the current position and navigation availability.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCardStack`, with any name above.
