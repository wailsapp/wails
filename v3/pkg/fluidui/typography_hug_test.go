package fluidui

import (
	"testing"
	"unicode/utf8"
)

// A form beside a list is sized by what is in it. A field's error used to answer
// with all the width on offer, so showing one took the form past the window's edge.
func TestProseAsksForNoMoreThanItNeeds(t *testing.T) {
	message := idNewFieldError("error", "Give the note a title")
	field := idNewInput("title", InputProps{})
	field.Widget.Bounds = Rect{W: 225, H: 36}
	form := idFlexColumn("form", field, message)
	row := idFlexRow("row", idFlexColumn("list", idText("empty", "Nothing here yet")), form).Width(Px(670))
	ui := NewUI()
	ui.MeasureWidget = func(w *Widget) (float64, float64) { return 7 * float64(utf8.RuneCountInString(w.Text)), 18 }
	if err := ui.AddTree(row); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 670, H: 400}); err != nil {
		t.Fatal(err)
	}
	formWidth := func() float64 {
		t.Helper()
		bounds, ok := ui.Bounds("form")
		if !ok {
			t.Fatal("no form")
		}
		return bounds.W
	}
	if got := formWidth(); got != 225 {
		t.Fatalf("the form is %v wide with its error showing, want the field's 225", got)
	}
	bounds, _ := ui.Bounds("form")
	if bounds.X+bounds.W > 670 {
		t.Fatalf("the form runs out of the row: %+v", bounds)
	}
}

func TestProseStillWrapsToWhatItIsGiven(t *testing.T) {
	long := "this is prose that is much too long for the column it has been put in"
	ui := NewUI()
	ui.MeasureWidget = func(w *Widget) (float64, float64) { return 7 * float64(utf8.RuneCountInString(w.Text)), 18 }
	if err := ui.AddTree(idFlexColumn("column", idNewTypography("prose", long, TypographyProps{})).Width(Px(200))); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 200, H: 400}); err != nil {
		t.Fatal(err)
	}
	bounds, _ := ui.Bounds("prose")
	if bounds.W != 200 || bounds.H < 40 {
		t.Fatalf("prose laid out at %+v, want it wrapped in 200", bounds)
	}
}
