package expr

import (
	"slices"
	"strings"
)

// Where an expression reads each name. Inside a filtered or
// computed total a bare name reads the related row first, so renaming a
// column, or one of its choices, has to know which totals a name sits in to
// tell deals.stage from this row's stage:
//
//	count(deals where stage = 'Won')        stage is the deal's
//	count(deals where region = this.region) region, then this row's region
//
// A NameUse is one name read once, with the totals around it, outermost
// first; the caller resolves which table each total reads, as its Env does.

// TotalScope is one filtered or computed total a name is read inside.
type TotalScope struct {
	// Candidates are the names that may be its related table, in order
	// (the first its Env resolves is the one it totals).
	Candidates []string
	// Via is the reference column it names, or "".
	Via string
	// Matched reports that its where matches this row's columns, so it may
	// total a table that doesn't refer to this row's (matched_totals.go).
	Matched bool
}

// NameUse is one name an expression reads.
type NameUse struct {
	Path []string
	// Pos is where the name starts in the source.
	Pos int
	// Totals are the filtered or computed totals the name is read inside,
	// outermost first; none outside every total.
	Totals []TotalScope
	// Via reports that the name is the innermost total's via column.
	Via bool
	// Table reports that the name reads a table's column whole, every row
	// of it, whether or not that table relates to the row: workdays'
	// holidays, workdays(starts_on, ends_on, 'Mon-Fri', holidays.on), whose
	// Env resolves [TableRoot, table, column]. Its Path is the
	// table, then the column.
	Table bool
}

// ThisRoot starts a name that reads the row a total belongs to, from
// inside the total: count(deals where region = this.region).
const ThisRoot = "this"

// thisPath is path without its this. when it reads the row a total belongs
// to.
func thisPath(path []string) ([]string, bool) {
	if len(path) >= 2 && strings.EqualFold(path[0], ThisRoot) {
		return path[1:], true
	}
	return path, false
}

// Uses lists every name e reads, in source order, each where it reads it.
func (e *Expr) Uses() []NameUse {
	var out []NameUse
	walkUses(e.root, nil, func(use NameUse) { out = append(out, use) })
	slices.SortStableFunc(out, func(a, b NameUse) int { return a.Pos - b.Pos })
	return out
}

// walkUses calls visit for each name under n, inside totals.
func walkUses(n node, totals []TotalScope, visit func(NameUse)) {
	switch typed := n.(type) {
	case *nameNode:
		visit(NameUse{Path: typed.path, Pos: typed.pos, Totals: totals})
	case *unaryNode:
		walkUses(typed.operand, totals, visit)
	case *binaryNode:
		walkUses(typed.left, totals, visit)
		walkUses(typed.right, totals, visit)
	case *callNode:
		if !typed.totalsRows() {
			for i, arg := range typed.args {
				if name, ok := arg.(*nameNode); ok && typed.readsTableWhole(i) && len(name.path) == 2 {
					visit(NameUse{Path: name.path, Pos: name.pos, Totals: totals, Table: true})
					continue
				}
				walkUses(arg, totals, visit)
			}
			return
		}
		inside := append(slices.Clone(totals), TotalScope{Candidates: typed.totalCandidates(), Via: typed.via, Matched: typed.matched()})
		walkUses(typed.args[0], inside, visit)
		if typed.via != "" {
			visit(NameUse{Path: []string{typed.via}, Pos: typed.viaPos, Totals: inside, Via: true})
		}
		if typed.where != nil {
			walkUses(typed.where, inside, visit)
		}
	}
}

