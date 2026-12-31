package viewgen

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// These are the changes to an object that have no command of their own in the first
// version of wails3 edit data: a field's settings, computed values, samples and rules.
// Constructor's Data tab, wails3 edit data and the wails_data_* tools all make them
// here, each through UpdateObject, so that the three write the same bytes for the same
// change. Nothing here checks an expression or a rule against the code an application
// runs: that is internal/datalogic, which the wails3 CLI does not link. Each caller
// checks in its own way before UpdateObject writes.

// FieldSettings is what can change about a field besides its name. A nil value stays
// as it is. Key makes the field the key in place of the one there is: an object has
// one key, so there is no unsetting it. Clear names what to take away, by its key in
// the data file, for a setting whose empty value would be a value.
//
// Choices, Default, OnUpdate, Unique and the bounds say what a value may be: the
// application checks every write against them, and dataobject.Validate refuses one
// that no record could meet. An empty Choices, Default or OnUpdate takes it away.
type FieldSettings struct {
	Label        *string   `json:"label,omitempty"`
	Type         *string   `json:"type,omitempty"`
	Key          bool      `json:"key,omitempty"`
	Required     *bool     `json:"required,omitempty"`
	Choices      *[]string `json:"choices,omitempty"`
	Default      *string   `json:"default,omitempty"`
	OnUpdate     *string   `json:"onUpdate,omitempty"`
	Unique       *bool     `json:"unique,omitempty"`
	Min          *float64  `json:"min,omitempty"`
	Max          *float64  `json:"max,omitempty"`
	ExclusiveMin *float64  `json:"exclusiveMin,omitempty"`
	ExclusiveMax *float64  `json:"exclusiveMax,omitempty"`
	MaxLength    *int      `json:"maxLength,omitempty"`
	// Currency is a money field's ISO 4217 code, such as EUR. A field that becomes
	// money without one takes ProjectCurrency's, and one that stops being money loses
	// it.
	Currency *string `json:"currency,omitempty"`
	// References names the object whose records the field points at, by its file's
	// name, with or without .data.json, as a suggestion's holds gives it, and Display
	// the field of that object that shows for one, by its ID. An
	// empty References takes the reference away, and its display with it.
	// WithReferenceTarget gives them what the target object says.
	References *string  `json:"references,omitempty"`
	Display    *string  `json:"display,omitempty"`
	Clear      []string `json:"clear,omitempty"`
}

// ClearableSettings are the keys FieldSettings.Clear can name.
func ClearableSettings() []string {
	return []string{"label", "choices", "default", "onUpdate", "unique", "min", "max", "exclusiveMin", "exclusiveMax", "maxLength", "currency", "references", "display"}
}

// Empty reports settings that change nothing.
func (s FieldSettings) Empty() bool {
	return s.Label == nil && s.Type == nil && !s.Key && s.Required == nil && s.Choices == nil && s.Default == nil &&
		s.OnUpdate == nil && s.Unique == nil && s.Min == nil && s.Max == nil && s.ExclusiveMin == nil &&
		s.ExclusiveMax == nil && s.MaxLength == nil && s.Currency == nil && s.References == nil && s.Display == nil && len(s.Clear) == 0
}

