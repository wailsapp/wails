package expr

import (
	"fmt"
	"math"
	"strings"
)

type node interface {
	eval(env Env) (any, error)
	check(types TypeEnv) (Type, error)
}

type literalNode struct {
	value any
	text  bool
	// pos and end are where a text literal's quotes start and end in the
	// source (RewriteCompared).
	pos, end int
}

type nameNode struct {
	path []string
	pos  int
}

type unaryNode struct {
	op      string
	operand node
	pos     int
}

type binaryNode struct {
	op          string
	left, right node
	pos         int
}

type callNode struct {
	fn   string
	args []node
	pos  int
	// A total's clauses (aggregate_rows.go): which reference column of
	// the related table (via) and which of its rows (where).
	via    string
	viaPos int
	where  node
}

func walk(n node, visit func(node)) {
	visit(n)
	switch typed := n.(type) {
	case *unaryNode:
		walk(typed.operand, visit)
	case *binaryNode:
		walk(typed.left, visit)
		walk(typed.right, visit)
	case *callNode:
		for _, arg := range typed.args {
			walk(arg, visit)
		}
		if typed.where != nil {
			walk(typed.where, visit)
		}
	}
}

func (n *literalNode) eval(Env) (any, error) { return n.value, nil }

func (n *nameNode) eval(env Env) (any, error) {
	value, ok := env(n.path)
	if !ok {
		return nil, &NameError{Name: strings.Join(n.path, "."), Pos: n.pos}
	}
	if _, isList := value.(List); isList {
		return nil, listError(n) // only a total reads a List (aggregate.go)
	}
	return normalise(Plain(value)), nil // a Named is its value (named.go)
}

// normalise is a value as expressions compute with it: whole numbers of any
// Go type become float64.
func normalise(value any) any {
	switch v := value.(type) {
	case int:
		return float64(v)
	case int8:
		return float64(v)
	case int16:
		return float64(v)
	case int32:
		return float64(v)
	case int64:
		return float64(v)
	case uint:
		return float64(v)
	case uint8:
		return float64(v)
	case uint16:
		return float64(v)
	case uint32:
		return float64(v)
	case uint64:
		return float64(v)
	case float32:
		return float64(v)
	case []byte:
		return string(v)
	}
	return value
}

func (n *unaryNode) eval(env Env) (any, error) {
	value, err := n.operand.eval(env)
	if err != nil {
		return nil, err
	}
	if n.op == "not" {
		return !Truthy(value), nil
	}
	number, null, ok := Number(value)
	if !ok {
		return nil, &Error{Pos: n.pos, Msg: fmt.Sprintf("%s %s is not a number", n.op, describe(value))}
	}
	if null {
		return nil, nil
	}
	if n.op == "-" {
		return -number, nil
	}
	return number, nil
}

var opWords = map[string]string{"+": "add", "-": "subtract", "*": "multiply", "/": "divide", "%": "take the remainder of"}

func (n *binaryNode) eval(env Env) (any, error) {
	if n.op == "=" || n.op == "!=" {
		return n.evalEquality(env) // a reference also equals its row's name (named.go)
	}
	left, err := n.left.eval(env)
	if err != nil {
		return nil, err
	}
	switch n.op {
	case "and":
		if !Truthy(left) {
			return false, nil
		}
		right, err := n.right.eval(env)
		if err != nil {
			return nil, err
		}
		return Truthy(right), nil
	case "or":
		if Truthy(left) {
			return true, nil
		}
		right, err := n.right.eval(env)
		if err != nil {
			return nil, err
		}
		return Truthy(right), nil
	}
	right, err := n.right.eval(env)
	if err != nil {
		return nil, err
	}
	switch n.op {
	case "=", "!=", "<", "<=", ">", ">=":
		return compare(n.op, left, right), nil
	}
	a, aNull, aOK := Number(left)
	b, bNull, bOK := Number(right)
	if n.op == "+" && (!aOK || !bOK) {
		if _, isBool := left.(bool); !isBool {
			if _, isBool := right.(bool); !isBool {
				return joinedText(n.left, left, env) + joinedText(n.right, right, env), nil // a reference by its row's name (named_text.go)
			}
		}
	}
	if !aOK || !bOK {
		bad := left
		if aOK {
			bad = right
		}
		return nil, &Error{Pos: n.pos, Msg: fmt.Sprintf("can't %s %s: it is not a number", opWords[n.op], describe(bad))}
	}
	if aNull || bNull {
		return nil, nil
	}
	switch n.op {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "/":
		if b == 0 {
			return nil, nil // null, as SQL divides by zero
		}
		return a / b, nil
	case "%":
		if b == 0 {
			return nil, nil
		}
		return math.Mod(a, b), nil
	}
	return nil, &Error{Pos: n.pos, Msg: "unknown operator " + n.op}
}

