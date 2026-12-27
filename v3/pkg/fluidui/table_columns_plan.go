package fluidui

import "slices"

// The width a table's columns take, decided once for every row alike
// (table_columns.go). It follows an HTML table's automatic layout, with what a
// table of records needs past it:
//
//   - When every column's whole content fits, the columns share the row in
//     proportion to it, each at least as wide as its longest word.
//   - Otherwise each starts at its longest word (or at its run of Words words),
//     and the room left goes first to whole headings, then to short values, the
//     smallest first, then to the columns that wrap, in proportion to how much
//     wider their content is than they are.
//   - A row's compact items take their narrower width before a short value wraps
//     or a column goes below its longest word. A row with a KeepWidth item folds
//     its Folds items instead, keeps that item labelled, and compacts only when the
//     floors do not fit even then.
//   - Columns that cannot have their longest word yield below it, down to their
//     floor: a truncated column to the first few characters of its value and
//     "…", a column with a Yield to that. Numbers never yield.
//   - Only when even the floors do not fit do the row's Folds items leave it, all
//     at once, and then, if the floors still do not fit, the columns that may fold,
//     the highest Fold first. The row's fold menu takes their place.
//   - What still does not fit is shared out below the floors, so a row is never
//     wider than its room: a truncated value ends in "…" and a wrapped one breaks
//     inside its words.

// columnSpec is what a column's cells measure: widths include each cell's own
// padding and chrome.
type columnSpec struct {
	natural float64 // the widest cell on one line
	min     float64 // the widest cell's longest word, or its whole line when it truncates
	heading float64 // the heading on one line, when it is short enough to keep whole
	short   float64 // the widest short value on one line
	words   float64 // the widest run of Words words, capped by WordsMax
	floor   float64 // how narrow it can go: its yield, its ellipsis floor, or min
	lo, hi  float64 // bounds on its share of the row while everything fits
	fold    int     // folding order: zero never folds, the highest folds first
}

// columnPlan is how every row of a table lays out its columns at one width.
type columnPlan struct {
	widths    []float64
	folded    []bool
	compact   bool // the rows' compact items take their compact width
	itemsFold bool // the rows' Folds items leave them
	keep      bool // the rows' kept items take their KeepWidth
	folds     bool // some column folded
	menu      bool // something folded, so the fold menu shows
}

// planRoom is what a row has for its columns: its width less its gaps and its
// other items, and what its compact items and fold menu would change.
type planRoom struct {
	room       float64 // beside the other items at their full widths
	saving     float64 // what the compact items give up when they compact
	menu       float64 // the fold menu and its gap, taken from the room when it shows
	folding    float64 // what the Folds items take at their full widths, with gaps
	foldSaving float64 // the part of saving the Folds items give up
	keep       float64 // what the kept items give up at their KeepWidth
	keptSaving float64 // what the items left compact from, once the row keeps
	canFold    bool    // the row has a fold menu
	kept       bool    // the row has a KeepWidth item
}

func planColumns(cols []columnSpec, r planRoom) columnPlan {
	plan := columnPlan{widths: make([]float64, len(cols)), folded: make([]bool, len(cols))}
	if !finite(r.room) {
		for i, c := range cols {
			plan.widths[i] = max(c.natural, c.min)
		}
		return plan
	}
	room := r.room
	natural := 0.
	for _, c := range cols {
		natural += max(c.natural, c.min)
	}
	if natural <= room+columnSlack {
		shareByContent(plan.widths, cols, nil, room)
		return plan
	}
	if r.kept && r.canFold {
		return planKept(plan, cols, r)
	}
	// The compact items give up their labels before a short value wraps or a
	// column goes below its longest word, and not when that would not save them.
	if r.saving > 0 {
		mins, shorts, hasShort := 0., 0., false
		for _, c := range cols {
			mins += c.min
			shorts += max(c.min, c.short)
			hasShort = hasShort || c.short > c.min
		}
		if mins > room+columnSlack || hasShort && shorts > room+columnSlack && shorts <= room+r.saving+columnSlack {
			plan.compact = true
			room += r.saving
		}
	}
	// Folds items free what they take as they are: compacted, if the row compacts.
	if plan.compact {
		r.folding -= r.foldSaving
	}
	words, room := planFolds(&plan, cols, room, r)
	sizeColumns(plan, cols, room, words)
	return plan
}

