package fluidui

import "testing"

func TestFlexBuilderMatchesStruct(t *testing.T) {
	got := idFlexColumn("c", idNewLabel("l", "x").Grow(1).NoShrink()).Gap(8).Align(AlignCenter).Padding(4, 12).Fluid()
	want := idNewFlex("c", FlexStyle{Direction: Column, Gap: 8, AlignItems: AlignCenter,
		Padding: Edges{4, 12, 4, 12}, Width: Percent(100)})
	if *got.Widget.Flex != *want.Widget.Flex {
		t.Fatalf("got %+v want %+v", *got.Widget.Flex, *want.Widget.Flex)
	}
	if child := got.Children[0].Widget.Flex; child.Grow != 1 || !child.NoShrink {
		t.Fatalf("child style %+v", *child)
	}
}

func TestFlexBuilderKeepsCollapsibleColumn(t *testing.T) {
	e := Element{Widget: &Widget{ID: "c", Kind: CollapsibleKind}}.Gap(4)
	if e.Widget.Flex.Direction != Column {
		t.Fatal("collapsible lost its implicit column direction")
	}
}

func TestFlexBuilderRegisters(t *testing.T) {
	ui := NewUI()
	root := idFlexRow("root", idNewLabel("a", "A"), idNewLabel("b", "B").Grow(1)).Gap(8).Fill()
	if err := ui.AddTree(root); err != nil {
		t.Fatal(err)
	}
}
