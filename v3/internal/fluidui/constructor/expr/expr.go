// Package expr is the small, safe expression language Constructor's rules,
// conditions and value bindings compute with:
//
//	${= event.quantity * event.unit_cost}
//	${= round(node.price.value * 1.1, 2)}
//	${= days(now.date, row.due) < 3}
//	quantity < reorder_level            (a binding's where, over each row)
//
// It is parsed by hand and evaluated by walking the tree: there is no eval,
// no reflection over Go values, no loops and no way to call anything but the
// functions listed below, so an expression always finishes and can only
// read the names its Env gives it.
//
// Grammar, loosest first:
//
//	expr    = or
//	or      = and { ("or" | "||") and }
//	and     = not { ("and" | "&&") not }
//	not     = ("not" | "!") not | compare
//	compare = sum [ ("=" | "==" | "!=" | "<>" | "<" | "<=" | ">" | ">=") sum ]
//	sum     = product { ("+" | "-") product }
//	product = unary { ("*" | "/" | "%") unary }
//	unary   = "-" unary | primary
//	primary = number | string | "true" | "false" | "null"
//	        | name | function "(" [ expr { "," expr } ] ")" | "(" expr ")"
//	name    = ident { "." ident } | "${" ident { "." ident } "}"
//	string  = '…' | "…"   (backslash escapes the quote and itself)
//
// Values are numbers (float64), text, booleans and null (nil). Text that
// reads as a number is a number to arithmetic and comparisons, as a
// service's arguments are, and empty text is null. Arithmetic with null is
// null and a comparison with null is false, as in SQL, so an empty cell
// is skipped by a total rather than failing it. + adds numbers and joins
// anything else as text. Comparisons compare numbers as numbers, dates
// (2026-12-24, 2026-12-24 09:30) as times and anything else as text.
package expr

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// Expr is a parsed expression.
type Expr struct {
	src  string
	root node
}

// Source is the text the expression was parsed from.
func (e *Expr) Source() string { return e.src }

// Env resolves the names an expression reads: path is the dotted name split
// at its dots (["event", "quantity"], ["quantity"]). ok is false when the
// name means nothing here, which fails evaluation; a name that exists but
// holds nothing returns nil and true.
type Env func(path []string) (value any, ok bool)

// Error is a syntax or evaluation error, with the byte offset in the source
// where it was found.
type Error struct {
	Pos int
	Msg string
}

func (e *Error) Error() string { return e.Msg }

// NameError is evaluation or checking failing on a name the Env does not
// know, so callers can suggest a close one.
type NameError struct {
	Name string
	Pos  int
	// Table is the related table a filtered or computed total reads the
	// name in, and Via its reference column, if one was named
	// (aggregate_rows.go): the name is one of that table's columns, or
	// the table itself.
	Table, Via string
	// Match is the match as written (course = this.course) when Name is
	// its related-row side and the related row doesn't have it, so it
	// would read this row's own (matched_unresolved.go).
	Match string
}

func (e *NameError) Error() string { return fmt.Sprintf("unknown name %q", e.Name) }

// Parse reads src as an expression.
func Parse(src string) (*Expr, error) {
	p := &parser{src: src}
	if err := p.lex(); err != nil {
		return nil, err
	}
	if len(p.tokens) == 1 {
		return nil, &Error{Pos: 0, Msg: "the expression is empty"}
	}
	root, err := p.expr()
	if err != nil {
		return nil, err
	}
	if t := p.peek(); t.kind != tokEOF {
		return nil, &Error{Pos: t.pos, Msg: fmt.Sprintf("unexpected %s after the end of the expression", t.describe())}
	}
	if err := durationLeft(root); err != nil { // a length of time on its own (durations.go)
		return nil, err
	}
	return &Expr{src: src, root: root}, nil
}

// Eval computes the expression's value with env's names.
func (e *Expr) Eval(env Env) (any, error) {
	if env == nil {
		env = func([]string) (any, bool) { return nil, false }
	}
	return e.root.eval(env)
}