// RewriteUses is Rewrite that knows where each name is read: rename gets
// each name with the totals around it, and returns its new text or false
// to keep it. src that doesn't parse is rewritten name by name as Rewrite
// does, every name outside any total.
func RewriteUses(src string, rename func(use NameUse) (text string, ok bool)) (string, error) {
	parsed, err := Parse(src)
	if err != nil {
		return Rewrite(src, func(path []string) (string, bool) { return rename(NameUse{Path: path}) })
	}
	lengths, err := tokenLengths(src)
	if err != nil {
		return src, err
	}
	type edit struct {
		pos, end int
		text     string
	}
	var edits []edit
	walkUses(parsed.root, nil, func(use NameUse) {
		size, ok := lengths[use.Pos]
		if !ok {
			return
		}
		if text, ok := rename(use); ok {
			edits = append(edits, edit{use.Pos, use.Pos + size, text})
		}
	})
	if len(edits) == 0 {
		return src, nil
	}
	slices.SortFunc(edits, func(a, b edit) int { return a.pos - b.pos })
	var b strings.Builder
	last := 0
	for _, e := range edits {
		if e.pos < last {
			continue
		}
		b.WriteString(src[last:e.pos])
		b.WriteString(e.text)
		last = e.end
	}
	b.WriteString(src[last:])
	return b.String(), nil
}

// tokenLengths is the length of each name token in src, by where it
// starts.
func tokenLengths(src string) (map[int]int, error) {
	p := &parser{src: src}
	if err := p.lex(); err != nil {
		return nil, err
	}
	out := map[int]int{}
	for _, t := range p.tokens {
		if t.kind == tokName {
			out[t.pos] = len(t.text)
		}
	}
	return out, nil
}

// RewriteComparedUses is RewriteCompared that knows where each compared
// name is read (NameUse): a choice of deals.stage renamed inside
// count(deals where stage = 'Won') is the deal's stage, and this row's
// stage beside it is another column's.
func RewriteComparedUses(src string, compared func(use NameUse) bool, replace func(text string) (string, bool)) (out string, changed bool, err error) {
	parsed, err := Parse(src)
	if err != nil {
		return src, false, err
	}
	accepted := map[int]bool{}
	walkUses(parsed.root, nil, func(use NameUse) {
		if compared(use) {
			accepted[use.Pos] = true
		}
	})
	return rewriteCompared(src, parsed, func(name *nameNode) bool { return accepted[name.pos] }, replace)
}

// ThisPathOf is path without its this. when it reads the row a total
// belongs to, for callers that resolve names as a total's Env does.
func ThisPathOf(path []string) ([]string, bool) { return thisPath(path) }

// Comparison is a name compared, with = or !=, against a text literal:
// contact = 'Ada Lovelace'. Pos and End are where the literal's quotes
// start and end in the source.
type Comparison struct {
	Use      NameUse
	Text     string
	Pos, End int
}

// Comparisons lists e's comparisons of a name with a text literal, each
// where its name is read (inside totals too), in source order.
func (e *Expr) Comparisons() []Comparison {
	var out []Comparison
	var visit func(n node, totals []TotalScope)
	visit = func(n node, totals []TotalScope) {
		switch typed := n.(type) {
		case *unaryNode:
			visit(typed.operand, totals)
		case *binaryNode:
			if typed.op == "=" || typed.op == "!=" {
				for _, sides := range [][2]node{{typed.left, typed.right}, {typed.right, typed.left}} {
					name, isName := sides[0].(*nameNode)
					literal, isLiteral := sides[1].(*literalNode)
					if isName && isLiteral && literal.text && literal.end > literal.pos {
						text, _ := literal.value.(string)
						out = append(out, Comparison{Use: NameUse{Path: name.path, Pos: name.pos, Totals: totals}, Text: text, Pos: literal.pos, End: literal.end})
					}
				}
			}
			visit(typed.left, totals)
			visit(typed.right, totals)
		case *callNode:
			if !typed.totalsRows() {
				for _, arg := range typed.args {
					visit(arg, totals)
				}
				return
			}
			inside := append(slices.Clone(totals), TotalScope{Candidates: typed.totalCandidates(), Via: typed.via, Matched: typed.matched()})
			visit(typed.args[0], inside)
			if typed.where != nil {
				visit(typed.where, inside)
			}
		}
	}
	visit(e.root, nil)
	slices.SortStableFunc(out, func(a, b Comparison) int { return a.Pos - b.Pos })
	return out
}
