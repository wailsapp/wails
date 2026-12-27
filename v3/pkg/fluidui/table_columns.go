package fluidui

import (
	"math"
	"strconv"
	"strings"
)

// Columns lines up the cells of a table's rows, which are separate flex rows, as
// columns sized by their content, the way an HTML table's automatic layout sizes
// them. Make one for a table, and put each row's cells in it with Element.Column:
//
//	columns := fluidui.NewColumns(fluidui.ColumnSizing{}, fluidui.ColumnSizing{Number: true})
//	fluidui.FlexRow(
//		fluidui.Text("Name").Column(columns, 0),
//		fluidui.Text("Total").Column(columns, 1),
//	)
//
// Every row of a table is laid out with the same column widths, so the columns
// line up whatever each row holds. While every column's content fits, the
// columns share the row in proportion to it. When it does not, each column keeps
// its longest word, short headings and values stay on one line while there is
// room, and the columns that wrap share the rest. A Text that truncates keeps its
// whole value while there is room, and then gives way down to its first few
// characters and "…". The first row in a table is its heading.
//
// In a row too narrow even for that, its CompactWidth items narrow first, then its
// Folds items, such as its actions, leave it, then columns with a Fold leave it, the
// highest Fold first, and its FoldMenu item shows in their place. Folded cells and
// items are not drawn, hit, focused or read, and Folded says which columns they are.
type Columns struct {
	sizing []ColumnSizing
	// values gives a column's values for rows that have no cells yet, as a
	// table whose rows are made as they scroll into view has (TableOf).
	values func(column int) []string

	ui       *UI
	pass     uint64
	members  [][]*Widget // each column's cells in this pass, the heading first
	firstRow string
	specs    []columnSpec
	plans    map[columnPlanKey]columnPlan
	last     columnPlan
	texts    map[columnTextKey]float64
}

// ColumnSizing says how one column of a Columns takes its width.
type ColumnSizing struct {
	// Min and Max bound the column's share of a row while every column fits
	// whole, in pixels, so a column of one-letter values still gets some room
	// and one long column does not take the row. Zero leaves the bound out.
	Min, Max float64
	// Words, above one, keeps that many words a line while the row has room
	// for them at its other columns' narrowest, folding its Fold columns first
	// if it must: a name column keeps two words a line beside its dates.
	// WordsMax, when positive, caps that width.
	Words    int
	WordsMax float64
	// Yield is how narrow the column may get below its longest word when its
	// row has no room for that, breaking its words. Zero keeps its longest word,
	// or a truncated value's first few characters.
	Yield float64
	// Number keeps the column's values whole, never yielding: amounts, counts
	// and dates that would read wrongly cut.
	Number bool
	// Fold lets the column leave a row too narrow for its columns at their
	// narrowest. The highest Fold leaves first. Zero never folds.
	Fold int
	// BreakAfterComma wraps the column's values only after their commas, so a
	// date and time, "18 Mar 2026, 07:00", wraps as its date and its time.
	BreakAfterComma bool
}

// NewColumns makes the columns of one table, sized as sizing says, one entry for
// each column in order. A column past the end of sizing takes the zero
// ColumnSizing.
func NewColumns(sizing ...ColumnSizing) *Columns {
	return &Columns{sizing: append([]ColumnSizing(nil), sizing...)}
}

// Folded lists the columns the most recent layout folded, in order.
func (c *Columns) Folded() []int {
	var out []int
	for i, folded := range c.last.folded {
		if folded {
			out = append(out, i)
		}
	}
	return out
}

// Column puts a row's cell in column index of columns. Each of a row's cells is
// in a different column, and its other items keep their own widths beside them.
func (e Element) Column(columns *Columns, index int) Element {
	return e.mutate(func(w *Widget) {
		role := w.ensureColumnRole()
		role.columns, role.index = columns, max(0, index)
	})
}

// CompactWidth is the narrower width an item in a row of Columns takes when the
// row's columns would otherwise have to wrap a short value or go below their
// longest words: a row's button, which then shows its icon alone. Every compact
// item of a row narrows at once, and every row alike. A Tooltip that says the
// button's label shows only while it is narrowed, as its label does not.
func (e Element) CompactWidth(width float64) Element {
	return e.mutate(func(w *Widget) { w.ensureColumnRole().compact = max(0, width) })
}

