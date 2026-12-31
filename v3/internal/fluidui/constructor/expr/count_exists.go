package expr

import "strings"

// Existence counts of a check's own table. A check
// sees the database as its write leaves it, so
//
//	form.status = 'Approved' and count(requests where status = 'Approved' and person.team = form.person.team) > 0
//
// counts the request being approved: once Approved it matches itself, and
// every approval is refused. A check's plain where is over the other rows
// already, and never compares the row with itself, so the intended check is
//
//	form.status = 'Approved' and (status = 'Approved' and person.team = form.person.team)
//
// RewriteExistsCount makes that rewrite.

// RewriteExistsCount rewrites src's one count of table own compared with
// > 0 or >= 1 (either way round), with a where and no via, into that
// where. ok is false when src has no such count, or more than one, or when
// a conjunct beside it reads another row's column or a function (it
// would then read the row the where reads), or when the count already
// leaves the row being written out (id != form.id).
func RewriteExistsCount(src, own string) (out string, ok bool) {
	parsed, err := Parse(src)
	if err != nil || parsed == nil || strings.TrimSpace(own) == "" {
		return src, false
	}
	var conjuncts []node
	var flatten func(n node)
	flatten = func(n node) {
		if b, isAnd := n.(*binaryNode); isAnd && b.op == "and" {
			flatten(b.left)
			flatten(b.right)
			return
		}
		conjuncts = append(conjuncts, n)
	}
	flatten(parsed.root)
	var found *binaryNode
	var call *callNode
	countLeft := false
	for _, c := range conjuncts {
		if b, left, counted := existsCount(c, own); counted {
			if found != nil {
				return src, false
			}
			found, call, countLeft = b, comparedCount(b, left), left
			continue
		}
		if readsRowsOrCalls(c) {
			return src, false
		}
	}
	if found == nil || call == nil || call.where == nil || excludesSelf(call.where) {
		return src, false
	}
	p := &parser{src: src}
	if p.lex() != nil {
		return src, false
	}
	open, close, op := -1, -1, -1
	for i, t := range p.tokens {
		if t.pos == call.pos && t.kind == tokName && open < 0 {
			open = i + 1
		}
		if t.pos == found.pos && t.kind == tokOp {
			op = i
		}
	}
	if open < 0 || op < 1 || op+1 >= len(p.tokens) || p.tokens[open].kind != tokLParen {
		return src, false
	}
	whereStart := -1
	depth := 0
	for i := open; i < len(p.tokens); i++ {
		t := p.tokens[i]
		switch {
		case t.kind == tokLParen:
			depth++
		case t.kind == tokRParen:
			depth--
		case depth == 1 && whereStart < 0 && t.kind == tokName && len(t.path) == 1 && strings.EqualFold(t.text, "where"):
			whereStart = i + 1
		}
		if depth == 0 {
			close = i
			break
		}
	}
	if close < 0 || whereStart < 0 || whereStart >= close {
		return src, false
	}
	where := strings.TrimSpace(src[p.tokens[whereStart].pos:p.tokens[close].pos])
	var start, end int
	if countLeft {
		literal := p.tokens[op+1]
		start, end = p.tokens[open-1].pos, literal.pos+len(literal.text)
	} else {
		start, end = p.tokens[op-1].pos, p.tokens[close].pos+1
	}
	if len(conjuncts) > 1 {
		where = "(" + where + ")"
	}
	return src[:start] + where + src[end:], true
}

// existsCount reports whether n is a count of own's rows compared with > 0
// or >= 1, and whether the count is on the left.
func existsCount(n node, own string) (*binaryNode, bool, bool) {
	b, ok := n.(*binaryNode)
	if !ok {
		return nil, false, false
	}
	for _, left := range []bool{true, false} {
		count, other, op := b.left, b.right, b.op
		if !left {
			count, other, op = b.right, b.left, flipped[b.op]
		}
		call := countCall(count)
		if call == nil || call.via != "" || !strings.EqualFold(call.args[0].(*nameNode).path[0], own) || len(call.args[0].(*nameNode).path) != 1 {
			continue
		}
		literal, isLiteral := other.(*literalNode)
		if !isLiteral {
			continue
		}
		number, isNumber := literal.value.(float64)
		if isNumber && (op == ">" && number == 0 || op == ">=" && number == 1) {
			return b, left, true
		}
	}
	return nil, false, false
}

// comparedCount is b's count call, on the left or the right.
func comparedCount(b *binaryNode, left bool) *callNode {
	if left {
		return countCall(b.left)
	}
	return countCall(b.right)
}

// readsRowsOrCalls reports whether n reads a column of a row by its bare
// name (or row.), or calls a function: beside an existence count, it would
// read the row the rewritten where reads, not the row being written.
func readsRowsOrCalls(n node) bool {
	reads := false
	walk(n, func(m node) {
		switch typed := m.(type) {
		case *callNode:
			reads = true
		case *nameNode:
			if len(typed.path) == 0 || !plainValueRoot(typed.path[0]) || strings.EqualFold(typed.path[0], "row") {
				reads = true
			}
		}
	})
	return reads
}