// planKept plans a row with a KeepWidth item and a fold menu whose columns do not
// fit at their naturals. While its short values fit whole beside its items, it is
// laid out as any row is, wrapping before any button hides. Otherwise its Folds
// items fold at once and its kept items take their KeepWidth, labelled; its compact
// items compact only if the columns' floors still do not fit.
func planKept(plan columnPlan, cols []columnSpec, r planRoom) columnPlan {
	room, shorts := r.room, 0.
	for _, c := range cols {
		shorts += max(c.min, c.short)
	}
	if shorts > room+columnSlack {
		plan.keep = true
		room += r.keep
		if r.folding > 0 {
			plan.itemsFold, plan.menu = true, true
			room += r.folding - r.menu
		}
		floors := 0.
		for _, c := range cols {
			floors += c.floor
		}
		if floors > room+columnSlack && r.keptSaving > 0 {
			plan.compact = true
			room += r.keptSaving
		}
	}
	r.folding = 0
	words, room := planFolds(&plan, cols, room, r)
	sizeColumns(plan, cols, room, words)
	return plan
}

// columnSlack absorbs rounding when widths are compared with room.
const columnSlack = 1e-6

// planFolds decides whether the row's Folds items fold, which columns fold, and
// whether the columns that keep runs of words keep them. Words are kept while the
// floors fit with them; a row whose floors do not fit folds its items, and then its
// columns, until they do, keeping words if folding can. It answers with the room
// the columns have once that is done.
func planFolds(plan *columnPlan, cols []columnSpec, room float64, r planRoom) (words bool, left float64) {
	need := func(withWords bool) float64 {
		total := 0.
		for i, c := range cols {
			if plan.folded[i] {
				continue
			}
			floor := c.floor
			if withWords {
				floor = max(floor, c.words)
			}
			total += floor
		}
		return total
	}
	if need(true) <= room+columnSlack {
		return true, room
	}
	if need(false) <= room+columnSlack {
		return false, room
	}
	if r.canFold && r.folding > 0 {
		plan.itemsFold, plan.menu = true, true
		room += r.folding - r.menu
		if need(true) <= room+columnSlack {
			return true, room
		}
		if need(false) <= room+columnSlack {
			return false, room
		}
	}
	var order []int
	for i, c := range cols {
		if c.fold > 0 {
			order = append(order, i)
		}
	}
	if !r.canFold || len(order) == 0 {
		return false, room
	}
	// The highest Fold first; of two alike, the later column.
	slices.SortStableFunc(order, func(a, b int) int {
		if cols[a].fold != cols[b].fold {
			return cols[b].fold - cols[a].fold
		}
		return b - a
	})
	if !plan.menu {
		room -= r.menu
	}
	plan.folds, plan.menu = true, true
	for _, withWords := range []bool{true, false} {
		clear(plan.folded)
		for _, i := range order {
			plan.folded[i] = true
			if need(withWords) <= room+columnSlack {
				return withWords, room
			}
		}
	}
	return false, room
}

// sizeColumns gives the columns that did not fold their widths in room.
func sizeColumns(plan columnPlan, cols []columnSpec, room float64, words bool) {
	widths := plan.widths
	start := 0.
	for i, c := range cols {
		if plan.folded[i] {
			continue
		}
		widths[i] = c.min
		if words {
			widths[i] = max(widths[i], c.words)
		}
		start += widths[i]
	}
	if start <= room+columnSlack {
		growColumns(widths, cols, plan.folded, room-start)
		return
	}
	yieldColumns(widths, cols, plan.folded, start-room, words)
}

// growColumns shares out what is left past the columns' starting widths: whole
// headings first, all or none, then short values one at a time, the smallest
// raise first, then the rest in proportion to the content each lacks.
func growColumns(widths []float64, cols []columnSpec, folded []bool, left float64) {
	raise := 0.
	for i, c := range cols {
		if !folded[i] {
			raise += max(0, c.heading-widths[i])
		}
	}
	if raise > 0 && raise <= left+columnSlack {
		for i, c := range cols {
			if !folded[i] {
				widths[i] = max(widths[i], c.heading)
			}
		}
		left -= raise
	}
	var shorts []int
	for i, c := range cols {
		if !folded[i] && c.short > widths[i] {
			shorts = append(shorts, i)
		}
	}
	slices.SortStableFunc(shorts, func(a, b int) int {
		da, db := cols[a].short-widths[a], cols[b].short-widths[b]
		switch {
		case da < db:
			return -1
		case da > db:
			return 1
		}
		return 0
	})
	for _, i := range shorts {
		if lift := cols[i].short - widths[i]; lift <= left+columnSlack {
			widths[i] = cols[i].short
			left -= lift
		}
	}
	lack := 0.
	for i, c := range cols {
		if !folded[i] {
			lack += max(0, c.natural-widths[i])
		}
	}
	if left <= 0 || lack <= 0 {
		return
	}
	share := min(1, left/lack)
	for i, c := range cols {
		if !folded[i] {
			widths[i] += max(0, c.natural-widths[i]) * share
		}
	}
}