// compare compares as numbers when both sides read as numbers, as times
// when both read as dates, else as text. null equals only null, and is
// neither smaller nor larger than anything.
func compare(op string, left, right any) bool {
	if left == nil || right == nil || left == "" && right != "" || right == "" && left != "" {
		if op == "=" {
			return isNull(left) && isNull(right)
		}
		if op == "!=" {
			return isNull(left) != isNull(right)
		}
		return false
	}
	lb, lIsBool := left.(bool)
	rb, rIsBool := right.(bool)
	if lIsBool || rIsBool {
		if !lIsBool {
			lb = Truthy(left)
		}
		if !rIsBool {
			rb = Truthy(right)
		}
		switch op {
		case "=":
			return lb == rb
		case "!=":
			return lb != rb
		}
		return false
	}
	order := 0
	if a, aNull, aOK := Number(left); aOK {
		if b, bNull, bOK := Number(right); bOK {
			if aNull || bNull {
				// Text of only spaces is null to Number, as in arithmetic: it equals
				// only null, and orders against nothing.
				switch op {
				case "=":
					return aNull && bNull
				case "!=":
					return aNull != bNull
				}
				return false
			}
			order = cmpFloat(a, b)
			return ordered(op, order)
		}
	}
	if order, ok := compareTimesOfDay(left, right); ok { // 9:30 before 10:00 (time_of_day.go)
		return ordered(op, order)
	}
	if a, ok := Date(left); ok {
		if b, ok := Date(right); ok {
			order = a.Compare(b)
			return ordered(op, order)
		}
	}
	return ordered(op, strings.Compare(Text(left), Text(right)))
}

func isNull(value any) bool { return value == nil || value == "" }

