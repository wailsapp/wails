package fluidui

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// columnsTable is a heading row and two rows of a name and a total, each a
// separate flex row, in Columns. The recording renderer measures 7px a character.
func columnsTable(columns *Columns, width float64, extra ...func(row string) []Element) Element {
	rows := [][2]string{{"Name", "Total"}, {"Ada Lovelace", "12.50"}, {"Grace Hopper", "1,024.00"}}
	var children []Element
	for i, cells := range rows {
		id := "row" + string(rune('0'+i))
		row := []Element{
			idText(id+"-name", cells[0]).Column(columns, 0),
			idText(id+"-total", cells[1]).Column(columns, 1),
		}
		for _, more := range extra {
			row = append(row, more(id)...)
		}
		children = append(children, idFlexRow(id, row...))
	}
	return idFlexColumn("table", children...).Width(Px(width))
}

func TestColumnsLineUpAndShareTheRowByContent(t *testing.T) {
	view, _ := wrapView(t, 400, 400, columnsTable(NewColumns(ColumnSizing{}, ColumnSizing{Number: true}), 400))
	// Names are 84px whole and totals 56px: 400 shared 84 to 56.
	for _, row := range []string{"row0", "row1", "row2"} {
		name, total := view.byID[row+"-name"], view.byID[row+"-total"]
		if !columnNear(name.Bounds.W, 240) || !columnNear(total.Bounds.X, 240) || !columnNear(total.Bounds.W, 160) {
			t.Fatalf("%s: name %+v, total %+v; want 240 and 160 in every row", row, name.Bounds, total.Bounds)
		}
	}
}

func TestColumnsThatDoNotFitKeepTheirLongestWordsAndNumbersWhole(t *testing.T) {
	view, gpu := wrapView(t, 120, 400, columnsTable(NewColumns(ColumnSizing{}, ColumnSizing{Number: true}), 120))
	// At their longest words the columns take 56 and 56; the 8 left goes to the
	// names, which wrap, and the totals stay whole.
	for _, row := range []string{"row0", "row1", "row2"} {
		name, total := view.byID[row+"-name"], view.byID[row+"-total"]
		if !columnNear(name.Bounds.W, 64) || !columnNear(total.Bounds.X, 64) || !columnNear(total.Bounds.W, 56) {
			t.Fatalf("%s: name %+v, total %+v", row, name.Bounds, total.Bounds)
		}
	}
	if got := drawn(gpu); !slices.Contains(got, "1,024.00") || !slices.Contains(got, "Lovelace") {
		t.Fatalf("painted %q: want the total whole and the name wrapped", got)
	}
}

// Columns with a Fold leave a row too narrow for them, the highest first, and the
// row's fold menu shows in their place. A folded cell is not drawn, hit or read.
func TestColumnsFoldIntoTheirRowsMenu(t *testing.T) {
	columns := NewColumns(ColumnSizing{}, ColumnSizing{Number: true}, ColumnSizing{Fold: 1}, ColumnSizing{Fold: 2})
	extra := func(row string) []Element {
		return []Element{
			idText(row+"-owner", "Lin").Column(columns, 2),
			idText(row+"-due", "Friday").Column(columns, 3),
			idButton(row+"-more", "⋯").Width(Px(28)).FoldMenu(),
		}
	}
	view, gpu := wrapView(t, 400, 400, columnsTable(columns, 400, extra))
	if view.byID["row1-due"].foldedOut() || !view.byID["row1-more"].foldedOut() || len(columns.Folded()) != 0 {
		t.Fatal("folded with room for every column")
	}
	// Floors: 56 + 56 + 21 + 42 = 175. At 170 the Fold 2 column leaves, and the menu
	// shows: 56 + 56 + 21 + 28 = 161.
	view, gpu = wrapView(t, 170, 400, columnsTable(columns, 170, extra))
	if got := columns.Folded(); len(got) != 1 || got[0] != 3 {
		t.Fatalf("folded %v, want the Fold 2 column", got)
	}
	for _, row := range []string{"row0", "row1", "row2"} {
		due, owner, more := view.byID[row+"-due"], view.byID[row+"-owner"], view.byID[row+"-more"]
		if !due.foldedOut() || owner.foldedOut() || more.foldedOut() {
			t.Fatalf("%s: due folded %v, owner %v, menu %v", row, due.foldedOut(), owner.foldedOut(), more.foldedOut())
		}
		if view.visible(due) || !view.visible(more) {
			t.Fatalf("%s: a folded cell is visible, or its menu is not", row)
		}
		if more.Bounds.X+more.Bounds.W > 170+1e-6 {
			t.Fatalf("%s: menu at %+v, past the row", row, more.Bounds)
		}
	}
	if got := drawn(gpu); slices.Contains(got, "Friday") || !slices.Contains(got, "Lin") {
		t.Fatalf("painted %q", got)
	}
	for _, node := range view.AccessibilityTree() {
		if node.WidgetID == "row1-due" || strings.Contains(node.Name, "Friday") {
			t.Fatalf("a folded cell is read: %+v", node)
		}
	}
	// Wider again, the column comes back.
	view, _ = wrapView(t, 400, 400, columnsTable(columns, 400, extra))
	if view.byID["row1-due"].foldedOut() || len(columns.Folded()) != 0 {
		t.Fatal("the column stayed folded with room for it")
	}
}

