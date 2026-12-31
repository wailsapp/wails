package expr

import "slices"

// ValueEquality is a comparison of a name with a literal value that an
// expression requires: status = 'Booked', qty = 5.
type ValueEquality struct {
	Name  []string
	Value any // a string or a float64
}

// ValueEqualities are the name = literal parts e requires, as Equalities
// are its name = name parts: those of its top level and its joins by and,
// either way round. A text or number literal only; null, a yes or no and
// anything under an or or a not are left out, so a caller narrowing rows
// with these keeps every row e could pass.
func (e *Expr) ValueEqualities() []ValueEquality {
	if e == nil {
		return nil
	}
	return valueEqualities(e.root)
}

func valueEqualities(n node) []ValueEquality {
	b, ok := n.(*binaryNode)
	if !ok {
		return nil
	}
	switch b.op {
	case "and":
		return append(valueEqualities(b.left), valueEqualities(b.right)...)
	case "=":
		for _, sides := range [][2]node{{b.left, b.right}, {b.right, b.left}} {
			name, isName := sides[0].(*nameNode)
			literal, isLiteral := sides[1].(*literalNode)
			if !isName || !isLiteral {
				continue
			}
			switch v := literal.value.(type) {
			case string:
				if v != "" {
					return []ValueEquality{{Name: slices.Clone(name.path), Value: v}}
				}
			case float64:
				return []ValueEquality{{Name: slices.Clone(name.path), Value: v}}
			}
		}
	}
	return nil
}

// totalValueEqualities is the ValueEqualities of a total's where.
func totalValueEqualities(where node) []ValueEquality {
	if where == nil {
		return nil
	}
	return valueEqualities(where)
}
