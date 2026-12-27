package expr

// Averages and ratios. A computed column that averages
// (avg(grades.score)) or divides (sum(points) / sum(weight)) makes numbers
// with long binary fractions, 86.6666666666667, that a person reads as
// 86.67, so a bound view shows such a column with at most two decimals
// when nothing gives it a format.

// Divides reports whether e averages or divides anywhere: an avg total or
// the / operator, in a total's argument or where too.
func (e *Expr) Divides() bool {
	if e == nil || e.root == nil {
		return false
	}
	found := false
	walk(e.root, func(m node) {
		switch typed := m.(type) {
		case *binaryNode:
			if typed.op == "/" {
				found = true
			}
		case *callNode:
			if typed.fn == "avg" {
				found = true
			}
		}
	})
	return found
}
