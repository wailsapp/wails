package importer

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// Objects is the Data converter that makes each of a project's tables a data object,
// views/data/<object>.data.json, and each Database form a form on it. A table's
// columns become fields, its computed columns computed values, and its sample rows
// samples that seed the table. A view that uses a table gets a data-source node for
// it, first in its page, as wails3 edit data scaffold writes one.
//
// What a data file cannot say yet stays behind with a note: a column's default,
// choices, reference and checks, and the project's rules. Make one with NewObjects;
// it remembers the tables between Project and the nodes.
type Objects struct {
	tables map[string]*table
	// sources are the data-sources each view needs, by view.
	sources map[string]map[string]*table
	// made are the nodes the converter added, which give way to the project's own
	// when they would share an ID.
	made map[*viewdoc.Node]bool
	// currency is the symbol of the project's config.currency, or empty for the
	// currency format's own. code is its ISO code, which a money field is in, or empty
	// for a data file's own, pounds; unknown is set when the config names a currency
	// a data file does not have, whose money stays a number shown in that format.
	currency, code string
	unknown        bool
}

// Config reads what the project's settings say of its data: the currency its money
// is in.
func (o *Objects) Config(raw json.RawMessage) {
	var config struct {
		Currency string `json:"currency"`
	}
	if json.Unmarshal(raw, &config) == nil {
		code := strings.ToUpper(strings.TrimSpace(config.Currency))
		if symbol, known := currencySymbols[code]; known {
			o.currency = symbol
		} else if code != "" {
			o.currency = code + " "
		}
		if _, known := dataobject.CurrencyNamed(code); known && code != "" {
			o.code = code
		} else if code != "" {
			o.unknown = true
		}
	}
}

// NewObjects makes an Objects converter.
func NewObjects() *Objects {
	return &Objects{tables: map[string]*table{}, sources: map[string]map[string]*table{}, made: map[*viewdoc.Node]bool{}}
}

// table is one of the project's tables, and the data object made of it.
type table struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Columns []column `json:"columns"`
	// Computed and SampleRows are as the project has them.
	Computed []struct {
		Name     string `json:"name"`
		Label    string `json:"label"`
		Computed string `json:"computed"`
		Format   string `json:"format"`
		Decimals *int   `json:"decimals"`
	} `json:"computedColumns"`
	SampleRows []map[string]any `json:"sampleRows"`

	object *dataobject.Object
	// source is the data-source's name in a view: purchaseOrders.
	source string
	// formats are how a table shows a field, by field ID: money in the project's
	// currency, a computed share as a percentage.
	formats map[string]any
	// later are the computed values that read other objects, which are tried once
	// every object is made and the references between them are set (references.go).
	later []laterValue
}

// column is a table's column, with what a form and a field read of it.
type column struct {
	Name       string   `json:"name"`
	Type       string   `json:"type"`
	Label      string   `json:"label"`
	Required   bool     `json:"required"`
	Default    any      `json:"default"`
	OnUpdate   string   `json:"onUpdate"`
	References string   `json:"references"`
	Choices    []any    `json:"choices"`
	Min        *float64 `json:"min"`
	Max        *float64 `json:"max"`
	MaxLength  int      `json:"maxLength"`
	Unique     bool     `json:"unique"`
	Format     string   `json:"format"`

	ExclusiveMin  *float64 `json:"exclusiveMin"`
	ExclusiveMax  *float64 `json:"exclusiveMax"`
	Step          *float64 `json:"step"`
	Display       string   `json:"display"`
	OnDelete      string   `json:"onDelete"`
	RenamedFrom   []string `json:"renamedFrom"`
	ChoiceRenames []any    `json:"choiceRenames"`
}

// moneyFormat marks a field a table shows as money, in the project's currency.
const moneyFormat = "money"

// fieldTypes are the data file types of a column's types. A reference holds the key
// of a row of another table, which is a whole number, as an object's key is: a
// table's rows are numbered as Constructor numbered them, so a sample's reference
// still finds its row. A column of money, or of numbers formatted as money, is a
// money field in the project's currency, which a view shows as money without being
// told; a time is a time of day.
var fieldTypes = map[string]string{
	"text": "string", "integer": "int", "real": "float64", "boolean": "bool", "money": dataobject.TypeMoney,
	"date": "time", "datetime": "time", "time": dataobject.TypeTimeOfDay, "reference": "int", "json": "text", "blob": "text",
}

