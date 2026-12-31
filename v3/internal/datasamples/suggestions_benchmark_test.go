package datasamples_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/datasamples"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor/importer"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// The suggestions benchmark reads the projects the importer's corpus holds, which
// people and agents built with the source Constructor, as what its suggestions should
// have given them: the type a field turned out to be, the fields an object turned out
// to have, the computed values people kept, and samples that the app would store. A
// suggestion that gets worse lowers a score, and the test fails.

// benchmarkFloors are the lowest scores the suggestions may reach, each a fraction of
// what the corpus holds.
var benchmarkFloors = map[string]float64{
	"types":    0.974,
	"fields":   0.734,
	"presets":  0.726,
	"valid":    1,
	"filled":   0.998,
	"compiles": 1,
}

// corpusProject is one project of the corpus: its tables as the source Constructor
// kept them, which say what the project turned out to need, and the same tables as
// the importer converts them to data objects, for the suggestions to read.
type corpusProject struct {
	name, domain string
	tables       []corpusTable
	objects      []*dataobject.Object
}

// corpusTable is a table as the source Constructor kept it, and its data object.
type corpusTable struct {
	ID      string `json:"id"`
	Columns []struct {
		Name       string `json:"name"`
		Type       string `json:"type"`
		References string `json:"references"`
		Format     string `json:"format"`
	} `json:"columns"`
	Computed []struct {
		Name     string `json:"name"`
		Computed string `json:"computed"`
	} `json:"computedColumns"`
	object *dataobject.Object
}

// suggestionCorpus is every project of the importer's corpus that has data objects.
func suggestionCorpus(t *testing.T) []corpusProject {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("..", "fluidui", "constructor", "importer", "testdata", "projects", "*.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no corpus: %v", err)
	}
	slices.Sort(paths)
	var projects []corpusProject
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var source struct {
			Name   string `json:"name"`
			Config struct {
				ProductName string `json:"productName"`
			} `json:"config"`
			Database struct {
				Tables []corpusTable `json:"tables"`
			} `json:"database"`
		}
		if err := json.Unmarshal(data, &source); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		name := strings.TrimSuffix(filepath.Base(path), ".json")
		result, err := importer.Convert(data, nil, importer.Options{Name: name, Data: importer.NewObjects()})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		project := corpusProject{name: name, domain: strings.TrimSpace(source.Config.ProductName + " " + source.Name)}
		for _, file := range slices.Sorted(maps.Keys(result.Files)) {
			base, isData := strings.CutSuffix(filepath.Base(file), dataobject.Extension)
			if !isData {
				continue
			}
			object, err := dataobject.Parse(base, result.Files[file])
			if err != nil {
				t.Fatalf("%s: %s: %v", name, file, err)
			}
			project.objects = append(project.objects, object)
		}
		for _, table := range source.Database.Tables {
			table.object = objectOfTable(project.objects, table.ID)
			if table.object != nil {
				project.tables = append(project.tables, table)
			}
		}
		// A reference column the importer kept as a plain field becomes a reference,
		// as the source held it, so that suggestions read the project's links.
		for _, table := range project.tables {
			for _, column := range table.Columns {
				target := objectOfTable(project.objects, column.References)
				field, ok := table.object.Field(dataobject.GoName(column.Name))
				if column.Type != "reference" || target == nil || !ok || field.References != "" {
					continue
				}
				field.References, field.Type = target.File, target.Key().Type
			}
		}
		if len(project.objects) > 0 {
			projects = append(projects, project)
		}
	}
	return projects
}

// withSourceComputed is the project's objects, each with the computed columns its
// source table kept, but for the one at leave in table: the computed values a person
// had made before they made that one.
func withSourceComputed(project corpusProject, table corpusTable, leave int) []*dataobject.Object {
	var objects []*dataobject.Object
	for _, other := range project.tables {
		copied := *other.object
		copied.Computed = nil
		for i, value := range other.Computed {
			if other.ID == table.ID && i == leave {
				continue
			}
			copied.Computed = append(copied.Computed, dataobject.Computed{ID: value.Name, Name: dataobject.GoName(value.Name), Expr: value.Computed})
		}
		objects = append(objects, &copied)
	}
	return objects
}

// presetObjectOf is the object of file among objects.
func presetObjectOf(objects []*dataobject.Object, file string) *dataobject.Object {
	for _, object := range objects {
		if object.File == file {
			return object
		}
	}
	return nil
}

// objectOfTable is the data object the importer made of the source's table id.
func objectOfTable(objects []*dataobject.Object, id string) *dataobject.Object {
	for _, object := range objects {
		if id != "" && (strings.EqualFold(object.Table, id) || strings.EqualFold(object.File, id) || strings.EqualFold(strings.ReplaceAll(object.File, "-", "_"), id)) {
			return object
		}
	}
	return nil
}

