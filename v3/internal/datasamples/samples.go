// Package datasamples makes believable sample records for data objects, so a
// view shows something like real use before there is any: recent dates, a few
// repeated categories, money at a sensible scale, names that fit the field,
// statuses that follow a record's age, and records that agree with the ones
// they refer to, such as payments within what their invoice owes.
//
// It reads only the data objects, never the toolkit or the database, so the
// Data tab, the CLI and agents' tools make the same records. What the
// application would refuse, and what its computed values come to, are hooks
// in Options, which callers fill from the data logic they run.
package datasamples

import (
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// Most is the most sample records one Generate makes.
const Most = MaxGeneratedSampleRows

// Options says what Generate knows beyond the data objects.
type Options struct {
	// Domain is what the application is about, in words such as its name or
	// title: in a "Gradebook" a course is a school course, not a gym class.
	Domain string
	// Values are, by object file and field name, values some fields' samples
	// are picked from, such as the options a view's Select offers.
	Values map[string]map[string][]string
	// Computed works out an object's computed values for records, by computed
	// name, as the application shows them. Without it, samples that follow a
	// computed value (a payment within what its invoice still owes) follow
	// the stored fields instead.
	Computed func(object *dataobject.Object, records []map[string]any) []map[string]any
	// Refuses reports whether the application would refuse record, saved
	// after before: a rule that refuses it, or a field's check. A refused
	// record is made again, and left out when none fits.
	Refuses func(object *dataobject.Object, record map[string]any, before []map[string]any) bool
	// Now is the moment the samples are made at; zero reads the clock.
	Now time.Time
}

// generating keeps one Generate at a time, as the clock it pins is shared.
var generating sync.Mutex

// Generate makes count more sample records for object, to follow the samples
// it has, by field name, as its data file keeps them. objects are every data
// object of the application, object among them, so records refer to the
// samples of the objects they reference. count is at most Most.
func Generate(objects []*dataobject.Object, object *dataobject.Object, count int, options Options) []map[string]any {
	if object == nil || count <= 0 {
		return nil
	}
	count = min(count, Most)
	generating.Lock()
	defer generating.Unlock()
	if !options.Now.IsZero() {
		previous := ruleNow
		now := options.Now
		ruleNow = func() time.Time { return now }
		defer func() { ruleNow = previous }()
	}
	if !containsObject(objects, object) {
		objects = append(append([]*dataobject.Object{}, objects...), object)
	}
	schema, tables := schemaOf(objects, options)
	table := tables[object]
	var refuses func(row map[string]any, before []map[string]any) bool
	if options.Refuses != nil {
		refuses = func(row map[string]any, before []map[string]any) bool {
			return options.Refuses(object, recordOf(object, tables, row), recordsOf(object, tables, before))
		}
	}
	rows := generateRecords(schema, table, table.SampleRows, count, refuses)
	return recordsOf(object, tables, rows)
}

func containsObject(objects []*dataobject.Object, object *dataobject.Object) bool {
	for _, have := range objects {
		if have == object {
			return true
		}
	}
	return false
}

// schemaOf reads objects as the generator's tables, each with its samples as
// rows, by column name.
func schemaOf(objects []*dataobject.Object, options Options) (DatabaseSchema, map[*dataobject.Object]*DatabaseTable) {
	// Money reads in the currency the project's money fields hold, and numbers in its
	// objects' locale.
	schema := DatabaseSchema{domain: options.Domain, currency: dataobject.ProjectCurrency(objects), locale: dataobject.ProjectLocale(objects)}
	tables := map[*dataobject.Object]*DatabaseTable{}
	byFile := map[string]*dataobject.Object{}
	for _, object := range objects {
		if object != nil {
			byFile[object.File] = object
		}
	}
	for _, object := range objects {
		if object == nil {
			continue
		}
		table := &DatabaseTable{ID: tableKey(object), Name: object.Name}
		for _, field := range object.Fields {
			if column := columnOf(object, field, byFile); column != nil {
				table.Columns = append(table.Columns, column)
			}
		}
		for _, computed := range object.Computed {
			table.Computed = append(table.Computed, &DatabaseColumn{Name: computed.Name, Label: computed.Label, Computed: computed.Expr})
		}
		tables[object] = table
		schema.Tables = append(schema.Tables, table)
		if values := options.Values[object.File]; len(values) > 0 {
			if schema.values == nil {
				schema.values = map[string]map[string][]string{}
			}
			schema.values[table.Key()] = values
		}
	}
	for object, table := range tables {
		for _, sample := range object.Samples {
			table.SampleRows = append(table.SampleRows, rowOf(object, tables, byFile, sample))
		}
	}
	if options.Computed != nil {
		objectOf := map[*DatabaseTable]*dataobject.Object{}
		for object, table := range tables {
			objectOf[table] = object
		}
		schema.compute = func(table *DatabaseTable, rows []map[string]any) []map[string]any {
			object := objectOf[table]
			if object == nil {
				return nil
			}
			return options.Computed(object, recordsOf(object, tables, rows))
		}
	}
	return schema, tables
}

// tableKey is how the generator names object's table: its table, lower
// case, which says what its records are (tasks, invoices, order_items).
func tableKey(object *dataobject.Object) string {
	if key := strings.ToLower(strings.TrimSpace(object.Table)); key != "" {
		return key
	}
	return sampleSnake(object.Name)
}

// storedKey reports whether field is a key the application numbers itself,
// which samples leave out, as a record saved through the app does.
func storedKey(field dataobject.Field) bool {
	return field.Key && field.Type == "int"
}

// columnOf reads field as a column, or nil for one samples leave alone.
func columnOf(object *dataobject.Object, field dataobject.Field, byFile map[string]*dataobject.Object) *DatabaseColumn {
	if storedKey(field) || strings.TrimSpace(field.Name) == "" {
		return nil
	}
	column := &DatabaseColumn{
		Name:         field.Name,
		Label:        field.Label,
		Required:     field.Required,
		Unique:       field.Unique || field.Key,
		Min:          field.Min,
		Max:          field.Max,
		ExclusiveMin: field.ExclusiveMin,
		ExclusiveMax: field.ExclusiveMax,
		MaxLength:    field.MaxLength,
		Choices:      field.Choices,
		Default:      field.Default,
		OnUpdate:     field.OnUpdate,
	}
	if target := byFile[referencedFile(field)]; target != nil && target != object {
		column.Type = ColumnTypeReference
		column.References = tableKey(target)
		return column
	}
	switch field.Type {
	case "string", "text":
		column.Type = "text"
	case "int":
		column.Type = "integer"
	case "float64":
		column.Type = "real"
	case dataobject.TypeMoney:
		column.Type, column.Format = "real", ColumnFormatMoney
	case "bool":
		column.Type = "boolean"
	case "time":
		column.Type = timeType(field.Name)
	case dataobject.TypeTimeOfDay:
		column.Type = ColumnTypeTime
	default:
		return nil // a list of words has no sample of its own
	}
	return column
}

// timeType is whether a time field holds a moment or a day, read from its
// name: startsAt and createdAt are moments, dueDate and birthday are days.
func timeType(name string) string {
	snake := sampleSnake(name)
	for _, word := range []string{"at", "time", "datetime", "timestamp", "when", "moment"} {
		if snake == word || strings.HasSuffix(snake, "_"+word) {
			return "datetime"
		}
	}
	return "date"
}

// rowOf reads a sample record as a generator row: by column name, a
// reference as the position of the record it points at among its object's
// samples, counted from 1.
func rowOf(object *dataobject.Object, tables map[*dataobject.Object]*DatabaseTable, byFile map[string]*dataobject.Object, sample map[string]any) map[string]any {
	row := map[string]any{}
	for name, value := range sample {
		field, ok := object.Field(name)
		if !ok {
			continue
		}
		if target := byFile[referencedFile(*field)]; target != nil && target != object {
			if at, ok := samplePosition(target, value); ok {
				row[field.Name] = float64(at)
			}
			continue
		}
		row[field.Name] = NormalizeSampleValue(value)
	}
	return row
}

// samplePosition is where the record with key among target's samples sits,
// from 1: by its key field when the samples give one, or else by number,
// as an application that numbers its records gives the samples it seeds.
func samplePosition(target *dataobject.Object, key any) (int, bool) {
	keyField := target.Key()
	for i, sample := range target.Samples {
		if keyField.Name != "" {
			if have, ok := sampleValue(sample, keyField); ok && cellText(NormalizeSampleValue(have)) == cellText(NormalizeSampleValue(key)) {
				return i + 1, true
			}
		}
	}
	if n, ok := sampleNumber(NormalizeSampleValue(key)); ok && n >= 1 && int(n) <= len(target.Samples) && n == float64(int(n)) {
		return int(n), true
	}
	return 0, false
}

// recordsOf writes generator rows as object's records.
func recordsOf(object *dataobject.Object, tables map[*dataobject.Object]*DatabaseTable, rows []map[string]any) []map[string]any {
	records := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		records = append(records, recordOf(object, tables, row))
	}
	return records
}

