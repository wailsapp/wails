package fluidui

import "testing"

func TestFluentCompoundsRegister(t *testing.T) {
	var changed string
	ui := NewUI()
	err := ui.AddTree(FlexColumn("root",
		Tabs("t").Tab("a", "Account", Text("ta", "A")).Tab("b", "Password", Text("tb", "B")).Value("b").OnChange(func(s string) { changed = s }),
		Accordion("acc").Section("x", "X", Text("ax", "x")).Section("y", "Y").Expanded("y"),
		Field("f", Input("name")).Label("Name").Required().Gap(2),
		Dialog("d", Text("dbody", "hi"), FlexRow("dfoot")).Title("Hello").FooterID("dfoot").Open(),
		Popover("p", Text("pbody", "p")).Title("P"),
		Sheet("s", Text("sbody", "s")).Edge(SheetLeft),
		AlertDialog("ad", Text("adbody", "?").WithBounds(Rect{X: 24, Y: 80})).Title("Sure?").Small(),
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
