package dataobject

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// A field's choices, default, checks and bounds, which say what its values may be. One
// checker serves every write: internal/datalogic runs it for a data-source's Save,
// in Constructor's canvas, a development run and a shipped application alike, and
// Validate runs it on a default, so that no default is one its own field refuses.

// The checks a value can fail, as a Refusal names them.
const (
	RuleRequired     = "required"
	RuleUnique       = "unique"
	RuleChoices      = "choices"
	RuleMin          = "min"
	RuleMax          = "max"
	RuleExclusiveMin = "exclusiveMin"
	RuleExclusiveMax = "exclusiveMax"
	RuleMaxLength    = "maxLength"
	RuleTimeOfDay    = "timeOfDay"
)

// The defaults that are not constants.
const (
	// DefaultNow is the moment a record is made: the date and time of a time field,
	// and as text in a string field.
	DefaultNow = "now"
	// DefaultToday is the day a record is made.
	DefaultToday = "today"
	// OnUpdateNow sets a field to the moment of every update.
	OnUpdateNow = "now"
)

// Time layouts of a time as text: a day, a day and a minute, and the full moment.
const (
	DayLayout    = time.DateOnly
	MinuteLayout = "2006-01-02 15:04"
)

// IsNumber reports a field whose values are numbers, which Min and Max bound.
func (f Field) IsNumber() bool { return f.Type == "int" || f.Type == "float64" || f.Type == TypeMoney }

// IsText reports a field holding one string, which Choices and MaxLength apply to.
func (f Field) IsText() bool { return f.Type == "string" || f.Type == "text" }

// Title is how a message names the field: its label, or its name in words, so
// UnitPrice is Unit price.
func (f Field) Title() string {
	if f.Label != "" {
		return f.Label
	}
	return Words(f.Name)
}

// Words spells a Go name as words: UnitPrice is Unit price, and ID stays ID.
func Words(name string) string {
	runes := []rune(name)
	var words strings.Builder
	for i, r := range runes {
		starts := i > 0 && unicode.IsUpper(r) && (!unicode.IsUpper(runes[i-1]) || i+1 < len(runes) && unicode.IsLower(runes[i+1]))
		if starts {
			words.WriteByte(' ')
		}
		if starts && (i+1 >= len(runes) || unicode.IsLower(runes[i+1])) {
			r = unicode.ToLower(r)
		}
		words.WriteRune(r)
	}
	return words.String()
}

