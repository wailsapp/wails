package expr

// Named values. A reference column stores the referenced row's id,
// but people name the row: room = 'Room 2', contact != 'Ada Lovelace'. An
// Env gives such a cell as a Named, its Value (the id) and a test of whether
// text names it. Every use of the name reads Value, except = and != against
// text that does not read as a number, which match the cell when its Value
// equals the text or the text names it:
//
//	room = 2          the id, as before
//	room = 'Room 2'   the row named Room 2
//	room != 'Room 2'  every other row, a row with no room included
//
// A Named never leaves a comparison: a name read anywhere else (a function's
// argument, arithmetic, an expression's result) is its Value, but for text
// joined with +, which shows its Shown name (named_text.go).

// Named is a value a name also identifies.

import "strings"

type Named struct {
	Value any
	// Names reports whether text names the value. nil names nothing.
	Names func(text string) bool
	// Shown is the name the value is shown by, which + joins into text
	// (named_text.go); "" for none.
	Shown string
}

// operand is n's value as a side of = or != reads it: a name's Named kept
// whole, anything else as eval gives it.
func operand(n node, env Env) (any, error) {
	name, ok := n.(*nameNode)
	if !ok {
		return n.eval(env)
	}
	value, found := env(name.path)
	if !found {
		return nil, &NameError{Name: strings.Join(name.path, "."), Pos: name.pos}
	}
	if _, isList := value.(List); isList {
		return nil, listError(name)
	}
	if named, isNamed := value.(Named); isNamed {
		return Named{Value: normalise(named.Value), Names: named.Names}, nil
	}
	return normalise(value), nil
}

// equality is = or != between left and right, which may be Named.
func equality(op string, left, right any) bool {
	l, leftNamed := left.(Named)
	r, rightNamed := right.(Named)
	if !leftNamed && !rightNamed {
		return compare(op, left, right)
	}
	if leftNamed {
		left = l.Value
	}
	if rightNamed {
		right = r.Value
	}
	equal := compare("=", left, right)
	if !equal && leftNamed && !rightNamed {
		equal = l.named(right)
	}
	if !equal && rightNamed && !leftNamed {
		equal = r.named(left)
	}
	if op == "!=" {
		return !equal
	}
	return equal
}

// named reports whether other is text that names n: text that reads as a
// number (or is blank) compares with the value only.
func (n Named) named(other any) bool {
	text, ok := other.(string)
	if !ok || n.Names == nil || n.Value == nil {
		return false
	}
	if _, _, number := Number(text); number {
		return false
	}
	return n.Names(text)
}

// Plain is value with a Named read as its Value.
func Plain(value any) any {
	if named, ok := value.(Named); ok {
		return named.Value
	}
	return value
}

// evalEquality is n, an = or !=, with its names read whole (operand).
func (n *binaryNode) evalEquality(env Env) (any, error) {
	left, err := operand(n.left, env)
	if err != nil {
		return nil, err
	}
	right, err := operand(n.right, env)
	if err != nil {
		return nil, err
	}
	return equality(n.op, left, right), nil
}
