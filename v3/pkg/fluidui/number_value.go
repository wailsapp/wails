package fluidui

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// NumberUnit is one choice of a NumberInput's unit dropdown. Value is what a
// NumberValue carries and what a person types after the number; Label defaults to it.
// Step and Precision replace the field's for this unit: a rem moves by less than a
// pixel does. Factor is the unit's size in any base shared across the list, such as
// px 1 and rem 16. Two units with a Factor convert into one another, on choosing a unit
// and in typed maths such as 1rem+4px. A unit without one keeps the number as it is.
type NumberUnit struct {
	Value, Label string
	Step         float64
	Precision    int
	Factor       float64
}

// NumberValue is what a NumberInput holds: a number and its unit, a keyword with no
// number, such as auto, or, with AllowEmpty, nothing. Number and Unit mean nothing
// when Keyword is set or Empty is true.
type NumberValue struct {
	Number  float64
	Unit    string
	Keyword string
	Empty   bool
}

// String is the value as text: "12px", "auto", or "" when empty.
func (v NumberValue) String() string {
	switch {
	case v.Empty:
		return ""
	case v.Keyword != "":
		return v.Keyword
	}
	return strconv.FormatFloat(v.Number, 'f', -1, 64) + v.Unit
}

// ParseNumberValue reads text as one value: a plain number, a number with one of units
// directly after it, or one of keywords. Empty text is an Empty value. It takes no
// maths and rewrites nothing, so a caller can tell what the control can represent:
// false means text is something else, such as "8px 16px" or "calc(100% - 8px)", and is
// best kept as text.
func ParseNumberValue(text string, units []NumberUnit, keywords []string) (NumberValue, bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return NumberValue{Empty: true}, true
	}
	if slices.Contains(keywords, text) {
		return NumberValue{Keyword: text}, true
	}
	end := numberLiteralEnd(text)
	number, err := strconv.ParseFloat(text[:end], 64)
	if err != nil || !finite(number) {
		return NumberValue{}, false
	}
	unit := text[end:]
	if unit != "" && !slices.ContainsFunc(units, func(u NumberUnit) bool { return u.Value == unit }) {
		return NumberValue{}, false
	}
	return NumberValue{Number: number, Unit: unit}, true
}

// numberLiteralEnd is where a decimal number at the start of text stops. There is no
// exponent, as the e of 1em would read as one.
func numberLiteralEnd(text string) int {
	i := 0
	if i < len(text) && (text[i] == '-' || text[i] == '+') {
		i++
	}
	for i < len(text) && (text[i] >= '0' && text[i] <= '9' || text[i] == '.') {
		i++
	}
	return i
}

// numberExpression reads what a person types: +, -, *, /, ^ and brackets over numbers
// that may carry a unit. Text that opens with *, / or ^ works on current, so *2 doubles
// it. The result takes the first unit typed, a bare number counts as that unit, and
// any other unit has to convert into it. No unit at all reports "".
func numberExpression(text string, current float64, units []NumberUnit) (float64, string, bool) {
	text = strings.TrimSpace(text)
	if first, _ := utf8.DecodeRuneInString(text); strings.ContainsRune("*/^×÷", first) {
		text = strconv.FormatFloat(current, 'f', -1, 64) + text
	}
	p := &numberParser{text: []rune(text), units: units}
	value := p.sum()
	p.space()
	if p.failed || p.at < len(p.text) || !finite(value) {
		return 0, "", false
	}
	return value, p.unit, true
}

type numberParser struct {
	text   []rune
	at     int
	units  []NumberUnit
	unit   string
	failed bool
	depth  int
}

func (p *numberParser) space() {
	for p.at < len(p.text) && unicode.IsSpace(p.text[p.at]) {
		p.at++
	}
}

// operator takes the next character if it is one of ops.
func (p *numberParser) operator(ops string) rune {
	p.space()
	if p.at < len(p.text) && strings.ContainsRune(ops, p.text[p.at]) {
		p.at++
		return p.text[p.at-1]
	}
	return 0
}

func (p *numberParser) sum() float64 {
	value := p.product()
	for !p.failed {
		switch p.operator("+-") {
		case '+':
			value += p.product()
		case '-':
			value -= p.product()
		default:
			return value
		}
	}
	return value
}

