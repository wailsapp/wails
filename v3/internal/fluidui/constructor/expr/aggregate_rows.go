package expr

import (
	"fmt"
	"strings"
)

// Filtered and computed totals. A total over a related table's rows
// can keep only some of them, name which reference column links them when
// the table has two to this one, and total an expression of each row:
//
//	count(deals where stage = 'Won')          the won deals of this contact
//	sum(deals.value where stage != 'Lost')    their value, lost deals left out
//	sum(lines.qty * lines.unit_price)         an invoice's lines, priced
//	count(deals via owner)                    deals whose owner is this person
//	sum(deals.value via owner where stage = 'Won')
//
// Inside such a total a name reads the related row: its columns by name
// (stage) or through the table's name (deals.stage), and the table's name
// alone is the row itself, so count(deals where …) counts rows. A name the
// related row doesn't have reads the outer row's, or now, as anywhere else.
//
// The caller's Env resolves [RowsRoot, table, via] to the related rows, one
// Env each, and its TypeEnv [RowRoot, table, via, name…] to a related row's
// name's type: via is "" when the total names none. A related table the Env
// doesn't resolve is a NameError on its name, with Table and Via set.

// RowsRoot starts the path an Env resolves to a related table's Rows.
const RowsRoot = "\x00rows"

// RowRoot starts the path a TypeEnv resolves to a related row's name's
// type; [RowRoot, table, via] alone says whether table is related here.
const RowRoot = "\x00row"

// Rows is a related table's rows, each the Env of one row, for a filtered
// or computed total.
type Rows []Env

// totalClauses reads a total's via and where clauses after its one
// argument, in either order.
func (p *parser) totalClauses(call *callNode) error {
	for {
		t := p.peek()
		if t.kind != tokName || len(t.path) != 1 || strings.HasPrefix(t.text, "${") {
			return nil
		}
		clause := strings.ToLower(t.text)
		if clause != "where" && clause != "via" {
			return nil
		}
		if !aggregateFunctions[call.fn] || call.fn == "streak" || len(call.args) != 1 {
			return &Error{Pos: t.pos, Msg: fmt.Sprintf("%s goes inside a total of one related table, such as count(deals %s …)", clause, clause)}
		}
		p.next()
		switch clause {
		case "via":
			if call.via != "" {
				return &Error{Pos: t.pos, Msg: "a total names one reference column with via"}
			}
			column := p.next()
			if column.kind != tokName || len(column.path) != 1 || strings.HasPrefix(column.text, "${") {
				return &Error{Pos: column.pos, Msg: fmt.Sprintf("via names the related table's reference column, such as count(deals via owner); found %s", column.describe())}
			}
			call.via, call.viaPos = column.path[0], column.pos
		case "where":
			if call.where != nil {
				return &Error{Pos: t.pos, Msg: "a total has one where; join its conditions with and"}
			}
			where, err := p.expr()
			if err != nil {
				return err
			}
			call.where = where
		}
	}
}

// totalsRows reports whether n totals a related table's rows one by one:
// it has a where or via, or its one argument is more than a name.
func (n *callNode) totalsRows() bool {
	if !aggregateFunctions[n.fn] || n.fn == "streak" || len(n.args) != 1 {
		return false
	}
	if n.where != nil || n.via != "" {
		return true
	}
	_, isName := n.args[0].(*nameNode)
	return !isName
}

// totalCandidates are the names whose first part may be the related table
// n totals, in order, each once: its argument's name, or the dotted names
// its expression reads.
func (n *callNode) totalCandidates() []string {
	if name, ok := n.args[0].(*nameNode); ok {
		return []string{name.path[0]}
	}
	var out []string
	seen := map[string]bool{}
	walk(n.args[0], func(m node) {
		name, ok := m.(*nameNode)
		if !ok || len(name.path) < 2 {
			return
		}
		first := strings.ToLower(name.path[0])
		if first == "now" || first == "node" || first == "row" || first == ThisRoot || seen[first] {
			return
		}
		seen[first] = true
		out = append(out, name.path[0])
	})
	return out
}

// relatedRows finds the related table n totals, the via it was found
// through, and its rows. found is false
// when no candidate is one, which is an error with a where or via and
// otherwise means n totals plain values.
func (n *callNode) relatedRows(env Env) (table, via string, rows Rows, found bool, err error) {
	candidates := n.totalCandidates()
	for _, via := range n.vias() { // a matched total's table last (matched_totals.go)
		for _, candidate := range candidates {
			value, ok := env([]string{RowsRoot, candidate, via})
			if !ok {
				continue
			}
			rows, isRows := value.(Rows)
			if !isRows {
				continue
			}
			return candidate, via, rows, true, nil
		}
	}
	if n.where == nil && n.via == "" {
		return "", "", nil, false, nil
	}
	return "", "", nil, false, n.unknownTable(candidates)
}

