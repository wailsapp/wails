package expr

import "slices"

// What a where says about a row without its date. The first
// guard-date fix put the date in front of a where (last_done and (…)) only
// when the date sat under ands, on a side of an ordering, so a where that
// read it under or, not, if, = or != had no fix. EmptyDateTruth works out,
// from the where alone, whether a row whose date is empty always fails it,
// always passes it, or may go either way (the rest of the where decides):
//
//   - an empty value passes no ordering, so days(last_done, now.date) > 30
//     fails it;
//   - null equals only null, so days(last_done, now.date) = 3 fails it and
//     days(last_done, now.date) != 3 passes it;
//   - not, and, or and if(…) follow their parts, as they run;
//   - anything else (another column, a function) may go either way.
//
// A where that always fails such a row is guarded with last_done and (…),
// and one that always passes it with not last_done or (…): neither changes
// which rows match. One that may go either way gets no fix, as either guard
// would.

// EmptyTruth is what a condition is for a row whose date is empty.
type EmptyTruth int

const (
	// EmptyEither: the rest of the condition decides.
	EmptyEither EmptyTruth = iota
	// EmptyFails: the condition is false.
	EmptyFails
	// EmptyPasses: the condition is true.
	EmptyPasses
)

// EmptyDateTruth is what e, a condition, is for a row whose path is empty.
func (e *Expr) EmptyDateTruth(path []string) EmptyTruth {
	if e == nil || e.root == nil {
		return EmptyEither
	}
	return emptyTruth(e.root, path)
}

// emptyTruth is what condition n is when path is empty.
func emptyTruth(n node, path []string) EmptyTruth {
	switch typed := n.(type) {
	case *nameNode:
		if pathGuarded(typed.path, [][]string{path}) {
			return EmptyFails // empty reads as no
		}
	case *literalNode:
		if typed.text {
			return EmptyEither
		}
		if Truthy(typed.value) {
			return EmptyPasses
		}
		return EmptyFails
	case *unaryNode:
		if typed.op == "not" {
			switch emptyTruth(typed.operand, path) {
			case EmptyFails:
				return EmptyPasses
			case EmptyPasses:
				return EmptyFails
			}
		}
	case *binaryNode:
		switch typed.op {
		case "and":
			left, right := emptyTruth(typed.left, path), emptyTruth(typed.right, path)
			if left == EmptyFails || right == EmptyFails {
				return EmptyFails
			}
			if left == EmptyPasses && right == EmptyPasses {
				return EmptyPasses
			}
		case "or":
			left, right := emptyTruth(typed.left, path), emptyTruth(typed.right, path)
			if left == EmptyPasses || right == EmptyPasses {
				return EmptyPasses
			}
			if left == EmptyFails && right == EmptyFails {
				return EmptyFails
			}
		case "<", "<=", ">", ">=":
			if emptyValue(typed.left, path) || emptyValue(typed.right, path) {
				return EmptyFails
			}
		case "=", "!=":
			return emptyEquality(typed, path)
		}
	case *callNode:
		if typed.fn == "if" && len(typed.args) == 3 {
			switch emptyTruth(typed.args[0], path) {
			case EmptyPasses:
				return emptyTruth(typed.args[1], path)
			case EmptyFails:
				return emptyTruth(typed.args[2], path)
			}
			if a, b := emptyTruth(typed.args[1], path), emptyTruth(typed.args[2], path); a == b {
				return a
			}
		}
	}
	return EmptyEither
}

// emptyEquality is what n, an = or !=, is when path is empty: null equals
// only null, so an empty side equals an empty side or an empty literal (”,
// null) and differs from any other literal.
func emptyEquality(n *binaryNode, path []string) EmptyTruth {
	leftEmpty, rightEmpty := emptyValue(n.left, path), emptyValue(n.right, path)
	if !leftEmpty && !rightEmpty {
		return EmptyEither
	}
	other := n.right
	if rightEmpty {
		other = n.left
	}
	equal := false
	switch {
	case leftEmpty && rightEmpty:
		equal = true
	default:
		literal, ok := other.(*literalNode)
		if !ok {
			return EmptyEither
		}
		equal = isNull(literal.value)
	}
	if equal == (n.op == "=") {
		return EmptyPasses
	}
	return EmptyFails
}

// emptyValue reports whether value n is empty when path is: the name
// itself, a date function reading it, arithmetic of one (+ only with a
// number, as + joins text), or an if(…) whose branch taken is.
func emptyValue(n node, path []string) bool {
	switch typed := n.(type) {
	case *nameNode:
		return pathGuarded(typed.path, [][]string{path})
	case *binaryNode:
		if typed.op == "+" {
			left, right := emptyValue(typed.left, path), emptyValue(typed.right, path)
			return (left && (right || isNumberLiteral(typed.right))) || (right && isNumberLiteral(typed.left))
		}
	case *callNode:
		if typed.fn == "if" && len(typed.args) == 3 {
			switch emptyTruth(typed.args[0], path) {
			case EmptyPasses:
				return emptyValue(typed.args[1], path)
			case EmptyFails:
				return emptyValue(typed.args[2], path)
			}
			return emptyValue(typed.args[1], path) && emptyValue(typed.args[2], path)
		}
	}
	return emptyDateEmpties(n, path)
}

// isNumberLiteral reports whether n is a number written out (bound.go).
func isNumberLiteral(n node) bool {
	_, ok := numberLiteral(n)
	return ok
}

// presentWhenFalse are the names a condition being false says are there:
// not last_done is false only when last_done is, last_done = null only when
// it isn't, and a or b only when both are false. The right side of an or
// runs only then, so these guard it, as an and's left side guards its right
// (UnguardedDateReads).
func presentWhenFalse(n node) [][]string {
	switch typed := n.(type) {
	case *unaryNode:
		if typed.op == "not" {
			return namesIn(typed.operand)
		}
	case *binaryNode:
		switch typed.op {
		case "or":
			return append(slices.Clone(presentWhenFalse(typed.left)), presentWhenFalse(typed.right)...)
		case "=":
			if name, ok := typed.left.(*nameNode); ok && nullLiteral(typed.right) {
				return [][]string{name.path}
			}
			if name, ok := typed.right.(*nameNode); ok && nullLiteral(typed.left) {
				return [][]string{name.path}
			}
		}
	}
	return nil
}

// nullLiteral reports whether n is null or ” written out.
func nullLiteral(n node) bool {
	literal, ok := n.(*literalNode)
	return ok && isNull(literal.value)
}
