package expr

import "slices"

// Equalities are the comparisons of two names that e requires:
// the name = name parts its top-level and joins, each as the two dotted
// names it compares. A value for which e is true has, for each, the two
// names equal as = compares them. Any other part, and anything under an
// or or a not, is left out, so a caller narrowing rows with these keeps
// every row e could pass, provided it compares the two values with
// EqualityHolds, as = does: Go's == would drop a row whose 7 is the
// number in one table and the text "7" in another.
func (e *Expr) Equalities() [][2][]string {
	if e == nil {
		return nil
	}
	var found [][2][]string
	var walk func(n node)
	walk = func(n node) {
		b, ok := n.(*binaryNode)
		if !ok {
			return
		}
		switch b.op {
		case "and":
			walk(b.left)
			walk(b.right)
		case "=":
			left, leftName := b.left.(*nameNode)
			right, rightName := b.right.(*nameNode)
			if leftName && rightName {
				found = append(found, [2][]string{slices.Clone(left.path), slices.Clone(right.path)})
			}
		}
	}
	walk(e.root)
	return found
}

// EqualityHolds reports whether left = right is true, as an expression
// compares them: a number and text that reads as it are equal, as are
// empty text and null, and a Named matches its value or a name of it.
func EqualityHolds(left, right any) bool {
	return equality("=", plainOperand(left), plainOperand(right))
}

// plainOperand is a value as operand gives it to =.
func plainOperand(value any) any {
	if named, isNamed := value.(Named); isNamed {
		return Named{Value: normalise(named.Value), Names: named.Names}
	}
	return normalise(value)
}
