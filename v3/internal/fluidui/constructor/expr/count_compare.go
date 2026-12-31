package expr

import (
	"slices"
	"sort"
	"strings"
)

// Counts compared with a limit, and the rows a total reads.
//
// A check sees the database as its write leaves it, so a count of the
// check's own table counts the row being written (constructor's
// checks_related.go): count(attendees where …) >= capacity refuses the
// last place. CountComparisons finds each count compared with a value, for
// the warning that says so and its fix (WithoutEquals), and
// RewriteOwnCountVia turns an agent's natural count(attendees via session
// …) >= session.capacity, on the attendees table's own check, into the
// form checks read. TotalFilters lists each total with the equalities its
// where requires, so a host reads only the rows a total could count.

// CountComparison is a count compared with another value.
type CountComparison struct {
	// Op is the comparison read with the count on the left: ">", ">=",
	// "<" or "<=". OpText is the operator as written, at OpPos.
	Op, OpText string
	OpPos      int
	// Table is the name the count's argument starts with, the table it
	// counts; Via the reference column it names, if any.
	Table, Via string
	// Other is the dotted name the count is compared with, when it is one;
	// Number the number, when it is a number.
	Other    []string
	Number   float64
	IsNumber bool
	// Counted are the text values the count's where requires a column to
	// equal (status = 'Booked'), in order.
	Counted []string
	// ExcludesSelf is whether the count's where leaves the row being
	// written out: id != form.id (or this.id).
	ExcludesSelf bool
}

// flipped is op with its sides swapped: a < count is count > a.
var flipped = map[string]string{">": "<", ">=": "<=", "<": ">", "<=": ">="}

// CountComparisons lists e's counts compared with another value by >, >=,
// < or <=, in source order.
func (e *Expr) CountComparisons() []CountComparison {
	if e == nil {
		return nil
	}
	var out []CountComparison
	walk(e.root, func(m node) {
		b, ok := m.(*binaryNode)
		if !ok || flipped[b.op] == "" {
			return
		}
		call, other, op := countCall(b.left), b.right, b.op
		if call == nil {
			call, other, op = countCall(b.right), b.left, flipped[b.op]
		}
		if call == nil {
			return
		}
		name, _ := call.args[0].(*nameNode)
		c := CountComparison{Op: op, OpText: b.op, OpPos: b.pos, Table: name.path[0], Via: call.via, Counted: countedValues(call.where), ExcludesSelf: excludesSelf(call.where)}
		switch side := other.(type) {
		case *nameNode:
			c.Other = slices.Clone(side.path)
		case *literalNode:
			c.Number, c.IsNumber = side.value.(float64)
		}
		out = append(out, c)
	})
	return out
}

// countCall is n when it counts a table's rows: count(t) or count(t where
// …), its argument a name that isn't a plain value; else nil.
func countCall(n node) *callNode {
	call, ok := n.(*callNode)
	if !ok || call.fn != "count" || len(call.args) != 1 {
		return nil
	}
	name, ok := call.args[0].(*nameNode)
	if !ok || plainValueRoot(name.path[0]) {
		return nil
	}
	return call
}

// countedValues are the text values where requires a name to equal.
func countedValues(where node) []string {
	var out []string
	var visit func(n node)
	visit = func(n node) {
		b, ok := n.(*binaryNode)
		if !ok {
			return
		}
		switch b.op {
		case "and":
			visit(b.left)
			visit(b.right)
		case "=":
			for _, sides := range [][2]node{{b.left, b.right}, {b.right, b.left}} {
				if _, isName := sides[0].(*nameNode); !isName {
					continue
				}
				if literal, ok := sides[1].(*literalNode); ok && literal.text {
					if text, ok := literal.value.(string); ok {
						out = append(out, text)
						break
					}
				}
			}
		}
	}
	if where != nil {
		visit(where)
	}
	return out
}

