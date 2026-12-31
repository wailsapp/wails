package fluidui

import "testing"

func TestAccordionStaysAColumnAfterWithFlex(t *testing.T) {
	for name, build := range map[string]func() Element{
		"WithFlex replaces the style": func() Element {
			return accordionFixture().WithFlex(FlexStyle{Width: Px(420)})
		},
		"WithWidth keeps the direction": func() Element { return accordionFixture().WithWidth(Px(420)) },
	} {
		t.Run(name, func(t *testing.T) {
			ui := NewUI()
			if err := ui.AddTree(build()); err != nil {
				t.Fatal(err)
			}
			if err := ui.Layout(Rect{W: 900, H: 700}); err != nil {
				t.Fatal(err)
			}
			first, _ := ui.Bounds("acc::one::trigger")
			second, _ := ui.Bounds("acc::two::trigger")
			if second.Y < first.Y+first.H-.5 {
				t.Fatalf("items overlap or sit side by side: first %+v, second %+v", first, second)
			}
			if second.X != first.X {
				t.Fatalf("items are not in one column: %+v vs %+v", first, second)
			}
		})
	}
}

func accordionFixture() Element {
	return idNewAccordion("acc", AccordionProps{Collapsible: true, Values: []string{"one"}, Items: []AccordionItem{
		{Value: "one", Title: "One", Children: []Element{idNewText("acc-one", "first body", TextProps{})}},
		{Value: "two", Title: "Two", Children: []Element{idNewText("acc-two", "second body", TextProps{})}},
	}})
}

func TestWithWidthAndHeightKeepTheRestOfTheStyle(t *testing.T) {
	e := idNewFlex("f", FlexStyle{Direction: Column, Gap: 7}).WithWidth(Px(100)).WithHeight(Px(50))
	if s := e.Widget.Flex; s.Direction != Column || s.Gap != 7 || s.Width != Px(100) || s.Height != Px(50) {
		t.Fatalf("style = %+v", *s)
	}
}

// A composite accordion has real child content right below its trigger; the
// legacy 64 px reservation for a painted Content string must not apply to it.
func TestCompositeAccordionReservesNoLegacyContentSpace(t *testing.T) {
	ui := NewUI()
	if err := ui.AddTree(accordionFixture()); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 900, H: 700}); err != nil {
		t.Fatal(err)
	}
	trigger, _ := ui.Bounds("acc::one::trigger")
	content, _ := ui.Bounds("acc::one::content")
	if gap := content.Y - (trigger.Y + trigger.H); gap > .5 || gap < -.5 {
		t.Fatalf("content starts %.1f px below its trigger, want 0", gap)
	}
	second, _ := ui.Bounds("acc::two::trigger")
	if second.Y > content.Y+content.H+2 {
		t.Fatalf("second item at %.1f leaves a gap under the open content ending at %.1f", second.Y, content.Y+content.H)
	}
}
