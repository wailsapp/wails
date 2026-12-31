package datasamples

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func setRuleNow(t *testing.T, now time.Time) {
	t.Helper()
	previous := ruleNow
	ruleNow = func() time.Time { return now }
	t.Cleanup(func() { ruleNow = previous })
}

var walkthroughDay = uxWalkthrough5Now

func sampleRowsOf(t *testing.T, schema DatabaseSchema, table string) []map[string]any {
	t.Helper()
	found, ok := schema.Table(table)
	if !ok {
		t.Fatalf("no table %s", table)
	}
	return found.SampleRows
}

func sampleNumberOf(value any) float64 {
	n, _ := sampleNumber(value)
	return n
}

var uxWalkthrough5Now = time.Date(2026, time.March, 18, 10, 30, 0, 0, time.UTC)

// sampleRowsFor is count rows for table on its own, as the generator makes
// them before it reads the other tables.
func sampleRowsFor(table *DatabaseTable, count int) []map[string]any {
	return sampleRowsFrom(table, 0, count)
}

// sampleRowsFrom is the rows that follow start rows, continuing the sequence.
func sampleRowsFrom(table *DatabaseTable, start, count int) []map[string]any {
	return sampleRowsWithOptions(table, start, count, nil)
}

// sampleRowsWithOptions is sampleRowsFrom where options lists, by column,
// the values a column is chosen from.
func sampleRowsWithOptions(table *DatabaseTable, start, count int, options map[string][]string) []map[string]any {
	return generateSampleRowsIn(nil, table, start, count, options)
}

// quickTypes are the type words a quickSchema column may end with.
var quickTypes = map[string]string{
	"text": "text", "string": "text", "email": "text", "url": "text", "phone": "text",
	"integer": "integer", "int": "integer", "number": "integer",
	"real": "real", "decimal": "real", "float": "real", "money": "real", "currency": "real",
	"boolean": "boolean", "bool": "boolean",
	"date": "date", "datetime": "datetime", "timestamp": "datetime", "time": ColumnTypeTime,
}

// quickSchema reads lines such as "units: property, name, bedrooms integer" as
// the generator's tables, as the source Constructor's quick tables read them,
// guessing only a date (_on, _date) and a moment (_at) by name: a column is
// text unless a type word follows its name; "(A, B)" are its choices, "= x" its default and a trailing * makes it
// required; "→ table", or a name that is an earlier table's in the singular,
// makes it a reference.
func quickSchema(t *testing.T, lines ...string) DatabaseSchema {
	t.Helper()
	var schema DatabaseSchema
	for _, line := range lines {
		name, rest, ok := strings.Cut(line, ":")
		if !ok {
			t.Fatalf("%q names no table", line)
		}
		table := &DatabaseTable{Name: strings.TrimSpace(name)}
		for _, spec := range splitQuick(rest) {
			table.Columns = append(table.Columns, quickColumn(schema, spec))
		}
		schema.Tables = append(schema.Tables, table)
	}
	return schema
}

// splitQuick splits columns at commas outside brackets.
func splitQuick(text string) []string {
	var parts []string
	depth, start := 0, 0
	for i, r := range text {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(text[start:i]))
				start = i + 1
			}
		}
	}
	return append(parts, strings.TrimSpace(text[start:]))
}

func quickColumn(schema DatabaseSchema, spec string) *DatabaseColumn {
	column := &DatabaseColumn{}
	if before, after, ok := strings.Cut(spec, "→"); ok {
		column.Type, column.References = ColumnTypeReference, strings.TrimSpace(after)
		spec = before
	}
	if open := strings.Index(spec, "("); open >= 0 {
		end := strings.LastIndex(spec, ")")
		for _, choice := range strings.FieldsFunc(spec[open+1:end], func(r rune) bool { return r == ',' || r == '|' }) {
			column.Choices = append(column.Choices, strings.TrimSpace(choice))
		}
		spec = spec[:open] + spec[end+1:]
	}
	if before, after, ok := strings.Cut(spec, "="); ok {
		column.Default = strings.TrimSpace(after)
		spec = before
	}
	words := strings.Fields(spec)
	if len(words) > 1 {
		if kind, ok := quickTypes[strings.ToLower(words[len(words)-1])]; ok && column.Type == "" {
			column.Type = kind
			words = words[:len(words)-1]
		}
	}
	name := strings.Join(words, "_")
	column.Name, column.Required = strings.TrimSuffix(name, "*"), strings.HasSuffix(name, "*")
	if column.Type == "" {
		column.Type = "text"
		switch {
		case len(column.Choices) > 0:
		case strings.HasSuffix(column.Name, "_at"):
			column.Type = "datetime" // the one guess kept: a moment by its name
		case strings.HasSuffix(column.Name, "_on") || strings.HasSuffix(column.Name, "_date"):
			column.Type = "date"
		}
		if column.Type == "text" && len(column.Choices) == 0 {
			singular := strings.TrimSuffix(column.Name, "_id")
			for _, table := range schema.Tables {
				key := table.Key()
				if key == singular+"s" || key == singular+"es" || key == strings.TrimSuffix(singular, "y")+"ies" {
					column.Type, column.References = ColumnTypeReference, key
				}
			}
		}
	}
	return column
}

// generateAll gives every table of schema count sample rows, in order, as
// Suggest samples does for each object of an application about domain.
func generateAll(t *testing.T, domain string, schema DatabaseSchema, count int) DatabaseSchema {
	t.Helper()
	schema.domain = domain
	for _, table := range schema.Tables {
		table.SampleRows = generateRecords(schema, table, nil, count, nil)
	}
	return schema
}

// columnTexts is column of table's sample rows, as text.
func columnTexts(schema DatabaseSchema, table, column string) []string {
	found, _ := schema.Table(table)
	var out []string
	for _, row := range found.SampleRows {
		out = append(out, fmt.Sprint(row[column]))
	}
	return out
}