// labelRepeatedByTooltip reports whether w is a compact item laid out at its own
// width, showing the label its Tooltip says again: its tooltip waits until the
// row compacts it to its icon, where the tooltip is what names it.
func (w *Widget) labelRepeatedByTooltip() bool {
	role := w.columnRole
	if role == nil || role.compact <= 0 || role.compacted || w.Text == "" {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(w.Tooltip), strings.TrimSpace(w.Text))
}

// FoldMenu marks the item of a row of Columns that shows only while some of the
// row's columns or Folds items have folded, in their place: a menu of the folded
// values and actions, or in a heading row a count of them. Columns.Folded says
// which columns they are.
func (e Element) FoldMenu() Element {
	return e.mutate(func(w *Widget) { w.ensureColumnRole().menu = true })
}

// Folds marks an item of a row of Columns, such as a row's action button, that
// leaves the row for its FoldMenu when even the row's compact items and its
// columns' floors do not fit: the row's Folds items all leave at once, before any
// column with a Fold. A heading row keeps the room of its rows' actions in one item
// that Folds, as wide as they are, so that it folds as they do. A row without a
// FoldMenu never folds them.
func (e Element) Folds() Element {
	return e.mutate(func(w *Widget) { w.ensureColumnRole().folds = true })
}

// KeepWidth keeps an item of a row of Columns, such as the button for a record's
// next step, labelled at width when its row is crowded. Without it, a row whose
// short values do not fit beside its items compacts every CompactWidth item to its
// icon. A row with a KeepWidth item instead folds its Folds items into its FoldMenu
// at once and keeps this item, labelled, at width; it compacts to its CompactWidth
// only when even then its columns' floors do not fit. Give every row's kept item
// the same KeepWidth, whichever step each row shows, so the columns line up.
func (e Element) KeepWidth(width float64) Element {
	return e.mutate(func(w *Widget) { w.ensureColumnRole().keep = max(0, width) })
}

// columnRole is a widget's part in a row of Columns.
type columnRole struct {
	columns   *Columns // a cell of these columns
	index     int
	compact   float64 // a compact item's narrower width
	compacted bool    // narrowed to it by this layout
	menu      bool    // the row's fold menu
	folds     bool    // an item that leaves the row for its fold menu
	keep      float64 // a kept item's width in a crowded row
	folded    bool    // left out of its row by this layout
	// onFold, on a fold menu, is told which of its row's columns folded. It is
	// given the menu, which in a row a table reuses is not the one it was made on.
	onFold func(ui *UI, row, menu *Widget, folded []int)
}

func (w *Widget) ensureColumnRole() *columnRole {
	if w.columnRole == nil {
		w.columnRole = &columnRole{index: -1}
	}
	return w.columnRole
}

// foldedOut reports a cell or fold menu that its row's layout left out.
func (w *Widget) foldedOut() bool { return w.columnRole != nil && w.columnRole.folded }

// skipFlexItem is skipLayout for a flex item, which still sees a folded cell: a
// row decides afresh at each width which of its cells fold.
func (ui *UI) skipFlexItem(w *Widget) bool {
	return w.Hidden || ui.collapsedContent(w) || ui.inactiveTabsContent(w)
}

func (c *Columns) sizingOf(index int) ColumnSizing {
	if index >= 0 && index < len(c.sizing) {
		return c.sizing[index]
	}
	return ColumnSizing{}
}

// beginColumns starts a layout: every cell and menu is back in its row until the
// layout leaves it out again.
func (ui *UI) beginColumns() {
	ui.columnPass++
	for _, w := range ui.widgets {
		if w.columnRole != nil {
			w.columnRole.folded = false
		}
	}
}

// columnSample is how many cells of a column are measured, in tree order: a
// table's heading and its first rows, and the value with the most characters
// among the rest, so a long table measures this many cells a column, not all.
const columnSample = 200

