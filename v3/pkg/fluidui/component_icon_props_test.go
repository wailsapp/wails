package fluidui

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func TestIconPropsReachTheWidgets(t *testing.T) {
	ui := NewUI()
	icons := func(i lucide.Icon) IconSlots { return IconSlots{Leading: i} }
	tree := NewFlex("root", FlexStyle{Direction: Column},
		NewButton("btn", "Save", ButtonProps{Icons: icons(lucide.Download)}),
		NewToggle("tgl", "Bold", ToggleProps{Icons: icons(lucide.Bold)}),
		NewToggleGroup("grp", ToggleGroupProps{Options: []Choice{{Value: "a", Text: "A", Icons: icons(lucide.TextAlignStart)}}}),
		NewTabs("tabs", TabsProps{Items: []TabItem{{Value: "t", Text: "T", Icons: icons(lucide.User)}}}),
		NewAccordion("acc", AccordionProps{Items: []AccordionItem{{Value: "i", Title: "I", Icons: icons(lucide.Palette)}}}),
	)
	if err := ui.AddTree(tree); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]lucide.Icon{
		"btn": lucide.Download, "tgl": lucide.Bold, "grp::a": lucide.TextAlignStart,
		"tabs::tab:t": lucide.User, "acc::i::trigger": lucide.Palette,
	} {
		w := ui.byID[id]
		if w == nil || w.Icons.Leading != want {
			t.Errorf("%s icons = %+v, want leading %v", id, w, want)
		}
	}
}