// Names lists the dotted names the expression reads, in order, each once.
func (e *Expr) Names() [][]string {
	var out [][]string
	seen := map[string]bool{}
	walk(e.root, func(n node) {
		if name, ok := n.(*nameNode); ok {
			key := strings.Join(name.path, ".")
			if !seen[key] {
				seen[key] = true
				out = append(out, name.path)
			}
		}
	})
	return out
}

// Eval parses and evaluates src in one step.
func Eval(src string, env Env) (any, error) {
	e, err := Parse(src)
	if err != nil {
		return nil, err
	}
	return e.Eval(env)
}

// Functions lists the functions an expression can call, for messages and
// docs.
var Functions = []string{"round", "floor", "ceil", "abs", "min", "max", "days", "if"}

// ---- values ----

// Number reads value as a number: a number, or text that reads as one.
// Empty text and nil are null (ok true, isNull true).
func Number(value any) (number float64, isNull, ok bool) {
	switch v := value.(type) {
	case nil:
		return 0, true, true
	case float64:
		return v, false, !math.IsNaN(v) && !math.IsInf(v, 0)
	case int:
		return float64(v), false, true
	case int64:
		return float64(v), false, true
	case string:
		text := strings.TrimSpace(v)
		if text == "" {
			return 0, true, true
		}
		n, err := strconv.ParseFloat(text, 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return 0, false, false
		}
		return n, false, true
	}
	return 0, false, false
}

// Truthy is value as a condition: false, 0, null and empty, "false", "0",
// "no" and "off" text are false.
func Truthy(value any) bool {
	switch v := value.(type) {
	case nil:
		return false
	case bool:
		return v
	case float64:
		return v != 0
	case int:
		return v != 0
	case int64:
		return v != 0
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "", "false", "0", "no", "off":
			return false
		}
		return true
	}
	return true
}

// Text is value as text: numbers without trailing zeros, null as empty.
func Text(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case bool:
		return strconv.FormatBool(v)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	}
	return fmt.Sprint(value)
}

// dateLayouts are the forms a date or date and time is written in by forms,
// sample rows, ${now} and agents.
var dateLayouts = []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02"}

// Date reads text written as a date, or a date and time.
func Date(value any) (time.Time, bool) {
	text, ok := value.(string)
	if !ok {
		return time.Time{}, false
	}
	text = strings.TrimSpace(text)
	if len(text) < 10 {
		return time.Time{}, false
	}
	for _, layout := range dateLayouts {
		if when, err := time.ParseInLocation(layout, text, time.Local); err == nil {
			return when, true
		}
	}
	return time.Time{}, false
}

func describe(value any) string {
	switch v := value.(type) {
	case nil:
		return "null"
	case string:
		return strconv.Quote(v)
	case bool:
		return strconv.FormatBool(v)
	}
	return Text(value)
}

// ---- lexer ----

type tokKind int

const (
	tokEOF tokKind = iota
	tokNumber
	tokString
	tokName // a dotted name, or a ${dotted.name}
	tokOp
	tokLParen
	tokRParen
	tokComma
)

type token struct {
	kind tokKind
	text string
	num  float64
	path []string
	pos  int
	// end is where a text token's closing quote ends.
	end int
	// unit is a number's length-of-time letter, h in 2h (durations.go).
	unit byte
}

func (t token) describe() string {
	switch t.kind {
	case tokEOF:
		return "end of expression"
	case tokString:
		return "text " + strconv.Quote(t.text)
	}
	return strconv.Quote(t.text)
}

type parser struct {
	src    string
	tokens []token
	at     int
	depth  int
}

// maxDepth bounds nesting (parentheses, calls, signs and nots), so a
// hostile expression is an error, not a stack overflow.
const maxDepth = 100

func isIdentStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isIdentPart(c byte) bool { return isIdentStart(c) || (c >= '0' && c <= '9') }

