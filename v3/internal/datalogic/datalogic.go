// Package datalogic runs what a data file says beyond its fields: the values worked
// out from a record, and the rules a write sets off. It reads them from the file as
// the application runs, which is what a production build embeds too, so Constructor's
// canvas, a development run and a shipped application all work them out here, with
// the same expression language, and cannot disagree.
//
// It is linked by pkg/fluidui/view/datasource, which only a project with a data file
// imports: an application with no data contains none of it.
package datalogic

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr"
)

// Logic is an object's computed values and rules, ready to run.
type Logic struct {
	object *dataobject.Object
	// set is the objects it was compiled with, whose records its values can read.
	set      *Set
	computed []computed
	rules    []rule
	// schedules are the object's schedules: see schedules.go.
	schedules []schedule
	// reads are the objects whose records its computed values read.
	reads map[string]bool
	// clock is the time its expressions read as now, the data logic's clock, Now,
	// when nil. A Memory sets it: see Memory.SetClock.
	clock func() time.Time
}

// moment is what the object's expressions read as now.
func (l *Logic) moment() time.Time {
	if l.clock != nil {
		return l.clock()
	}
	return Now()
}

type computed struct {
	id, view string
	expr     *expr.Expr
}

// Compile reads an object's computed values and rules, and reports everything wrong
// with them together. An object whose values read other objects' records is compiled
// with them, by CompileSet.
func Compile(object *dataobject.Object) (*Logic, error) {
	set, err := CompileSet([]*dataobject.Object{object})
	if err != nil {
		return nil, err
	}
	return set.Logic(object.File), nil
}

// compile reads l's computed values and rules.
func (l *Logic) compile() error {
	object := l.object
	var problems []error
	fail := func(format string, args ...any) {
		problems = append(problems, fmt.Errorf("%s%s: %s", object.File, dataobject.Extension, fmt.Sprintf(format, args...)))
	}
	l.reads = map[string]bool{}
	for _, value := range object.Computed {
		parsed, err := expr.Parse(value.Expr)
		if err != nil {
			fail("computed %s: %q is not an expression: %v", value.Name, value.Expr, err)
			continue
		}
		if _, err := parsed.Check(l.types(0, l.reads)); err != nil {
			fail("computed %s: %s", value.Name, l.explain(err))
			continue
		}
		if call, name := l.plainTotal(value.Expr); call != "" {
			fail("computed %s: %s", value.Name, l.explainTotal(call, name))
			continue
		}
		l.computed = append(l.computed, computed{id: value.ID, view: dataobject.ViewName(value.Name), expr: parsed})
	}
	if cycle := l.cycle(); cycle != "" {
		fail("computed values read each other in a circle, %s: one of them has to read the record's fields instead", cycle)
		l.computed = nil
	}
	for _, written := range object.Rules {
		compiled, ruleProblems := l.compileRule(written)
		problems = append(problems, ruleProblems...)
		l.rules = append(l.rules, compiled)
	}
	problems = append(problems, l.compileSchedules()...)
	return errors.Join(problems...)
}

func fieldIDs(object *dataobject.Object) []string {
	ids := make([]string, len(object.Fields))
	for i, field := range object.Fields {
		ids[i] = field.ID
	}
	return ids
}

// Names lists the computed values by the names a view uses.
func (l *Logic) Names() []string {
	names := make([]string, len(l.computed))
	for i, value := range l.computed {
		names[i] = value.view
	}
	return names
}

// Value works out a computed value of a record, by its name in a view, as the text a
// view shows. A record is the struct of the object, or a map by field ID. known is
// false for a name that is not computed. A value that reads other records reads none
// here: see ValueWith.
func (l *Logic) Value(record any, name string) (text string, known bool) {
	return l.ValueWith(record, name, nil)
}

// ValueWith is Value reading other records from records: what a reference points at,
// and the records that refer to this one. A reference field, by its name in a view,
// is the text of the record it points at, as Shown says. records may be nil.
func (l *Logic) ValueWith(record any, name string, records Related) (text string, known bool) {
	if field := l.referenceNamed(name); field != nil {
		return l.shownFor(*field, Values(record), records), true
	}
	at := slices.IndexFunc(l.computed, func(value computed) bool { return value.view == name })
	if at < 0 {
		return "", false
	}
	value, err := l.computed[at].expr.Eval(l.envWith(Values(record), records, 0))
	if err != nil {
		return "", true // a value that cannot be worked out shows as nothing, as an empty cell does
	}
	return Text(value), true
}