// sourceKind is a source column's type as a guess is judged, or "" for a reference,
// which no name guesses.
func sourceKind(kind, format string) string {
	switch kind {
	case "integer", "real":
		if format == "money" {
			return dataobject.TypeMoney
		}
		return "number"
	case "boolean":
		return "bool"
	case "date", "datetime":
		return "time"
	case "time":
		return dataobject.TypeTimeOfDay
	case "text":
		return "text"
	}
	return ""
}

// kindOf is a field's type as a guess is judged: a number of either kind is a number.
func kindOf(kind string) string {
	switch kind {
	case "int", "float64":
		return "number"
	case "string", "text":
		return "text"
	}
	return kind
}

// snake is a Go name in lower case with underscores between its words, as a person
// types a field's name: DueOn is due_on.
func snake(name string) string {
	var b strings.Builder
	for i, r := range name {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('_')
			}
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}

// sameExpr compares two expressions as written, ignoring spaces, case and quotes.
func sameExpr(a, b string) bool {
	tidy := func(s string) string {
		return strings.ReplaceAll(strings.ToLower(strings.Join(strings.Fields(s), "")), `"`, "'")
	}
	return tidy(a) == tidy(b)
}

// benchmarkScores works out each score over the corpus, and what it missed.
func benchmarkScores(t *testing.T, projects []corpusProject) (map[string]float64, map[string][]string) {
	t.Helper()
	at := time.Date(2026, time.March, 17, 9, 0, 0, 0, time.Local)
	defer dataobject.SetClock(func() time.Time { return at })()
	missed := map[string][]string{}
	var typesRight, types, fieldScore, objects, presetsKept, computed, valid, records, filled, cells, compiles, offered float64
	for _, project := range projects {
		set, _ := datalogic.CompileSet(project.objects)
		for _, table := range project.tables {
			object := table.object
			objects++
			// Types: what a column's name says it holds, against what it turned out to hold.
			var have []string
			for _, column := range table.Columns {
				have = append(have, strings.ToLower(column.Name))
				want := sourceKind(column.Type, column.Format)
				if want == "" || strings.EqualFold(column.Name, "id") {
					continue
				}
				types++
				if guess := viewgen.GuessedType(column.Name); kindOf(guess) == want {
					typesRight++
				} else {
					missed["types"] = append(missed["types"], project.name+": "+table.ID+"."+column.Name+" guessed "+guess+", is "+want)
				}
			}
			// Fields: what a new object of its name is suggested, beside the others.
			others := slices.DeleteFunc(slices.Clone(project.objects), func(o *dataobject.Object) bool { return o == object })
			suggested := viewgen.SuggestFields(object.File, others)
			if len(suggested) > 0 && len(have) > 0 {
				var hits float64
				for _, field := range suggested {
					if slices.Contains(have, snake(field.Spec.Name)) {
						hits++
					}
				}
				precision, recall := hits/float64(len(suggested)), hits/float64(len(have))
				if hits > 0 {
					fieldScore += 2 * precision * recall / (precision + recall)
				}
			} else if len(have) > 0 {
				missed["fields"] = append(missed["fields"], project.name+": "+table.ID+" suggests nothing")
			}
			// Presets: each computed column people kept, offered as a preset beside the
			// project's others.
			for i, value := range table.Computed {
				computed++
				objects := withSourceComputed(project, table, i)
				presets := viewgen.ComputedPresetsIn(presetObjectOf(objects, object.File), objects)
				if slices.ContainsFunc(presets, func(p viewgen.ComputedPreset) bool { return sameExpr(p.Expression, value.Computed) }) {
					presetsKept++
				} else {
					missed["presets"] = append(missed["presets"], project.name+": "+table.ID+"."+value.Name+" = "+value.Computed)
				}
			}
			// Compiles: every preset offered beside all the source's computed columns is
			// one the data logic compiles, where the object compiles without it.
			objects := withSourceComputed(project, table, -1)
			if base, err := datalogic.CompileSet(objects); err == nil || base.Problem(object.File) == nil {
				for _, preset := range viewgen.ComputedPresetsIn(presetObjectOf(objects, object.File), objects) {
					offered++
					with := slices.Clone(objects)
					at := slices.IndexFunc(with, func(o *dataobject.Object) bool { return o.File == object.File })
					copied := *with[at]
					copied.Computed = append(slices.Clone(copied.Computed), dataobject.Computed{ID: snake(preset.Name), Name: preset.Name, Expr: preset.Expression})
					with[at] = &copied
					if set, _ := datalogic.CompileSet(with); set != nil && set.Problem(object.File) == nil {
						compiles++
					} else {
						problem := ""
						if set != nil {
							problem = set.Problem(object.File).Error()
						}
						missed["compiles"] = append(missed["compiles"], project.name+": "+table.ID+" "+preset.Name+" = "+preset.Expression+": "+problem)
					}
				}
			}
			// Samples: what the generator makes, as the app would store it.
			logic := set.Logic(object.File)
			if logic == nil || set.Problem(object.File) != nil {
				continue
			}
			made := datasamples.Generate(project.objects, object, 5, datalogic.SampleOptions(project.domain))
			for i, sample := range made {
				records++
				problem := sampleProblem(project.objects, object, logic, sample, at)
				if problem == "" {
					valid++
				} else {
					missed["valid"] = append(missed["valid"], project.name+": "+object.File+" sample "+string(rune('1'+i))+": "+problem)
				}
			}
			// Filled: every field a sample can hold holds a value in one of them, as an
			// optional one may be left empty in some.
			if len(made) > 0 {
				for _, field := range object.Fields {
					if field.Key && field.Type == "int" || field.Type == "[]string" {
						continue
					}
					cells++
					if slices.ContainsFunc(made, func(sample map[string]any) bool { return sample[field.Name] != nil && sample[field.Name] != "" }) {
						filled++
					} else {
						missed["filled"] = append(missed["filled"], project.name+": "+object.File+"."+field.Name+" is empty in every sample")
					}
				}
			}
		}
	}
	ratio := func(a, b float64) float64 {
		if b == 0 {
			return 0
		}
		return math.Round(a/b*1000) / 1000
	}
	missed["counts"] = []string{fmt.Sprintf("%.0f types, %.0f objects, %.0f computed, %.0f presets offered, %.0f samples, %.0f fields sampled", types, objects, computed, offered, records, cells)}
	return map[string]float64{
		"types":    ratio(typesRight, types),
		"fields":   ratio(fieldScore, objects),
		"presets":  ratio(presetsKept, computed),
		"valid":    ratio(valid, records),
		"filled":   ratio(filled, cells),
		"compiles": ratio(compiles, offered),
	}, missed
}

