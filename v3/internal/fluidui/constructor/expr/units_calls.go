package expr

// Calls with a unit. Unit counts every call it doesn't total
// (days, workdays, hours, count) as a plain number, so a rate times
// days(out_on, returned_on) wasn't money where a rate times a stored days
// column was. UnitWithCalls lets a caller name the unit of such a
// call, as of names a name's: days(…) and hours(…) a quantity a rate is
// charged by. Unit and UnitWith are unchanged.

// CallUnit is the unit of a call Unit counts plain, by function name: ""
// leaves it plain.
type CallUnit func(fn string) string

// UnitWithCalls is UnitWith where call names the unit of a call Unit
// counts plain. The result is never soft, as UnitWith's isn't.
func (e *Expr) UnitWithCalls(of func(path []string) string, product ProductUnit, call CallUnit) (unit string, ok bool) {
	unit, ok = e.SoftUnitWithCalls(of, product, call)
	return softPlain(unit), ok
}

// SoftUnitWithCalls is UnitWithCalls with a soft result kept soft, for a
// caller that reads a computed column's unit to use it in another
// expression: a column computed as days(out_on, returned_on) is a soft
// quantity, so a rate times it is money.
func (e *Expr) SoftUnitWithCalls(of func(path []string) string, product ProductUnit, call CallUnit) (unit string, ok bool) {
	if e == nil || e.root == nil {
		return "", true
	}
	return unitOfWith(e.root, of, product, call)
}