func (p *parser) lex() error {
	s := p.src
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			i++
		case c >= '0' && c <= '9' || (c == '.' && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9'):
			start := i
			for i < len(s) && (s[i] >= '0' && s[i] <= '9' || s[i] == '.') {
				i++
			}
			if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
				j := i + 1
				if j < len(s) && (s[j] == '+' || s[j] == '-') {
					j++
				}
				if j < len(s) && s[j] >= '0' && s[j] <= '9' {
					i = j
					for i < len(s) && s[i] >= '0' && s[i] <= '9' {
						i++
					}
				}
			}
			n, err := strconv.ParseFloat(s[start:i], 64)
			if err != nil {
				return &Error{Pos: start, Msg: fmt.Sprintf("%q is not a number", s[start:i])}
			}
			var unit byte
			i, unit = lexDuration(s, i) // 2h, 30m, 14d (durations.go)
			p.tokens = append(p.tokens, token{kind: tokNumber, text: s[start:i], num: n, pos: start, unit: unit})
		case c == '\'' || c == '"':
			start := i
			var b strings.Builder
			i++
			closed := false
			for i < len(s) {
				if s[i] == '\\' && i+1 < len(s) {
					b.WriteByte(s[i+1])
					i += 2
					continue
				}
				if s[i] == c {
					closed = true
					i++
					break
				}
				b.WriteByte(s[i])
				i++
			}
			if !closed {
				return &Error{Pos: start, Msg: "text that starts here has no closing quote"}
			}
			p.tokens = append(p.tokens, token{kind: tokString, text: b.String(), pos: start, end: i})
		case c == '$' && i+1 < len(s) && s[i+1] == '{':
			start := i
			end := strings.IndexByte(s[i:], '}')
			if end < 0 {
				return &Error{Pos: start, Msg: "${ has no closing }"}
			}
			inner := strings.TrimSpace(s[i+2 : i+end])
			path, ok := splitName(inner, true)
			if !ok {
				return &Error{Pos: start, Msg: fmt.Sprintf("%q is not a name like ${event.quantity}", s[i:i+end+1])}
			}
			p.tokens = append(p.tokens, token{kind: tokName, text: s[i : i+end+1], path: path, pos: start})
			i += end + 1
		case isIdentStart(c):
			start := i
			for i < len(s) && (isIdentPart(s[i]) || (s[i] == '.' && i+1 < len(s) && isIdentPart(s[i+1]))) {
				i++
			}
			text := s[start:i]
			switch strings.ToLower(text) {
			case "and", "or", "not":
				p.tokens = append(p.tokens, token{kind: tokOp, text: strings.ToLower(text), pos: start})
				continue
			}
			path, ok := splitName(text, false)
			if !ok {
				return &Error{Pos: start, Msg: fmt.Sprintf("%q is not a name", text)}
			}
			p.tokens = append(p.tokens, token{kind: tokName, text: text, path: path, pos: start})
		case c == '(':
			p.tokens = append(p.tokens, token{kind: tokLParen, text: "(", pos: i})
			i++
		case c == ')':
			p.tokens = append(p.tokens, token{kind: tokRParen, text: ")", pos: i})
			i++
		case c == ',':
			p.tokens = append(p.tokens, token{kind: tokComma, text: ",", pos: i})
			i++
		default:
			op := ""
			for _, candidate := range []string{"==", "!=", "<>", "<=", ">=", "&&", "||", "=", "<", ">", "+", "-", "*", "/", "%", "!"} {
				if strings.HasPrefix(s[i:], candidate) {
					op = candidate
					break
				}
			}
			if op == "" {
				return &Error{Pos: i, Msg: fmt.Sprintf("%q can't be used in an expression", string(c))}
			}
			pos := i
			i += len(op)
			switch op {
			case "&&":
				op = "and"
			case "||":
				op = "or"
			case "!":
				op = "not"
			case "==":
				op = "="
			case "<>":
				op = "!="
			}
			p.tokens = append(p.tokens, token{kind: tokOp, text: op, pos: pos})
		}
	}
	p.tokens = append(p.tokens, token{kind: tokEOF, pos: len(s)})
	return nil
}

