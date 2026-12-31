package fluidui

import (
	"slices"
	"testing"
)

type fitTicket struct {
	ID      string `ui:"-"`
	Subject string
	Owner   string
	Due     string
	Total   float64
}

func fitTable(t *testing.T, width float64, tickets []fitTicket) (*UI, *componentIconGPU) {
	view, gpu, _ := fitTableOf(t, width, tickets)
	return view, gpu
}

func fitTableOf(t *testing.T, width float64, tickets []fitTicket) (*UI, *componentIconGPU, *Property[[]fitTicket]) {
	t.Helper()
	r, gpu := componentRenderer(t, NeutralLight())
	view := NewUI()
	view.SetRendererMeasurer(r)
	view.Viewport = Rect{W: width, H: 400}
	rows := NewProperty(tickets)
	table := idTableOf("tickets", rows).Key(func(f fitTicket) string { return f.ID }).
		FitColumns(ColumnSizing{}, ColumnSizing{Fold: 1}, ColumnSizing{Fold: 2}, ColumnSizing{Number: true})
	if err := view.AddTree(idFlexColumn("page", table.Element).Size(width, 400)); err != nil {
		t.Fatal(err)
	}
	layoutTwice(t, view)
	gpu.labels = nil
	view.Draw(r)
	return view, gpu, rows
}

func TestATableFitsItsColumnsAndFoldsThem(t *testing.T) {
	tickets := []fitTicket{{"1", "Printer jams", "Lin", "Friday", 12}, {"2", "Change my billing email", "Sam", "Monday", 7.5}}
	view, _ := fitTable(t, 800, tickets)
	slot := view.mustPool("tickets::body").slotAt(1).root.ID
	for i := range 4 {
		head, cell := view.byID["tickets::heading-cell-"+string(rune('0'+i))], view.byID[slot+":cell-"+string(rune('0'+i))]
		if head == nil || cell == nil || !columnNear(head.Bounds.X, cell.Bounds.X) || !columnNear(head.Bounds.W, cell.Bounds.W) {
			t.Fatalf("column %d: heading %+v, cell %+v; want them lined up", i, head, cell)
		}
	}
	// The subject takes more of the row than the owner, whose values are short.
	if s, o := view.byID[slot+":cell-0"].Bounds.W, view.byID[slot+":cell-1"].Bounds.W; s <= o {
		t.Fatalf("subject %v and owner %v wide", s, o)
	}
	if count := view.byID["tickets::header::folded"]; count == nil || !count.foldedOut() {
		t.Fatal("the heading counts folded columns with none folded")
	}
	// At their narrowest the columns take 87 (the subject's first eight characters
	// and "…"), 67, 66 and 67, which 280 cannot hold. Due folds first, the heading
	// says so, and each row's menu offers its value.
	view, gpu := fitTable(t, 280, tickets)
	slot = view.mustPool("tickets::body").slotAt(0).root.ID
	if due := view.byID[slot+":cell-2"]; !due.foldedOut() {
		t.Fatalf("due is not folded at 280: %+v", due.Bounds)
	}
	count := view.byID["tickets::header::folded"]
	if count.foldedOut() || count.Text != "+1" || count.Tooltip != "1 more column: Due" {
		t.Fatalf("heading count %q, %q", count.Text, count.Tooltip)
	}
	more := view.byID[slot+":more"]
	if more == nil || more.foldedOut() || len(more.Options) != 1 || more.Options[0].Label != "Due: Friday" {
		t.Fatalf("row menu %+v", more)
	}
	if got := drawn(gpu); slices.Contains(got, "Friday") {
		t.Fatalf("painted a folded value: %q", got)
	}
	for _, w := range []*Widget{view.byID[slot+":cell-3"], more} {
		if w.Bounds.X+w.Bounds.W > 280+1e-6 {
			t.Fatalf("%s at %+v, past the row", w.ID, w.Bounds)
		}
	}
}

// A row the table reuses for other values offers those values when it folds.
func TestAReusedRowOffersItsOwnFoldedValues(t *testing.T) {
	view, _, rows := fitTableOf(t, 280, []fitTicket{{"1", "Printer jams", "Lin", "Friday", 12}})
	rows.Set([]fitTicket{{"2", "Change my billing email", "Sam", "Monday", 7.5}})
	layoutTwice(t, view)
	slot := view.mustPool("tickets::body").slotAt(0).root.ID
	more := view.byID[slot+":more"]
	if more == nil || more.foldedOut() || len(more.Options) != 1 || more.Options[0].Label != "Due: Monday" {
		t.Fatalf("row menu %+v", more)
	}
}
