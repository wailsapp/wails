package expr

import "strings"

// Names outside totals. A check reads the row being written and
// the database as the write leaves it: the names a total reads belong to
// the rows it totals, so a caller that asks which row a check reads needs
// the names it reads outside its totals.

// NamesOutsideTotals is the names e reads outside its totals, each once: a
// filtered or computed total's names (count(deals where stage = 'Won')),
// and the one name a plain total of one argument reads (count(deals),
// sum(deals.value)), are left out. A name a plain total reads from now,
// node, row, this or form is a plain value, so it stays.
func (e *Expr) NamesOutsideTotals() [][]string {
	inside := map[node]bool{}
	walk(e.root, func(m node) {
		call, ok := m.(*callNode)
		if !ok || !aggregateFunctions[call.fn] || call.fn == "streak" || len(call.args) != 1 {
			return
		}
		if call.totalsRows() {
			mark := func(m node) { inside[m] = true }
			walk(call.args[0], mark)
			if call.where != nil {
				walk(call.where, mark)
			}
			return
		}
		if name, ok := call.args[0].(*nameNode); ok && !plainValueRoot(name.path[0]) {
			inside[name] = true
		}
	})
	var out [][]string
	seen := map[string]bool{}
	walk(e.root, func(m node) {
		name, ok := m.(*nameNode)
		if !ok || inside[m] {
			return
		}
		if key := strings.Join(name.path, "."); !seen[key] {
			seen[key] = true
			out = append(out, name.path)
		}
	})
	return out
}

// HasTotals reports whether e totals a table's rows: a filtered or computed
// total, or a plain total of one name that isn't a plain value.
func (e *Expr) HasTotals() bool {
	found := false
	walk(e.root, func(m node) {
		call, ok := m.(*callNode)
		if found || !ok || !aggregateFunctions[call.fn] || call.fn == "streak" || len(call.args) != 1 {
			return
		}
		if call.totalsRows() {
			found = true
			return
		}
		if name, ok := call.args[0].(*nameNode); ok && !plainValueRoot(name.path[0]) {
			found = true
		}
	})
	return found
}

// plainValueRoot reports whether a name starting with first reads one
// value, never a table's rows.
func plainValueRoot(first string) bool {
	switch strings.ToLower(first) {
	case "now", "node", "row", ThisRoot, "form":
		return true
	}
	return false
}