// gather finds the columns' cells, once a pass.
func (c *Columns) gather(ui *UI) {
	if c.ui == ui && c.pass == ui.columnPass && c.pass != 0 {
		return
	}
	if c.ui != ui {
		c.texts = nil // measured by another window's renderer
	}
	c.ui, c.pass, c.specs, c.firstRow = ui, ui.columnPass, nil, ""
	clear(c.plans)
	for i := range c.members {
		c.members[i] = c.members[i][:0]
	}
	for _, w := range ui.widgets {
		role := w.columnRole
		if role == nil || role.columns != c || ui.byID[w.ID] != w || !ui.columnShown(w) {
			continue
		}
		for len(c.members) <= role.index {
			c.members = append(c.members, nil)
		}
		if c.firstRow == "" {
			c.firstRow = w.Parent
		}
		c.members[role.index] = append(c.members[role.index], w)
	}
	for i := len(c.members); i < len(c.sizing); i++ {
		c.members = append(c.members, nil)
	}
}

// columnShown reports a cell that is in its table: not hidden, nor in something
// hidden, such as a row a table keeps for later.
func (ui *UI) columnShown(w *Widget) bool {
	for depth := 0; w != nil && depth <= len(ui.widgets); depth++ {
		if ui.skipFlexItem(w) {
			return false
		}
		if w.Parent == "" {
			return true
		}
		w = ui.byID[w.Parent]
	}
	return true
}

// cellText finds the widget in a cell that shows its value: the cell itself, or
// its first Text or button.
func (ui *UI) cellText(cell *Widget) *Widget {
	if cell.Kind == TextKind || cell.Kind == ButtonKind || cell.Kind == LabelKind {
		return cell
	}
	for _, child := range ui.children(cell.ID) {
		if found := ui.cellText(child); found != nil {
			return found
		}
	}
	return nil
}

type columnTextKey struct {
	text   string
	size   float64
	weight int
	family FontFamily
	scale  float64
}

// measureText measures a value as leaf shows it, keeping the answer across
// layouts: it depends on nothing but the text and how it is set.
func (c *Columns) measureText(ui *UI, leaf *Widget, text string) float64 {
	size, weight := leaf.textSize(), leaf.Weight
	if leaf.Kind == ButtonKind {
		size, weight = buttonLabelStyle.fontSize, buttonLabelStyle.weight
	}
	key := columnTextKey{text, size, weight, widgetFontFamily(leaf), ui.TextScale()}
	if width, ok := c.texts[key]; ok {
		return width
	}
	if c.texts == nil || len(c.texts) > 4096 {
		c.texts = make(map[columnTextKey]float64)
	}
	width := componentTextMeasurer(ui, leaf, size, weight)(text)
	c.texts[key] = width
	return width
}

// measure works out what each column's cells need, once a pass.
func (c *Columns) measure(ui *UI) []columnSpec {
	c.gather(ui)
	if c.specs != nil {
		return c.specs
	}
	c.specs = make([]columnSpec, len(c.members))
	for i, cells := range c.members {
		c.specs[i] = c.measureColumn(ui, i, cells)
	}
	return c.specs
}