// ApplyFieldSettings changes a field, found by its name in Go or in a view, or by its
// ID.
func ApplyFieldSettings(object *dataobject.Object, name string, settings FieldSettings) error {
	if settings.Empty() {
		return errors.New("say what to change: a label, a type, the key, required, choices, a default, onUpdate, unique, a bound, a currency or a reference")
	}
	target, found := object.Field(name)
	if !found {
		return fmt.Errorf("%s has no field %s", object.Name, name)
	}
	set := map[string]bool{"label": settings.Label != nil, "choices": settings.Choices != nil, "default": settings.Default != nil,
		"onUpdate": settings.OnUpdate != nil, "unique": settings.Unique != nil, "min": settings.Min != nil, "max": settings.Max != nil,
		"exclusiveMin": settings.ExclusiveMin != nil, "exclusiveMax": settings.ExclusiveMax != nil, "maxLength": settings.MaxLength != nil,
		"currency": settings.Currency != nil, "references": settings.References != nil, "display": settings.Display != nil}
	for _, key := range settings.Clear {
		switch {
		case !slices.Contains(ClearableSettings(), key):
			return fmt.Errorf("%q cannot be cleared. Clear %s", key, strings.Join(ClearableSettings(), ", "))
		case set[key]:
			return fmt.Errorf("%s is both given and cleared", key)
		}
		switch key {
		case "label":
			target.Label = ""
		case "choices":
			target.Choices = nil
		case "default":
			target.Default = ""
		case "onUpdate":
			target.OnUpdate = ""
		case "unique":
			target.Unique = false
		case "min":
			target.Min = nil
		case "max":
			target.Max = nil
		case "exclusiveMin":
			target.ExclusiveMin = nil
		case "exclusiveMax":
			target.ExclusiveMax = nil
		case "maxLength":
			target.MaxLength = nil
		case "currency":
			target.Currency = ""
		case "references":
			target.References, target.Display = "", ""
		case "display":
			target.Display = ""
		}
	}
	if settings.Label != nil {
		target.Label = strings.TrimSpace(*settings.Label)
	}
	if settings.Type != nil {
		if _, known := dataobject.TypeNamed(*settings.Type); !known {
			return fmt.Errorf("%q is not a type. Use %s", *settings.Type, strings.Join(dataobject.TypeNames(), ", "))
		}
		target.Type = *settings.Type
		if target.Type != dataobject.TypeMoney {
			target.Currency = ""
		}
	}
	if settings.Currency != nil {
		target.Currency = strings.ToUpper(strings.TrimSpace(*settings.Currency))
	}
	if settings.References != nil {
		target.References = referenceName(*settings.References)
		if target.References == "" {
			target.Display = ""
		}
	}
	if settings.Display != nil {
		target.Display = strings.TrimSpace(*settings.Display)
	}
	if settings.Required != nil {
		target.Required = *settings.Required
	}
	if settings.Choices != nil {
		var choices []string
		for _, choice := range *settings.Choices {
			choices = append(choices, strings.TrimSpace(choice))
		}
		target.Choices = choices
	}
	if settings.Default != nil {
		target.Default = strings.TrimSpace(*settings.Default)
	}
	if settings.OnUpdate != nil {
		target.OnUpdate = strings.TrimSpace(*settings.OnUpdate)
	}
	if settings.Unique != nil {
		target.Unique = *settings.Unique
	}
	for _, bound := range []struct {
		given *float64
		to    **float64
	}{{settings.Min, &target.Min}, {settings.Max, &target.Max}, {settings.ExclusiveMin, &target.ExclusiveMin}, {settings.ExclusiveMax, &target.ExclusiveMax}} {
		if bound.given != nil {
			value := *bound.given
			*bound.to = &value
		}
	}
	if settings.MaxLength != nil {
		length := *settings.MaxLength
		target.MaxLength = &length
	}
	if settings.Key {
		id := target.ID
		for i := range object.Fields {
			object.Fields[i].Key = object.Fields[i].ID == id
		}
	}
	return nil
}

// ComputedID makes a computed value's ID from its name, as a field's is made: unlike
// any field's or computed value's the object has or has had.
func ComputedID(object *dataobject.Object, name string) string {
	var id strings.Builder
	runes := []rune(name)
	for i, r := range runes {
		if r >= 'A' && r <= 'Z' && i > 0 && (runes[i-1] < 'A' || runes[i-1] > 'Z' || i+1 < len(runes) && runes[i+1] >= 'a' && runes[i+1] <= 'z') {
			id.WriteByte('_')
		}
		id.WriteString(strings.ToLower(string(r)))
	}
	taken := func(candidate string) bool {
		for _, field := range append(slices.Clone(object.Fields), object.Retired...) {
			if strings.EqualFold(field.ID, candidate) {
				return true
			}
		}
		return slices.ContainsFunc(object.Computed, func(c dataobject.Computed) bool { return strings.EqualFold(c.ID, candidate) })
	}
	candidate := id.String()
	for n := 2; taken(candidate); n++ {
		candidate = fmt.Sprintf("%s_%d", id.String(), n)
	}
	return candidate
}

// FindComputed finds a computed value by its name in Go or in a view, or by its ID,
// or returns -1.
func FindComputed(object *dataobject.Object, name string) int {
	return slices.IndexFunc(object.Computed, func(c dataobject.Computed) bool {
		return c.Name == name || c.ID == name || dataobject.ViewName(c.Name) == name
	})
}

