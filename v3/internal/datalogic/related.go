package datalogic

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr"
)

// A value can read past its own record, as Constructor's always could:
//
//	customer.name             through a reference, the record it points at
//	order.customer.tier       and on, through that record's references
//	count(lines)              the records of another object that refer to this one
//	sum(lines.amount)         totalled, their computed values included
//	sum(lines.qty * lines.price where qty > 1)
//	count(tasks via owner)    naming the reference, when there are two
//
// An object that refers to this one is named by its file's name or its table's, or
// either with an s, which is how a data-source is named: line, lines. The records
// come from Related, which a data-source fills from live lists in memory and
// Constructor's canvas from the samples, so the two cannot disagree on what a value
// is, and nothing a view's thread reads waits for the database.

// maxDepth is how far a value reads through references and totals. It stops values
// that read each other through other objects.
const maxDepth = 4

// Set is a project's objects, compiled together so that the values of one can read
// the records of the others.
type Set struct {
	logic    map[string]*Logic
	files    []string
	problems map[string]error

	samples     sync.Once
	sampleIndex map[string]*Index
}

// CompileSet compiles objects together, and reports everything wrong with any of
// them. The Set it returns holds those that compiled, even with an error.
func CompileSet(objects []*dataobject.Object) (*Set, error) {
	set := &Set{logic: map[string]*Logic{}, problems: map[string]error{}}
	for _, object := range objects {
		set.logic[object.File] = &Logic{object: object, set: set}
		set.files = append(set.files, object.File)
	}
	slices.Sort(set.files)
	var problems []error
	for _, file := range set.files {
		if err := set.logic[file].compile(); err != nil {
			set.problems[file] = err
			problems = append(problems, err)
		}
	}
	return set, errors.Join(problems...)
}

// Logic is the compiled logic of the object in file, or nil if it is not in the set
// or did not compile.
func (s *Set) Logic(file string) *Logic {
	if s == nil || s.problems[file] != nil {
		return nil
	}
	return s.logic[file]
}

// objects are the data files of the set that compiled, in the order they were given.
func (s *Set) objects() []*dataobject.Object {
	if s == nil {
		return nil
	}
	var objects []*dataobject.Object
	for _, file := range s.files {
		if logic := s.Logic(file); logic != nil {
			objects = append(objects, logic.object)
		}
	}
	return objects
}

// Problem says what is wrong with the object in file, if anything.
func (s *Set) Problem(file string) error { return s.problems[file] }

// named finds the object a value means by name: its file's or its table's, or either
// with an s.
func (s *Set) named(name string) *Logic {
	if s == nil {
		return nil
	}
	for _, file := range s.files {
		object := s.logic[file].object
		for _, spelled := range []string{object.File, object.Table, object.File + "s", object.Table + "s"} {
			if strings.EqualFold(spelled, name) {
				return s.logic[file]
			}
		}
	}
	return nil
}

// Related is the records of a project's objects, each a map by field ID as Values
// gives it, which is what a value reads past its own record. (Records is what a
// rule writes to.)
type Related interface {
	// Get returns the record of object, by its file's name, whose key reads as key.
	Get(object, key string) (map[string]any, bool)
	// Referring returns the records of object whose field, by ID, holds key.
	Referring(object, field, key string) []map[string]any
	// All returns every record of object.
	All(object string) []map[string]any
}

// Index is one object's records in memory, found by key and by what a field holds.
type Index struct {
	key     string
	records []map[string]any

	mu      sync.Mutex
	byKey   map[string]int
	byField map[string]map[string][]int
}

// NewIndex holds records of object, each a map by field ID as Values gives it.
func NewIndex(object *dataobject.Object, records []map[string]any) *Index {
	return &Index{key: object.Key().ID, records: records}
}

// Get returns the record whose key reads as key.
func (x *Index) Get(key string) (map[string]any, bool) {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.byKey == nil {
		x.byKey = make(map[string]int, len(x.records))
		for at, record := range x.records {
			if text := keyText(record[x.key]); text != "" {
				x.byKey[text] = at
			}
		}
	}
	at, found := x.byKey[key]
	if !found {
		return nil, false
	}
	return x.records[at], true
}