func (c *Columns) measureColumn(ui *UI, index int, cells []*Widget) columnSpec {
	sizing := c.sizingOf(index)
	spec := columnSpec{lo: sizing.Min, hi: sizing.Max, fold: sizing.Fold}
	measure := func(leaf *Widget) func(string) float64 {
		return func(s string) float64 { return c.measureText(ui, leaf, s) }
	}
	// Every cell of a column is set alike, so what a cell adds to its text, its
	// padding, is measured once for the heading and once for the rest.
	chrome := func(cell, leaf *Widget) float64 {
		natural, _ := ui.intrinsic(cell, math.Inf(1), math.Inf(1))
		return max(0, natural-c.measureText(ui, leaf, leaf.Text))
	}
	var body *Widget
	var bodyChrome float64
	bodyTruncates := !sizing.BreakAfterComma && sizing.Words <= 1 && sizing.Yield == 0
	measured, longest, longestRunes := 0, "", -1
	value := func(text string, leaf *Widget, pad float64, truncates bool) {
		if sizing.BreakAfterComma {
			text = breakAfterCommaText(text)
		}
		m := measure(leaf)
		whole := pad + m(text)
		spec.natural = max(spec.natural, whole)
		switch {
		case truncates || sizing.Number:
			spec.min = max(spec.min, whole)
			floor := whole
			if !sizing.Number {
				floor = pad + m(ellipsisFloor(text))
			}
			spec.floor = max(spec.floor, floor)
		default:
			word := pad + longestWord(text, m)
			spec.min = max(spec.min, word)
			spec.floor = max(spec.floor, word)
		}
		if shortValue(text) {
			spec.short = max(spec.short, whole)
		}
		if sizing.Words > 1 {
			run := pad + widestRun(text, sizing.Words, m)
			if sizing.WordsMax > 0 {
				run = min(run, max(sizing.WordsMax, pad+longestWord(text, m)))
			}
			spec.words = max(spec.words, run)
		}
	}
	for _, cell := range cells {
		leaf := ui.cellText(cell)
		if leaf == nil {
			continue
		}
		if cell.Parent == c.firstRow {
			pad := chrome(cell, leaf)
			m := measure(leaf)
			whole := pad + m(leaf.Text)
			spec.natural = max(spec.natural, whole)
			// A heading keeps its longest word, and its whole self while there
			// is room when it is short.
			word := pad + longestWord(leaf.Text, m)
			spec.min, spec.floor = max(spec.min, word), max(spec.floor, word)
			if shortValue(leaf.Text) {
				spec.heading = max(spec.heading, whole)
			}
			continue
		}
		if body == nil {
			body, bodyChrome = leaf, chrome(cell, leaf)
			bodyTruncates = leaf.Truncate || leaf.Kind == ButtonKind
		}
		leaf.commaBreaks = sizing.BreakAfterComma && leaf.Kind == TextKind
		if measured < columnSample {
			value(leaf.Text, leaf, bodyChrome, bodyTruncates)
			measured++
		} else if n := len([]rune(leaf.Text)); n > longestRunes {
			longest, longestRunes = leaf.Text, n
		}
	}
	if c.values != nil && body != nil {
		// The rows not made yet: as many as the sample allows, and the one with
		// the most characters among the rest.
		for _, text := range c.values(index) {
			if measured < columnSample {
				value(text, body, bodyChrome, bodyTruncates)
				measured++
			} else if n := len([]rune(text)); n > longestRunes {
				longest, longestRunes = text, n
			}
		}
	}
	if longestRunes >= 0 && body != nil {
		value(longest, body, bodyChrome, bodyTruncates)
	}
	if sizing.Yield > 0 && !sizing.Number {
		spec.floor = min(spec.floor, max(sizing.Yield, c.headingWord(ui, index)))
	}
	spec.floor = min(spec.floor, spec.min)
	spec.words = max(spec.words, spec.min)
	if sizing.Words <= 1 {
		spec.words = 0
	}
	return spec
}

// headingWord is the narrowest a column's heading reads whole word by word.
func (c *Columns) headingWord(ui *UI, index int) float64 {
	for _, cell := range c.members[index] {
		if cell.Parent != c.firstRow {
			continue
		}
		if leaf := ui.cellText(cell); leaf != nil {
			natural, _ := ui.intrinsic(cell, math.Inf(1), math.Inf(1))
			pad := max(0, natural-c.measureText(ui, leaf, leaf.Text))
			return pad + longestWord(leaf.Text, func(s string) float64 { return c.measureText(ui, leaf, s) })
		}
	}
	return 0
}

type columnPlanKey struct {
	room, saving, menu, gap, folding, foldSaving, keep, keptSaving float64
	canFold, kept                                                  bool
}

// plan is how every row with room r lays out its columns, each with gap after it.
func (c *Columns) plan(ui *UI, r planRoom, gap float64) columnPlan {
	specs := c.measure(ui)
	key := columnPlanKey{r.room, r.saving, r.menu, gap, r.folding, r.foldSaving, r.keep, r.keptSaving, r.canFold, r.kept}
	if plan, ok := c.plans[key]; ok {
		c.last = plan
		return plan
	}
	// Each column owns the gap after it, so a column that folds frees its gap.
	withGaps := make([]columnSpec, len(specs))
	for i, s := range specs {
		s.natural, s.min, s.floor = s.natural+gap, s.min+gap, s.floor+gap
		if s.heading > 0 {
			s.heading += gap
		}
		if s.short > 0 {
			s.short += gap
		}
		if s.words > 0 {
			s.words += gap
		}
		withGaps[i] = s
	}
	plan := planColumns(withGaps, r)
	for i := range plan.widths {
		plan.widths[i] = max(0, plan.widths[i]-gap)
	}
	if c.plans == nil {
		c.plans = make(map[columnPlanKey]columnPlan)
	}
	c.plans[key] = plan
	c.last = plan
	return plan
}