// ApplyComputed gives a computed value its expression, adding it if the object has no
// value by that name. A label that is not nil replaces the value's label.
func ApplyComputed(object *dataobject.Object, name, expression string, label *string) error {
	expression = strings.TrimSpace(expression)
	if expression == "" {
		return errors.New("a computed value needs an expression")
	}
	at := FindComputed(object, name)
	if at < 0 {
		at = FindComputed(object, dataobject.GoName(name)) // stock value is StockValue
	}
	if at >= 0 {
		object.Computed[at].Expr = expression
		if label != nil {
			object.Computed[at].Label = strings.TrimSpace(*label)
		}
		return nil
	}
	goName := dataobject.GoName(name)
	if !dataobject.IsGoName(goName) {
		return fmt.Errorf("%q cannot name a computed value: it must be one word starting with a capital", name)
	}
	value := dataobject.Computed{ID: ComputedID(object, goName), Name: goName, Expr: expression}
	if label != nil {
		value.Label = strings.TrimSpace(*label)
	}
	object.Computed = append(object.Computed, value)
	return nil
}

// ApplyRemoveComputed takes a computed value out. Nothing stores one, so nothing is
// kept.
func ApplyRemoveComputed(object *dataobject.Object, name string) error {
	at := FindComputed(object, name)
	if at < 0 {
		return fmt.Errorf("%s has no computed value %s", object.Name, name)
	}
	object.Computed = slices.Delete(object.Computed, at, at+1)
	return nil
}

// ParseSample reads text typed for a field as the value a data file holds, as JSON
// gives it to the application, or says what is wrong with it. Empty text is no value.
func ParseSample(field dataobject.Field, text string) (any, string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, ""
	}
	switch field.Type {
	case "int":
		n, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			return nil, "A whole number, such as 12"
		}
		return n, ""
	case "float64":
		n, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, "A number, such as 4.5"
		}
		return n, ""
	case dataobject.TypeMoney:
		// Typed as a person writes money, £1,234.50, and kept to the penny.
		n, ok := dataobject.ParseNumber(text, "")
		if !ok {
			return nil, "An amount, such as 4.50"
		}
		return dataobject.RoundMoney(n, field.Currency), ""
	case dataobject.TypeTimeOfDay:
		clock, ok := dataobject.ParseTimeOfDay(text)
		if !ok {
			return nil, "A time of day, such as 09:30 or 9.30pm"
		}
		return clock, ""
	case "bool":
		switch strings.ToLower(text) {
		case "true", "yes", "on", "1":
			return true, ""
		case "false", "no", "off", "0":
			return false, ""
		}
		return nil, "Yes or no"
	case "time":
		for _, layout := range []string{time.RFC3339, "2006-01-02 15:04", time.DateOnly} {
			if _, err := time.Parse(layout, text); err == nil {
				return text, ""
			}
		}
		return nil, "A date, such as 2026-03-18, or 2026-03-18 07:00"
	case "[]string":
		var items []any
		if strings.HasPrefix(text, "[") {
			// Read as SampleValue reads a list given as one: [] is an empty list, and
			// each item is text, so null is not taken as "".
			var list []any
			if err := json.Unmarshal([]byte(text), &list); err != nil || slices.ContainsFunc(list, func(item any) bool { _, isText := item.(string); return !isText }) {
				return nil, `Words with commas between, or a list such as ["ACME, Inc.", "Other"]`
			}
			return append([]any{}, list...), ""
		}
		for _, item := range strings.Split(text, ",") {
			if item = strings.TrimSpace(item); item != "" {
				items = append(items, item)
			}
		}
		return items, ""
	}
	return text, ""
}