// excludesSelf reports whether where requires id != form.id (or this.id),
// among the conditions it ands.
func excludesSelf(where node) bool {
	b, ok := where.(*binaryNode)
	if !ok {
		return false
	}
	switch b.op {
	case "and":
		return excludesSelf(b.left) || excludesSelf(b.right)
	case "!=":
		left, _ := b.left.(*nameNode)
		right, _ := b.right.(*nameNode)
		if left == nil || right == nil {
			return false
		}
		for _, sides := range [][2]*nameNode{{left, right}, {right, left}} {
			own, form := sides[0].path, sides[1].path
			if len(own) == 2 && strings.EqualFold(own[0], "row") {
				own = own[1:]
			}
			if len(own) == 1 && strings.EqualFold(own[0], "id") && len(form) == 2 && strings.EqualFold(form[1], "id") && (strings.EqualFold(form[0], "form") || strings.EqualFold(form[0], ThisRoot)) {
				return true
			}
		}
	}
	return false
}

// WithoutEquals is src with the comparison at c written strictly: >= as >,
// <= as <. Unchanged when it already is.
func WithoutEquals(src string, c CountComparison) string {
	if !strings.HasSuffix(c.OpText, "=") || c.OpPos < 0 || c.OpPos+len(c.OpText) > len(src) || src[c.OpPos:c.OpPos+len(c.OpText)] != c.OpText {
		return src
	}
	return src[:c.OpPos] + strings.TrimSuffix(c.OpText, "=") + src[c.OpPos+len(c.OpText):]
}

// sourceEdit replaces src[at:end] with text.
type sourceEdit struct {
	at, end int
	text    string
}

func applyEdits(src string, edits []sourceEdit) string {
	sort.SliceStable(edits, func(i, j int) bool { return edits[i].at > edits[j].at })
	for _, edit := range edits {
		src = src[:edit.at] + edit.text + src[edit.end:]
	}
	return src
}

// RewriteOwnCountVia rewrites the one count of table own that names via
// one of own's reference columns (isReference), which a check of own reads
// as no rows, into the form a check reads: the rows sharing the row being
// written's reference, named in the where. Outside the count, a name read
// through that reference reads the row being written's (this.), and a >=
// or <= with the count becomes strict, since the count includes the row
// being written, unless its where leaves that row out (id != this.id):
//
//	count(attendees via session where status = 'Booked') >= session.capacity
//	count(attendees where session = this.session and status = 'Booked') > this.session.capacity
//
// ok is false when src has no such count, or more than one.
func RewriteOwnCountVia(src, own string, isReference func(column string) bool) (out string, ok bool) {
	parsed, err := Parse(src)
	if err != nil {
		return src, false
	}
	var found *callNode
	several := false
	walk(parsed.root, func(m node) {
		call := countCall(m)
		if call == nil || call.via == "" || !strings.EqualFold(call.args[0].(*nameNode).path[0], own) || !isReference(call.via) {
			return
		}
		if found != nil {
			several = true
		}
		found = call
	})
	if found == nil || several {
		return src, false
	}
	p := &parser{src: src}
	if p.lex() != nil {
		return src, false
	}
	open, viaKeyword, whereKeyword, close := -1, -1, -1, -1
	for i, t := range p.tokens {
		if t.pos == found.pos && t.kind == tokName {
			open = i + 1
			break
		}
	}
	if open < 0 || open >= len(p.tokens) || p.tokens[open].kind != tokLParen {
		return src, false
	}
	depth := 0
	for i := open; i < len(p.tokens); i++ {
		t := p.tokens[i]
		switch {
		case t.kind == tokLParen:
			depth++
		case t.kind == tokRParen:
			depth--
		case depth == 1 && t.kind == tokName && len(t.path) == 1 && strings.EqualFold(t.text, "via") && i+1 < len(p.tokens) && p.tokens[i+1].pos == found.viaPos:
			viaKeyword = i
		case depth == 1 && t.kind == tokName && len(t.path) == 1 && strings.EqualFold(t.text, "where"):
			whereKeyword = i
		}
		if depth == 0 {
			close = i
			break
		}
	}
	if viaKeyword < 0 || close < 0 {
		return src, false
	}
	via := found.via
	share := via + " = " + ThisRoot + "." + via
	viaStart := p.tokens[viaKeyword].pos
	viaEnd := found.viaPos + len(p.tokens[viaKeyword+1].text)
	for viaStart > 0 && src[viaStart-1] == ' ' {
		viaStart--
	}
	edits := []sourceEdit{{at: viaStart, end: viaEnd}}
	if whereKeyword >= 0 && whereKeyword+1 < close {
		first := p.tokens[whereKeyword+1].pos
		if b, isBinary := found.where.(*binaryNode); isBinary && b.op == "or" {
			edits = append(edits, sourceEdit{at: first, end: first, text: share + " and ("}, sourceEdit{at: p.tokens[close].pos, end: p.tokens[close].pos, text: ")"})
		} else {
			edits = append(edits, sourceEdit{at: first, end: first, text: share + " and "})
		}
	} else {
		edits = append(edits, sourceEdit{at: p.tokens[close].pos, end: p.tokens[close].pos, text: " where " + share})
	}
	start, end := p.tokens[open-1].pos, p.tokens[close].pos
	// A name inside another total's rows reads that total's row first
	// (rowEnv), so it stays as written.
	inOtherTotal := map[node]bool{}
	walk(parsed.root, func(m node) {
		if call, isCall := m.(*callNode); isCall && call != found && call.totalsRows() {
			walk(call.args[0], func(inner node) { inOtherTotal[inner] = true })
			if call.where != nil {
				walk(call.where, func(inner node) { inOtherTotal[inner] = true })
			}
		}
	})
	walk(parsed.root, func(m node) {
		name, ok := m.(*nameNode)
		if !ok || inOtherTotal[m] || name.pos >= start && name.pos <= end || len(name.path) < 2 || !strings.EqualFold(name.path[0], via) {
			return
		}
		edits = append(edits, sourceEdit{at: name.pos, end: name.pos, text: ThisRoot + "."})
	})
	for _, c := range parsed.CountComparisons() {
		if c.OpPos > end || c.OpPos < start {
			// A count whose where leaves the row being written out does not count
			// it, so its comparison stays as it was.
			if strings.HasSuffix(c.OpText, "=") && strings.EqualFold(c.Table, own) && c.Via != "" && !c.ExcludesSelf {
				edits = append(edits, sourceEdit{at: c.OpPos, end: c.OpPos + len(c.OpText), text: strings.TrimSuffix(c.OpText, "=")})
			}
		}
	}
	out = applyEdits(src, edits)
	if _, err := Parse(out); err != nil {
		return src, false
	}
	return out, true
}