// yieldColumns takes deficit from the columns that can go below their starting
// width, in proportion to how far each can go, keeping runs of words when the
// row keeps them; past their floors, from every column in proportion to its
// width, so the row still fits.
func yieldColumns(widths []float64, cols []columnSpec, folded []bool, deficit float64, words bool) {
	floor := func(c columnSpec) float64 {
		if words {
			return max(c.floor, c.words)
		}
		return c.floor
	}
	give := 0.
	for i, c := range cols {
		if !folded[i] {
			give += max(0, widths[i]-floor(c))
		}
	}
	if give > 0 {
		part := min(1, deficit/give)
		for i, c := range cols {
			if !folded[i] {
				cut := max(0, widths[i]-floor(c)) * part
				widths[i] -= cut
				deficit -= cut
			}
		}
	}
	if deficit <= columnSlack {
		return
	}
	total := 0.
	for i := range cols {
		if !folded[i] {
			total += widths[i]
		}
	}
	if total <= 0 {
		return
	}
	scale := max(0, total-deficit) / total
	for i := range cols {
		if !folded[i] {
			widths[i] *= scale
		}
	}
}

// shareByContent shares room among columns that all fit whole, in proportion to
// their content within each column's bounds, and never below a column's minimum.
func shareByContent(widths []float64, cols []columnSpec, folded []bool, room float64) {
	weight := make([]float64, len(cols))
	fixed := make([]bool, len(cols))
	for i, c := range cols {
		w := max(c.natural, 1)
		if c.lo > 0 {
			w = max(w, c.lo)
		}
		if c.hi > 0 {
			w = min(w, max(c.hi, 1))
		}
		weight[i] = w
		fixed[i] = folded != nil && folded[i]
	}
	for range cols {
		left, total := room, 0.
		for i := range cols {
			if fixed[i] {
				left -= widths[i]
			} else {
				total += weight[i]
			}
		}
		if total <= 0 {
			return
		}
		frozen := false
		for i, c := range cols {
			if fixed[i] {
				continue
			}
			widths[i] = left * weight[i] / total
			if widths[i] < c.min-columnSlack {
				widths[i], fixed[i], frozen = c.min, true, true
			}
		}
		if !frozen {
			return
		}
	}
}

// ellipsisFloorRunes is how many characters a truncated value keeps at its
// narrowest, before its "…".
const ellipsisFloorRunes = 8

// ellipsisFloor is the narrowest a truncated value is drawn: its first
// ellipsisFloorRunes characters and "…", or all of it when that is no shorter.
func ellipsisFloor(text string) string {
	runes := []rune(text)
	if len(runes) <= ellipsisFloorRunes+1 {
		return text
	}
	return string(runes[:ellipsisFloorRunes]) + "…"
}

// breakAfterCommaText joins every space but one after a comma, so the text wraps
// only after its commas: "18 Mar 2026, 07:00" wraps as its date and its time.
func breakAfterCommaText(text string) string {
	runes := []rune(text)
	changed := false
	for i, r := range runes {
		if r == ' ' && (i == 0 || runes[i-1] != ',') {
			runes[i], changed = '\u00a0', true
		}
	}
	if !changed {
		return text
	}
	return string(runes)
}

// textWords splits text where it may wrap: at its spaces.
func textWords(text string) []string {
	var words []string
	start := -1
	for i, r := range text {
		if r == ' ' || r == '\n' {
			if start >= 0 {
				words = append(words, text[start:i])
				start = -1
			}
			continue
		}
		if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		words = append(words, text[start:])
	}
	return words
}

// longestWord is the width of text's widest word.
func longestWord(text string, measure func(string) float64) float64 {
	widest := 0.
	for _, word := range textWords(text) {
		widest = max(widest, measure(word))
	}
	return widest
}

// widestRun is the width of text's widest run of n words in a row, with the
// spaces between them; text with fewer words is measured whole.
func widestRun(text string, n int, measure func(string) float64) float64 {
	words := textWords(text)
	if len(words) <= n {
		return measure(joinWords(words))
	}
	widest := 0.
	for i := 0; i+n <= len(words); i++ {
		widest = max(widest, measure(joinWords(words[i:i+n])))
	}
	return widest
}

func joinWords(words []string) string {
	size := max(0, len(words)-1)
	for _, w := range words {
		size += len(w)
	}
	out := make([]byte, 0, size)
	for i, w := range words {
		if i > 0 {
			out = append(out, ' ')
		}
		out = append(out, w...)
	}
	return string(out)
}

// shortValue reports text that a table keeps whole on one line when it can: a
// value of one or two words, such as "Ada Lovelace" or "Treatment room".
func shortValue(text string) bool {
	n := len(textWords(text))
	return n >= 1 && n <= 2
}
