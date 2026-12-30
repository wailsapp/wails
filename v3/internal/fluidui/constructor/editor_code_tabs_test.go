package constructor

import (
	"testing"
)

func TestOpeningAnOpenFileGoesToItsTabAndThePanelIsNamedForIt(t *testing.T) {
	e, _ := treeFixture(t) // notes.go is open
	e.code.closeCode()
	e.code.moveTo = "settings.json"
	e.Tick()
	e.code.moveTo = "Makefile"
	e.Tick()
	if len(e.code.tabs) != 2 || e.code.panel.label() != "Makefile" {
		t.Fatalf("%d tabs, showing %q", len(e.code.tabs), e.code.panel.label())
	}
	if tab, _ := e.UI.Lookup(e.Workspace.TabID(codePanelID)); tab == nil || tab.Text != "Makefile" {
		t.Fatalf("the panel's tab is %+v", tab)
	}
	e.code.moveTo = "settings.json"
	e.Tick()
	if len(e.code.tabs) != 2 || e.code.active != 0 || e.code.panel.label() != "settings.json" {
		t.Fatalf("%d tabs, showing %q at %d", len(e.code.tabs), e.code.panel.label(), e.code.active)
	}
	e.code.closeCode()
	e.code.closeCode()
	if err := e.UI.Layout(e.UI.Viewport); err != nil {
		t.Fatal(err)
	}
	if e.code.panel != nil || e.widgets[codeSplash].Hidden {
		t.Fatal("with nothing open the panel does not say how to open something")
	}
}
