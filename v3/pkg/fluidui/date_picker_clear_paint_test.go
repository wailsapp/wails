package fluidui

import (
	"testing"
	"time"
)

// TestDatePickerClearIsPainted: the Clear button is drawn over the
// trigger's end while the field holds a date, and nothing is drawn there
// once it is empty. A date picker paints as one control, so a child it
// held wasn't drawn at all: the button worked but couldn't be seen.
func TestDatePickerClearIsPainted(t *testing.T) {
	r, err := NewRenderer(300, 80, 1, NeutralLight())
	if err != nil {
		t.Skipf("no native renderer: %v", err)
	}
	defer r.Close()
	ui := NewUI()
	ui.MeasureWidget = r.MeasureWidget
	day := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	picker := &Widget{ID: "paid", Kind: DatePickerKind, Bounds: Rect{20, 20, 240, 36},
		DatePicker: &DatePickerOptions{Clearable: true, Calendar: CalendarOptions{Month: day, Today: day, Selected: []time.Time{day}}}}
	if err := ui.Add(picker); err != nil {
		t.Fatal(err)
	}
	draw := func() map[[2]int]bool {
		t.Helper()
		if err := ui.Layout(Rect{W: 300, H: 80}); err != nil {
			t.Fatal(err)
		}
		r.Clear()
		ui.Draw(r)
		img := r.Image()
		b, _ := ui.Bounds(datePickerClearID(picker))
		dark := map[[2]int]bool{}
		for y := int(b.Y) + 4; y < int(b.Y+b.H)-4; y++ {
			for x := int(b.X) + 4; x < int(b.X+b.W)-4; x++ {
				if c := img.RGBAAt(x, y); c.R < 128 && c.G < 128 && c.B < 128 {
					dark[[2]int{x, y}] = true
				}
			}
		}
		return dark
	}
	if len(draw()) == 0 {
		t.Fatal("the Clear button's × isn't drawn while the field holds a date")
	}
	if err := ui.SetDatePickerSelection(picker.ID); err != nil {
		t.Fatal(err)
	}
	if got := draw(); len(got) != 0 {
		t.Fatalf("%d dark pixels where the Clear button was, on an empty field", len(got))
	}
}
