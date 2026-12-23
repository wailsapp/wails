package fluidui

import "testing"

func TestFluentCompoundsRegister(t *testing.T) {
	var changed string
	ui := NewUI()
	err := ui.AddTree(idFlexColumn("root",
		idTabs("t").Tab("a", "Account", idText("ta", "A")).Tab("b", "Password", idText("tb", "B")).Value("b").OnChange(func(s string) { changed = s }),
		idAccordion("acc").Section("x", "X", idText("ax", "x")).Section("y", "Y").Expanded("y"),
		idField("f", idInput("name")).Label("Name").Required().Gap(2),
		idDialog("d", idText("dbody", "hi"), idFlexRow("dfoot")).Title("Hello").FooterID("dfoot").Open(),
		idPopover("p", idText("pbody", "p")).Title("P"),
		idSheet("s", idText("sbody", "s")).Edge(SheetLeft),
		idAlertDialog("ad", idText("adbody", "?").WithBounds(Rect{X: 24, Y: 80})).Title("Sure?").Small(),
	))
	if err != nil {
		t.Fatal(err)
	}
	if ui.byID["t::tab:b"] == nil || !ui.byID["t::tab:b"].Checked {
		t.Fatal("tab b should be selected")
	}
	if ui.byID["f::label"] == nil || ui.byID["f::label"].Text != "Name *" {
		t.Fatal("field label missing")
	}
	if d := ui.byID["d"]; d.Text != "Hello" || !d.Open || d.Dialog.FooterID != "dfoot" {
		t.Fatalf("dialog %+v", d.Dialog)
	}
	if ui.byID["s"].Sheet.Side != SheetLeft || !ui.byID["ad"].AlertDialog.Small {
		t.Fatal("sheet/alert options lost")
	}
	if f := ui.byID["f"].Flex; f.Direction != Column || f.Gap != 2 {
		t.Fatalf("field flex %+v", f)
	}
	_ = changed
}
