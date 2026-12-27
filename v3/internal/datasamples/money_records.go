package datasamples

import "slices"

// moneyRecord reports whether child's rows move money: it has a
// number column of its own that reads as money.
func moneyRecord(child *DatabaseTable) bool {
	if child == nil {
		return false
	}
	return slices.ContainsFunc(child.Columns, func(c *DatabaseColumn) bool {
		return c != nil && !c.IsReference() && presetNumberType(c.Type) && readsAsMoney(c.Name, true)
	})
}