// valuesProblem says what is wrong with a field's choices, default and checks, or
// nothing. A choice, a bound or a default that could never be met is an error here,
// not something to find when every record is refused.
func (f Field) valuesProblem() string {
	if len(f.Choices) > 0 {
		if !f.IsText() {
			return fmt.Sprintf("choices are for a string or text field, and this is %s", f.Type)
		}
		for i, choice := range f.Choices {
			if strings.TrimSpace(choice) != choice || choice == "" {
				return fmt.Sprintf("choice %d, %q, is empty or has spaces around it", i+1, choice)
			}
			if at := slices.IndexFunc(f.Choices[:i], func(other string) bool { return strings.EqualFold(other, choice) }); at >= 0 {
				return fmt.Sprintf("choices %d and %d are both %q", at+1, i+1, choice)
			}
		}
	}
	if f.MaxLength != nil {
		if !f.IsText() {
			return fmt.Sprintf("maxLength is for a string or text field, and this is %s", f.Type)
		}
		if *f.MaxLength < 1 {
			return "maxLength must be 1 or more"
		}
		for _, choice := range f.Choices {
			if utf8.RuneCountInString(choice) > *f.MaxLength {
				return fmt.Sprintf("choice %q is longer than maxLength %d, so it could never be saved", choice, *f.MaxLength)
			}
		}
	}
	bounds := map[string]*float64{RuleMin: f.Min, RuleMax: f.Max, RuleExclusiveMin: f.ExclusiveMin, RuleExclusiveMax: f.ExclusiveMax}
	for _, name := range []string{RuleMin, RuleMax, RuleExclusiveMin, RuleExclusiveMax} {
		if bound := bounds[name]; bound != nil && !f.IsNumber() {
			return fmt.Sprintf("%s is for an int or float64 field, and this is %s", name, f.Type)
		} else if bound != nil && (math.IsNaN(*bound) || math.IsInf(*bound, 0)) {
			return fmt.Sprintf("%s must be a number", name)
		}
	}
	// lowest and highest give the bound that decides each end, so an end is exclusive
	// when the exclusive bound is the one given: at least 5, at most 5 and more than 0
	// is 5.
	low, high := f.lowest(), f.highest()
	if low != nil && high != nil && (*low > *high || *low == *high && (low == f.ExclusiveMin || high == f.ExclusiveMax)) {
		return "its bounds leave no number it can be"
	}
	if first, last, bounded := f.wholeRange(); f.Type == "int" && bounded && first > last {
		return fmt.Sprintf("its bounds leave no whole number it can be: %s", f.Hint())
	}
	if f.Unique && (f.Type == "bool" || f.Type == "[]string") {
		return fmt.Sprintf("a %s field cannot be unique", f.Type)
	}
	if f.OnUpdate != "" && (f.OnUpdate != OnUpdateNow || f.Type != "time" && f.Type != TypeTimeOfDay && !f.IsText()) {
		return fmt.Sprintf("onUpdate %q is not one it can have: a time, timeOfDay, string or text field can have \"now\", which sets it to the moment of each update", f.OnUpdate)
	}
	if f.Default == "" {
		return ""
	}
	if f.Key {
		return "the key is given its own value, so it has no default"
	}
	if _, follows := f.Follows(); follows {
		return "" // the object says whether what it follows is a date
	}
	value, err := f.defaultValue(time.Date(2026, 12, 24, 9, 30, 0, 0, time.UTC))
	if err != nil {
		if readsAPath(f.Default) {
			// Written as a value read from another record, which a default is not.
			return fmt.Sprintf(`%v. A default is a value: to keep one from the record a reference points at, as it is when this record is added, give the object a rule on create that sets it, {"type": "record.set", "params": {"field": %q, "expr": %q}}`, err, f.ID, f.Default)
		}
		return err.Error()
	}
	if problem, _ := f.Problem(Plain(value)); problem != "" {
		return fmt.Sprintf("its default %q is refused: it %s", f.Default, problem)
	}
	return ""
}

// readsAPath reports whether text is written as a path an expression reads, such as
// item.price.
func readsAPath(text string) bool {
	parts := strings.Split(text, ".")
	if len(parts) < 2 {
		return false
	}
	for _, part := range parts {
		if part == "" || !(part[0] == '_' || 'a' <= part[0]|0x20 && part[0]|0x20 <= 'z') {
			return false
		}
		for _, r := range part {
			if !(r == '_' || 'a' <= r|0x20 && r|0x20 <= 'z' || '0' <= r && r <= '9') {
				return false
			}
		}
	}
	return true
}

// wholeRange is the first and last whole number within a field's bounds, when it has
// both: min 0.5 and max 0.9 have none, and nor do exclusive bounds of 1 and 2.
func (f Field) wholeRange() (first, last float64, bounded bool) {
	low, high := f.lowest(), f.highest()
	if low == nil || high == nil {
		return 0, 0, false
	}
	first, last = math.Ceil(*low), math.Floor(*high)
	if low != f.Min && first == *low {
		first++ // above an exclusive bound
	}
	if high != f.Max && last == *high {
		last--
	}
	return first, last, true
}

// lowest and highest are the bounds a value must be within, whichever kind they are.
func (f Field) lowest() *float64 {
	if f.Min != nil && (f.ExclusiveMin == nil || *f.Min > *f.ExclusiveMin) {
		return f.Min
	}
	return f.ExclusiveMin
}

func (f Field) highest() *float64 {
	if f.Max != nil && (f.ExclusiveMax == nil || *f.Max < *f.ExclusiveMax) {
		return f.Max
	}
	return f.ExclusiveMax
}

// DefaultAt is the value a new record's field starts as, made at now: a time.Time,
// a string, a float64 for a number, or a bool. known is false for a field with none.
func (f Field) DefaultAt(now time.Time) (value any, known bool) {
	if f.Default == "" || f.Key {
		return nil, false
	}
	value, err := f.defaultValue(now)
	return value, err == nil
}

