package expr

import "strings"

// Totals matched on columns. A total
// over a table that doesn't refer to this row's table keeps the rows whose
// columns match this row's: an enrolment (a student and a course) totals
// the grades (a student and an assignment) of its student in its course,
//
//	avg(grades.score where student = this.student and assignment.course = this.course)
//
// A where matches when one of its conditions joined by and is an =
// between this.<column> and a name the related row reads. The Env is asked
// for [RowsRoot, table, MatchedVia] only when the table is no related one
// ([RowsRoot, table, via] fails), so a total over a table that refers to
// this row's reads its rows as before; and a total over a table that
// doesn't, without a match, stays an error on the table's name: it would
// total every row.

// MatchedVia is the via a matched total asks its Env and TypeEnv for:
// [RowsRoot, table, MatchedVia] is every row of a table that has no
// reference to this row's table, which the total's where matches.
const MatchedVia = "\x00matched"

// ThisMatch is one condition of a matched total's where: the related row's
// name Row equals this row's This.
type ThisMatch struct {
	Row, This []string
}

// thisMatches are the matches among where's conditions joined by and.
func thisMatches(where node) []ThisMatch {
	b, ok := where.(*binaryNode)
	if !ok {
		return nil
	}
	switch b.op {
	case "and":
		return append(thisMatches(b.left), thisMatches(b.right)...)
	case "=":
		if m, ok := thisMatchOf(b); ok {
			return []ThisMatch{m}
		}
	}
	return nil
}

// thisMatchOf reads an = as a match: one side this.<column>, the other a
// name that isn't this's, now or a component's.
func thisMatchOf(b *binaryNode) (ThisMatch, bool) {
	left, leftName := b.left.(*nameNode)
	right, rightName := b.right.(*nameNode)
	if !leftName || !rightName {
		return ThisMatch{}, false
	}
	leftOwn, leftThis := thisPath(left.path)
	rightOwn, rightThis := thisPath(right.path)
	if leftThis == rightThis {
		return ThisMatch{}, false
	}
	row, this := left.path, rightOwn
	if leftThis {
		row, this = right.path, leftOwn
	}
	switch strings.ToLower(row[0]) {
	case "now", "node", "form", "event":
		return ThisMatch{}, false
	}
	return ThisMatch{Row: row, This: this}, true
}

// matched reports whether n is a total whose where matches the related row
// on this row's columns, so it may total a table that doesn't refer to
// this row's.
func (n *callNode) matched() bool {
	return n.via == "" && n.where != nil && len(thisMatches(n.where)) > 0
}

// vias are the vias n asks its related table's rows through, in order:
// its own, then MatchedVia when it is matched.
func (n *callNode) vias() []string {
	if n.matched() {
		return []string{n.via, MatchedVia}
	}
	return []string{n.via}
}

// MatchedTotal is one matched total an expression holds: the table it may
// total and its where's matches.
type MatchedTotal struct {
	Candidates []string
	Matches    []ThisMatch
}

// MatchedTotals lists e's totals whose where matches this row's columns.
func (e *Expr) MatchedTotals() []MatchedTotal {
	var out []MatchedTotal
	walk(e.root, func(m node) {
		if call, ok := m.(*callNode); ok && call.totalsRows() && call.matched() {
			out = append(out, MatchedTotal{Candidates: call.totalCandidates(), Matches: thisMatches(call.where)})
		}
	})
	return out
}

// DropMatches is src with the matches drop accepts taken out of the wheres
// of its totals over table, and a where left with nothing dropped too:
// once the related table refers to this row's, sum(grades.score where
// student = this.student and assignment.course = this.course) is
// sum(grades.score). changed is false when nothing is dropped.
func DropMatches(src, table string, drop func(ThisMatch) bool) (out string, changed bool, err error) {
	parsed, err := Parse(src)
	if err != nil {
		return src, false, err
	}
	walk(parsed.root, func(m node) {
		call, ok := m.(*callNode)
		if !ok || !call.totalsRows() || call.where == nil || call.via != "" {
			return
		}
		over := false
		for _, candidate := range call.totalCandidates() {
			if strings.EqualFold(candidate, table) {
				over = true
			}
		}
		if !over {
			return
		}
		kept, empty, dropped := dropMatches(call.where, drop)
		if !dropped {
			return
		}
		changed = true
		if empty {
			call.where = nil
		} else {
			call.where = kept
		}
	})
	if !changed {
		return src, false, nil
	}
	return format(parsed.root), true, nil
}

// dropMatches is n without the matches drop accepts among its conditions
// joined by and; empty when none is left.
func dropMatches(n node, drop func(ThisMatch) bool) (kept node, empty, dropped bool) {
	b, ok := n.(*binaryNode)
	if !ok {
		return n, false, false
	}
	switch b.op {
	case "and":
		left, leftEmpty, leftDropped := dropMatches(b.left, drop)
		right, rightEmpty, rightDropped := dropMatches(b.right, drop)
		switch {
		case !leftDropped && !rightDropped:
			return n, false, false
		case leftEmpty && rightEmpty:
			return nil, true, true
		case leftEmpty:
			return right, false, true
		case rightEmpty:
			return left, false, true
		}
		return &binaryNode{op: "and", left: left, right: right, pos: b.pos}, false, true
	case "=":
		if m, ok := thisMatchOf(b); ok && drop(m) {
			return nil, true, true
		}
	}
	return n, false, false
}
