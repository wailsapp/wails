package expr

import "slices"

// NumberBound is e read as one comparison of a name with a number:
// form.qty <= 0, or 0 >= form.qty, gives the path, the operator as if the
// name were on the left ("<="), and the number. ok is false for anything
// else: two comparisons, an and, a name compared with a name or text.
func (e *Expr) NumberBound() (path []string, op string, number float64, ok bool) {
	if e == nil {
		return nil, "", 0, false
	}
	b, isBinary := e.root.(*binaryNode)
	if !isBinary {
		return nil, "", 0, false
	}
	flipped := map[string]string{"<": ">", "<=": ">=", ">": "<", ">=": "<="}
	if _, compares := flipped[b.op]; !compares {
		return nil, "", 0, false
	}
	if name, isName := b.left.(*nameNode); isName {
		if n, isNumber := numberLiteral(b.right); isNumber {
			return slices.Clone(name.path), b.op, n, true
		}
	}
	if name, isName := b.right.(*nameNode); isName {
		if n, isNumber := numberLiteral(b.left); isNumber {
			return slices.Clone(name.path), flipped[b.op], n, true
		}
	}
	return nil, "", 0, false
}

// numberLiteral is n's value when it is a number, or a minus before one.
func numberLiteral(n node) (float64, bool) {
	switch typed := n.(type) {
	case *literalNode:
		number, ok := typed.value.(float64)
		return number, ok && !typed.text
	case *unaryNode:
		if typed.op == "-" {
			number, ok := numberLiteral(typed.operand)
			return -number, ok
		}
	}
	return 0, false
}