// fitColumns lays out a row's cells as its table's columns, when it has any: each
// takes its column's width, folded cells leave the row, and its compact items and
// fold menu take the widths the columns leave them.
func (ui *UI) fitColumns(w *Widget, s FlexStyle, items []*flexItem, main float64) []*flexItem {
	var columns *Columns
	for _, item := range items {
		if role := item.widget.columnRole; role != nil && role.columns != nil {
			columns = role.columns
			break
		}
	}
	if columns == nil {
		return items
	}
	gap, _ := flexGaps(s, true)
	r := planRoom{room: main + gap, canFold: false}
	var menu *flexItem
	for _, item := range items {
		role := item.widget.columnRole
		margins := item.margin.before + item.margin.after
		switch {
		case role != nil && role.columns == columns:
			r.room -= margins
		case role != nil && role.menu:
			if menu == nil {
				menu = item
				r.menu, r.canFold = item.main+margins+gap, true
			}
		default:
			r.room -= item.main + margins + gap
			saving := 0.
			if role != nil && role.compact > 0 && role.compact < item.main {
				saving = item.main - role.compact
				r.saving += saving
			}
			switch {
			case role != nil && role.folds:
				r.folding += item.main + margins + gap
				r.foldSaving += saving
			case role != nil && role.keep > 0:
				kept := min(item.main, role.keep)
				r.kept, r.keep = true, r.keep+item.main-kept
				if role.compact > 0 && role.compact < kept {
					r.keptSaving += kept - role.compact
				}
			default:
				r.keptSaving += saving
			}
		}
	}
	if menu == nil {
		r.folding, r.foldSaving = 0, 0
	}
	if !finite(main) {
		r.room = math.Inf(1)
	}
	plan := columns.plan(ui, r, gap)
	kept := items[:0]
	for _, item := range items {
		role := item.widget.columnRole
		if role != nil {
			role.compacted = false
		}
		switch {
		case role != nil && role.columns == columns:
			if role.index < len(plan.folded) && plan.folded[role.index] {
				role.folded = true
				item.widget.Bounds = Rect{}
				continue
			}
			width := 0.
			if role.index < len(plan.widths) {
				width = plan.widths[role.index] // its margins are already out of the room
			}
			fixColumnItem(item, width)
		case role != nil && role.folds && plan.itemsFold:
			role.folded = true
			item.widget.Bounds = Rect{}
			continue
		case role != nil && role.menu && item == menu:
			if !plan.menu {
				role.folded = true
				item.widget.Bounds = Rect{}
				continue
			}
			if role.onFold != nil {
				role.onFold(ui, w, item.widget, plan.foldedIndexes())
			}
		case role != nil && role.menu:
			role.folded = true
			continue
		case role != nil && plan.keep && role.keep > 0 && !role.folds:
			width := min(item.main, role.keep)
			if plan.compact && role.compact > 0 && role.compact < width {
				width, role.compacted = role.compact, true
			}
			fixColumnItem(item, width)
		case role != nil && plan.compact && role.compact > 0 && role.compact < item.main:
			fixColumnItem(item, role.compact)
			role.compacted = true
		}
		kept = append(kept, item)
	}
	return kept
}

// fixColumnItem gives an item a width that flexing does not change.
func fixColumnItem(item *flexItem, width float64) {
	item.base, item.main, item.min, item.max = width, width, width, width
	item.style.Grow, item.style.Shrink, item.style.NoShrink = 0, 0, true
}

func (p columnPlan) foldedIndexes() []int {
	var out []int
	for i, folded := range p.folded {
		if folded {
			out = append(out, i)
		}
	}
	return out
}

// foldedSummary names folded columns by their headings: "2 more columns: Due,
// Owner".
func foldedSummary(headings []string) string {
	if len(headings) == 1 {
		return "1 more column: " + headings[0]
	}
	return strconv.Itoa(len(headings)) + " more columns: " + strings.Join(headings, ", ")
}