// SampleValue reads a value given as JSON for a field, as a tool gives one: text is
// read as a person's typing is, by ParseSample, and a number, a yes or no, or a list
// must be what the field holds. nil is no value.
func SampleValue(field dataobject.Field, value any) (any, error) {
	refuse := func(message string) error { return fmt.Errorf("%s: %s", field.Name, message) }
	switch typed := value.(type) {
	case nil:
		return nil, nil
	case string:
		parsed, problem := ParseSample(field, typed)
		if problem != "" {
			return nil, refuse(problem)
		}
		return parsed, nil
	case float64:
		switch field.Type {
		case "int":
			if typed != math.Trunc(typed) || math.Abs(typed) > 1<<53 {
				return nil, refuse("A whole number, such as 12")
			}
			return int64(typed), nil
		case "float64":
			return typed, nil
		case dataobject.TypeMoney:
			return dataobject.RoundMoney(typed, field.Currency), nil
		}
		return ParseSampleText(field, strconv.FormatFloat(typed, 'f', -1, 64))
	case int:
		return SampleValue(field, int64(typed))
	case int64:
		// Read as its digits are, so a whole number past 2^53 is not rounded as a
		// float64 first.
		return ParseSampleText(field, strconv.FormatInt(typed, 10))
	case bool:
		if field.Type != "bool" {
			return ParseSampleText(field, strconv.FormatBool(typed))
		}
		return typed, nil
	case []any:
		if field.Type != "[]string" {
			return nil, refuse("a list is only for a []string field")
		}
		items := make([]any, 0, len(typed))
		for _, item := range typed {
			text, ok := item.(string)
			if !ok {
				return nil, refuse("each item of a list is text")
			}
			items = append(items, text)
		}
		return items, nil
	case []string:
		items := make([]any, len(typed))
		for i, item := range typed {
			items[i] = item
		}
		return SampleValue(field, items)
	}
	return nil, refuse(fmt.Sprintf("%v is not a value a data file holds", value))
}

// ParseSampleText is ParseSample with its problem as an error naming the field.
func ParseSampleText(field dataobject.Field, text string) (any, error) {
	parsed, problem := ParseSample(field, text)
	if problem != "" {
		return nil, fmt.Errorf("%s: %s", field.Name, problem)
	}
	return parsed, nil
}

// SetSampleField sets a field in a sample under its ID, taking out any other name the
// file gave it. A nil value takes it out.
func SetSampleField(object *dataobject.Object, sample map[string]any, field dataobject.Field, value any) {
	for name := range sample {
		if found, known := object.Field(name); known && found.ID == field.ID {
			delete(sample, name)
		}
	}
	if value != nil {
		sample[field.ID] = value
	}
}

// ApplySamples replaces an object's samples with records given as JSON, by each
// field's name or ID, and sets whether the application seeds its table with them. A
// seed that is nil stays as it is, and no samples leave nothing to seed.
func ApplySamples(object *dataobject.Object, records []map[string]any, seed *bool) error {
	samples := make([]map[string]any, 0, len(records))
	for index, record := range records {
		sample := map[string]any{}
		for name, value := range record {
			field, found := object.Field(name)
			if !found {
				return fmt.Errorf("sample %d names %q, which is not a field of %s", index+1, name, object.Name)
			}
			parsed, err := SampleValue(*field, value)
			if err != nil {
				return fmt.Errorf("sample %d: %w", index+1, err)
			}
			SetSampleField(object, sample, *field, parsed)
		}
		samples = append(samples, sample)
	}
	object.Samples = samples
	if len(samples) == 0 {
		object.Samples = nil
	}
	if seed != nil {
		object.Seed = *seed
	}
	if len(object.Samples) == 0 {
		object.Seed = false
	}
	return nil
}

// RuleID makes a rule's ID from its name, unlike any rule's the object has.
func RuleID(object *dataobject.Object, name string) string {
	base := strings.Trim(strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			return r
		case r >= 'A' && r <= 'Z':
			return r - 'A' + 'a'
		}
		return '-'
	}, name), "-")
	for strings.Contains(base, "--") {
		base = strings.ReplaceAll(base, "--", "-")
	}
	if base == "" {
		base = "rule"
	}
	taken := func(candidate string) bool {
		return slices.ContainsFunc(object.Rules, func(r dataobject.Rule) bool { return r.ID == candidate })
	}
	candidate := base
	for n := 2; taken(candidate); n++ {
		candidate = fmt.Sprintf("%s-%d", base, n)
	}
	return candidate
}

// ApplyRule puts a rule in place of the one with its ID, or adds it. A rule with no ID
// is new, and gets one from its name. Its conditions and actions are written with
// their keys in order, so that the same rule is the same bytes however it was given.
func ApplyRule(object *dataobject.Object, rule dataobject.Rule) error {
	if rule.ID == "" {
		rule.ID = RuleID(object, rule.Name)
	}
	for _, list := range []struct {
		items []json.RawMessage
		what  string
	}{{rule.Conditions, "condition"}, {rule.Actions, "action"}} {
		for index, raw := range list.items {
			ordered, err := orderedJSON(raw)
			if err != nil {
				return fmt.Errorf("rule %s, %s %d: %w", rule.ID, list.what, index+1, err)
			}
			list.items[index] = ordered
		}
	}
	if at := slices.IndexFunc(object.Rules, func(r dataobject.Rule) bool { return r.ID == rule.ID }); at >= 0 {
		object.Rules[at] = rule
		return nil
	}
	object.Rules = append(object.Rules, rule)
	return nil
}

