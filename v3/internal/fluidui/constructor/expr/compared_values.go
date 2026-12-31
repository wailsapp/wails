package expr

import (
	"strconv"
	"strings"
)

// ComparedValues are the values e requires names to equal: each
// name = literal (or literal = name) part of its top-level and joins, as
// the literal reads ("In" for direction = 'In', 3 for priority = 3).
// Anything under an or or a not, and any other comparison, is left out
// (a chart series named by what its where picks out).
func (e *Expr) ComparedValues() []string {
	if e == nil {
		return nil
	}
	var found []string
	var walk func(n node)
	walk = func(n node) {
		b, ok := n.(*binaryNode)
		if !ok {
			return
		}
		switch b.op {
		case "and":
			walk(b.left)
			walk(b.right)
		case "=":
			for _, sides := range [][2]node{{b.left, b.right}, {b.right, b.left}} {
				if _, isName := sides[0].(*nameNode); !isName {
					continue
				}
				if number, isNumber := numberLiteral(sides[1]); isNumber { // -3 too (bound.go)
					found = append(found, strconv.FormatFloat(number, 'f', -1, 64))
					break
				}
				literal, isLiteral := sides[1].(*literalNode)
				if !isLiteral || literal.value == nil {
					continue
				}
				value, isText := literal.value.(string)
				if !isText {
					continue // yes or no names nothing a reader would recognise
				}
				found = append(found, value)
				break
			}
		}
	}
	walk(e.root)
	return found
}

// Token is one piece of an expression's text, as Tokens reads it.
type Token struct {
	// Text is the piece as written: a name's dotted path, an operator,
	// a number or a text literal with its quotes.
	Text string
	// Name says Text is a name (a column, or a path through references).
	Name bool
}

// Tokens are src's pieces in order, or nil when src doesn't read
// (a chart series' expression spelled out in words).
func Tokens(src string) []Token {
	p := &parser{src: src}
	if err := p.lex(); err != nil {
		return nil
	}
	var out []Token
	for _, t := range p.tokens {
		if t.kind == tokEOF {
			break
		}
		text := t.text
		switch t.kind {
		case tokName:
			text = strings.Join(t.path, ".")
		case tokString:
			if t.end > t.pos && t.end <= len(src) {
				text = src[t.pos:t.end]
			}
		}
		out = append(out, Token{Text: text, Name: t.kind == tokName})
	}
	return out
}
