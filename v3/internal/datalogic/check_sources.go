package datalogic

import (
	"fmt"
	"io/fs"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// A data-source's order and where are read as the application connects it, so one
// that names no field used to be found only when the window opened with nothing in
// it. This check reads them as the application will, beside the view: Constructor's
// Problems panel lists what it finds, and so do wails3 edit check and the MCP check.

// The codes of what checkDataSources finds, and the fix it offers.
const (
	// CodeSourceOrder is an order naming something the object does not have.
	CodeSourceOrder = "data-source.order"
	// CodeSourceWhere is a where that is not an expression over the object's
	// fields and computed values.
	CodeSourceWhere = "data-source.where"
	// CodeSourceSamples is a sample that the app would refuse to save.
	CodeSourceSamples = "data-source.samples"
	// CodeSliderBounds is a slider bound to a number field whose min, max or step
	// let it choose a value the field refuses.
	CodeSliderBounds = "slider.field-bounds"
	// CodeUnguardedDate is a where that reads a date through days(…) or another date
	// function without saying what a record with no date does.
	CodeUnguardedDate = "data-source.unguarded-date"
	// FixGuardDate says it, without changing which records the where keeps.
	FixGuardDate = "guard-date"
	// FixSourceName replaces a misspelt name with the field it most likely meant.
	FixSourceName = "use-field"
	// FixSliderBound sets a slider's bound to the field's.
	FixSliderBound = "use-field-bound"
	// CodeTableColumn is a column of a table bound to a data-source's rows whose
	// heading names no field or computed value of its object.
	CodeTableColumn = "table.column-field"
	// FixColumnField renames the column to the field it most likely meant.
	FixColumnField = "use-column-field"
)

func init() { viewdoc.RegisterDesignCheck("data-sources", checkDataSources) }

func checkDataSources(project *viewdoc.Project, context *viewdoc.DesignContext) []viewdoc.Problem {
	files := context.Options.Data
	if files == nil {
		return nil
	}
	var found []viewdoc.Problem
	samplesSeen := map[string]bool{}
	for _, w := range project.Windows {
		sources := map[string]*Logic{}
		w.Root.Walk(func(node *viewdoc.Node) bool {
			if node.Type != viewdoc.DataSourceType {
				return true
			}
			props := viewdoc.NodeProps(node)
			object, _ := props["object"].(string)
			logic := readLogic(files, object)
			if logic == nil {
				return true // wails3 edit check reports a data file it cannot read
			}
			name, _ := props["name"].(string)
			if name == "" {
				name = object + "s"
			}
			sources[name] = logic
			add := func(code, property, message string, fixes ...viewdoc.Fix) {
				found = append(found, viewdoc.Problem{Code: code, Severity: viewdoc.SeverityError, Group: viewdoc.GroupDatabase,
					Window: w.ID, Node: node.ID, Property: property, Message: message, Fixes: fixes})
			}
			if !samplesSeen[object] {
				samplesSeen[object] = true
				for _, problem := range logic.SampleProblems() {
					found = append(found, viewdoc.Problem{Code: CodeSourceSamples, Severity: viewdoc.SeverityWarning, Group: viewdoc.GroupDatabase,
						Window: w.ID, Node: node.ID, Property: "object", Message: fmt.Sprintf("In %s%s, %s: the canvas and Preview show it, and the app would refuse to save it.",
							object, dataobject.Extension, problem)})
				}
			}
			order, _ := props["order"].(string)
			names := splitOrder(order)
			for i, name := range names {
				if _, err := logic.Query(Arrangement{Order: []string{name}}); err != nil {
					spelled, reversed := strings.CutPrefix(name, "-")
					var fixes []viewdoc.Fix
					if near := logic.nearestName(spelled); near != "" {
						fixed := slices.Clone(names)
						fixed[i] = map[bool]string{true: "-"}[reversed] + near
						fixes = append(fixes, viewdoc.SetPropFix(FixSourceName, fmt.Sprintf("Order by %s", near), node.ID, "order", strings.Join(fixed, ", "), true))
					}
					add(CodeSourceOrder, "order", fmt.Sprintf("The %s data-source cannot be ordered by %s: %s has no field or computed value of that name, so the window would open empty. It has %s.",
						object, spelled, logic.object.Name, strings.Join(logic.names(), ", ")), fixes...)
				}
			}
			where, _ := props["where"].(string)
			if strings.TrimSpace(where) == "" {
				return true
			}
			if _, err := logic.Query(Arrangement{Where: where}); err != nil {
				var fixes []viewdoc.Fix
				if fixed, near, ok := logic.respellWhere(where); ok {
					fixes = append(fixes, viewdoc.SetPropFix(FixSourceName, fmt.Sprintf("Read %s", near), node.ID, "where", fixed, true))
				}
				add(CodeSourceWhere, "where", fmt.Sprintf("The %s data-source's where cannot run, so the window would open empty: %v", object, err), fixes...)
				return true
			}
			for _, guard := range logic.unguardedDates(where) {
				var fixes []viewdoc.Fix
				if guard.fixed != "" {
					fixes = append(fixes, viewdoc.SetPropFix(FixGuardDate, guard.title, node.ID, "where", guard.fixed, false))
				}
				found = append(found, viewdoc.Problem{Code: CodeUnguardedDate, Severity: viewdoc.SeverityInfo, Group: viewdoc.GroupDatabase,
					Window: w.ID, Node: node.ID, Property: "where", Message: guard.message, Fixes: fixes})
			}
			return true
		})
		found = append(found, checkSliders(w, sources)...)
		found = append(found, checkTableColumns(w, sources)...)
	}
	return found
}

// checkTableColumns finds a column of a table bound to a data-source's rows that
// names nothing a row has. The app refuses to load such a view, and the canvas shows
// the column empty, so this says it where the design is checked.
func checkTableColumns(w *viewdoc.Window, sources map[string]*Logic) []viewdoc.Problem {
	var found []viewdoc.Problem
	w.Root.Walk(func(node *viewdoc.Node) bool {
		if node.Type != "table" {
			return true
		}
		bindings, _ := node.Bindings()
		name, bound := strings.CutSuffix(bindings["rows"].Source, ".rows")
		logic := sources[name]
		if !bound || logic == nil {
			return true
		}
		headings := viewdoc.RenderList(viewdoc.NodeProps(node)["columns"])
		for i, field := range viewdoc.TableFields(node) {
			if field == "" || logic.rowHas(field) {
				continue
			}
			var fixes []viewdoc.Fix
			if near := logic.nearestName(field); near != "" {
				fixed := slices.Clone(headings)
				fixed[i] = logic.columnHeading(near)
				fixes = append(fixes, viewdoc.SetPropFix(FixColumnField, fmt.Sprintf("Show %s", near), node.ID, "columns", fixed, true))
			}
			found = append(found, viewdoc.Problem{Code: CodeTableColumn, Severity: viewdoc.SeverityError, Group: viewdoc.GroupDatabase,
				Window: w.ID, Node: node.ID, Property: "columns", Fixes: fixes,
				Message: fmt.Sprintf("Column %q shows the field %s, and %s has no field or computed value of that name, so the app would refuse to load the view. It has %s.",
					headings[i], field, logic.object.Name, strings.Join(logic.names(), ", "))})
		}
		return true
	})
	return found
}

// rowHas says whether a row of the object has name, as the app reads a column: a
// field by its Go name in any case, or a computed value as a view spells it.
func (l *Logic) rowHas(name string) bool {
	for _, field := range l.object.Fields {
		if strings.EqualFold(field.Name, name) {
			return true
		}
	}
	return slices.ContainsFunc(l.computed, func(value computed) bool { return value.view == name })
}

// columnHeading is a heading for a column that shows name, as a view spells it: Unit
// price for unitPrice, and ID for id. It is name itself when no heading in words
// reads back as name.
func (l *Logic) columnHeading(name string) string {
	words := dataobject.Words(name)
	for _, field := range l.object.Fields {
		if dataobject.ViewName(field.Name) == name {
			words = dataobject.Words(field.Name)
		}
	}
	runes := []rune(words)
	if len(runes) == 0 {
		return name
	}
	runes[0] = unicode.ToUpper(runes[0])
	heading := string(runes)
	if fields := viewdoc.TableFields(&viewdoc.Node{Props: map[string]any{"columns": []any{heading}}}); len(fields) != 1 || fields[0] != name {
		return name
	}
	return heading
}

// checkSliders finds a slider bound to a number field that can go where the field
// refuses: below its min, above its max, or between whole numbers of an int.
func checkSliders(w *viewdoc.Window, sources map[string]*Logic) []viewdoc.Problem {
	var found []viewdoc.Problem
	w.Root.Walk(func(node *viewdoc.Node) bool {
		if node.Type != "slider" {
			return true
		}
		bindings, _ := node.Bindings()
		parts := strings.Split(bindings["value"].Source, ".")
		if len(parts) != 3 || parts[1] != "current" || sources[parts[0]] == nil {
			return true
		}
		field, known := sources[parts[0]].object.Field(parts[2])
		if !known || !field.IsNumber() {
			return true
		}
		props := viewdoc.NodeProps(node)
		lowest, highest, step := sliderNumber(props, "min", 0), sliderNumber(props, "max", 100), sliderNumber(props, "step", 1)
		add := func(property, message string, fixes ...viewdoc.Fix) {
			found = append(found, viewdoc.Problem{Code: CodeSliderBounds, Severity: viewdoc.SeverityWarning, Group: viewdoc.GroupDatabase,
				Window: w.ID, Node: node.ID, Property: property, Message: message, Fixes: fixes})
		}
		refused := func(value float64) string {
			problem, _ := field.Problem(value)
			return problem
		}
		bound := func(property string, value *float64) []viewdoc.Fix {
			if value == nil || refused(*value) != "" {
				return nil
			}
			return []viewdoc.Fix{viewdoc.SetPropFix(FixSliderBound, fmt.Sprintf("Use %s's %s, %s", field.Title(), property, strconv.FormatFloat(*value, 'f', -1, 64)), node.ID, property, *value, true)}
		}
		if problem := refused(lowest); problem != "" {
			add("min", fmt.Sprintf("The slider goes down to %s, and %s %s.", strconv.FormatFloat(lowest, 'f', -1, 64), field.Title(), problem), bound("min", field.Min)...)
		}
		if problem := refused(highest); problem != "" {
			add("max", fmt.Sprintf("The slider goes up to %s, and %s %s.", strconv.FormatFloat(highest, 'f', -1, 64), field.Title(), problem), bound("max", field.Max)...)
		}
		if field.Type == "int" && (step != math.Trunc(step) || lowest != math.Trunc(lowest)) {
			add("step", fmt.Sprintf("The slider moves to fractions, and %s is a whole number: give it a whole step and min.", field.Title()))
		}
		return true
	})
	return found
}

// readLogic reads and compiles a view's data file, or is nil when it cannot be.
func readLogic(files fs.FS, object string) *Logic {
	if object == "" {
		return nil
	}
	content, err := fs.ReadFile(files, path.Join(dataobject.Folder, object+dataobject.Extension))
	if err != nil {
		return nil
	}
	definition, err := dataobject.Parse(object, content)
	if err == nil {
		err = definition.Validate()
	}
	if err != nil {
		return nil
	}
	logic, err := Compile(definition)
	if err != nil {
		return nil
	}
	return logic
}

// names are the fields and computed values a view can order and keep records by, as
// a view spells them.
func (l *Logic) names() []string {
	var names []string
	for _, field := range l.object.Fields {
		names = append(names, dataobject.ViewName(field.Name))
	}
	for _, value := range l.computed {
		names = append(names, value.view)
	}
	return names
}

// nearestName is the field or computed value a misspelt name most likely meant, as a
// view spells it, or "" when none is close: the same letters in another case or with
// underscores, or a typo or two away.
func (l *Logic) nearestName(name string) string {
	squeezed := func(text string) string { return strings.ToLower(strings.ReplaceAll(text, "_", "")) }
	for _, candidate := range l.names() {
		if squeezed(candidate) == squeezed(name) {
			return candidate
		}
	}
	for _, field := range l.object.Fields {
		if squeezed(field.ID) == squeezed(name) {
			return dataobject.ViewName(field.Name)
		}
	}
	best, distance := "", 3
	for _, candidate := range l.names() {
		if utf8.RuneCountInString(candidate) < 4 {
			continue
		}
		if d := editDistance(strings.ToLower(name), strings.ToLower(candidate)); d < distance {
			best, distance = candidate, d
		}
	}
	return best
}

// respellWhere is where with each name it cannot read replaced by the one it most
// likely meant, when every such name has one, and the names it used.
func (l *Logic) respellWhere(where string) (fixed, used string, ok bool) {
	parsed, err := expr.Parse(where)
	if err != nil {
		return "", "", false
	}
	types := l.queryTypes()
	replaced := map[string]string{}
	for _, name := range parsed.Names() {
		if _, known := types(name); known || len(name) != 1 {
			continue
		}
		near := l.nearestName(name[0])
		if near == "" {
			return "", "", false
		}
		replaced[name[0]] = near
	}
	if len(replaced) == 0 {
		return "", "", false
	}
	fixed, err = expr.Rewrite(where, func(name []string) (string, bool) {
		if len(name) == 1 {
			near, found := replaced[name[0]]
			return near, found
		}
		return "", false
	})
	if err != nil {
		return "", "", false
	}
	if _, err := l.Query(Arrangement{Where: fixed}); err != nil {
		return "", "", false
	}
	var words []string
	for _, near := range replaced {
		words = append(words, near)
	}
	slices.Sort(words)
	return fixed, strings.Join(words, " and "), true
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

// sliderNumber reads a slider's number property as the canvas does, or fallback.
func sliderNumber(props map[string]any, key string, fallback float64) float64 {
	number, err := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(props[key])), 64)
	if props[key] == nil || err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
		return fallback
	}
	return number
}