// A row's actions fold into its "⋯" menu once even their icons do not fit, before a
// column with a Fold gives way, and every row folds alike, its columns lined up with
// the heading's. The heading keeps the actions' room in one item that Folds.
func TestARowsActionsFoldIntoItsMenuBeforeItsColumns(t *testing.T) {
	columns := NewColumns(ColumnSizing{}, ColumnSizing{Number: true}, ColumnSizing{Fold: 1})
	extra := func(row string) []Element {
		owner := idText(row+"-owner", "Lin").Column(columns, 2)
		if row == "row0" {
			return []Element{idText(row+"-owner", "Owner").Column(columns, 2),
				idNewFlex(row+"-actions", FlexStyle{Width: Px(140), NoShrink: true}).CompactWidth(60).Folds(),
				idNewFlex(row+"-more", FlexStyle{Width: Px(28), NoShrink: true}).FoldMenu()}
		}
		return []Element{owner,
			idButton(row+"-edit", "Edit").Width(Px(64)).CompactWidth(30).Folds(),
			idButton(row+"-delete", "Delete").Width(Px(76)).CompactWidth(30).Folds(),
			idButton(row+"-more", "⋯").Width(Px(28)).FoldMenu()}
	}
	actions := func(row string) []string {
		if row == "row0" {
			return []string{row + "-actions"}
		}
		return []string{row + "-edit", row + "-delete"}
	}
	// Floors: 56 + 56 + 35 = 147, beside actions of 140, 60 compacted, or a 28 menu.
	for _, band := range []struct {
		width                  float64
		compact, folds, column bool
	}{{400, false, false, false}, {250, true, false, false}, {190, true, true, false}, {150, true, true, true}} {
		view, gpu := wrapView(t, band.width, 400, columnsTable(columns, band.width, extra))
		for _, row := range []string{"row0", "row1", "row2"} {
			for _, id := range actions(row) {
				w := view.byID[id]
				if w.foldedOut() != band.folds || view.visible(w) == band.folds {
					t.Fatalf("at %v: %s folded %v, visible %v; want folded %v", band.width, id, w.foldedOut(), view.visible(w), band.folds)
				}
				if !band.folds && w.columnRole.compacted != band.compact {
					t.Fatalf("at %v: %s compacted %v, want %v", band.width, id, w.columnRole.compacted, band.compact)
				}
			}
			more := view.byID[row+"-more"]
			if more.foldedOut() == band.folds || band.folds && more.Bounds.X+more.Bounds.W > band.width+1e-6 {
				t.Fatalf("at %v: %s menu folded %v at %+v", band.width, row, more.foldedOut(), more.Bounds)
			}
			if owner := view.byID[row+"-owner"]; owner.foldedOut() != band.column {
				t.Fatalf("at %v: %s owner folded %v, want %v", band.width, row, owner.foldedOut(), band.column)
			}
			for _, cell := range []string{"-name", "-total"} {
				head, got := view.byID["row0"+cell].Bounds, view.byID[row+cell].Bounds
				if math.Abs(head.X-got.X) > .01 || math.Abs(head.W-got.W) > .01 {
					t.Fatalf("at %v: %s%s at %+v, the heading's at %+v", band.width, row, cell, got, head)
				}
			}
		}
		if band.folds && slices.Contains(drawn(gpu), "Delete") {
			t.Fatalf("at %v: a folded action is painted", band.width)
		}
		for _, node := range view.AccessibilityTree() {
			if band.folds && node.WidgetID == "row1-delete" {
				t.Fatalf("at %v: a folded action is read: %+v", band.width, node)
			}
		}
	}
	// The same rows, widened, take their actions back and put the menu away.
	view, _ := wrapView(t, 190, 400, columnsTable(columns, 190, extra))
	if !view.byID["row1-edit"].foldedOut() {
		t.Fatal("at 190 the actions did not fold")
	}
	table := view.byID["table"]
	table.Flex.Width = Px(400)
	if err := view.Layout(Rect{W: 400, H: 400}); err != nil {
		t.Fatal(err)
	}
	if edit, more := view.byID["row1-edit"], view.byID["row1-more"]; edit.foldedOut() || !view.visible(edit) || !more.foldedOut() {
		t.Fatalf("widened to 400: Edit folded %v, visible %v; menu folded %v", edit.foldedOut(), view.visible(edit), more.foldedOut())
	}
}