// Referring returns the records whose field holds key.
func (x *Index) Referring(field, key string) []map[string]any {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.byField == nil {
		x.byField = map[string]map[string][]int{}
	}
	byValue, built := x.byField[field]
	if !built {
		byValue = map[string][]int{}
		for at, record := range x.records {
			if text := keyText(record[field]); text != "" {
				byValue[text] = append(byValue[text], at)
			}
		}
		x.byField[field] = byValue
	}
	found := make([]map[string]any, len(byValue[key]))
	for i, at := range byValue[key] {
		found[i] = x.records[at]
	}
	return found
}

// All returns every record.
func (x *Index) All() []map[string]any { return x.records }

// Indexes is Related over an Index for each object, by its file's name. nil means no
// records.
type Indexes func(object string) *Index

func (f Indexes) Get(object, key string) (map[string]any, bool) {
	if index := f(object); index != nil {
		return index.Get(key)
	}
	return nil, false
}

func (f Indexes) Referring(object, field, key string) []map[string]any {
	if index := f(object); index != nil {
		return index.Referring(field, key)
	}
	return nil
}

func (f Indexes) All(object string) []map[string]any {
	if index := f(object); index != nil {
		return index.All()
	}
	return nil
}

// sampleRecords are the samples of every object in the set, which is what
// Constructor's canvas reads a value's other records from.
func (s *Set) sampleRecords() Related {
	if s == nil {
		return nil
	}
	s.samples.Do(func() {
		s.sampleIndex = map[string]*Index{}
		for _, file := range s.files {
			logic := s.logic[file]
			records := make([]map[string]any, 0, len(logic.object.Samples))
			for _, sample := range logic.object.Samples {
				records = append(records, Values(logic.Sample(sample)))
			}
			s.sampleIndex[file] = NewIndex(logic.object, records)
		}
	})
	return Indexes(func(object string) *Index { return s.sampleIndex[object] })
}

// sampleIndexOf is the samples of the object in file, or nil.
func (s *Set) sampleIndexOf(file string) *Index {
	if s.sampleRecords() == nil {
		return nil
	}
	return s.sampleIndex[file]
}

// ReferenceOptions are the records a reference to object can point at, as a select
// lists them: each its key and what display shows for it, as key|label, in the order
// of their labels. A record that shows nothing is labelled by its key.
func ReferenceOptions(object *dataobject.Object, display string, records []map[string]any) []string {
	key, shown := object.Key().ID, object.Shown(display).ID
	type option struct{ value, label string }
	all := make([]option, 0, len(records))
	for _, record := range records {
		value := Text(record[key])
		label := Text(record[shown])
		if label == "" {
			label = value
		}
		all = append(all, option{value, label})
	}
	slices.SortStableFunc(all, func(a, b option) int { return cmp.Or(cmp.Compare(a.label, b.label), cmp.Compare(a.value, b.value)) })
	items := make([]string, len(all))
	for i, item := range all {
		items[i] = item.value + "|" + item.label
	}
	return items
}

// keyText is a key as Related finds it: 3 for the float64 an int key reads as.
func keyText(value any) string {
	if value == nil {
		return ""
	}
	return Text(value)
}

// referenceKey is the key of the record field's reference names, or "" when it names
// none: it is empty, or the key 0, which a record's whole-number key never is (pkg/data
// numbers them from 1). A reference left empty is stored as 0, as every whole-number
// column is, so a reference of 0 reads as none, as pkg/data's Follow reads it. To a
// whole-number key, the text of 0, as a form or a tool may give it, is 0 too. A key of
// text is as the index holds it: "0" and " C1 " are keys of their own.
func referenceKey(field dataobject.Field, value any) string {
	switch number := value.(type) {
	case float64:
		if number == 0 {
			return ""
		}
	case int:
		if number == 0 {
			return ""
		}
	case int64:
		if number == 0 {
			return ""
		}
	}
	key := keyText(value)
	if strings.TrimSpace(key) == "" {
		return ""
	}
	if field.Type == "int" {
		if number, err := strconv.ParseFloat(strings.TrimSpace(key), 64); err == nil && number == 0 {
			return ""
		}
	}
	return key
}