// unknownTable is the error for a total whose where or via reads no related
// table.
func (n *callNode) unknownTable(candidates []string) error {
	if len(candidates) == 0 {
		return &Error{Pos: n.pos, Msg: fmt.Sprintf("%s with where or via totals a related table's rows, such as %s(deals.value where stage = 'Won')", n.fn, n.fn)}
	}
	pos := n.pos
	walk(n.args[0], func(m node) {
		if name, ok := m.(*nameNode); ok && pos == n.pos && strings.EqualFold(name.path[0], candidates[0]) {
			pos = name.pos
		}
	})
	return &NameError{Name: candidates[0], Pos: pos, Table: candidates[0], Via: n.via}
}

// rowEnv reads names inside a total over table: the related row first,
// then outer. A match's related-row side (rowSides, matched_unresolved.go)
// is the related row's alone: one the row doesn't read is null, never
// outer's.
func rowEnv(table string, row, outer Env, rowSides map[string]bool) Env {
	return func(path []string) (any, bool) {
		if strings.EqualFold(path[0], table) {
			if len(path) == 1 {
				return row([]string{"id"}) // the row itself: counted by its id
			}
			return row(path[1:])
		}
		if own, ok := thisPath(path); ok {
			return outer(own) // this.<column>: the row the total belongs to (name_uses.go)
		}
		if value, ok := row(path); ok {
			return value, true
		}
		if rowSides[sideKey(path)] {
			return nil, true
		}
		return outer(path)
	}
}

// evalRowsTotal is a filtered or computed total. handled is false when n's
// expression reads no related table, so it totals plain values.
func (n *callNode) evalRowsTotal(env Env) (value any, handled bool, err error) {
	table, via, rows, found, err := n.relatedRows(env)
	if err != nil {
		return nil, true, err
	}
	if !found {
		return nil, false, nil
	}
	if len(rows) > 0 {
		if err := n.evalMatches(table, via, rows); err != nil { // matched_unresolved.go
			return nil, true, err
		}
	}
	values := make([]any, 0, len(rows))
	sides := n.rowSides()
	for _, row := range rows {
		read := rowEnv(table, row, env, sides)
		if n.where != nil {
			keep, err := n.where.eval(read)
			if err != nil {
				return nil, true, n.inTable(err, table)
			}
			if !Truthy(keep) {
				continue
			}
		}
		value, err := n.args[0].eval(read)
		if err != nil {
			return nil, true, n.inTable(err, table)
		}
		values = append(values, value)
	}
	total, err := n.total(values)
	return total, true, err
}

// inTable marks a NameError from inside a total over table with the table.
func (n *callNode) inTable(err error, table string, via ...string) error {
	if nameErr, ok := err.(*NameError); ok && nameErr.Table == "" {
		nameErr.Table, nameErr.Via = table, n.via
		if len(via) == 1 {
			nameErr.Via = via[0] // MatchedVia for a matched total (matched_totals.go)
		}
	}
	return err
}

// rowTypes reads names' types inside a total over table: the related row's
// first, then outer's.
func rowTypes(table, via string, types TypeEnv) TypeEnv {
	inner := func(path []string) (Type, bool) {
		return types(append([]string{RowRoot, table, via}, path...))
	}
	return func(path []string) (Type, bool) {
		if strings.EqualFold(path[0], table) {
			if len(path) == 1 {
				return NumberType, true // the row, by its id
			}
			return inner(path[1:])
		}
		if own, ok := thisPath(path); ok {
			return types(own)
		}
		if t, ok := inner(path); ok {
			return t, true
		}
		return types(path)
	}
}