// recordOf writes a generator row as one of object's records, as its data
// file keeps them: a time as the application writes one, a whole number for
// an int, a reference as the key of the record it points at.
func recordOf(object *dataobject.Object, tables map[*dataobject.Object]*DatabaseTable, row map[string]any) map[string]any {
	record := map[string]any{}
	byTable := map[string]*dataobject.Object{}
	for other, table := range tables {
		byTable[table.Key()] = other
	}
	table := tables[object]
	for _, field := range object.Fields {
		value, ok := row[field.Name]
		if !ok || value == nil {
			continue
		}
		column := table.Column(field.Name)
		switch {
		case column != nil && column.IsReference():
			target := byTable[column.References]
			if key, ok := referenceKey(target, value); ok {
				record[field.Name] = key
			}
		case field.Type == "time":
			if text, ok := value.(string); ok {
				if moment, ok := parseSampleTime(text); ok {
					record[field.Name] = dataobject.FormatTime(moment)
				}
			}
		case field.Type == "int":
			if n, ok := sampleNumber(value); ok {
				record[field.Name] = float64(int64(n))
			}
		case field.Type == dataobject.TypeMoney:
			if n, ok := sampleNumber(value); ok {
				record[field.Name] = dataobject.RoundMoney(n, field.Currency) // in the minor units its currency has
			}
		default:
			record[field.Name] = value
		}
	}
	return record
}

// sampleValue is field's value in a sample, which a data file keeps by the field's
// ID and a made record by its name.
func sampleValue(sample map[string]any, field dataobject.Field) (any, bool) {
	if value, ok := sample[field.ID]; ok {
		return value, true
	}
	value, ok := sample[field.Name]
	return value, ok
}

// referenceKey is the key of target's sample at position value (from 1).
func referenceKey(target *dataobject.Object, value any) (any, bool) {
	n, ok := sampleNumber(value)
	if target == nil || !ok || n < 1 {
		return nil, false
	}
	at := int(n)
	if keyField := target.Key(); keyField.Name != "" && at <= len(target.Samples) {
		if key, ok := sampleValue(target.Samples[at-1], keyField); ok {
			return key, true
		}
	}
	return float64(at), true
}

// parseSampleTime reads the times the generator writes: a day, or a day and
// a time to the second.
func parseSampleTime(text string) (time.Time, bool) {
	text = strings.TrimSpace(text)
	for _, layout := range []string{time.DateTime, dataobject.MinuteLayout, time.DateOnly, time.RFC3339} {
		if moment, err := time.ParseInLocation(layout, text, time.Local); err == nil {
			return moment, true
		}
	}
	return time.Time{}, false
}
