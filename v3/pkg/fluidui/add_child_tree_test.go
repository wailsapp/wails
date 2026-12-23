package fluidui

import "testing"

func TestAddChildTreeMountsUnderExistingParent(t *testing.T) {
	ui := NewUI()
	if err := ui.AddTree(idFlexColumn("root").Fluid().Height(Percent(100))); err != nil {
		t.Fatal(err)
	}
	row := idFlexRow("row", idText("row-copy", "row")).Height(Px(30))
	if err := ui.AddChildTree("root", row); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 200, H: 100}); err != nil {
		t.Fatal(err)
	}
	w, ok := ui.Lookup("row")
	if !ok || w.Parent != "root" {
		t.Fatalf("row parent = %+v ok=%v", w, ok)
	}
	if _, ok := ui.Lookup("row-copy"); !ok {
		t.Fatal("row child was not registered")
	}
	if err := ui.AddChildTree("missing", row); err == nil {
		t.Fatal("missing parent accepted a child tree")
	}
	if err := ui.Remove("row"); err != nil {
		t.Fatal(err)
	}
	if _, ok := ui.Lookup("row-copy"); ok {
		t.Fatal("removing the child tree left a descendant")
	}
}