// Reaches lists the objects whose records l reads, for its values and for what its
// references show, by file, each once. A data-source holds these in memory.
func (l *Logic) Reaches() []string {
	if l == nil {
		return nil
	}
	reached := map[string]bool{}
	for _, field := range l.object.ReferenceFields() {
		reached[field.References] = true
	}
	// A value of another object that this one reads reads records of its own.
	seen := map[*Logic]bool{}
	for queue := []*Logic{l}; len(queue) > 0; queue = queue[1:] {
		at := queue[0]
		if at == nil || seen[at] {
			continue
		}
		seen[at] = true
		for file := range at.reads {
			reached[file] = true
			queue = append(queue, l.set.logic[file])
		}
	}
	files := make([]string, 0, len(reached))
	for file := range reached {
		files = append(files, file)
	}
	slices.Sort(files)
	return files
}

// referenceNamed finds a reference field by its name in a view.
func (l *Logic) referenceNamed(name string) *dataobject.Field {
	for i := range l.object.Fields {
		field := &l.object.Fields[i]
		if field.References != "" && dataobject.ViewName(field.Name) == name {
			return field
		}
	}
	return nil
}

// shownFor is what a reference shows: the text of the field Shown gives of the record
// it points at, or its key if that record is not there.
func (l *Logic) shownFor(field dataobject.Field, values map[string]any, records Related) string {
	key := referenceKey(field, values[field.ID])
	target := l.set.logic[field.References]
	if key == "" || target == nil || records == nil {
		return key
	}
	record, found := records.Get(target.object.File, key)
	if !found {
		return key
	}
	return Text(record[target.object.Shown(field.Display).ID])
}

// fieldByID finds one of l's fields by its ID, as an expression names it.
func (l *Logic) fieldByID(id string) *dataobject.Field {
	for i := range l.object.Fields {
		if strings.EqualFold(l.object.Fields[i].ID, id) {
			return &l.object.Fields[i]
		}
	}
	return nil
}

// computedByID finds one of l's computed values by its ID. written reports one the
// file has, compiled or not.
func (l *Logic) computedByID(id string) (compiled *computed, written bool) {
	for i := range l.computed {
		if strings.EqualFold(l.computed[i].id, id) {
			return &l.computed[i], true
		}
	}
	for _, value := range l.object.Computed {
		if strings.EqualFold(value.ID, id) {
			return nil, true
		}
	}
	return nil, false
}

// child finds the object called name whose records refer to l's, and the field they
// do it through: via names it, by ID or name, and with none there must be just one.
// A matched total asks for any object of that name.
func (l *Logic) child(name, via string) (child *Logic, field string, ok bool) {
	child = l.set.named(name)
	if child == nil {
		return nil, "", false
	}
	if via == expr.MatchedVia {
		return child, "", true
	}
	var found []dataobject.Field
	for _, candidate := range child.object.Fields {
		if candidate.References != l.object.File {
			continue
		}
		if via == "" || strings.EqualFold(candidate.ID, via) || strings.EqualFold(candidate.Name, via) {
			found = append(found, candidate)
		}
	}
	if len(found) != 1 {
		return nil, "", false
	}
	return child, found[0].ID, true
}

// own strips the row. or this. a name may begin with.
func own(path []string) []string {
	if len(path) >= 2 && (strings.EqualFold(path[0], "row") || strings.EqualFold(path[0], expr.ThisRoot)) {
		return path[1:]
	}
	return path
}

// envWith gives an expression a record's fields and computed values by ID, now, and
// what it reads through references and totals from records.
func (l *Logic) envWith(values map[string]any, records Related, depth int) expr.Env {
	return func(path []string) (any, bool) { return l.lookup(values, records, depth, path) }
}

