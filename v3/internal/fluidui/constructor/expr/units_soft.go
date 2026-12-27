package expr

import "strings"

// Soft units and products. A rate read on its own (a project's
// rate) isn't known to be money, and hours aren't money, but a rate times
// hours is an amount: walkthrough 12's entries computed `hours *
// project.rate` and showed 180 where 180.00 was due. UnitWith lets a caller
// name such units soft, with a leading "~" ("~rate", "~qty"): a soft unit
// counts as a plain number everywhere (added to money it is money, a price
// over hours is still a price) except in a product, where product says what
// two units make (a rate times a quantity is money). Unit has no soft
// units, so its answers are as before.

// ProductUnit is the unit of a * b when both have a unit: known false
// leaves the product to Unit's own rule (a soft unit is plain; two hard
// units don't combine).
type ProductUnit func(a, b string) (unit string, ok, known bool)

// UnitWith is Unit with soft units (a leading "~") and product, the unit
// of two units multiplied. The result is never soft: a soft one is plain.
func (e *Expr) UnitWith(of func(path []string) string, product ProductUnit) (unit string, ok bool) {
	if e == nil || e.root == nil {
		return "", true
	}
	unit, ok = unitOfWith(e.root, of, product, nil)
	return softPlain(unit), ok
}

// softPlain is unit, or plain when it is soft.
func softPlain(unit string) string {
	if strings.HasPrefix(unit, "~") {
		return ""
	}
	return unit
}

// sharedSoftUnit is the unit of two values added together: their shared
// unit, soft or not; else either's when the other is plain or soft.
func sharedSoftUnit(a, b string) (string, bool) {
	switch {
	case a == b, b == "":
		return a, true
	case a == "":
		return b, true
	}
	return sharedUnit(softPlain(a), softPlain(b))
}

// productUnit is the unit of left * right: either's when the other is
// plain (a soft one stays soft, so rate * 1.1 * hours is still a rate
// times hours), product's when it knows the two, else a hard unit times a
// soft or plain one.
func productUnit(left, right string, product ProductUnit) (string, bool) {
	switch {
	case left == "":
		return right, true
	case right == "":
		return left, true
	}
	if product != nil {
		if unit, ok, known := product(left, right); known {
			return unit, ok
		}
	}
	left, right = softPlain(left), softPlain(right)
	if left != "" && right != "" {
		return "", false
	}
	return left + right, true
}