// TotalFilter is one total of an expression: the names that may be the
// table it totals (Candidates, in order), its via, and the equalities of
// two names its where requires (Equalities, as Equalities gives them).
// Plain is a total of one name with no where (count(t), sum(t.qty)).
// Nested is a total inside another's argument or where, whose rows belong
// to the outer total's rows.
type TotalFilter struct {
	Candidates []string
	Via        string
	Plain      bool
	Nested     bool
	Equalities [][2][]string
	// Values are its where's name = literal parts (ValueEqualities).
	Values []ValueEquality
}

// TotalFilters lists e's totals over a table's rows: filtered and computed
// totals, and plain totals of one name that isn't a plain value.
func (e *Expr) TotalFilters() []TotalFilter {
	if e == nil {
		return nil
	}
	var out []TotalFilter
	var visit func(n node, nested bool)
	visit = func(n node, nested bool) {
		switch typed := n.(type) {
		case *unaryNode:
			visit(typed.operand, nested)
		case *binaryNode:
			visit(typed.left, nested)
			visit(typed.right, nested)
		case *callNode:
			inner := nested
			if aggregateFunctions[typed.fn] && len(typed.args) == 1 {
				if typed.totalsRows() {
					total := TotalFilter{Candidates: typed.totalCandidates(), Via: typed.via, Nested: nested}
					if typed.where != nil {
						total.Equalities = (&Expr{root: typed.where}).Equalities()
						total.Values = totalValueEqualities(typed.where)
					}
					out = append(out, total)
					inner = true
				} else if name, ok := typed.args[0].(*nameNode); ok && !plainValueRoot(name.path[0]) {
					out = append(out, TotalFilter{Candidates: []string{name.path[0]}, Plain: true, Nested: nested})
					inner = true
				}
			}
			for _, arg := range typed.args {
				visit(arg, inner)
			}
			if typed.where != nil {
				visit(typed.where, inner)
			}
		}
	}
	visit(e.root, false)
	return out
}