func (l *Logic) lookup(values map[string]any, records Related, depth int, path []string) (any, bool) {
	if depth > maxDepth || len(path) == 0 {
		return nil, false
	}
	if path[0] == expr.RowsRoot {
		return l.rows(values, records, depth, path[1:])
	}
	if value, found := now(path, l.moment); found {
		return value, true
	}
	path = own(path)
	if len(path) == 1 {
		if field := l.fieldByID(path[0]); field != nil {
			if value := values[field.ID]; value != nil || field.Type != "bool" {
				return value, true
			}
			// An empty yes or no is no, as a checkbox shows it and the built app
			// stores it.
			return false, true
		}
		if strings.EqualFold(path[0], "id") {
			return values[l.object.Key().ID], true // a record counted by its key
		}
		if value, written := l.computedByID(path[0]); written {
			if value == nil {
				return nil, true
			}
			// The record's own computed values cannot read each other in a circle,
			// which Compile refuses, so reading one goes no further from the record.
			result, err := value.expr.Eval(l.envWith(values, records, depth))
			if err != nil {
				return nil, true
			}
			return result, true
		}
	}
	if field := l.fieldByID(path[0]); field != nil && field.References != "" && len(path) >= 2 {
		target := l.set.logic[field.References]
		if target == nil {
			return nil, false
		}
		key := referenceKey(*field, values[field.ID])
		if key == "" || records == nil {
			return nil, true // a reference to nothing reads as nothing
		}
		record, found := records.Get(target.object.File, key)
		if !found {
			return nil, true
		}
		return target.lookup(record, records, depth+1, path[1:])
	}
	child, field, ok := l.child(path[0], "")
	if !ok {
		return nil, false
	}
	list := expr.List{}
	if records == nil {
		return list, true
	}
	for _, record := range records.Referring(child.object.File, field, keyText(values[l.object.Key().ID])) {
		if len(path) == 1 {
			list = append(list, record[child.object.Key().ID])
			continue
		}
		value, ok := child.lookup(record, records, depth+1, path[1:])
		if !ok {
			return nil, false
		}
		list = append(list, value)
	}
	return list, true
}

// rows is a filtered or computed total's records: path is a table and a via.
func (l *Logic) rows(values map[string]any, records Related, depth int, path []string) (any, bool) {
	if len(path) != 2 {
		return nil, false
	}
	child, field, ok := l.child(path[0], path[1])
	if !ok {
		return nil, false
	}
	rows := expr.Rows{}
	if records == nil || depth+1 > maxDepth {
		// Past how far a value reads, a total reads no records: a row that could read
		// none of its own names would read them of this record instead, and a value
		// by the same name as one of the row's, sum(amount * lines.qty), read itself.
		return rows, true
	}
	var found []map[string]any
	if path[1] == expr.MatchedVia {
		found = records.All(child.object.File)
	} else {
		found = records.Referring(child.object.File, field, keyText(values[l.object.Key().ID]))
	}
	for _, record := range found {
		rows = append(rows, child.envWith(record, records, depth+1))
	}
	return rows, true
}

// types gives Check what a name holds, noting in reads every object it reaches.
func (l *Logic) types(depth int, reads map[string]bool) expr.TypeEnv {
	return func(path []string) (expr.Type, bool) { return l.typeOf(path, depth, reads) }
}

func (l *Logic) typeOf(path []string, depth int, reads map[string]bool) (expr.Type, bool) {
	if depth > maxDepth || len(path) == 0 {
		return expr.Any, false
	}
	if path[0] == expr.RowRoot {
		if len(path) < 3 {
			return expr.Any, false
		}
		child, _, ok := l.child(path[1], path[2])
		if !ok {
			return expr.Any, false
		}
		reads[child.object.File] = true
		if len(path) == 3 {
			return expr.Any, true
		}
		return child.typeOf(path[3:], depth+1, reads)
	}
	if _, found := now(path, l.moment); found {
		return expr.Any, true
	}
	path = own(path)
	if len(path) == 1 {
		if l.fieldByID(path[0]) != nil || strings.EqualFold(path[0], "id") {
			return expr.Any, true
		}
		if _, written := l.computedByID(path[0]); written {
			return expr.Any, true
		}
	}
	if field := l.fieldByID(path[0]); field != nil && field.References != "" && len(path) >= 2 {
		target := l.set.logic[field.References]
		if target == nil {
			return expr.Any, false
		}
		reads[target.object.File] = true
		return target.typeOf(path[1:], depth+1, reads)
	}
	child, _, ok := l.child(path[0], "")
	if !ok {
		return expr.Any, false
	}
	if len(path) > 1 {
		if _, ok := child.typeOf(path[1:], depth+1, reads); !ok {
			return expr.Any, false
		}
	}
	reads[child.object.File] = true
	return expr.ListType, true
}

