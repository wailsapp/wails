package expr

import (
	"slices"
	"strings"
)

// RewriteCompared rewrites the text literals src compares, with = or !=,
// against a name compared accepts, leaving the rest of src as it was:
// renaming a column's choice Done renames it in status = 'Done' and
// 'Done' != row.status, not in title = 'Done'. replace returns a
// literal's new text, or false to keep it; a rewritten literal keeps its
// quote character. changed is false when nothing was rewritten, and src
// that doesn't parse is returned unchanged with the error.
func RewriteCompared(src string, compared func(path []string) bool, replace func(text string) (string, bool)) (out string, changed bool, err error) {
	parsed, err := Parse(src)
	if err != nil {
		return src, false, err
	}
	return rewriteCompared(src, parsed, func(name *nameNode) bool { return compared(name.path) }, replace)
}

// rewriteCompared is RewriteCompared over parsed, src's parse, with the
// names it accepts.
func rewriteCompared(src string, parsed *Expr, compared func(name *nameNode) bool, replace func(text string) (string, bool)) (out string, changed bool, err error) {
	type edit struct {
		pos, end int
		text     string
	}
	var edits []edit
	walk(parsed.root, func(n node) {
		comparison, ok := n.(*binaryNode)
		if !ok || comparison.op != "=" && comparison.op != "!=" {
			return
		}
		for _, sides := range [][2]node{{comparison.left, comparison.right}, {comparison.right, comparison.left}} {
			name, isName := sides[0].(*nameNode)
			literal, isLiteral := sides[1].(*literalNode)
			if !isName || !isLiteral || !literal.text || literal.end <= literal.pos || !compared(name) {
				continue
			}
			if next, ok := replace(literal.value.(string)); ok {
				edits = append(edits, edit{literal.pos, literal.end, quoteText(next, src[literal.pos])})
			}
		}
	})
	if len(edits) == 0 {
		return src, false, nil
	}
	slices.SortFunc(edits, func(a, b edit) int { return a.pos - b.pos })
	var b strings.Builder
	last := 0
	for _, e := range edits {
		if e.pos < last {
			continue
		}
		b.WriteString(src[last:e.pos])
		b.WriteString(e.text)
		last = e.end
	}
	b.WriteString(src[last:])
	return b.String(), true, nil
}

// quoteText writes text as a literal between quote characters, escaping
// them and backslashes.
func quoteText(text string, quote byte) string {
	q := string(quote)
	return q + strings.NewReplacer(`\`, `\\`, q, `\`+q).Replace(text) + q
}