// splitName splits a dotted name; inside ${…} a part may hold dashes, as
// some component IDs do.
func splitName(text string, dashes bool) ([]string, bool) {
	if text == "" {
		return nil, false
	}
	parts := strings.Split(text, ".")
	for _, part := range parts {
		if part == "" || !isIdentStart(part[0]) && !(part[0] >= '0' && part[0] <= '9') {
			return nil, false
		}
		for i := 0; i < len(part); i++ {
			if !isIdentPart(part[i]) && !(dashes && part[i] == '-') {
				return nil, false
			}
		}
	}
	return parts, true
}

func (p *parser) peek() token { return p.tokens[p.at] }

func (p *parser) tooDeep() error {
	return &Error{Pos: p.peek().pos, Msg: fmt.Sprintf("the expression nests more than %d deep", maxDepth)}
}

func (p *parser) next() token {
	t := p.tokens[p.at]
	if t.kind != tokEOF {
		p.at++
	}
	return t
}

func (p *parser) isOp(ops ...string) (token, bool) {
	t := p.peek()
	if t.kind != tokOp {
		return t, false
	}
	for _, op := range ops {
		if t.text == op {
			return t, true
		}
	}
	return t, false
}

// ---- parser ----

func (p *parser) expr() (node, error) { return p.binary(0) }

var levels = [][]string{{"or"}, {"and"}, nil, {"=", "!=", "<", "<=", ">", ">="}, {"+", "-"}, {"*", "/", "%"}}

func (p *parser) binary(level int) (node, error) {
	switch {
	case level == 2:
		if t, ok := p.isOp("not"); ok {
			if p.depth++; p.depth > maxDepth {
				return nil, p.tooDeep()
			}
			defer func() { p.depth-- }()
			p.next()
			operand, err := p.binary(2)
			if err != nil {
				return nil, err
			}
			return &unaryNode{op: "not", operand: operand, pos: t.pos}, nil
		}
		return p.binary(3)
	case level >= len(levels):
		return p.unary()
	}
	left, err := p.binary(level + 1)
	if err != nil {
		return nil, err
	}
	for {
		t, ok := p.isOp(levels[level]...)
		if !ok {
			return left, nil
		}
		p.next()
		right, err := p.binary(level + 1)
		if err != nil {
			return nil, err
		}
		if left, err = joinDuration(t.text, left, right, t.pos); err != nil { // starts_at + 2h (durations.go)
			return nil, err
		}
		if level == 3 {
			// a < b < c reads as (a < b) < c in most languages and is
			// almost always a mistake: say so.
			if t2, ok := p.isOp(levels[3]...); ok {
				return nil, &Error{Pos: t2.pos, Msg: "comparisons can't be chained; join them with and"}
			}
			return left, nil
		}
	}
}

func (p *parser) unary() (node, error) {
	if p.depth++; p.depth > maxDepth {
		return nil, p.tooDeep()
	}
	defer func() { p.depth-- }()
	if t, ok := p.isOp("-"); ok {
		p.next()
		operand, err := p.unary()
		if err != nil {
			return nil, err
		}
		return &unaryNode{op: "-", operand: operand, pos: t.pos}, nil
	}
	if t, ok := p.isOp("+"); ok {
		p.next()
		operand, err := p.unary()
		if err != nil {
			return nil, err
		}
		return &unaryNode{op: "+", operand: operand, pos: t.pos}, nil
	}
	return p.primary()
}

