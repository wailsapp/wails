package expr

// Rounded values. Rule text shows a ${= …} number as views show
// numbers, unless the expression chose its own decimals: round(x, 3),
// floor(x) and ceil(x) show as they are worked out.

// Rounds reports whether e's outermost operation is round, floor or ceil.
func (e *Expr) Rounds() bool {
	if e == nil || e.root == nil {
		return false
	}
	call, ok := e.root.(*callNode)
	return ok && (call.fn == "round" || call.fn == "floor" || call.fn == "ceil")
}
