package expr

// Guarding a where's empty date. database.unguarded-date's fix
// for a where puts the date in front of it, last_done and (…), which
// changes no row's answer only when a row without the date already fails
// the where: the date function reads it under ands alone, on a side of an
// ordering (<, <=, > or >=) that the empty date leaves empty (the date
// function, or - * / % of it), since an empty value passes no ordering.
// EmptyDateTruth works this out under or, not, if, = and != too, and guards a
// where that a row without the date always passes with not last_done or
// (…) (date_guard_truth.go).

// EmptyDateFails reports whether e, a where, fails every row whose path is
// empty, as a date function reads it (UnguardedDateReads).
func (e *Expr) EmptyDateFails(path []string) bool {
	return e.EmptyDateTruth(path) == EmptyFails // date_guard_truth.go
}

// emptyDateEmpties reports whether value n is empty when path is: a date
// function reading it, or arithmetic of one besides +, which joins text.
func emptyDateEmpties(n node, path []string) bool {
	switch typed := n.(type) {
	case *unaryNode:
		return typed.op == "-" && emptyDateEmpties(typed.operand, path)
	case *binaryNode:
		switch typed.op {
		case "-", "*", "/", "%":
			return emptyOperand(typed.left, path) || emptyOperand(typed.right, path) // a bare date too
		}
	case *callNode:
		if typed.totalsRows() || (typed.fn != "days" && typed.fn != "workdays" && !dateFunctions[typed.fn]) {
			return false
		}
		for _, arg := range dateArgs(typed) {
			if name, ok := arg.(*nameNode); ok && pathGuarded(name.path, [][]string{path}) {
				return true
			}
			if emptyDateEmpties(arg, path) {
				return true
			}
		}
	}
	return false
}
