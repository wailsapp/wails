package expr

import "strings"

// A match the related row can't read is refused. Inside a total
// a name the related row doesn't have reads the outer row's (rowEnv), so
// in count(grades where course = this.course), grades having no course,
// course reads this row's course too: the condition compares this row
// with itself, is always true, and the total keeps every grade. A match's
// related-row side must be the related row's: one of its columns, the
// table's name (the row, by its id), or one step through one of its
// references (assignment.course). Otherwise checking and evaluating the
// total is a NameError on that side with Match set, so nothing totals the
// rows. A bare name outside a match keeps reading the outer
// row as before (count(lines where qty > min_qty)).

// matchSide is a match's related-row side and the match as written.
type matchSide struct {
	row   *nameNode
	match string
}

// thisMatchSides are the related-row sides of where's matches joined by
// and, as thisMatches finds them.
func thisMatchSides(where node) []matchSide {
	b, ok := where.(*binaryNode)
	if !ok {
		return nil
	}
	switch b.op {
	case "and":
		return append(thisMatchSides(b.left), thisMatchSides(b.right)...)
	case "=":
		if _, ok := thisMatchOf(b); !ok {
			return nil
		}
		row := b.left.(*nameNode)
		if _, isThis := thisPath(row.path); isThis {
			row = b.right.(*nameNode)
		}
		return []matchSide{{row: row, match: format(b)}}
	}
	return nil
}

// rowSides are the related-row sides of n's matches, by sideKey, which
// rowEnv reads from the related row alone: a grade with no assignment reads
// no assignment.course, not this row's.
func (n *callNode) rowSides() map[string]bool {
	if n.where == nil {
		return nil
	}
	var out map[string]bool
	for _, side := range thisMatchSides(n.where) {
		if out == nil {
			out = map[string]bool{}
		}
		out[sideKey(side.row.path)] = true
	}
	return out
}

// sideKey is path as rowSides keys it.
func sideKey(path []string) string {
	return strings.ToLower(strings.Join(path, "."))
}

// relatedSide is path as the related row of table reads it: without the
// table's name, empty for the row itself.
func relatedSide(table string, path []string) []string {
	if strings.EqualFold(path[0], table) {
		return path[1:]
	}
	return path
}

// checkMatches is the error for the first match of n's where whose
// related-row side the rows of table (through via) don't have.
func (n *callNode) checkMatches(table, via string, types TypeEnv) error {
	if n.where == nil {
		return nil
	}
	for _, side := range thisMatchSides(n.where) {
		path := relatedSide(table, side.row.path)
		if len(path) == 0 {
			continue
		}
		if _, ok := types(append([]string{RowRoot, table, via}, path...)); ok {
			continue
		}
		return side.unresolved(table, via)
	}
	return nil
}

// evalMatches is checkMatches for evaluation: the error for the first
// match whose related-row side the related rows don't read. A side through
// a reference (assignment.course) is read on a row whose reference is set:
// a grade with no assignment reads no course, which says nothing of the
// column, and a where that asks for an assignment first leaves it out.
func (n *callNode) evalMatches(table, via string, rows Rows) error {
	if n.where == nil {
		return nil
	}
	for _, side := range thisMatchSides(n.where) {
		path := relatedSide(table, side.row.path)
		if len(path) == 0 {
			continue
		}
		row, set := rowWithReference(rows, path)
		if !set {
			continue
		}
		if _, ok := row(path); ok {
			continue
		}
		return side.unresolved(table, via)
	}
	return nil
}

// rowWithReference is the first of rows that can say whether it reads path:
// any row for a column of its own, and for a path through a reference the
// first whose reference is set. set is false when no row's is.
func rowWithReference(rows Rows, path []string) (row Env, set bool) {
	if len(path) == 1 {
		return rows[0], true
	}
	for _, row := range rows {
		if reference, found := row(path[:1]); !found || !isNull(Plain(reference)) {
			return row, true
		}
	}
	return nil, false
}

// unresolved is the NameError for a match side the related row doesn't
// have.
func (s matchSide) unresolved(table, via string) error {
	return &NameError{Name: strings.Join(s.row.path, "."), Pos: s.row.pos, Table: table, Via: via, Match: s.match}
}
