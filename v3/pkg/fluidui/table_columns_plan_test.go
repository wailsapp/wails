package fluidui

import (
	"math"
	"testing"
)

func columnNear(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func columnSum(values []float64) float64 {
	total := 0.
	for _, v := range values {
		total += v
	}
	return total
}

func wantWidths(t *testing.T, plan columnPlan, want ...float64) {
	t.Helper()
	if len(plan.widths) != len(want) {
		t.Fatalf("widths %v, want %v", plan.widths, want)
	}
	for i := range want {
		if !columnNear(plan.widths[i], want[i]) {
			t.Fatalf("widths %v, want %v", plan.widths, want)
		}
	}
}

// Columns whose content fits share the row in proportion to it, as an HTML
// table's automatic layout does.
func TestColumnsThatFitShareTheRowByTheirContent(t *testing.T) {
	plan := planColumns([]columnSpec{{natural: 100, min: 40, floor: 40}, {natural: 300, min: 60, floor: 60}}, planRoom{room: 800})
	wantWidths(t, plan, 200, 600)
	// Min and Max bound a column's share, not its longest word.
	plan = planColumns([]columnSpec{{natural: 10, min: 10, floor: 10, lo: 100}, {natural: 1000, min: 60, floor: 60, hi: 300}}, planRoom{room: 1200})
	wantWidths(t, plan, 300, 900)
}

// Columns that do not fit start at their longest words: a column of one word a
// value keeps its width, and the columns that wrap share the rest by what each
// lacks.
func TestColumnsThatDoNotFitStartAtTheirLongestWords(t *testing.T) {
	cols := []columnSpec{
		{natural: 70, min: 70, floor: 70},  // a date
		{natural: 400, min: 80, floor: 80}, // notes
		{natural: 200, min: 60, floor: 60}, // a subject
	}
	plan := planColumns(cols, planRoom{room: 300})
	left := 300. - 210
	wantWidths(t, plan, 70, 80+left*320/460, 60+left*140/460)
	if !columnNear(columnSum(plan.widths), 300) {
		t.Fatalf("widths %v fill %v, want 300", plan.widths, columnSum(plan.widths))
	}
}

// A short heading is whole on one line when every one can be, and otherwise none
// are raised for it.
func TestShortHeadingsAreWholeTogetherOrNotAtAll(t *testing.T) {
	cols := []columnSpec{
		{natural: 300, min: 40, floor: 40, heading: 70}, // "Days late"
		{natural: 300, min: 40, floor: 40, heading: 90},
	}
	plan := planColumns(cols, planRoom{room: 160})
	if plan.widths[0] < 70 || plan.widths[1] < 90 {
		t.Fatalf("headings not whole at 160: %v", plan.widths)
	}
	plan = planColumns(cols, planRoom{room: 150})
	if !columnNear(plan.widths[0], plan.widths[1]) {
		t.Fatalf("one heading raised alone at 150: %v", plan.widths)
	}
}

// Short values are kept whole one column at a time, the smallest raise first.
func TestShortValuesAreKeptWholeSmallestFirst(t *testing.T) {
	cols := []columnSpec{
		{natural: 500, min: 50, floor: 50},
		{natural: 100, min: 60, floor: 60, short: 100}, // "Ada Lovelace"
		{natural: 90, min: 70, floor: 70, short: 90},   // "Treatment room"
	}
	// 180 at their longest words, 50 left: room for the 20 raise, not the 40.
	plan := planColumns(cols, planRoom{room: 230})
	if !columnNear(plan.widths[2], 90) || plan.widths[1] >= 100 {
		t.Fatalf("widths %v: want the third whole and the second not", plan.widths)
	}
}

// A row's compact items give up their labels before its short values wrap, and
// not when that would not save them.
func TestCompactItemsGiveWayBeforeShortValuesWrap(t *testing.T) {
	cols := []columnSpec{{natural: 200, min: 60, floor: 60, short: 140}}
	plan := planColumns(cols, planRoom{room: 120, saving: 40})
	if !plan.compact || !columnNear(plan.widths[0], 160) {
		t.Fatalf("plan %+v: want compact items and the short value whole", plan)
	}
	plan = planColumns(cols, planRoom{room: 80, saving: 40})
	if plan.compact {
		t.Fatalf("compacted although that leaves the short value wrapped: %+v", plan)
	}
	// Columns that need the room for their longest words compact them too.
	plan = planColumns([]columnSpec{{natural: 200, min: 100, floor: 100}}, planRoom{room: 80, saving: 40})
	if !plan.compact || !columnNear(plan.widths[0], 120) {
		t.Fatalf("plan %+v: want compact items and the column at its longest word", plan)
	}
}

// Columns too wide for their longest words yield down to their floors, in
// proportion to how far each can go; numbers keep theirs.
func TestColumnsYieldDownToTheirFloors(t *testing.T) {
	cols := []columnSpec{
		{natural: 300, min: 120, floor: 60}, // yields to 60
		{natural: 80, min: 80, floor: 80},   // a number
		{natural: 200, min: 100, floor: 70}, // yields to 70
	}
	plan := planColumns(cols, planRoom{room: 255})
	// 300 at their longest words, 45 short; the first can give 60 and the third 30.
	wantWidths(t, plan, 120-30, 80, 100-15)
	plan = planColumns(cols, planRoom{room: 100})
	if !columnNear(columnSum(plan.widths), 100) {
		t.Fatalf("widths %v are wider than the row's 100", plan.widths)
	}
}

// A long value that truncates holds its column open to its whole line while there
// is room, and gives way down to its first characters and "…".
func TestATruncatedValueGivesWayToItsEllipsisFloor(t *testing.T) {
	if got := ellipsisFloor("katherine.johnson@example.com"); got != "katherin…" {
		t.Fatalf("floor %q", got)
	}
	if got := ellipsisFloor("ada@x.io"); got != "ada@x.io" {
		t.Fatalf("short value floored to %q", got)
	}
	cols := []columnSpec{
		{natural: 203, min: 203, floor: 63}, // an email, 29 characters, floor 9
		{natural: 100, min: 60, floor: 60},
	}
	plan := planColumns(cols, planRoom{room: 263})
	if !columnNear(plan.widths[0], 203) {
		t.Fatalf("widths %v: the email is cut with room for it", plan.widths)
	}
	plan = planColumns(cols, planRoom{room: 150})
	if !columnNear(plan.widths[0], 90) || !columnNear(plan.widths[1], 60) {
		t.Fatalf("widths %v: want the email at 90 and the other at its word", plan.widths)
	}
}

// Columns fold only when even their floors do not fit, the highest Fold first,
// one at a time, and the fold menu takes their place.
func TestColumnsFoldOnlyWhenTheirFloorsDoNotFit(t *testing.T) {
	cols := []columnSpec{
		{natural: 200, min: 100, floor: 100},
		{natural: 100, min: 100, floor: 100, fold: 1},
		{natural: 100, min: 100, floor: 100, fold: 2},
	}
	plan := planColumns(cols, planRoom{room: 300, menu: 40, canFold: true})
	if plan.folds || plan.folded[1] || plan.folded[2] {
		t.Fatalf("folded with room for every floor: %+v", plan)
	}
	plan = planColumns(cols, planRoom{room: 280, menu: 40, canFold: true})
	if !plan.folds || plan.folded[1] || !plan.folded[2] || !columnNear(plan.widths[0]+plan.widths[1], 240) {
		t.Fatalf("plan %+v: want the Fold 2 column folded and the rest in 240", plan)
	}
	plan = planColumns(cols, planRoom{room: 200, menu: 40, canFold: true})
	if !plan.folded[1] || !plan.folded[2] {
		t.Fatalf("plan %+v: want both to fold", plan)
	}
	// Without a menu to show them in, nothing folds.
	plan = planColumns(cols, planRoom{room: 200})
	if plan.folds || !columnNear(columnSum(plan.widths), 200) {
		t.Fatalf("plan %+v: want no folds and the row filled", plan)
	}
}

// A row's actions fold into its menu only once they do not fit even compacted, and
// before any column with a Fold. A text column of 88 and a number of 64 sit beside
// Edit (64, 30 compact) and Delete (76, 30 compact) that fold into a 30 menu: the
// row compacted needs 212, folded 182.
func TestARowsActionsFoldBeforeItsColumns(t *testing.T) {
	cols := []columnSpec{{natural: 120, min: 88, floor: 88}, {natural: 64, min: 64, floor: 64, lo: 0}}
	room := func(width float64) planRoom {
		return planRoom{room: width - 140, saving: 80, menu: 30, folding: 140, foldSaving: 80, canFold: true}
	}
	for _, band := range []struct {
		width            float64
		compact, actions bool
	}{{330, false, false}, {250, true, false}, {220, true, false}, {190, true, true}} {
		plan := planColumns(cols, room(band.width))
		if plan.compact != band.compact || plan.itemsFold != band.actions || plan.menu != band.actions || plan.folds {
			t.Fatalf("at %v: plan %+v, want compact %v and the actions folded %v", band.width, plan, band.compact, band.actions)
		}
		if band.actions && !columnNear(columnSum(plan.widths), band.width-30) {
			t.Fatalf("at %v: columns %v beside a 30 menu", band.width, plan.widths)
		}
	}
	// A column with a Fold stays while folding the actions makes room for it.
	withOwner := append(cols, columnSpec{natural: 40, min: 25, floor: 25, fold: 1})
	plan := planColumns(withOwner, room(215))
	if !plan.itemsFold || plan.folds || plan.folded[2] {
		t.Fatalf("plan %+v: want the actions folded and the Fold column kept", plan)
	}
	// Narrower still, it folds too, and the menu is counted once.
	plan = planColumns(withOwner, room(185))
	if !plan.itemsFold || !plan.folds || !plan.folded[2] || !columnNear(columnSum(plan.widths), 155) {
		t.Fatalf("plan %+v: want the actions and the Fold column folded, the rest in 155", plan)
	}
	// Without a menu to show them in, they stay.
	plan = planColumns(cols, planRoom{room: 190 - 140, saving: 80})
	if plan.itemsFold || plan.menu {
		t.Fatalf("plan %+v: folded with no menu", plan)
	}
}

// A crowded row with a KeepWidth item folds its actions and keeps its next step
// labelled, where it would otherwise compact every button to its icon. A name of 56
// (84 whole, two words) and a number of 56 sit beside the next step (90, 30
// compact) and two actions that fold (150, 60 compact) into a 28 menu.
func TestACrowdedRowPlansItsNextStepLabelled(t *testing.T) {
	cols := []columnSpec{{natural: 84, min: 56, short: 84, floor: 56}, {natural: 56, min: 56, short: 56, floor: 56}}
	room := func(width float64, kept bool) planRoom {
		r := planRoom{room: width - 240, saving: 60 + 90, menu: 28, folding: 150, foldSaving: 90, canFold: true}
		if kept {
			r.kept, r.keptSaving = true, 60
		}
		return r
	}
	// Without KeepWidth, the short name not fitting compacts every button.
	if plan := planColumns(cols, room(360, false)); !plan.compact || plan.itemsFold {
		t.Fatalf("without KeepWidth: %+v, want every button compacted and none folded", plan)
	}
	for _, band := range []struct {
		width                float64
		keep, folds, compact bool
	}{{400, false, false, false}, {360, true, true, false}, {190, true, true, true}} {
		plan := planColumns(cols, room(band.width, true))
		if plan.keep != band.keep || plan.itemsFold != band.folds || plan.compact != band.compact {
			t.Fatalf("at %v: %+v, want kept %v, folded %v, compacted %v", band.width, plan, band.keep, band.folds, band.compact)
		}
	}
}

// A name column keeps its run of words while the floors fit with it, and a row that
// must fold folds until it can keep them.
func TestAColumnKeepsItsWordsWhileItCan(t *testing.T) {
	cols := []columnSpec{
		{natural: 300, min: 60, floor: 60, words: 110}, // "Change my billing email"
		{natural: 90, min: 90, floor: 90, fold: 1},     // a datetime
		{natural: 90, min: 90, floor: 90, fold: 2},
	}
	plan := planColumns(cols, planRoom{room: 290, menu: 30, canFold: true})
	if plan.folds || !columnNear(plan.widths[0], 110) {
		t.Fatalf("plan %+v: want two words a line and nothing folded", plan)
	}
	// 240 fits the floors with the name at its longest word: no fold, no words.
	plan = planColumns(cols, planRoom{room: 240, menu: 30, canFold: true})
	if plan.folds || plan.widths[0] >= 110 {
		t.Fatalf("plan %+v: want the name at its longest word and nothing folded", plan)
	}
	// 230 must fold; with one folded and the menu shown, the name keeps its words.
	plan = planColumns(cols, planRoom{room: 230, menu: 30, canFold: true})
	if !plan.folded[2] || plan.folded[1] || !columnNear(plan.widths[0], 110) {
		t.Fatalf("plan %+v: want the later column folded and two words a line", plan)
	}
}

// A row with no width to share, as when it is measured for its natural size,
// gives every column its whole content.
func TestColumnsAtNaturalSizeAreWhole(t *testing.T) {
	plan := planColumns([]columnSpec{{natural: 120, min: 30}, {natural: 40, min: 40}}, planRoom{room: math.Inf(1)})
	wantWidths(t, plan, 120, 40)
}

func TestTextWordsAndRuns(t *testing.T) {
	measure := func(s string) float64 { return float64(len([]rune(s))) * 7 }
	if got := longestWord("Change my billing email", measure); got != 7*7 {
		t.Fatalf("longest word %v", got)
	}
	if got := widestRun("Change my billing email", 2, measure); got != float64(len("billing email"))*7 {
		t.Fatalf("widest run %v", got)
	}
	if got := breakAfterCommaText("18 Mar 2026, 07:00"); got != "18\u00a0Mar\u00a02026, 07:00" {
		t.Fatalf("break after comma %q", got)
	}
	if got := longestWord(breakAfterCommaText("18 Mar 2026, 07:00"), measure); got != float64(len("18 Mar 2026,"))*7 {
		t.Fatalf("a date's longest word %v", got)
	}
	if !shortValue("Ada Lovelace") || shortValue("Change my billing email") || shortValue("") {
		t.Fatal("short values")
	}
}

// A column that keeps its run of words keeps it while another column yields.
func TestKeptWordsHoldWhileAnotherColumnYields(t *testing.T) {
	cols := []columnSpec{
		{natural: 300, min: 28, floor: 28, words: 63}, // two words a line
		{natural: 210, min: 210, floor: 63},           // a truncated value
	}
	plan := planColumns(cols, planRoom{room: 140})
	if !columnNear(plan.widths[0], 63) || !columnNear(plan.widths[1], 77) {
		t.Fatalf("widths %v, want 63 and 77", plan.widths)
	}
}