// cycle names computed values of l's that read each other, in order, or is empty.
func (l *Logic) cycle() string {
	reads := map[string][]string{}
	for _, value := range l.computed {
		for _, path := range value.expr.NamesOutsideTotals() {
			path = own(path)
			if len(path) == 1 {
				if _, written := l.computedByID(path[0]); written {
					reads[strings.ToLower(value.id)] = append(reads[strings.ToLower(value.id)], strings.ToLower(path[0]))
				}
			}
		}
		// Inside a total, this. reads the record, and so does a name the records it
		// totals do not have: count(lines where this.total > 0) reads total.
		for _, use := range value.expr.Uses() {
			if id, read := l.ownInTotal(use); read {
				reads[strings.ToLower(value.id)] = append(reads[strings.ToLower(value.id)], strings.ToLower(id))
			}
		}
	}
	state := map[string]int{}
	var trail []string
	var visit func(string) bool
	visit = func(id string) bool {
		switch state[id] {
		case 1:
			trail = append(trail, id)
			return true
		case 2:
			return false
		}
		state[id] = 1
		trail = append(trail, id)
		for _, next := range reads[id] {
			if visit(next) {
				return true
			}
		}
		trail = trail[:len(trail)-1]
		state[id] = 2
		return false
	}
	for _, value := range l.computed {
		if visit(strings.ToLower(value.id)) {
			return strings.Join(trail[slices.Index(trail, trail[len(trail)-1]):], " → ")
		}
	}
	return ""
}

// ownInTotal is the computed value of l's that a name inside totals reads, if it reads
// one, as a total's rows read names: the row's own first, then the row of the total
// around it, and so on out to the record, with this. starting one total further out.
func (l *Logic) ownInTotal(use expr.NameUse) (string, bool) {
	if len(use.Totals) == 0 || use.Via || use.Table {
		return "", false
	}
	// The objects the totals around the name total, outermost first, and the names
	// they are totalled by: nil for one that totals no object's records.
	rows, tables := make([]*Logic, len(use.Totals)), make([]string, len(use.Totals))
	for i, scope := range use.Totals {
		vias := []string{scope.Via}
		if scope.Matched {
			vias = append(vias, expr.MatchedVia)
		}
	resolved:
		for _, via := range vias {
			for _, candidate := range scope.Candidates {
				for k := i - 1; k >= -1; k-- {
					owner := l
					if k >= 0 {
						owner = rows[k]
					}
					if owner == nil {
						continue
					}
					if child, _, ok := owner.child(candidate, via); ok {
						rows[i], tables[i] = child, candidate
						break resolved
					}
				}
			}
		}
	}
	path, from := use.Path, len(rows)-1
	if len(path) >= 2 && strings.EqualFold(path[0], expr.ThisRoot) {
		path, from = path[1:], from-1
	}
	if path = own(path); len(path) != 1 {
		return "", false
	}
	for i := from; i >= 0; i-- {
		if rows[i] == nil {
			continue
		}
		if strings.EqualFold(path[0], tables[i]) {
			return "", false // the row itself
		}
		if _, known := rows[i].typeOf(path, 0, map[string]bool{}); known {
			return "", false
		}
	}
	if _, written := l.computedByID(path[0]); written {
		return path[0], true
	}
	return "", false
}