// dateGuard is what a where that reads a date unguarded is told, and the where that
// says what a record with no date does, if one says it without changing the answer.
type dateGuard struct{ message, title, fixed string }

// unguardedDates are the dates a where reads through a date function, itself or
// through a computed value, without first saying what a record with no date does:
// days(due, now.date) of no due is empty, and an empty value passes no ordering, so
// such a record silently leaves the list, or stays in it under !=. A where that a
// record with no date always fails is guarded with due and (…), one it always
// passes with not due or (…), and either guard counts: neither changes which
// records it keeps. One the rest of the where decides has no fix.
func (l *Logic) unguardedDates(where string) []dateGuard {
	expanded, err := expr.Rewrite(where, func(path []string) (string, bool) {
		if len(path) == 2 && strings.EqualFold(path[0], "row") {
			path = path[1:]
		}
		if len(path) != 1 {
			return "", false
		}
		at, computed := l.computedNamed(path[0])
		if !computed {
			return "", false
		}
		for _, value := range l.object.Computed {
			if value.ID == l.computed[at].id {
				return "(" + value.Expr + ")", true
			}
		}
		return "", false
	})
	if err != nil {
		return nil
	}
	parsed, err := expr.Parse(expanded)
	if err != nil {
		return nil
	}
	var guards []dateGuard
	seen := map[string]bool{}
	for _, read := range parsed.UnguardedDateReads() {
		path := read.Path
		if len(path) == 2 && strings.EqualFold(path[0], "row") {
			path = path[1:]
		}
		field, known := l.object.Field(path[0])
		if len(path) != 1 || !known || field.Type != "time" || seen[field.ID] {
			continue
		}
		seen[field.ID] = true
		name := strings.Join(read.Path, ".") // as the date function reads it, which the guard must
		guard := dateGuard{}
		said := fmt.Sprintf("The where reads %s through %s(…), which is empty for a record with no %s", field.Title(), read.Func, field.Title())
		switch parsed.EmptyDateTruth(read.Path) {
		case expr.EmptyFails:
			guard.message = said + ", so every such record is left out without the where saying so."
			guard.title, guard.fixed = fmt.Sprintf("Say that records with no %s are left out", field.Title()), fmt.Sprintf("%s and (%s)", name, where)
		case expr.EmptyPasses:
			guard.message = said + ", so every such record is kept without the where saying so."
			guard.title, guard.fixed = fmt.Sprintf("Say that records with no %s are kept", field.Title()), fmt.Sprintf("not %s or (%s)", name, where)
		default:
			guard.message = said + fmt.Sprintf(": test %s first, as %s and (…) or not %s or (…), to say whether such a record is kept.", name, name, name)
		}
		guards = append(guards, guard)
	}
	return guards
}
