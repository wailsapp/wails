package expr

// A reference joined into text shows its row's name. A Named's
// Value is the referenced row's id, which every use reads, so
// 'by ' + author read "by 2" where the Table beside it showed Le Guin.
// When + joins text, a name it reads directly whose Named carries Shown,
// the referenced row's name as views show it, now joins that name: "by Le
// Guin". Everything else still reads the id: arithmetic, comparisons,
// functions' arguments, an expression's result that is the name alone, and
// author.id, which isn't a Named. A reference whose row isn't there carries
// no Shown and joins its id, so nothing is hidden.

// joinedText is the text value, read by n, joins into text with +: the
// row's name for a name whose Named carries Shown, else value as text.
func joinedText(n node, value any, env Env) string {
	if name, ok := n.(*nameNode); ok {
		if read, found := env(name.path); found {
			if named, isNamed := read.(Named); isNamed && named.Shown != "" {
				return named.Shown
			}
		}
	}
	return Text(value)
}