// Project makes a data object of each table, and reports the rules, events and
// timers, which no data file runs yet.
func (o *Objects) Project(keys map[string]json.RawMessage) (map[string][]byte, []Note, error) {
	var notes []Note
	raw, ok := keys["database"]
	if !ok {
		return nil, o.rules(keys), nil
	}
	var database struct {
		Tables []*table `json:"tables"`
		// SeedSampleRows put the samples in a generated app's database.
		SeedSampleRows bool `json:"seedSampleRows"`
	}
	if err := json.Unmarshal(raw, &database); err != nil {
		return nil, append(notes, Note{Kind: NeedsData, Property: "database", Reason: "the tables cannot be read: " + err.Error()}), nil
	}
	files := map[string][]byte{}
	taken := map[string]bool{}
	for _, t := range database.Tables {
		object, made := o.object(t, taken, database.SeedSampleRows)
		notes = append(notes, made...)
		if object == nil {
			continue
		}
		t.object = object
		for _, name := range []string{t.ID, t.Name} {
			if name != "" {
				o.tables[strings.ToLower(name)] = t
			}
		}
	}
	notes = append(notes, o.references(database.Tables)...) // references.go
	notes = append(notes, o.rules(keys)...)
	for _, t := range o.sorted() {
		encoded, err := dataobject.Marshal(t.object)
		if err != nil {
			return nil, nil, err
		}
		files[dataobject.Folder+"/"+t.object.File+dataobject.Extension] = encoded
	}
	return files, notes, nil
}

// object makes a table's data object, or says why it cannot.
func (o *Objects) object(t *table, taken map[string]bool, seed bool) (*dataobject.Object, []Note) {
	id := cmp(t.ID, t.Name)
	where := "table " + id
	file, name := objectNames(id, taken)
	if file == "" || !validTable(id) {
		return nil, []Note{{Kind: NeedsData, Property: where, Reason: "its name makes no data object: " + tableReason}}
	}
	t.source = sourceName(id)
	object := &dataobject.Object{File: file, Version: dataobject.Version, Name: name, Table: id,
		Fields: []dataobject.Field{{ID: "id", Name: "ID", Type: "int", Key: true}}}
	t.formats = map[string]any{}
	var notes []Note
	for _, c := range t.Columns {
		kind, known := fieldTypes[c.Type]
		if !known || c.Name == "" || strings.EqualFold(c.Name, "id") {
			notes = append(notes, Note{Kind: NeedsData, Property: where + " column " + c.Name, Reason: fmt.Sprintf("a %s column has no field type yet", c.Type)})
			continue
		}
		if kind == "float64" && strings.EqualFold(c.Format, "money") {
			kind = dataobject.TypeMoney
		}
		if kind == dataobject.TypeMoney && o.unknown {
			// A currency no data file has: a number, shown in its format.
			kind = "float64"
		}
		field := dataobject.Field{ID: c.Name, Name: dataobject.GoName(c.Name), Type: kind, Label: columnLabel(c)}
		if kind == dataobject.TypeMoney {
			field.Currency = o.code
		}
		if !dataobject.IsGoName(field.Name) || fieldProblem(object, field) != "" {
			notes = append(notes, Note{Kind: NeedsData, Property: where + " column " + c.Name, Reason: "its name makes no Go field another field does not have"})
			continue
		}
		if field.Label == dataobject.ViewName(field.Name) || field.Label == field.Name || field.Label == (dataobject.Field{Name: field.Name}).Title() {
			field.Label = ""
		}
		refused := carrySettings(object, &field, c)
		for _, key := range slices.Sorted(maps.Keys(refused)) {
			notes = append(notes, Note{Kind: NeedsData, Property: where + " column " + c.Name + " " + key, Reason: refused[key]})
		}
		object.Fields = append(object.Fields, field)
		if field.Type == "float64" && (strings.EqualFold(c.Format, "money") || c.Type == "money") {
			t.formats[field.ID] = moneyFormat
		}

	}
	for _, c := range t.Computed {
		value := dataobject.Computed{ID: c.Name, Name: dataobject.GoName(c.Name), Label: c.Label, Expr: c.Computed}
		if value.Label == value.Name || value.Label == columnLabel(column{Name: c.Name}) {
			value.Label = ""
		}
		trial := *object
		trial.Computed = append(slices.Clone(object.Computed), value)
		if !dataobject.IsGoName(value.Name) || trial.Validate() != nil {
			notes = append(notes, Note{Kind: NeedsData, Property: where + " computed " + c.Name,
				Reason: "a computed value data files cannot work out yet: " + c.Computed})
			continue
		}
		if _, err := datalogic.Compile(&trial); err != nil {
			// It may read other objects: it is tried again once they are all made.
			t.later = append(t.later, laterValue{value: value, format: c.Format, decimals: c.Decimals})
			continue
		}
		object.Computed = append(object.Computed, value)
		t.formatComputed(value.ID, c.Format, c.Decimals)
	}
	object.Samples = samples(object, t.SampleRows)
	object.Seed = seed && len(object.Samples) > 0
	if err := object.Validate(); err != nil {
		return nil, append(notes, Note{Kind: NeedsData, Property: where, Reason: err.Error()})
	}
	return object, notes
}