// checkRowsTotal checks a filtered or computed total. handled is false when
// its expression reads no related table.
func (n *callNode) checkRowsTotal(types TypeEnv) (t Type, handled bool, err error) {
	candidates := n.totalCandidates()
	table, via := "", n.via
	for _, try := range n.vias() { // a matched total's table last (matched_totals.go)
		for _, candidate := range candidates {
			if _, ok := types([]string{RowRoot, candidate, try}); ok {
				table, via = candidate, try
				break
			}
		}
		if table != "" {
			break
		}
	}
	if table == "" {
		if n.where == nil && n.via == "" {
			return Any, false, nil
		}
		return Any, true, n.unknownTable(candidates)
	}
	read := rowTypes(table, via, types)
	if n.where != nil {
		if _, err := n.where.check(read); err != nil {
			return Any, true, n.inTable(err, table, via)
		}
		if err := n.checkMatches(table, via, types); err != nil { // matched_unresolved.go
			return Any, true, err
		}
	}
	value, err := n.args[0].check(read)
	if err != nil {
		return Any, true, n.inTable(err, table, via)
	}
	if t, handled, err := n.checkDateTotal(value, sourceOf(n.args[0])); handled { // min and max of dates (aggregate_dates.go)
		return t, true, err
	}
	if n.fn != "count" && value != Any && value != NumberType {
		return Any, true, &Error{Pos: n.pos, Msg: fmt.Sprintf("%s needs numbers, and %s is %s", n.fn, sourceOf(n.args[0]), value)}
	}
	return NumberType, true, nil
}

// Total is a filtered or computed total an expression holds, for callers
// that check the cells it reads (Totals).
type Total struct {
	// Candidates are the names that may be its related table, in order.
	Candidates []string
	// Via is the reference column it names, or "".
	Via string
	// Names are the dotted names its value and where read, as written.
	Names [][]string
	// Matched reports that its where matches this row's columns, so it may
	// total a table that doesn't refer to this row's (matched_totals.go).
	Matched bool
}

// Totals lists e's filtered and computed totals, and the names e reads
// outside them, each once.
func (e *Expr) Totals() (totals []Total, outside [][]string) {
	inside := map[node]bool{}
	walk(e.root, func(m node) {
		call, ok := m.(*callNode)
		if !ok || !call.totalsRows() {
			return
		}
		total := Total{Candidates: call.totalCandidates(), Via: call.via, Matched: call.matched()}
		seen := map[string]bool{}
		add := func(m node) {
			inside[m] = true
			if name, ok := m.(*nameNode); ok {
				if key := strings.Join(name.path, "."); !seen[key] {
					seen[key] = true
					total.Names = append(total.Names, name.path)
				}
			}
		}
		walk(call.args[0], add)
		if call.where != nil {
			walk(call.where, add)
		}
		totals = append(totals, total)
	})
	seen := map[string]bool{}
	walk(e.root, func(m node) {
		name, ok := m.(*nameNode)
		if !ok || inside[m] {
			return
		}
		if key := strings.Join(name.path, "."); !seen[key] {
			seen[key] = true
			outside = append(outside, name.path)
		}
	})
	return totals, outside
}

// InsertVia is src with "via column" written into the total whose argument
// reads the name at pos, before its where or its closing parenthesis:
// count(deals) becomes count(deals via owner). ok is false when there is
// no such total, or it names one already.
func InsertVia(src string, pos int, column string) (out string, ok bool) {
	parsed, err := Parse(src)
	if err != nil {
		return src, false
	}
	// The innermost total whose argument reads the name: walk visits a total
	// before the totals inside it.
	var total *callNode
	walk(parsed.root, func(m node) {
		call, isCall := m.(*callNode)
		if !isCall || !aggregateFunctions[call.fn] || call.fn == "streak" || len(call.args) != 1 {
			return
		}
		walk(call.args[0], func(inner node) {
			if name, isName := inner.(*nameNode); isName && name.pos == pos {
				total = call
			}
		})
	})
	if total == nil || total.via != "" {
		return src, false
	}
	p := &parser{src: src}
	if p.lex() != nil {
		return src, false
	}
	open := -1
	for i, t := range p.tokens {
		if t.kind == tokName && t.pos == total.pos {
			open = i + 1
			break
		}
	}
	if open < 0 || open >= len(p.tokens) || p.tokens[open].kind != tokLParen {
		return src, false
	}
	depth := 0
	for _, t := range p.tokens[open:] {
		switch {
		case t.kind == tokLParen:
			depth++
		case t.kind == tokRParen:
			depth--
			if depth == 0 {
				return strings.TrimRight(src[:t.pos], " ") + " via " + column + src[t.pos:], true
			}
		case depth == 1 && t.kind == tokName && len(t.path) == 1 && !strings.HasPrefix(t.text, "${") && strings.EqualFold(t.text, "where"):
			return strings.TrimRight(src[:t.pos], " ") + " via " + column + " " + src[t.pos:], true
		case t.kind == tokEOF:
			return src, false
		}
	}
	return src, false
}
