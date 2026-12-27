package expr

// Date guards for workdays. workdays reads its first two arguments as
// dates; its third and fourth, the working week and the holidays, are
// neither guarded nor a reason to guard. And arithmetic of the bare date
// (last_done - 1) is empty when the date is, as - * / % of an empty value
// is null, so the where reading it gets a fix like days(last_done, …) - 1.

// dateArgs are the arguments n, a date function, reads as dates: all of
// them, but workdays' first two only.
func dateArgs(n *callNode) []node {
	if n.fn == "workdays" && len(n.args) > 2 {
		return n.args[:2]
	}
	return n.args
}

// emptyOperand reports whether n, a side of - * / or %, is empty when path
// is: the name itself, or a value emptyDateEmpties says is.
func emptyOperand(n node, path []string) bool {
	if name, ok := n.(*nameNode); ok {
		return pathGuarded(name.path, [][]string{path})
	}
	return emptyDateEmpties(n, path)
}
