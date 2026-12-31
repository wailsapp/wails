package expr

import (
	"strconv"
	"strings"
)

// DropReading is src without the parts that read a name empty accepts, as
// a where reads when a component it names holds nothing and filterEmpty is
// all: "assignee = node.people.value and status != 'Done'" with
// no person chosen is "status != 'Done'", not every row. The where is
// read as conditions joined by and, or and not; a part is anything else (a
// comparison, a function call, a name), and a part that reads an empty
// name anywhere in it is empty, which stands for no condition at all:
//
//	a and EMPTY   a           the and keeps its other side
//	EMPTY and b   b
//	a or EMPTY    EMPTY       no condition on one side passes every row,
//	                          so the whole or is no condition
//	not EMPTY     EMPTY       not of no condition is no condition
//
// out is "" when the whole of src is empty: every row passes. changed is
// false, and out is src as it was, when nothing reads an empty name. src
// that doesn't parse is returned unchanged with the error. The parts kept
// are written back as expression text, with the parentheses their order
// needs.
func DropReading(src string, empty func(path []string) bool) (out string, changed bool, err error) {
	parsed, err := Parse(src)
	if err != nil {
		return src, false, err
	}
	kept, dropped := dropEmpty(parsed.root, empty)
	if dropped {
		return "", true, nil
	}
	if kept == parsed.root {
		return src, false, nil
	}
	return format(kept), true, nil
}

// dropEmpty is n without its empty parts, or true when the whole of n is
// empty. n itself is returned when nothing in it is.
func dropEmpty(n node, empty func(path []string) bool) (node, bool) {
	switch typed := n.(type) {
	case *binaryNode:
		if typed.op != "and" && typed.op != "or" {
			break
		}
		left, leftEmpty := dropEmpty(typed.left, empty)
		right, rightEmpty := dropEmpty(typed.right, empty)
		switch {
		case typed.op == "or" && (leftEmpty || rightEmpty):
			return nil, true
		case leftEmpty && rightEmpty:
			return nil, true
		case leftEmpty:
			return right, false
		case rightEmpty:
			return left, false
		case left == typed.left && right == typed.right:
			return n, false
		}
		return &binaryNode{op: typed.op, left: left, right: right, pos: typed.pos}, false
	case *unaryNode:
		if typed.op != "not" {
			break
		}
		operand, operandEmpty := dropEmpty(typed.operand, empty)
		switch {
		case operandEmpty:
			return nil, true
		case operand == typed.operand:
			return n, false
		}
		return &unaryNode{op: "not", operand: operand, pos: typed.pos}, false
	}
	reads := false
	walk(n, func(inner node) {
		if name, ok := inner.(*nameNode); ok && empty(name.path) {
			reads = true
		}
	})
	if reads {
		return nil, true
	}
	return n, false
}

// Binding strengths, as the parser reads them: or binds loosest.
const (
	precOr = iota
	precAnd
	precNot
	precCompare
	precAdd
	precMultiply
	precUnary
	precPrimary
)

// precedence is how tightly n binds.
func precedence(n node) int {
	switch typed := n.(type) {
	case *binaryNode:
		switch typed.op {
		case "or":
			return precOr
		case "and":
			return precAnd
		case "=", "!=", "<", "<=", ">", ">=":
			return precCompare
		case "+", "-":
			return precAdd
		}
		return precMultiply
	case *unaryNode:
		if typed.op == "not" {
			return precNot
		}
		return precUnary
	}
	return precPrimary
}

// format writes n as expression text that parses back to n.
func format(n node) string {
	switch typed := n.(type) {
	case *literalNode:
		if number, ok := typed.value.(float64); ok {
			return strconv.FormatFloat(number, 'g', -1, 64)
		}
		return Literal(typed.value)
	case *nameNode:
		return formatName(typed.path)
	case *unaryNode:
		at := precUnary
		if typed.op == "not" {
			// not reads a comparison or another not: a and/or needs ( ).
			return "not " + wrap(typed.operand, precNot)
		}
		return typed.op + wrap(typed.operand, at)
	case *binaryNode:
		at := precedence(typed)
		left := wrap(typed.left, at)
		// Every binary operator reads left to right, so a right side as
		// loose as the operator needs ( ): a - (b - c).
		right := wrap(typed.right, at+1)
		if at == precCompare {
			// Comparisons don't chain: both sides bind tighter.
			left = wrap(typed.left, at+1)
		}
		return left + " " + typed.op + " " + right
	case *callNode:
		args := make([]string, len(typed.args))
		for i, arg := range typed.args {
			args[i] = format(arg)
		}
		text := strings.Join(args, ", ")
		// A total's clauses (aggregate_rows.go): count(deals via owner
		// where stage = 'Won').
		if typed.via != "" {
			text += " via " + typed.via
		}
		if typed.where != nil {
			text += " where " + format(typed.where)
		}
		return typed.fn + "(" + text + ")"
	}
	return ""
}

// wrap is n written to sit where a binding of at least at is read: in ( )
// when n binds looser.
func wrap(n node, at int) string {
	if precedence(n) < at {
		return "(" + format(n) + ")"
	}
	return format(n)
}

// formatName writes a dotted name as it was read: bare when every part is a
// plain name, else inside ${…}, which also reads parts with dashes.
func formatName(path []string) string {
	plain := len(path) > 0 && isIdentStart(path[0][0])
	if plain && len(path) == 1 {
		switch strings.ToLower(path[0]) {
		case "true", "false", "null", "and", "or", "not":
			plain = false
		}
	}
	for _, part := range path {
		for i := 0; plain && i < len(part); i++ {
			if !isIdentPart(part[i]) {
				plain = false
			}
		}
	}
	if plain {
		return strings.Join(path, ".")
	}
	return "${" + strings.Join(path, ".") + "}"
}