// explain makes a mistake in a name say what the name could have meant.
func (l *Logic) explain(err error) string {
	var name *expr.NameError
	if !errors.As(err, &name) {
		return err.Error()
	}
	path := own(strings.Split(name.Name, "."))
	if name.Table != "" {
		if child := l.set.named(name.Table); child != nil {
			return fmt.Sprintf("%v: %s has no field %q; its fields are %s", err, child.object.File, name.Name, strings.Join(readable(child.object), ", "))
		}
	}
	if len(path) >= 2 {
		if field := l.fieldByID(path[0]); field != nil && field.References != "" {
			if target := l.set.logic[field.References]; target != nil {
				return fmt.Sprintf("%v: %s references %s, which has no field %q; its fields are %s", err, field.ID, target.object.File, path[1], strings.Join(readable(target.object), ", "))
			}
		}
	}
	if other := l.set.named(path[0]); other != nil && l.fieldByID(path[0]) == nil {
		var through []string
		for _, field := range other.object.Fields {
			if field.References == l.object.File {
				through = append(through, field.ID)
			}
		}
		switch {
		case len(through) == 1 && len(path) >= 2:
			return fmt.Sprintf("%v: %s has no field %q; its fields are %s", err, other.object.File, path[1], strings.Join(readable(other.object), ", "))
		case len(through) == 0:
			return fmt.Sprintf("%v: no field of %s references %s, so none of its records belong to one. A total reads the records of an object that references this one: give %s a field that references %s", err, other.object.File, l.object.File, other.object.File, l.object.File)
		case len(through) > 1:
			return fmt.Sprintf("%v: %s references %s through %s, so it could mean either: name one with via, such as count(%s via %s)", err, other.object.File, l.object.File, strings.Join(through, " and "), path[0], through[0])
		}
	}
	if len(path) >= 2 && l.fieldByID(path[0]) != nil {
		return fmt.Sprintf("%v: %s is a field, and only a field that references another object can be read through", err, path[0])
	}
	return fmt.Sprintf("%v. It reads the record's fields by ID: %s", err, strings.Join(fieldIDs(l.object), ", "))
}

// totals are the functions that add up the records referring to a record.
var totals = []string{"sum", "count", "avg", "min", "max"}

// plainTotal finds a total of one name that is not records, such as sum(price) or
// count(customer), which an expression allows, since sum(a, b) adds its arguments,
// but which totals a single value. It returns the call as written, and the name.
func (l *Logic) plainTotal(src string) (call, name string) {
	tokens := expr.Tokens(src)
	for i := 0; i+3 < len(tokens); i++ {
		if !slices.Contains(totals, strings.ToLower(tokens[i].Text)) || tokens[i+1].Text != "(" || !tokens[i+2].Name || tokens[i+3].Text != ")" {
			continue
		}
		path := strings.Split(tokens[i+2].Text, ".")
		if kind, found := l.typeOf(path, 0, map[string]bool{}); found && kind != expr.ListType {
			return tokens[i].Text + "(" + tokens[i+2].Text + ")", tokens[i+2].Text
		}
	}
	return "", ""
}

// explainTotal says why call totals nothing, and what it could total.
func (l *Logic) explainTotal(call, name string) string {
	var children []string
	for _, file := range l.set.files {
		for _, field := range l.set.logic[file].object.Fields {
			if field.References == l.object.File {
				children = append(children, file+"s")
				break
			}
		}
	}
	said := fmt.Sprintf("%s totals one value: %s is not the records of another object. A total reads the records that refer to this one", call, name)
	if len(children) == 0 {
		return fmt.Sprintf("%s, and no object references %s: give one a field with \"references\": %q", said, l.object.File, l.object.File)
	}
	return fmt.Sprintf("%s, such as count(%s)", said, strings.Join(children, "), count("))
}

// readable lists what a value can read of an object's records, by ID: its fields,
// then its computed values.
func readable(object *dataobject.Object) []string {
	names := fieldIDs(object)
	for _, value := range object.Computed {
		names = append(names, value.ID)
	}
	return names
}