// validTable reports a table name a data object can keep.
func validTable(id string) bool {
	return id != "" && strings.IndexFunc(id, func(r rune) bool { return !(r == '_' || r == '-' || unicode.IsLetter(r) || unicode.IsDigit(r)) }) < 0
}

// objectNames are an object's file and Go names, from its table's: purchase_orders
// is purchase-order and PurchaseOrder. A name another table has taken keeps its plural.
func objectNames(id string, taken map[string]bool) (file, name string) {
	words := strings.FieldsFunc(strings.ToLower(id), func(r rune) bool { return r == '_' || r == '-' || r == ' ' })
	if len(words) == 0 {
		return "", ""
	}
	plural := slices.Clone(words)
	words[len(words)-1] = singular(words[len(words)-1])
	for _, candidate := range [][]string{words, plural} {
		file := strings.Join(candidate, "-")
		if !taken[file] && file != "" && unicode.IsLetter(rune(file[0])) {
			taken[file] = true
			return file, dataobject.GoName(file)
		}
	}
	return "", ""
}

// singular is a word's singular, by the rules English mostly follows.
func singular(word string) string {
	switch {
	case strings.HasSuffix(word, "ies") && len(word) > 4:
		return word[:len(word)-3] + "y"
	case strings.HasSuffix(word, "sses"), strings.HasSuffix(word, "ches"), strings.HasSuffix(word, "shes"), strings.HasSuffix(word, "xes"):
		return word[:len(word)-2]
	case strings.HasSuffix(word, "ss"), strings.HasSuffix(word, "us"), strings.HasSuffix(word, "is"), len(word) < 4:
		return word
	case strings.HasSuffix(word, "s"):
		return word[:len(word)-1]
	}
	return word
}