// sampleProblem is what is wrong with a made sample, or "": the app refuses it, it
// holds money in more decimals than its currency has, a date far from now, or a
// reference to a record there is not.
func sampleProblem(objects []*dataobject.Object, object *dataobject.Object, logic *datalogic.Logic, sample map[string]any, now time.Time) string {
	record := logic.Sample(sample)
	for id, value := range logic.Fill(record, now) {
		record[id] = value
	}
	if refusal := logic.Check(record); refusal != nil {
		return refusal.Field.Name + " " + refusal.Problem
	}
	for _, field := range object.Fields {
		value, given := sample[field.Name]
		if !given || value == nil || value == "" {
			continue
		}
		switch {
		case field.References != "":
			target := slices.IndexFunc(objects, func(o *dataobject.Object) bool { return o.File == field.References })
			if target < 0 {
				continue
			}
			key, samples := objects[target].Key(), objects[target].Samples
			// A key the app numbers is a sample's place, as seeding numbers them.
			numbered := key.Type == "int" && !slices.ContainsFunc(samples, func(s map[string]any) bool { return s[key.Name] != nil })
			at, isNumber := value.(float64)
			if numbered && isNumber && at >= 1 && int(at) <= len(samples) {
				continue
			}
			if numbered || !slices.ContainsFunc(samples, func(s map[string]any) bool {
				return datalogic.Text(s[key.Name]) == datalogic.Text(value)
			}) {
				return field.Name + " refers to " + datalogic.Text(value) + ", which " + field.References + " has no sample of"
			}
		case field.Type == dataobject.TypeMoney:
			amount, ok := value.(float64)
			if !ok {
				return field.Name + " holds money as " + datalogic.Text(value)
			}
			if dataobject.RoundMoney(amount, field.Currency) != amount {
				return field.Name + " holds " + datalogic.Text(value) + ", more decimals than its currency has"
			}
		case field.Type == "time":
			when, ok := dataobject.ParseTime(datalogic.Text(value))
			lower := strings.ToLower(field.Name)
			if !ok || strings.Contains(lower, "birth") || strings.Contains(lower, "born") || strings.Contains(lower, "dob") {
				continue
			}
			if when.Before(now.AddDate(-10, 0, 0)) || when.After(now.AddDate(3, 0, 0)) {
				return field.Name + " is " + datalogic.Text(value) + ", far from now"
			}
		}
	}
	return ""
}

// The suggestions do at least as well over the corpus as their floors, and the test
// logs each score and the first things it missed, for whoever raises them.
func TestSuggestionsScoreAtLeastTheirBenchmark(t *testing.T) {
	if testing.Short() {
		t.Skip("converts the whole corpus")
	}
	scores, missed := benchmarkScores(t, suggestionCorpus(t))
	t.Log(missed["counts"][0])
	for _, name := range []string{"types", "fields", "presets", "compiles", "valid", "filled"} {
		t.Logf("%-8s %.3f", name, scores[name])
		if testing.Verbose() {
			for i, miss := range missed[name] {
				if i == 40 && os.Getenv("SUGGESTIONS_MISSED") == "" {
					t.Logf("    … %d more", len(missed[name])-40)
					break
				}
				t.Logf("    %s", miss)
			}
		}
		if scores[name] < benchmarkFloors[name] {
			t.Errorf("%s scores %.3f, below its floor of %.3f", name, scores[name], benchmarkFloors[name])
		}
	}
}
