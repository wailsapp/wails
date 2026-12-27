package expr

// StreakArgs lists the dotted names e's streak calls count, as written:
// [day] for streak(day), [checkins day] for streak(checkins.day). A call
// whose argument isn't a name is left out.
func (e *Expr) StreakArgs() [][]string {
	if e == nil {
		return nil
	}
	var out [][]string
	walk(e.root, func(m node) {
		call, ok := m.(*callNode)
		if !ok || call.fn != "streak" || len(call.args) != 1 {
			return
		}
		if name, ok := call.args[0].(*nameNode); ok {
			out = append(out, name.path)
		}
	})
	return out
}