// A crowded row keeps its next step labelled at its KeepWidth and folds its other
// actions, and compacts the step to its icon only when the columns' floors do not
// fit even then. Each row's next step differs, and every row keeps it alike.
func TestACrowdedRowKeepsItsNextStepLabelled(t *testing.T) {
	columns := NewColumns(ColumnSizing{}, ColumnSizing{Number: true})
	extra := func(row string) []Element {
		if row == "row0" {
			return []Element{
				idNewFlex(row+"-step", FlexStyle{Width: Px(90), NoShrink: true}).KeepWidth(90).CompactWidth(30),
				idNewFlex(row+"-actions", FlexStyle{Width: Px(150), NoShrink: true}).CompactWidth(60).Folds(),
				idNewFlex(row+"-more", FlexStyle{Width: Px(28), NoShrink: true}).FoldMenu()}
		}
		step := map[string]string{"row1": "Check in", "row2": "Done"}[row]
		return []Element{
			idButton(row+"-step", step).Width(Px(90)).KeepWidth(90).CompactWidth(30),
			idButton(row+"-cancel", "Cancel").Width(Px(70)).CompactWidth(30).Folds(),
			idButton(row+"-absent", "No-show").Width(Px(80)).CompactWidth(30).Folds(),
			idButton(row+"-more", "⋯").Width(Px(28)).FoldMenu()}
	}
	// Short values whole: 84 + 56 = 140; floors 56 + 56 = 112.
	for _, band := range []struct {
		width          float64
		folds, compact bool
	}{{400, false, false}, {360, true, false}, {190, true, true}} {
		view, _ := wrapView(t, band.width, 400, columnsTable(columns, band.width, extra))
		for _, row := range []string{"row0", "row1", "row2"} {
			step := view.byID[row+"-step"]
			wantWidth := 90.
			if band.compact {
				wantWidth = 30
			}
			if step.foldedOut() || step.columnRole.compacted != band.compact || math.Abs(step.Bounds.W-wantWidth) > .01 {
				t.Fatalf("at %v: %s step folded %v, compacted %v, %v wide; want %v wide", band.width, row, step.foldedOut(), step.columnRole.compacted, step.Bounds.W, wantWidth)
			}
			if more := view.byID[row+"-more"]; more.foldedOut() == band.folds {
				t.Fatalf("at %v: %s menu folded %v", band.width, row, more.foldedOut())
			}
			for _, cell := range []string{"-name", "-total"} {
				head, got := view.byID["row0"+cell].Bounds, view.byID[row+cell].Bounds
				if math.Abs(head.X-got.X) > .01 || math.Abs(head.W-got.W) > .01 {
					t.Fatalf("at %v: %s%s at %+v, the heading's at %+v", band.width, row, cell, got, head)
				}
			}
		}
		if cancel := view.byID["row1-cancel"]; cancel.foldedOut() != band.folds {
			t.Fatalf("at %v: Cancel folded %v, want %v", band.width, cancel.foldedOut(), band.folds)
		}
	}
}

