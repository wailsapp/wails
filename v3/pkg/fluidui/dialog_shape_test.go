package fluidui

import (
	"strings"
	"testing"
)

func actions() Element {
	return idFlexRow("actions",
		idButton("no", "Keep").Variant(Outline).CloseTarget("confirm"),
		idButton("yes", "Delete").CloseTarget("confirm"),
	).Gap(8)
}

// layOutOpen lays a modal out, and returns where its title ends.
func layOutOpen(t *testing.T, tree Element, id string) *UI {
	t.Helper()
	view := NewUI()
	view.Viewport = Rect{W: 800, H: 600}
	if err := view.AddTree(idFlexColumn("root", tree)); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(view.Viewport); err != nil {
		t.Fatal(err)
	}
	return view
}

// The buttons of the tester's dialog went on top of the title. The form anyone writes
// first has to work, with no FooterID.
func TestARowInAnAlertDialogIsItsFooter(t *testing.T) {
	for name, tree := range map[string]Element{
		"row":      idAlertDialog("confirm", actions()).Title("Delete?").Description("For good.").Open(),
		"buttons":  idAlertDialog("confirm", idButton("no", "Keep"), idButton("yes", "Delete")).Title("Delete?").Description("For good.").Open(),
		"props":    idNewAlertDialog("confirm", AlertDialogProps{Title: "Delete?", Description: "For good.", Open: true}, actions()),
		"footerid": idAlertDialog("confirm", actions()).Title("Delete?").Description("For good.").FooterID("actions").Open(),
	} {
		t.Run(name, func(t *testing.T) {
			view := layOutOpen(t, tree, "confirm")
			dialog := widget(t, view, "confirm")
			footer := view.modalFooter(dialog)
			if footer == nil {
				t.Fatal("no footer")
			}
			_, _, header := view.modalHeader(dialog, dialog.Bounds.W)
			if top := footer.Bounds.Y; top < 24+header {
				t.Fatalf("the footer at %v starts inside the header, which ends at %v", top, 24+header)
			}
		})
	}
}

func TestARowOfButtonsEndsADialog(t *testing.T) {
	view := layOutOpen(t, idDialog("confirm", idInput("name"), actions()).Title("Rename").Open(), "confirm")
	dialog := widget(t, view, "confirm")
	if footer := view.modalFooter(dialog); footer == nil || footer.ID != "actions" {
		t.Fatalf("footer %+v", footer)
	}
	view = layOutOpen(t, idDialog("confirm", actions()).Title("Rename").Open(), "confirm")
	if footer := view.modalFooter(widget(t, view, "confirm")); footer == nil {
		t.Fatal("a sole row of buttons should be the footer")
	}
}

func TestARowOfFieldsStaysInADialogsBody(t *testing.T) {
	view := layOutOpen(t, idDialog("confirm", idFlexRow("fields", idInput("first"), idInput("last"))).Title("Name").Open(), "confirm")
	if footer := view.modalFooter(widget(t, view, "confirm")); footer != nil {
		t.Fatalf("fields are not a footer: %+v", footer)
	}
}

func TestAWrongDialogShapeStopsAddTree(t *testing.T) {
	for _, test := range []struct {
		name string
		tree Element
		says string
	}{
		{"unknown footer", idDialog("d", idText("body", "b")).FooterID("nope").Open(), `FooterID "nope"`},
		{"footer is no row", idDialog("d", idText("body", "b")).FooterID("body").Open(), "must be a fluidui.FlexRow, not a text"},
		{"sheet", idSheet("d", idText("body", "b")).FooterID("nope"), `sheet "d": FooterID "nope"`},
		{"alert footer", idAlertDialog("d", actions()).FooterID("nope"), `alert dialog "d": FooterID "nope"`},
		{"cancel", idAlertDialog("d", actions()).CancelID("nope"), `CancelID "nope"`},
		{"over the title", idAlertDialog("d", idText("body", "b")).Title("Sure?"), "would draw over the title"},
		{"beside a footer", idAlertDialog("d", idText("body", "b"), actions()).Title("Sure?"), "would draw over the title"},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := NewUI().AddTree(idFlexColumn("root", test.tree))
			if err == nil || !strings.Contains(err.Error(), test.says) {
				t.Fatalf("got %v, want %q", err, test.says)
			}
		})
	}
}

func TestAChildPlacedBelowTheHeaderIsItsOwnBusiness(t *testing.T) {
	tree := idAlertDialog("d", idText("body", "b").WithBounds(Rect{X: 24, Y: 100})).Title("Sure?")
	if err := NewUI().AddTree(idFlexColumn("root", tree)); err != nil {
		t.Fatal(err)
	}
}