// StampAt is what an update sets the field to, made at now. known is false for a
// field that an update leaves as it is.
func (f Field) StampAt(now time.Time) (value any, known bool) {
	if f.OnUpdate != OnUpdateNow {
		return nil, false
	}
	stamp := f
	stamp.Default = DefaultNow
	value, err := stamp.defaultValue(now)
	return value, err == nil
}

func (f Field) defaultValue(now time.Time) (any, error) {
	text := f.Default
	switch {
	case strings.EqualFold(text, DefaultNow) || strings.EqualFold(text, DefaultToday):
		moment := now.Truncate(time.Minute)
		if strings.EqualFold(text, DefaultToday) {
			moment = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		}
		switch {
		case f.Type == "time":
			return moment, nil
		case f.Type == TypeTimeOfDay && strings.EqualFold(text, DefaultNow):
			return TimeOfDayAt(moment), nil
		case f.IsText() && strings.EqualFold(text, DefaultToday):
			return moment.Format(DayLayout), nil
		case f.IsText():
			return moment.Format(MinuteLayout), nil
		}
		return nil, fmt.Errorf("its default %q is for a time, string or text field, and this is %s", text, f.Type)
	}
	switch f.Type {
	case TypeMoney:
		number, ok := ParseNumber(text, "")
		if !ok {
			return nil, fmt.Errorf("its default %q is not an amount of money", text)
		}
		return RoundMoney(number, f.Currency), nil
	case TypeTimeOfDay:
		clock, ok := ParseTimeOfDay(text)
		if !ok {
			return nil, fmt.Errorf("its default %q is not now or a time of day such as 09:30", text)
		}
		return clock, nil
	}
	switch f.Type {
	case "string", "text":
		return text, nil
	case "int":
		number, err := strconv.Atoi(text)
		if err != nil {
			return nil, fmt.Errorf("its default %q is not a whole number", text)
		}
		return float64(number), nil
	case "float64":
		number, err := strconv.ParseFloat(text, 64)
		if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
			return nil, fmt.Errorf("its default %q is not a number", text)
		}
		return number, nil
	case "bool":
		switch strings.ToLower(text) {
		case "true", "yes":
			return true, nil
		case "false", "no":
			return false, nil
		}
		return nil, fmt.Errorf("its default %q is not true or false", text)
	case "time":
		if moment, ok := ParseTime(text); ok {
			return moment, nil
		}
		return nil, fmt.Errorf("its default %q is not now, today or a date such as 2026-12-24", text)
	}
	return nil, fmt.Errorf("a %s field cannot have a default", f.Type)
}

// ParseTime reads a time as a record's text gives one: a day, a day and a minute, a
// day and a second, or RFC 3339.
func ParseTime(text string) (time.Time, bool) {
	text = strings.TrimSpace(text)
	// A time Go set has its seconds, and their fraction, which this layout reads too.
	for _, layout := range []string{time.RFC3339, MinuteLayout, MinuteLayout + ":05", DayLayout} {
		if moment, err := time.ParseInLocation(layout, text, time.Local); err == nil {
			return moment, true
		}
	}
	return time.Time{}, false
}

// FormatTime writes a time as a record's text: nothing for no time, the day alone at
// midnight, and otherwise the day and the minute.
func FormatTime(moment time.Time) string {
	switch {
	case moment.IsZero():
		return ""
	case moment.Hour() == 0 && moment.Minute() == 0 && moment.Second() == 0:
		return moment.Format(DayLayout)
	}
	return moment.Format(MinuteLayout)
}

// Plain is a value as the checks see it: a number is a float64 and a time is text.
func Plain(value any) any {
	switch v := value.(type) {
	case time.Time:
		if v.IsZero() {
			return nil
		}
		return FormatTime(v)
	case int:
		return float64(v)
	}
	return value
}

