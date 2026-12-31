package expr

import (
	"slices"
	"strings"
)

// Unguarded date reads. A date function of an empty date is empty
// (days, add_days, add_months, hours), and an empty value passes no
// comparison, so a never-done task's next due date drops it out of every
// where that reads it (agent dogfood 11). An expression guards a date by
// testing it first: if(not last_done, now.date, add_months(last_done,
// every)), or last_done and days(last_done, now.date) > 30.

// DateRead is a name a date function reads as one of its arguments.
type DateRead struct {
	Path []string
	// Func is the date function that reads it.
	Func string
	Pos  int
}

// UnguardedDateReads lists the names a date function (days, add_days,
// add_months, hours) reads directly as an argument, outside any if(…)
// whose condition, and any and whose left side, reads the same name. Names
// read inside a filtered or computed total are left out, since they may be
// the related rows'. Each name is listed once, in source order.
func (e *Expr) UnguardedDateReads() []DateRead {
	if e == nil || e.root == nil {
		return nil
	}
	var out []DateRead
	seen := map[string]bool{}
	var visit func(n node, guarded [][]string)
	visit = func(n node, guarded [][]string) {
		switch typed := n.(type) {
		case *unaryNode:
			visit(typed.operand, guarded)
		case *binaryNode:
			visit(typed.left, guarded)
			right := guarded
			switch typed.op {
			case "and":
				right = append(slices.Clone(guarded), namesIn(typed.left)...)
			case "or": // not last_done or (…) guards it (date_guard_truth.go)
				right = append(slices.Clone(guarded), presentWhenFalse(typed.left)...)
			}
			visit(typed.right, right)
		case *callNode:
			if typed.totalsRows() {
				return
			}
			if typed.fn == "if" && len(typed.args) > 0 {
				visit(typed.args[0], guarded)
				inner := append(slices.Clone(guarded), namesIn(typed.args[0])...)
				for _, arg := range typed.args[1:] {
					visit(arg, inner)
				}
				return
			}
			if typed.fn == "days" || typed.fn == "workdays" || dateFunctions[typed.fn] {
				for _, arg := range dateArgs(typed) { // workdays' week and holidays aren't its dates
					name, ok := arg.(*nameNode)
					if !ok || pathGuarded(name.path, guarded) {
						continue
					}
					key := strings.ToLower(strings.Join(name.path, "."))
					if !seen[key] {
						seen[key] = true
						out = append(out, DateRead{Path: name.path, Func: typed.fn, Pos: name.pos})
					}
				}
			}
			for _, arg := range typed.args {
				visit(arg, guarded)
			}
		}
	}
	visit(e.root, nil)
	slices.SortStableFunc(out, func(a, b DateRead) int { return a.Pos - b.Pos })
	return out
}

// namesIn are the names n reads, outside totals.
func namesIn(n node) [][]string {
	var out [][]string
	walkUses(n, nil, func(use NameUse) {
		if len(use.Totals) == 0 {
			out = append(out, use.Path)
		}
	})
	return out
}

// pathGuarded reports whether guarded lists path, case aside.
func pathGuarded(path []string, guarded [][]string) bool {
	want := strings.ToLower(strings.Join(path, "."))
	for _, g := range guarded {
		if strings.ToLower(strings.Join(g, ".")) == want {
			return true
		}
	}
	return false
}
