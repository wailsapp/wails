package fluidui

import (
	"fmt"
	"math"
	"testing"
)

func cardStackCards() []CardStackCard {
	return []CardStackCard{
		{Title: "Alpha", Description: "First card"},
		{Title: "Beta", Description: "Second card"},
		{Title: "Gamma", Description: "Third card"},
		{Title: "Delta", Description: "Fourth card"},
	}
}

func TestCardStackNavigationStateAndAccessibility(t *testing.T) {
	var changes []CardStackState
	var stack *CardStack
	stackElement := idNewCardStack("stack", CardStackProps{Label: "Design review", Depth: 1, OnChange: func(state CardStackState) {
		changes = append(changes, state)
	}}, cardStackCards()...).Into(&stack)
	view := testUI(t, stackElement)

	if stack.Active() != 0 || stack.State() != (CardStackState{Index: 0, Count: 4, ActiveID: "stack::card:0", Title: "Alpha", CanNext: true}) {
		t.Fatalf("initial state: %+v", stack.State())
	}
	if !view.FocusWidget("stack") || view.Focused() != "stack" {
		t.Fatal("stack root did not take keyboard focus")
	}
	view.KeyDown(KeyRight, false)
	if stack.Active() != 1 || len(changes) != 1 || changes[0].Index != 1 || changes[0].Title != "Beta" {
		t.Fatalf("keyboard next: active=%d changes=%+v", stack.Active(), changes)
	}
	view.KeyDown(KeyLeft, false)
	view.KeyDown(KeyEnd, false)
	if stack.Active() != 3 {
		t.Fatalf("End did not select the last card: %d", stack.Active())
	}
	state := stack.State()
	if state.CanNext || !state.CanPrevious {
		t.Fatalf("end bounds: %+v", state)
	}
	if next, _ := view.Lookup("stack::next"); !next.Disabled {
		t.Fatal("next control stayed enabled at the end")
	}
	if stack.Next() {
		t.Fatal("Next moved past the end without Loop")
	}

	click(t, view, "stack::previous")
	if stack.Active() != 2 {
		t.Fatalf("pointer previous: %d", stack.Active())
	}
	click(t, view, "stack::next")
	if stack.Active() != 3 {
		t.Fatalf("pointer next: %d", stack.Active())
	}

	var rootNode AccessibilityNode
	var cardNames []string
	var previousNode, nextNode AccessibilityNode
	for _, node := range view.AccessibilityTree() {
		switch node.WidgetID {
		case "stack":
			rootNode = node
		case "stack::card:2", "stack::card:3":
			if node.Role != AccessibilityGroup {
				t.Fatalf("card semantics: %+v", node)
			}
			cardNames = append(cardNames, node.Name)
		case "stack::previous":
			previousNode = node
		case "stack::next":
			nextNode = node
		}
	}
	if rootNode.Role != AccessibilityGroup || rootNode.Name != "Design review, card 4 of 4: Delta" || rootNode.Description == "" {
		t.Fatalf("stack semantics: %+v", rootNode)
	}
	if len(cardNames) != 2 || cardNames[0] != "Gamma" || cardNames[1] != "Delta" {
		t.Fatalf("visible card labels: %v", cardNames)
	}
	for _, node := range view.AccessibilityTree() {
		if node.Role == AccessibilityText && (node.Name == "Gamma" || node.Name == "Delta" || node.Name == "Third card") {
			t.Fatalf("card text was repeated in the accessibility tree: %+v", node)
		}
	}
	if previousNode.Actions&AccessibilityActivate == 0 || nextNode.Actions&AccessibilityActivate != 0 || !nextNode.Disabled {
		t.Fatalf("control semantics: previous=%+v next=%+v", previousNode, nextNode)
	}
	if !view.PerformAccessibilityAction(previousNode.ID, AccessibilityActivate) || stack.Active() != 2 {
		t.Fatal("accessibility activation did not move to the previous card")
	}
}