// Samples are the object's sample records as a view reads them: each field and
// computed value by its name in a view, as text. Constructor's canvas shows these.
// A reference shows the sample it points at, and a computed value reads the samples
// of other objects as it would their records.
func (l *Logic) Samples() []map[string]string {
	records := l.set.sampleRecords()
	rows := make([]map[string]string, 0, len(l.object.Samples))
	defaults := l.Defaults(l.moment())
	for _, sample := range l.object.Samples {
		record := l.sampleRecord(sample, defaults)
		row := map[string]string{}
		for _, field := range l.object.Fields {
			value, given := record[field.ID]
			switch {
			case !given:
			case field.References != "":
				row[dataobject.ViewName(field.Name)] = l.shownFor(field, Values(record), records)
			default:
				row[dataobject.ViewName(field.Name)] = Text(plain(reflect.ValueOf(value)))
			}
		}
		for _, value := range l.computed {
			row[value.view], _ = l.ValueWith(record, value.view, records)
		}
		rows = append(rows, row)
	}
	return rows
}

// sampleRecord is a sample as a seeded record has it: what it gives, the defaults
// of the rest, as the draft it starts from has them, and the dates that follow from
// its own.
func (l *Logic) sampleRecord(sample map[string]any, defaults map[string]any) map[string]any {
	record := l.Sample(sample)
	for id, value := range defaults {
		if _, given := record[id]; !given {
			record[id] = value // as the draft a seeded record starts from has it
		}
	}
	for _, field := range l.object.Fields {
		if _, given := record[field.ID]; !given && field.Type == "bool" {
			record[field.ID] = false // as a stored record holds a yes or no left unwritten
		}
	}
	maps.Copy(record, l.Follow(record))
	return record
}

// Sample is a sample record by field ID, whichever way the file names its fields.
func (l *Logic) Sample(sample map[string]any) map[string]any {
	record := map[string]any{}
	for name, value := range sample {
		if field, known := l.object.Field(name); known {
			record[field.ID] = value
		}
	}
	maps.Copy(record, l.Normalised(record))
	return record
}

// env gives an expression a record's fields and computed values by ID, reading no
// other records: a rule's and a sort's expressions read the record alone.
func (l *Logic) env(values map[string]any) expr.Env {
	return l.envWith(values, nil, 0)
}

// Values reads a record into what expressions and rules see, by field ID: numbers
// are float64, a time is its date, and a list is its items joined.
func Values(record any) map[string]any {
	values := map[string]any{}
	if given, ok := record.(map[string]any); ok {
		for name, value := range given {
			values[name] = plain(reflect.ValueOf(value))
		}
		return values
	}
	held := reflect.ValueOf(record)
	for held.Kind() == reflect.Interface || held.Kind() == reflect.Pointer {
		if held.IsNil() {
			return values
		}
		held = held.Elem()
	}
	if held.Kind() != reflect.Struct {
		return values
	}
	for i := range held.NumField() {
		field := held.Type().Field(i)
		if !field.IsExported() {
			continue
		}
		id, _, _ := strings.Cut(field.Tag.Get("data"), ",")
		if id == "" {
			id = field.Name
		}
		values[id] = plain(held.Field(i))
	}
	return values
}

func plain(value reflect.Value) any {
	if !value.IsValid() {
		return nil
	}
	if moment, ok := value.Interface().(time.Time); ok {
		// As short as the time allows, and never shorter: a date, a minute, or the
		// seconds and their fraction, which text orders as the times are ordered.
		switch {
		case moment.IsZero():
			return nil
		case moment.Second() != 0 || moment.Nanosecond() != 0:
			return moment.Format("2006-01-02 15:04:05.999999999")
		case moment.Hour() == 0 && moment.Minute() == 0:
			return moment.Format(time.DateOnly)
		}
		return moment.Format("2006-01-02 15:04")
	}
	switch value.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(value.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return float64(value.Uint())
	case reflect.Float32, reflect.Float64:
		return value.Float()
	case reflect.Bool:
		return value.Bool()
	case reflect.String:
		return value.String()
	case reflect.Slice:
		if items, ok := value.Interface().([]string); ok {
			return strings.Join(items, ", ")
		}
	}
	return value.Interface()
}

// Text is a value as a view shows it: yes or no, and a number without the noise of
// arithmetic, so 0.1+0.2 shows 0.3.
func Text(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case bool:
		if v {
			return "Yes"
		}
		return "No"
	case float64:
		if math.IsInf(v, 0) || math.IsNaN(v) || v == 0 {
			return strconv.FormatFloat(v, 'f', -1, 64)
		}
		rounded, err := strconv.ParseFloat(strconv.FormatFloat(v, 'g', 15, 64), 64)
		if err != nil {
			return strconv.FormatFloat(v, 'f', -1, 64)
		}
		return strconv.FormatFloat(rounded, 'f', -1, 64)
	}
	return expr.Text(value)
}