func cmpFloat(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func ordered(op string, order int) bool {
	switch op {
	case "=":
		return order == 0
	case "!=":
		return order != 0
	case "<":
		return order < 0
	case "<=":
		return order <= 0
	case ">":
		return order > 0
	case ">=":
		return order >= 0
	}
	return false
}

type function struct {
	min, max int
	arity    string
}

var functions = map[string]function{
	"round": {1, 2, "a number and, optionally, how many decimals: round(x) or round(x, 2)"},
	"floor": {1, 1, "one number"},
	"ceil":  {1, 1, "one number"},
	"abs":   {1, 1, "one number"},
	"min":   {1, -1, "one or more numbers"},
	"max":   {1, -1, "one or more numbers"},
	"days":  {2, 2, "two dates, from and to: days(now.date, due) is how many days until due"},
	"if":    {3, 3, "a condition, the value when it holds and the value when it doesn't: if(quantity < 5, 'Low', 'OK')"},
}

func (n *callNode) eval(env Env) (any, error) {
	if aggregateFunctions[n.fn] {
		return n.evalAggregate(env) // aggregate.go
	}
	if n.fn == "workdays" && len(n.args) > 2 {
		return n.evalWorkdaysWith(env) // workdays_week.go
	}
	if n.fn == "if" {
		condition, err := n.args[0].eval(env)
		if err != nil {
			return nil, err
		}
		if Truthy(condition) {
			return n.args[1].eval(env)
		}
		return n.args[2].eval(env)
	}
	args := make([]any, len(n.args))
	for i, arg := range n.args {
		value, err := arg.eval(env)
		if err != nil {
			return nil, err
		}
		args[i] = value
	}
	if dateFunctions[n.fn] {
		return n.evalDate(args) // date_functions.go
	}
	if n.fn == "time" {
		return n.evalTimeOfDay(args) // time_of_day.go
	}
	if n.fn == "days" {
		return n.evalDays(args) // days.go
	}
	if yearsCall(n.fn) {
		return n.evalYears(args) // years and age (years.go)
	}
	if n.fn == "workdays" {
		return n.evalWorkdays(args) // workdays.go
	}
	numbers := make([]float64, 0, len(args))
	for _, arg := range args {
		number, null, ok := Number(arg)
		if !ok {
			return nil, &Error{Pos: n.pos, Msg: fmt.Sprintf("%s needs numbers; %s is not one", n.fn, describe(arg))}
		}
		if null {
			if n.fn == "min" || n.fn == "max" {
				continue // as SQL's min and max skip NULL
			}
			return nil, nil
		}
		numbers = append(numbers, number)
	}
	switch n.fn {
	case "round":
		places := 0.0
		if len(numbers) == 2 {
			places = math.Trunc(numbers[1])
		}
		scale := math.Pow(10, places)
		return math.Round(numbers[0]*scale) / scale, nil
	case "floor":
		return math.Floor(numbers[0]), nil
	case "ceil":
		return math.Ceil(numbers[0]), nil
	case "abs":
		return math.Abs(numbers[0]), nil
	case "min", "max":
		if len(numbers) == 0 {
			return nil, nil
		}
		best := numbers[0]
		for _, number := range numbers[1:] {
			if n.fn == "min" {
				best = math.Min(best, number)
			} else {
				best = math.Max(best, number)
			}
		}
		return best, nil
	}
	return nil, &Error{Pos: n.pos, Msg: "unknown function " + n.fn}
}

// ---- static checking ----

// Type is what a name or expression holds, for Check.
type Type int

const (
	// Any is a value only known when the expression runs (a component's
	// value, an event field): it is checked then.
	Any Type = iota
	NumberType
	TextType
	Bool
	DateType
)

// TypeName is t in words, for messages.
func (t Type) String() string {
	switch t {
	case NumberType:
		return "a number"
	case TextType:
		return "text"
	case Bool:
		return "yes or no"
	case DateType:
		return "a date"
	case ListType:
		return "the values of several rows"
	case TimeType:
		return "a time" // time_of_day.go
	}
	return "a value"
}

// TypeEnv gives a name's type for Check; ok is false for a name that means
// nothing here.
type TypeEnv func(path []string) (Type, bool)

// Check finds the mistakes that are certain before the expression runs:
// names types does not know, and arithmetic on text, dates or yes-or-no
// values. A name of type Any passes; it is checked when the expression runs.
func (e *Expr) Check(types TypeEnv) (Type, error) {
	if types == nil {
		types = func([]string) (Type, bool) { return Any, true }
	}
	return e.root.check(types)
}

func (n *literalNode) check(TypeEnv) (Type, error) {
	switch v := n.value.(type) {
	case float64:
		return NumberType, nil
	case bool:
		return Bool, nil
	case string:
		if _, _, ok := Number(v); ok && strings.TrimSpace(v) != "" {
			return Any, nil // '5' reads as a number too
		}
		if _, ok := Date(v); ok {
			return DateType, nil
		}
		return TextType, nil
	}
	return Any, nil
}

func (n *nameNode) check(types TypeEnv) (Type, error) {
	t, ok := types(n.path)
	if !ok {
		return Any, &NameError{Name: strings.Join(n.path, "."), Pos: n.pos}
	}
	if t == ListType {
		return Any, listError(n) // only a total reads a List (aggregate.go)
	}
	return t, nil
}

func (n *unaryNode) check(types TypeEnv) (Type, error) {
	t, err := n.operand.check(types)
	if err != nil {
		return Any, err
	}
	if n.op == "not" {
		return Bool, nil
	}
	if t != Any && t != NumberType {
		return Any, &Error{Pos: n.pos, Msg: fmt.Sprintf("%s needs a number, and %s is %s", n.op, sourceOf(n.operand), t)}
	}
	return NumberType, nil
}

// sourceOf names an operand in messages: a name, or "the value".
func sourceOf(n node) string {
	if name, ok := n.(*nameNode); ok {
		return strings.Join(name.path, ".")
	}
	if literal, ok := n.(*literalNode); ok {
		return describe(literal.value)
	}
	return "the value"
}

func (n *binaryNode) check(types TypeEnv) (Type, error) {
	left, err := n.left.check(types)
	if err != nil {
		return Any, err
	}
	right, err := n.right.check(types)
	if err != nil {
		return Any, err
	}
	switch n.op {
	case "and", "or":
		return Bool, nil
	case "=", "!=", "<", "<=", ">", ">=":
		known := left != Any && right != Any
		if known && left != right && !(n.op == "=" || n.op == "!=") && !timesCompare(left, right) {
			return Any, &Error{Pos: n.pos, Msg: fmt.Sprintf("%s is %s and %s is %s, so %s can't compare them%s", sourceOf(n.left), left, sourceOf(n.right), right, n.op, timeCompareHint(n, left, right))} // time_of_day.go
		}
		return Bool, nil
	}
	// + joins text with anything but a yes or no, which Eval refuses too.
	joins := n.op == "+" && (left == TextType || right == TextType)
	if joins && left != Bool && right != Bool {
		return TextType, nil
	}
	for _, side := range []struct {
		t    Type
		node node
	}{{left, n.left}, {right, n.right}} {
		if side.t == Any || side.t == NumberType || joins && side.t == TextType {
			continue
		}
		hint := ""
		if side.t == DateType {
			hint = dateArithmeticHint(n.op) // date_functions.go
		}
		return Any, &Error{Pos: n.pos, Msg: fmt.Sprintf("can't %s %s: it is %s, not a number%s", opWords[n.op], sourceOf(side.node), side.t, hint)}
	}
	return NumberType, nil
}

func (n *callNode) check(types TypeEnv) (Type, error) {
	if aggregateFunctions[n.fn] {
		return n.checkAggregate(types) // aggregate.go
	}
	if n.fn == "workdays" && len(n.args) > 2 {
		return n.checkWorkdaysWith(types) // workdays_week.go
	}
	argTypes := make([]Type, len(n.args))
	for i, arg := range n.args {
		t, err := arg.check(types)
		if err != nil {
			return Any, err
		}
		argTypes[i] = t
	}
	if dateFunctions[n.fn] {
		return n.checkDate(argTypes) // date_functions.go
	}
	if n.fn == "time" {
		return n.checkTimeOfDay(argTypes) // time_of_day.go
	}
	switch n.fn {
	case "if":
		if argTypes[1] == argTypes[2] {
			return argTypes[1], nil
		}
		return Any, nil
	case "days", "workdays", "years", "age": // years and age: years.go
		for i, t := range argTypes {
			if t != Any && t != DateType {
				return Any, &Error{Pos: n.pos, Msg: fmt.Sprintf("%s needs dates, and %s is %s", n.fn, sourceOf(n.args[i]), t)}
			}
		}
		return NumberType, nil
	}
	for i, t := range argTypes {
		if t != Any && t != NumberType {
			return Any, &Error{Pos: n.pos, Msg: fmt.Sprintf("%s needs numbers, and %s is %s", n.fn, sourceOf(n.args[i]), t)}
		}
	}
	return NumberType, nil
}