func (p *parser) primary() (node, error) {
	t := p.next()
	switch t.kind {
	case tokNumber:
		if t.unit != 0 {
			return &durationNode{count: t.num, unit: t.unit, text: t.text, pos: t.pos}, nil // durations.go
		}
		return &literalNode{value: t.num}, nil
	case tokString:
		return &literalNode{value: t.text, text: true, pos: t.pos, end: t.end}, nil
	case tokLParen:
		inner, err := p.expr()
		if err != nil {
			return nil, err
		}
		if closing := p.next(); closing.kind != tokRParen {
			return nil, &Error{Pos: closing.pos, Msg: fmt.Sprintf("expected ) to close the ( at %d, found %s", t.pos+1, closing.describe())}
		}
		return inner, nil
	case tokName:
		if len(t.path) == 1 && !strings.HasPrefix(t.text, "${") {
			switch strings.ToLower(t.text) {
			case "true":
				return &literalNode{value: true}, nil
			case "false":
				return &literalNode{value: false}, nil
			case "null":
				return &literalNode{value: nil}, nil
			}
			if p.peek().kind == tokLParen {
				return p.call(t)
			}
		}
		return &nameNode{path: t.path, pos: t.pos}, nil
	case tokEOF:
		return nil, &Error{Pos: t.pos, Msg: "the expression ends where a value was expected"}
	}
	return nil, &Error{Pos: t.pos, Msg: fmt.Sprintf("expected a value, found %s", t.describe())}
}

func (p *parser) call(name token) (node, error) {
	fn := strings.ToLower(name.text)
	spec, ok := functions[fn]
	if !ok {
		return nil, &Error{Pos: name.pos, Msg: fmt.Sprintf("there is no function %q; the functions are %s", name.text, strings.Join(Functions, ", "))}
	}
	p.next() // (
	var args []node
	if p.peek().kind != tokRParen {
		for {
			arg, err := p.expr()
			if err != nil {
				return nil, err
			}
			args = append(args, arg)
			if p.peek().kind != tokComma {
				break
			}
			p.next()
		}
	}
	call := &callNode{fn: fn, args: args, pos: name.pos}
	if err := p.totalClauses(call); err != nil { // aggregate_rows.go
		return nil, err
	}
	if closing := p.next(); closing.kind != tokRParen {
		return nil, &Error{Pos: closing.pos, Msg: fmt.Sprintf("expected , or ) in %s(…), found %s", fn, closing.describe())}
	}
	if len(args) < spec.min || (spec.max >= 0 && len(args) > spec.max) {
		return nil, &Error{Pos: name.pos, Msg: fmt.Sprintf("%s takes %s", fn, spec.arity)}
	}
	return withAgeClock(call), nil // age(date) reads now.date (years.go)
}

// Substitute rewrites src with each name replace knows written as a
// literal, leaving the rest of the text as it was: a simulation fills in the
// component values it knows and evaluates the rest later. Names replace
// returns false for are kept.
func Substitute(src string, replace func(path []string) (value any, ok bool)) (string, error) {
	return Rewrite(src, func(path []string) (string, bool) {
		value, ok := replace(path)
		if !ok {
			return "", false
		}
		return Literal(value), true
	})
}

// Rewrite rewrites src with each name rename knows written as the text it
// returns, leaving the rest as it was: renaming a column renames it in the
// expressions that read it. A function's name and the literals true, false
// and null are no names, as the parser reads them (primary), so rename isn't
// asked about them; ${true} is a name.
func Rewrite(src string, rename func(path []string) (text string, ok bool)) (string, error) {
	p := &parser{src: src}
	if err := p.lex(); err != nil {
		return src, err
	}
	var out strings.Builder
	last := 0
	for i, t := range p.tokens {
		if t.kind != tokName {
			continue
		}
		if len(t.path) == 1 && !strings.HasPrefix(t.text, "${") {
			if p.tokens[i+1].kind == tokLParen {
				continue // a function: round(price)
			}
			switch strings.ToLower(t.text) {
			case "true", "false", "null":
				continue
			}
		}
		text, ok := rename(t.path)
		if !ok {
			continue
		}
		out.WriteString(src[last:t.pos])
		out.WriteString(text)
		last = t.pos + len(t.text)
	}
	out.WriteString(src[last:])
	return out.String(), nil
}

// Literal is value written as an expression literal.
func Literal(value any) string {
	switch v := normalise(value).(type) {
	case nil:
		return "null"
	case bool:
		return strconv.FormatBool(v)
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return "null"
		}
		return "(" + strconv.FormatFloat(v, 'g', -1, 64) + ")"
	case string:
		return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(v) + "'"
	}
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(Text(value)) + "'"
}
