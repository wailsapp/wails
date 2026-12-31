package expr

// Units of an expression's value. A chart that totals qty *
// unit_price shows its axis in the currency unit_price is shown in: a
// quantity times a price is a price. Unit works that out from the units of
// the names an expression reads, as the caller knows them ("currency:$",
// "percent", or "" for a plain number):
//
//   - + and - keep the unit their sides share (a plain number added to a
//     price is a price);
//   - * keeps the one side's unit when the other is plain; a price times a
//     rate has no unit Unit can name;
//   - / keeps the left's unit over a plain number (price / 2), and a unit
//     over itself is a plain ratio (revenue / cost);
//   - round, floor, ceil, abs, min, max, a total (sum, avg) and if keep
//     their values' shared unit; a count, days, a comparison and anything
//     else are plain.

// Unit is the unit of the expression's value, given of, each name's unit.
// ok is false when the parts' units don't combine into one: a price times
// a price, a price plus a percentage.
func (e *Expr) Unit(of func(path []string) string) (unit string, ok bool) {
	return e.UnitWith(of, nil)
}

func unitOf(n node, of func(path []string) string) (string, bool) {
	return unitOfWith(n, of, nil, nil)
}

func unitOfWith(n node, of func(path []string) string, product ProductUnit, call CallUnit) (string, bool) {
	switch typed := n.(type) {
	case *literalNode:
		return "", true
	case *nameNode:
		return of(typed.path), true
	case *unaryNode:
		if typed.op == "-" {
			return unitOfWith(typed.operand, of, product, call)
		}
		return "", true
	case *binaryNode:
		left, ok := unitOfWith(typed.left, of, product, call)
		if !ok {
			return "", false
		}
		right, ok := unitOfWith(typed.right, of, product, call)
		if !ok {
			return "", false
		}
		switch typed.op {
		case "+", "-":
			return sharedSoftUnit(left, right)
		case "*":
			return productUnit(left, right, product)
		case "/", "%":
			left, right = softPlain(left), softPlain(right)
			switch {
			case right == "":
				return left, true
			case left == right && typed.op == "/":
				return "", true
			}
			return "", false
		}
		return "", true // a comparison, and or or
	case *callNode:
		args := typed.args
		switch typed.fn {
		case "round", "floor", "ceil", "abs":
			if len(args) == 0 {
				return "", true
			}
			return unitOfWith(args[0], of, product, call)
		case "if":
			if len(args) == 3 {
				args = args[1:]
			}
		case "min", "max", "sum", "avg":
		default:
			if call != nil { // a caller's quantity: days, hours (units_calls.go)
				return call(typed.fn), true
			}
			return "", true // count, days, streak
		}
		unit := ""
		for _, arg := range args {
			next, ok := unitOfWith(arg, of, product, call)
			if !ok {
				return "", false
			}
			if unit, ok = sharedSoftUnit(unit, next); !ok {
				return "", false
			}
		}
		return unit, true
	}
	return "", true
}

// sharedUnit is the unit of two values added together: either's when the
// other is plain, and none when they differ.
func sharedUnit(a, b string) (string, bool) {
	switch {
	case a == "":
		return b, true
	case b == "" || a == b:
		return a, true
	}
	return "", false
}