// sourceName is a data-source's name in a view: purchase_orders is purchaseOrders.
func sourceName(id string) string {
	words := strings.FieldsFunc(strings.ToLower(id), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	for i := 1; i < len(words); i++ {
		words[i] = strings.ToUpper(words[i][:1]) + words[i][1:]
	}
	name := strings.Join(words, "")
	if name == "" || !unicode.IsLetter(rune(name[0])) {
		name = "rows" + name
	}
	return name
}

// columnLabel is what a column is called where people see it: its label, or its
// name in words, as Constructor showed it ("due_at" reads "Due at").
func columnLabel(c column) string {
	if label := strings.TrimSpace(c.Label); label != "" {
		return label
	}
	words := strings.FieldsFunc(c.Name, func(r rune) bool { return r == '_' || r == '-' || r == ' ' })
	for i, word := range words {
		switch {
		case strings.EqualFold(word, "id"):
			words[i] = "ID"
		case i == 0:
			words[i] = strings.ToUpper(word[:1]) + word[1:]
		default:
			words[i] = strings.ToLower(word)
		}
	}
	return strings.Join(words, " ")
}

// samples are a table's sample rows as a data file's samples: each value as its
// field's type has it, and a value that cannot be one left out. Each is numbered as
// Constructor numbered its rows, from 1, so a reference to one still finds it.
func samples(object *dataobject.Object, rows []map[string]any) []map[string]any {
	var out []map[string]any
	for index, row := range rows {
		sample := map[string]any{}
		for key, value := range row {
			field, known := object.Field(key)
			if !known {
				continue
			}
			if converted, ok := sampleValue(field.Type, value); ok {
				sample[field.ID] = converted
			}
		}
		if len(sample) > 0 {
			sample[object.Key().ID] = int64(index + 1)
			out = append(out, sample)
		}
	}
	return out
}

// sampleValue is a sample's value as a field of kind holds it.
func sampleValue(kind string, value any) (any, bool) {
	switch kind {
	case "string", "text":
		switch typed := value.(type) {
		case string:
			return typed, true
		case float64:
			return strconv.FormatFloat(typed, 'f', -1, 64), true
		case bool:
			return strconv.FormatBool(typed), true
		}
	case "int":
		switch typed := value.(type) {
		case float64:
			if typed == float64(int64(typed)) {
				return int64(typed), true
			}
		case string:
			if number, err := strconv.ParseInt(strings.TrimSpace(typed), 10, 64); err == nil {
				return number, true
			}
		}
	case "float64", dataobject.TypeMoney:
		switch typed := value.(type) {
		case float64:
			return typed, true
		case string:
			if number, err := strconv.ParseFloat(strings.TrimSpace(typed), 64); err == nil {
				return number, true
			}
		}
	case dataobject.TypeTimeOfDay:
		if text, ok := value.(string); ok {
			return dataobject.ParseTimeOfDay(text)
		}
	case "bool":
		switch typed := value.(type) {
		case bool:
			return typed, true
		case float64:
			return typed != 0, true
		case string:
			if truth, err := strconv.ParseBool(typed); err == nil {
				return truth, true
			}
		}
	case "time":
		if text, ok := value.(string); ok {
			for _, layout := range []string{time.RFC3339, "2006-01-02 15:04", time.DateOnly} {
				if _, err := time.Parse(layout, text); err == nil {
					return text, true
				}
			}
			for _, layout := range []string{"2006-01-02T15:04", "2006-01-02 15:04:05", "2006-01-02T15:04:05"} {
				if moment, err := time.Parse(layout, text); err == nil {
					return moment.Format("2006-01-02 15:04"), true
				}
			}
		}
	}
	return nil, false
}

// Node makes a Database form a form on its table's data object, and binds a Table,
// List, Stat or Chart that reads a table to its rows (bound_nodes.go, bound_stats.go).
func (o *Objects) Node(view string, node *viewdoc.Node) []Note {
	switch node.Type {
	case "database-form":
		return o.form(view, node)
	case "table":
		return o.boundTable(view, node)
	case "list":
		return o.boundList(view, node)
	case "stat":
		return o.boundStat(view, node)
	case "chart":
		return o.boundChart(view, node)
	}
	return nil
}

// use notes that a view needs the data-source of a table.
func (o *Objects) use(view string, t *table) {
	if o.sources[view] == nil {
		o.sources[view] = map[string]*table{}
	}
	o.sources[view][t.source] = t
}

// Root puts a data-source node first in a view's page for each table the view's
// nodes use, and gives each node the converter added an ID no other node has.
func (o *Objects) Root(view string, root *viewdoc.Node) []Note {
	used := o.sources[view]
	if len(used) == 0 || root == nil {
		return nil
	}
	notes := unfollowed(view, root)
	ids := map[string]bool{}
	var added []*viewdoc.Node
	root.Walk(func(n *viewdoc.Node) bool {
		if o.made[n] {
			added = append(added, n)
		} else {
			ids[n.ID] = true
		}
		return true
	})
	for _, n := range added {
		id := n.ID
		for at := 2; ids[id]; at++ {
			id = fmt.Sprintf("%s-%d", n.ID, at)
		}
		n.ID, ids[id] = id, true
	}
	var sources []*viewdoc.Node
	for _, name := range slices.Sorted(maps.Keys(used)) {
		id := "data-" + strings.ReplaceAll(used[name].object.File, "_", "-")
		for at := 2; ids[id]; at++ {
			id = fmt.Sprintf("data-%s-%d", used[name].object.File, at)
		}
		ids[id] = true
		sources = append(sources, &viewdoc.Node{ID: id, Type: viewdoc.DataSourceType, Props: map[string]any{"object": used[name].object.File, "name": name}})
	}
	root.Children = append(sources, root.Children...)
	return notes
}

// table finds a table by what a node's source names.
func (o *Objects) table(source any) *table {
	name, _ := source.(string)
	return o.tables[strings.ToLower(strings.TrimSpace(name))]
}