func TestAColumnWrapsOnlyAfterItsCommas(t *testing.T) {
	columns := NewColumns(ColumnSizing{}, ColumnSizing{BreakAfterComma: true})
	root := idFlexColumn("table",
		idFlexRow("row0", idText("h0", "Subject").Column(columns, 0), idText("h1", "Due").Column(columns, 1)),
		idFlexRow("row1", idText("s", "Change my billing email").Column(columns, 0), idText("d", "18 Mar 2026, 07:00").Column(columns, 1)),
	).Width(Px(150))
	view, gpu := wrapView(t, 150, 400, root)
	due := view.byID["d"]
	// "18 Mar 2026," is its longest unbroken run, 84px.
	if due.Bounds.W < 84-1e-6 {
		t.Fatalf("due is %v wide, narrower than its date", due.Bounds.W)
	}
	got := drawn(gpu)
	if !slices.Contains(got, "18 Mar 2026, ") && !slices.Contains(got, "18 Mar 2026,") {
		t.Fatalf("painted %q: want the date on a line of its own", got)
	}
	for _, line := range got {
		if strings.Contains(line, "\u00a0") {
			t.Fatalf("painted %q with its joined spaces", line)
		}
	}
	if due.Text != "18 Mar 2026, 07:00" {
		t.Fatalf("the value became %q", due.Text)
	}
}

func TestCompactItemsShowTheirIconBeforeValuesWrap(t *testing.T) {
	columns := NewColumns(ColumnSizing{}, ColumnSizing{Number: true})
	extra := func(row string) []Element {
		return []Element{withLeading(idButton(row+"-edit", "Edit"), lucide.Pencil).Width(Px(80)).CompactWidth(36)}
	}
	// 230 has room for "Ada Lovelace" beside 80px buttons: nothing compacts.
	view, _ := wrapView(t, 230, 400, columnsTable(columns, 230, extra))
	if w := view.byID["row1-edit"].Bounds.W; !columnNear(w, 80) {
		t.Fatalf("edit is %v wide with room for its label", w)
	}
	// 190 leaves the names 54 beside the buttons, short of their 84: compacted, the
	// buttons leave 98, and the names are whole.
	view, gpu := wrapView(t, 190, 400, columnsTable(columns, 190, extra))
	for _, row := range []string{"row0", "row1", "row2"} {
		if w := view.byID[row+"-edit"].Bounds.W; !columnNear(w, 36) {
			t.Fatalf("%s: edit is %v wide, want its compact 36", row, w)
		}
	}
	if got := drawn(gpu); slices.Contains(got, "Edit") || !slices.Contains(got, "Ada Lovelace") {
		t.Fatalf("painted %q: want icons alone and names whole", got)
	}
}

func withLeading(e Element, icon lucide.Icon) Element {
	return e.mutate(func(w *Widget) { w.Icons.Leading = icon })
}