func TestCardStackDepthLayoutAndPointerDrag(t *testing.T) {
	var stack *CardStack
	stackElement := idNewCardStack("depth", CardStackProps{Depth: 1}, cardStackCards()...).Into(&stack)
	stack.SetActive(2)
	view := testUI(t, stackElement)

	for i, wantVisible := range []bool{false, true, true, true} {
		card, _ := view.Lookup(fmt.Sprintf("depth::card:%d", i))
		if card.Hidden != !wantVisible {
			t.Fatalf("card %d Hidden=%t, want %t", i, card.Hidden, !wantVisible)
		}
	}
	active, _ := view.Lookup("depth::card:2")
	before, _ := view.Lookup("depth::card:1")
	after, _ := view.Lookup("depth::card:3")
	if active.Flex.Order <= before.Flex.Order || before.Flex.Order != after.Flex.Order {
		t.Fatalf("paint order active=%d previous=%d next=%d", active.Flex.Order, before.Flex.Order, after.Flex.Order)
	}
	if before.Transform.Y != 6 || after.Transform.Y != -6 || active.Transform.Y != 0 {
		t.Fatalf("stack offsets: previous=%v active=%v next=%v", before.Transform.Y, active.Transform.Y, after.Transform.Y)
	}
	if math.Abs(active.Transform.ScaleX-1) > 1e-9 || math.Abs(before.Transform.ScaleX-.955) > 1e-9 {
		t.Fatalf("stack scales: active=%v previous=%v", active.Transform.ScaleX, before.Transform.ScaleX)
	}

	box, _ := view.Bounds("depth::card:2")
	view.PointerDown(box.X+box.W/2, box.Y+box.H/2)
	view.PointerMove(box.X+box.W/2-64, box.Y+box.H/2)
	view.PointerUp(box.X+box.W/2-64, box.Y+box.H/2)
	if stack.Active() != 3 {
		t.Fatalf("left drag did not advance: %d", stack.Active())
	}

	var loop *CardStack
	loopElement := idNewCardStack("loop", CardStackProps{Depth: 1, Loop: true, Active: 3}, cardStackCards()...).Into(&loop)
	loopView := testUI(t, loopElement)
	next, _ := loopView.Lookup("loop::card:0")
	previous, _ := loopView.Lookup("loop::card:2")
	if next.Hidden || previous.Hidden || next.Transform.Y != -6 || previous.Transform.Y != 6 {
		t.Fatalf("loop slots: next=%+v previous=%+v", next.Transform, previous.Transform)
	}

	var flat *CardStack
	flatElement := idNewCardStack("flat", CardStackProps{Depth: -1}, cardStackCards()...).Into(&flat)
	flat.SetActive(1)
	flatView := testUI(t, flatElement)
	for i := 0; i < 4; i++ {
		card, _ := flatView.Lookup(fmt.Sprintf("flat::card:%d", i))
		if card.Hidden != (i != 1) {
			t.Fatalf("negative depth card %d Hidden=%t", i, card.Hidden)
		}
	}

	var defaulted *CardStack
	defaultedElement := idNewCardStack("default-depth", CardStackProps{}, cardStackCards()...).Into(&defaulted)
	defaultView := testUI(t, defaultedElement)
	for i := 0; i < 4; i++ {
		card, _ := defaultView.Lookup(fmt.Sprintf("default-depth::card:%d", i))
		if card.Hidden {
			t.Fatalf("default depth hid card %d", i)
		}
	}
}

func TestCardStackReducedMotionTransitions(t *testing.T) {
	var stack *CardStack
	stackElement := idNewCardStack("motion", CardStackProps{Depth: 2}, cardStackCards()...).Into(&stack)
	view := testUI(t, stackElement)
	view.Motion = DefaultMotion()
	view.AnimationTime = 0
	view.StepEffects()

	card, _ := view.Lookup("motion::card:0")
	before, _ := view.Bounds(card.ID)
	stack.SetActive(1)
	view.StepEffects()
	view.AnimationTime = .06
	if !view.StepEffects() {
		t.Fatal("transform transition did not produce a frame")
	}
	during, _ := view.Bounds(card.ID)
	if during.W >= before.W || during.W <= card.Bounds.W*.955 {
		t.Fatalf("transform did not animate between stack slots: before=%+v during=%+v targetWidth=%v", before, during, card.Bounds.W*.955)
	}

	view.ReducedMotion = true
	view.AnimationTime = .1
	stack.SetActive(2)
	view.StepEffects()
	if view.StepEffects() {
		t.Fatal("reduced motion left an unsettled transition")
	}
	got, _ := view.Bounds(card.ID)
	root, _ := view.Bounds("motion")
	_, wantY := card.Transform.Point(card.Bounds, card.Bounds.X, card.Bounds.Y)
	wantW := card.Bounds.W * card.Transform.ScaleX
	if math.Abs(got.W-wantW) > .001 || math.Abs(got.Y-(root.Y+wantY)) > .001 {
		t.Fatalf("reduced motion did not snap: got=%+v want width=%v y=%v", got, wantW, root.Y+wantY)
	}

	var local *CardStack
	idNewCardStack("local-motion", CardStackProps{ReducedMotion: true, Depth: 1}, cardStackCards()...).Into(&local)
	if local.cards[0].TransformTransition.Duration != 0 {
		t.Fatal("local ReducedMotion retained a transition")
	}
}

func TestCardStackOnlyActiveContentIsInteractive(t *testing.T) {
	var stack *CardStack
	stackElement := idNewCardStack("interactive", CardStackProps{Depth: 2},
		CardStackCard{Title: "One", Content: []Element{idButton("one-action", "One")}},
		CardStackCard{Title: "Two", Content: []Element{idButton("two-action", "Two")}}).Into(&stack)
	view := testUI(t, stackElement)
	one, _ := view.Lookup("one-action")
	two, _ := view.Lookup("two-action")
	if one.Inert || !two.Inert {
		t.Fatalf("initial inert state: one=%t two=%t", one.Inert, two.Inert)
	}
	if !view.FocusWidget("one-action") {
		t.Fatal("active card content did not accept focus")
	}
	if _, ok := view.Lookup("two-action"); !ok {
		t.Fatal("inactive content was removed from layout")
	}
	stack.SetActive(1)
	if !one.Inert || two.Inert {
		t.Fatalf("updated inert state: one=%t two=%t", one.Inert, two.Inert)
	}
	var oneAction bool
	for _, node := range view.AccessibilityTree() {
		if node.WidgetID == "one-action" {
			oneAction = true
		}
	}
	if oneAction {
		t.Fatal("inactive card content stayed in the accessibility tree")
	}
}