func (p *numberParser) product() float64 {
	value := p.power()
	for !p.failed {
		switch p.operator("*/×÷") {
		case '*', '×':
			value *= p.power()
		case '/', '÷':
			value /= p.power()
		default:
			return value
		}
	}
	return value
}

func (p *numberParser) power() float64 {
	base := p.signed()
	if p.operator("^") != 0 {
		return math.Pow(base, p.power())
	}
	return base
}

func (p *numberParser) signed() float64 {
	if p.depth++; p.depth > 64 {
		p.failed = true
		return 0
	}
	defer func() { p.depth-- }()
	switch p.operator("+-") {
	case '+':
		return p.signed()
	case '-':
		return -p.signed()
	}
	if p.operator("(") != 0 {
		value := p.sum()
		if p.operator(")") == 0 {
			p.failed = true
		}
		return value
	}
	return p.literal()
}

// literal is a number and any unit directly after it.
func (p *numberParser) literal() float64 {
	p.space()
	start := p.at
	for p.at < len(p.text) && (p.text[p.at] >= '0' && p.text[p.at] <= '9' || p.text[p.at] == '.') {
		p.at++
	}
	value, err := strconv.ParseFloat(string(p.text[start:p.at]), 64)
	if err != nil {
		p.failed = true
		return 0
	}
	start = p.at
	for p.at < len(p.text) && (unicode.IsLetter(p.text[p.at]) || p.text[p.at] == '%') {
		p.at++
	}
	if start == p.at {
		return value
	}
	unit := string(p.text[start:p.at])
	found := slices.IndexFunc(p.units, func(u NumberUnit) bool { return u.Value == unit })
	if found < 0 {
		p.failed = true
		return 0
	}
	if p.unit == "" {
		p.unit = unit
		return value
	}
	if p.unit == unit {
		return value
	}
	into := slices.IndexFunc(p.units, func(u NumberUnit) bool { return u.Value == p.unit })
	if p.units[found].Factor <= 0 || p.units[into].Factor <= 0 {
		p.failed = true
		return 0
	}
	return value * p.units[found].Factor / p.units[into].Factor
}

// stepDecimals is how many decimals a step has.
func stepDecimals(step float64) int {
	text := strconv.FormatFloat(step, 'f', -1, 64)
	if dot := strings.IndexByte(text, '.'); dot >= 0 {
		return min(len(text)-dot-1, 12)
	}
	return 0
}

// roundDecimals rounds through decimal text, which leaves no binary tail such as
// 0.30000000000000004 to show in a field or write to a file.
func roundDecimals(value float64, decimals int) float64 {
	rounded, err := strconv.ParseFloat(strconv.FormatFloat(value, 'f', decimals, 64), 64)
	if err != nil {
		return value
	}
	return rounded
}

func validNumberUnits(options NumberInputOptions) error {
	seen := map[string]bool{}
	for _, unit := range options.Units {
		if unit.Value == "" || seen[unit.Value] {
			return fmt.Errorf("number input unit %q is empty or repeated", unit.Value)
		}
		seen[unit.Value] = true
		if !finite(unit.Step) || unit.Step < 0 || !finite(unit.Factor) || unit.Factor < 0 || unit.Precision < 0 {
			return fmt.Errorf("number input unit %q needs a finite, positive step and factor", unit.Value)
		}
	}
	for _, keyword := range options.Keywords {
		if keyword == "" || seen[keyword] {
			return fmt.Errorf("number input keyword %q is empty or repeated", keyword)
		}
		seen[keyword] = true
	}
	if len(options.Units) > 0 && options.Suffix != "" {
		return fmt.Errorf("number input takes Units or a Suffix, not both")
	}
	if !finite(options.Step) || options.Step < 0 || options.Precision < 0 {
		return fmt.Errorf("number input needs a finite, positive step")
	}
	if options.Min != nil && !finite(*options.Min) || options.Max != nil && !finite(*options.Max) ||
		options.Min != nil && options.Max != nil && *options.Min > *options.Max {
		return fmt.Errorf("number input range is not valid")
	}
	return nil
}