// A table of 200 rows of five cells, laid out at alternating widths, with its
// columns shared evenly and with Columns.
func BenchmarkColumnsLayout(b *testing.B) {
	for _, fit := range []bool{false, true} {
		name := "even"
		if fit {
			name = "columns"
		}
		b.Run(name, func(b *testing.B) {
			r, err := newTestRenderer(1280, 800, 1, NeutralLight())
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(func() { r.Close() })
			view := NewUI()
			view.MeasureWidget = r.MeasureWidget
			columns := NewColumns(ColumnSizing{Words: 2}, ColumnSizing{}, ColumnSizing{Fold: 1}, ColumnSizing{Fold: 2}, ColumnSizing{Number: true})
			var rows []Element
			for i := range 200 {
				var cells []Element
				for c, text := range []string{"Change my billing email", "Lin Okafor", "Friday", "18 Mar 2026, 07:00", "1,024.00"} {
					cell := idText("r"+strconv.Itoa(i)+"-c"+strconv.Itoa(c), text).Grow(1).Basis(Px(0))
					if fit {
						cell = cell.Column(columns, c)
					}
					cells = append(cells, cell)
				}
				cells = append(cells, idButton("r"+strconv.Itoa(i)+"-more", "⋯").Width(Px(32)).FoldMenu())
				rows = append(rows, idFlexRow("r"+strconv.Itoa(i), cells...).Gap(12))
			}
			if err := view.AddTree(idFlexColumn("table", rows...).Width(Percent(100))); err != nil {
				b.Fatal(err)
			}
			widths := []float64{1280, 700, 420}
			b.ResetTimer()
			for i := 0; b.Loop(); i++ {
				if err := view.Layout(Rect{W: widths[i%len(widths)], H: 800}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// Past the first rows a table measures, its value with the most characters still
// counts: a long number further down widens its column.
func TestALongValuePastTheSampleWidensItsColumn(t *testing.T) {
	columns := NewColumns(ColumnSizing{}, ColumnSizing{Number: true})
	rows := []Element{idFlexRow("head", idText("h0", "Name").Column(columns, 0), idText("h1", "N").Column(columns, 1))}
	for i := range columnSample + 5 {
		value := "7"
		if i == columnSample+3 {
			value = "1234567890"
		}
		id := "r" + strconv.Itoa(i)
		rows = append(rows, idFlexRow(id, idText(id+"-a", "a").Column(columns, 0), idText(id+"-b", value).Column(columns, 1)))
	}
	view, _ := wrapView(t, 500, 400, idFlexColumn("table", rows...).Width(Px(500)))
	if w := view.byID["r0-b"].Bounds.W; w < 70-1e-6 {
		t.Fatalf("the number column is %v wide, narrower than its 70px value", w)
	}
}

// A cell's margins come out of its row once.
func TestACellsMarginsComeOutOfItsRowOnce(t *testing.T) {
	columns := NewColumns(ColumnSizing{}, ColumnSizing{})
	cell := func(id, text string, i int) Element {
		return idText(id, text).Column(columns, i).Margin(0, 5)
	}
	root := idFlexColumn("table",
		idFlexRow("head", cell("h0", "aaaa", 0), cell("h1", "bbbb", 1)),
		idFlexRow("row", cell("a", "aaaa", 0), cell("b", "bbbb", 1)),
	).Width(Px(200))
	view, _ := wrapView(t, 200, 400, root)
	b := view.byID["b"].Bounds
	if !columnNear(b.X+b.W+5, 200) {
		t.Fatalf("the last cell ends at %v, want its margin to reach the row's 200", b.X+b.W+5)
	}
}

// A compact row button's tooltip names it once it shows its icon alone; at its own
// width, where it shows its label, the tooltip would only repeat it and waits. A
// tooltip that says more than the label shows either way.
func TestACompactedButtonShowsItsTooltipAndAFullOneDoesNot(t *testing.T) {
	columns := NewColumns(ColumnSizing{}, ColumnSizing{Number: true})
	extra := func(row string) []Element {
		return []Element{
			withLeading(idButton(row+"-edit", "Edit"), lucide.Pencil).Width(Px(80)).CompactWidth(36).WithTooltip("Edit"),
			withLeading(idButton(row+"-drop", "Drop"), lucide.Trash).Width(Px(80)).CompactWidth(36).WithTooltip("Drop this row"),
		}
	}
	view, _ := wrapView(t, 330, 400, columnsTable(columns, 330, extra))
	if edit := view.byID["row1-edit"]; !columnNear(edit.Bounds.W, 80) || view.tooltipAvailable(edit) {
		t.Fatalf("at %v wide, showing its label, edit offers its tooltip: %v", edit.Bounds.W, view.tooltipAvailable(edit))
	}
	if drop := view.byID["row1-drop"]; !view.tooltipAvailable(drop) {
		t.Fatal("a tooltip that says more than the label waits")
	}
	view, _ = wrapView(t, 230, 400, columnsTable(columns, 230, extra))
	if edit := view.byID["row1-edit"]; !columnNear(edit.Bounds.W, 36) || !view.tooltipAvailable(edit) {
		t.Fatalf("compacted to %v, edit offers no tooltip", edit.Bounds.W)
	}
}