// orderedJSON writes a JSON value again with its keys in order, its numbers as they
// were written, and nothing escaped for HTML.
func orderedJSON(raw json.RawMessage) (json.RawMessage, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, errors.New("holds more than one value, or text after it")
	}
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return json.RawMessage(bytes.TrimSpace(out.Bytes())), nil
}

// ApplyRemoveRule takes a rule out, by its ID.
func ApplyRemoveRule(object *dataobject.Object, id string) error {
	at := slices.IndexFunc(object.Rules, func(r dataobject.Rule) bool { return r.ID == id })
	if at < 0 {
		return fmt.Errorf("%s has no rule %s", object.Name, id)
	}
	object.Rules = slices.Delete(object.Rules, at, at+1)
	return nil
}

// WithProjectCurrency is settings that make a field money taking the currency the
// project's money is already in, so that a project's currency is chosen once: the
// Data tab and the tools both ask through here. Settings that name a currency, or
// clear it, or a field that is already money, are left as they are.
func (s FieldSettings) WithProjectCurrency(objects []*dataobject.Object, field dataobject.Field) FieldSettings {
	if s.Type == nil || *s.Type != dataobject.TypeMoney || s.Currency != nil || field.Type == dataobject.TypeMoney || slices.Contains(s.Clear, "currency") {
		return s
	}
	if code := dataobject.ProjectCurrency(objects); code != "" {
		s.Currency = &code
	}
	return s
}

// ApplyObjectLocale writes an object's numbers and money in a locale's separators: a
// BCP 47 tag such as de-DE, written as BCP 47 writes it, so de_de is de-DE. Empty takes
// the locale away, and the object's numbers are written as English writes them. The
// Data tab, wails3 edit data set-object and wails_data_set_object all set it here.
func ApplyObjectLocale(object *dataobject.Object, locale string) error {
	locale = strings.TrimSpace(locale)
	if locale == "" {
		object.Locale = ""
		return nil
	}
	tag, known := dataobject.CanonicalLocale(locale)
	if !known {
		return fmt.Errorf("%q is not a locale this wails3 knows: give a BCP 47 tag such as en-GB or de-DE; these write numbers other than as English does: %s", locale, strings.Join(dataobject.NumberLocaleTags(), ", "))
	}
	object.Locale = tag
	return nil
}

// WithReferenceTarget is settings that make a field reference another object, given
// what that object says: the field takes the type of the object's key, unless the
// settings give one, and a display given by the name of one of its fields is that
// field's ID. A target there is no data file of is left for dataobject.Check to refuse,
// with the objects there are. wails3 edit data set-field, wails_data_set_field and the
// Data tab's reference control all ask through here.
func (s FieldSettings) WithReferenceTarget(objects []*dataobject.Object) (FieldSettings, error) {
	if s.References == nil || referenceName(*s.References) == "" {
		return s, nil
	}
	name := referenceName(*s.References)
	var target *dataobject.Object
	for _, object := range objects {
		if object.File == name {
			target = object
		}
	}
	if target == nil {
		return s, nil
	}
	if s.Type == nil {
		kind := target.Key().Type
		s.Type = &kind
	}
	if s.Display != nil && strings.TrimSpace(*s.Display) != "" {
		shown, found := target.Field(strings.TrimSpace(*s.Display))
		if !found {
			var names []string
			for _, field := range target.Fields {
				if !field.Key {
					names = append(names, field.Name)
				}
			}
			return s, fmt.Errorf("%s has no field %s to show for its records: it has %s", target.Name, strings.TrimSpace(*s.Display), strings.Join(names, ", "))
		}
		id := shown.ID
		s.Display = &id
	}
	return s, nil
}

// referenceName is the object a reference names, by its file's name.
func referenceName(given string) string {
	return strings.TrimSuffix(strings.TrimSpace(given), dataobject.Extension)
}