// Problem says why value breaks the field's choices, bounds or length, in the words
// after its title, such as "must be 5 or less", and names the check. It is "", ""
// for a value that fits. Numbers are float64, as datalogic.Values gives them. An
// empty value is not judged here: Required is about the record.
func (f Field) Problem(value any) (problem, rule string) {
	switch v := value.(type) {
	case float64:
		if !f.IsNumber() {
			return "", ""
		}
		if f.Min != nil && v < *f.Min {
			return "must be " + numberText(*f.Min) + " or more", RuleMin
		}
		if f.Max != nil && v > *f.Max {
			return "must be " + numberText(*f.Max) + " or less", RuleMax
		}
		if f.ExclusiveMin != nil && v <= *f.ExclusiveMin {
			return "must be more than " + numberText(*f.ExclusiveMin), RuleExclusiveMin
		}
		if f.ExclusiveMax != nil && v >= *f.ExclusiveMax {
			return "must be less than " + numberText(*f.ExclusiveMax), RuleExclusiveMax
		}
	case string:
		if f.Type == TypeTimeOfDay && v != "" {
			if clock, ok := ParseTimeOfDay(v); !ok || clock != v {
				return "must be a time of day, such as 09:30", RuleTimeOfDay
			}
			return "", ""
		}
		if !f.IsText() || v == "" {
			return "", ""
		}
		if len(f.Choices) > 0 && !slices.Contains(f.Choices, v) {
			problem := "must be one of " + ChoiceWords(f.Choices)
			if near := NearestChoice(v, f.Choices); near != "" {
				problem += fmt.Sprintf("; did you mean %q?", near)
			}
			return problem, RuleChoices
		}
		if f.MaxLength != nil && utf8.RuneCountInString(v) > *f.MaxLength {
			return "must be at most " + plural(*f.MaxLength, "character"), RuleMaxLength
		}
	}
	return "", ""
}

// Hint describes what the field takes, for a form to show beside it: "one of To do,
// Doing or Done", "1 to 5", "up to 40 characters". It is "" for a field with none.
func (f Field) Hint() string {
	switch {
	case len(f.Choices) > 0:
		return "one of " + ChoiceWords(f.Choices)
	case f.MaxLength != nil:
		return "up to " + plural(*f.MaxLength, "character")
	}
	var parts []string
	switch {
	case f.Min != nil && f.Max != nil:
		parts = append(parts, numberText(*f.Min)+" to "+numberText(*f.Max))
	case f.Min != nil:
		parts = append(parts, numberText(*f.Min)+" or more")
	case f.Max != nil:
		parts = append(parts, numberText(*f.Max)+" or less")
	}
	if f.ExclusiveMin != nil {
		parts = append(parts, "more than "+numberText(*f.ExclusiveMin))
	}
	if f.ExclusiveMax != nil {
		parts = append(parts, "less than "+numberText(*f.ExclusiveMax))
	}
	return strings.Join(parts, ", ")
}

// ChoiceWords lists choices as a sentence does: To do, Doing or Done.
func ChoiceWords(choices []string) string {
	if len(choices) < 2 {
		return strings.Join(choices, "")
	}
	return strings.Join(choices[:len(choices)-1], ", ") + " or " + choices[len(choices)-1]
}

// NearestChoice is the choice a value most likely meant: the same words in another
// case or with other spaces, or one a typo or two away. It is "" when none is near.
func NearestChoice(value string, choices []string) string {
	squeezed := func(text string) string { return strings.ToLower(strings.Join(strings.Fields(text), "")) }
	for _, choice := range choices {
		if squeezed(choice) == squeezed(value) {
			return choice
		}
	}
	best, distance := "", 3
	for _, choice := range choices {
		if utf8.RuneCountInString(choice) < 4 {
			continue
		}
		if d := editDistance(strings.ToLower(value), strings.ToLower(choice)); d < distance {
			best, distance = choice, d
		}
	}
	return best
}

func editDistance(a, b string) int {
	left, right := []rune(a), []rune(b)
	row := make([]int, len(right)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(left); i++ {
		previous := row[0]
		row[0] = i
		for j := 1; j <= len(right); j++ {
			cost := 1
			if left[i-1] == right[j-1] {
				cost = 0
			}
			previous, row[j] = row[j], min(row[j]+1, row[j-1]+1, previous+cost)
		}
	}
	return row[len(right)]
}

func numberText(number float64) string { return strconv.FormatFloat(number, 'f', -1, 64) }

func plural(count int, word string) string {
	if count == 1 {
		return "1 " + word
	}
	return strconv.Itoa(count) + " " + word + "s"
}
