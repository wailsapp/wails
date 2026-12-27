package commands

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// These change what Constructor's Data tab changes and the first data commands did
// not: a field's settings, computed values, samples and rules. Each goes through the
// viewgen function the Data tab uses, so the CLI, the wails_data_* tools and the tab
// write the same bytes. A computed value or a rule is checked first by the code an
// application runs, which the CLI does not link: viewtool runs it in the project, and
// nothing is written when it refuses.

// EditDataSetFieldOptions are what can change about a field besides its name.
type EditDataSetFieldOptions struct {
	Label    string `name:"label" description:"The heading it has in a table and the label a form gives it"`
	NoLabel  bool   `name:"no-label" description:"Take the label away, so the field shows its name"`
	Type     string `name:"type" description:"One of string, text, bool, int, float64, money, time, timeOfDay and []string"`
	Currency string `name:"currency" description:"A money field's currency, as an ISO code such as GBP or EUR; a new money field takes the project's"`
	Key      bool   `name:"key" description:"Make it the object's key, in place of the key now"`
	Required bool   `name:"required" description:"A form cannot be submitted without it"`
	Optional bool   `name:"optional" description:"A form can be submitted without it"`

	Choices      string `name:"choices" description:"A string or text field's only values, as Calm,Busy,Away or a JSON list"`
	Default      string `name:"default" description:"What a new record starts with: now, today, or a value such as 0 or Open"`
	OnUpdate     string `name:"on-update" description:"now stamps a time, string or text field each time a record is saved again"`
	Unique       bool   `name:"unique" description:"No two records may hold the same value"`
	NotUnique    bool   `name:"not-unique" description:"Records may share a value"`
	Min          string `name:"min" description:"The lowest a number may be"`
	Max          string `name:"max" description:"The highest a number may be"`
	ExclusiveMin string `name:"exclusive-min" description:"What a number must be more than"`
	ExclusiveMax string `name:"exclusive-max" description:"What a number must be less than"`
	MaxLength    string `name:"max-length" description:"The most characters a string may hold"`
	References   string `name:"references" description:"Make it point at a record of another object, by the object's data file name, such as customer; it takes the type of that object's key"`
	Display      string `name:"display" description:"The field of the referenced object that shows for its record, such as name"`
	Clear        string `name:"clear" description:"Take settings away, such as default,min: label, choices, default, onUpdate, unique, min, max, exclusiveMin, exclusiveMax, maxLength, currency, references and display"`
}

// EditDataComputedOptions labels a computed value.
type EditDataComputedOptions struct {
	Label   string `name:"label" description:"The heading it has in a table, if not its name"`
	NoLabel bool   `name:"no-label" description:"Take the label away, so the table heads it with its name"`
}

// EditDataSamplesOptions says whether the application seeds its table.
type EditDataSamplesOptions struct {
	Seed    bool `name:"seed" description:"Put the samples in the table when the application makes it"`
	NoSeed  bool `name:"no-seed" description:"Show the samples in Constructor only"`
	Suggest int  `name:"suggest" description:"Make this many more sample records that fit the object, instead of giving them as JSON"`
}

// EditDataPreviewOptions tries a computed value before it is written.
type EditDataPreviewOptions struct {
	Name string `name:"name" description:"A computed value to try, new or one the object has"`
	Expr string `name:"expr" description:"The expression to try it with, such as round(qty * price, 2)"`
}

// settings reads the flags as viewgen's settings.
func (o *EditDataSetFieldOptions) settings() (viewgen.FieldSettings, error) {
	var settings viewgen.FieldSettings
	if o.Label != "" && o.NoLabel {
		return settings, errors.New("give --label or --no-label, not both")
	}
	if o.Required && o.Optional {
		return settings, errors.New("give --required or --optional, not both")
	}
	if o.Label != "" || o.NoLabel {
		label := o.Label
		settings.Label = &label
	}
	if o.Type != "" {
		kind := o.Type
		settings.Type = &kind
	}
	if o.Currency != "" {
		settings.Currency = &o.Currency
	}
	if o.Required || o.Optional {
		required := o.Required
		settings.Required = &required
	}
	settings.Key = o.Key
	if o.Unique && o.NotUnique {
		return settings, errors.New("give --unique or --not-unique, not both")
	}
	if o.Unique || o.NotUnique {
		unique := o.Unique
		settings.Unique = &unique
	}
	if o.Choices != "" {
		var choices []string
		if strings.HasPrefix(strings.TrimSpace(o.Choices), "[") {
			if err := json.Unmarshal([]byte(o.Choices), &choices); err != nil {
				return settings, fmt.Errorf("--choices is a comma list or a JSON list of text: %w", err)
			}
		} else {
			for _, choice := range strings.Split(o.Choices, ",") {
				if choice = strings.TrimSpace(choice); choice != "" {
					choices = append(choices, choice)
				}
			}
		}
		settings.Choices = &choices
	}
	if o.Default != "" {
		settings.Default = &o.Default
	}
	if o.References != "" {
		settings.References = &o.References
	}
	if o.Display != "" {
		settings.Display = &o.Display
	}
	if o.OnUpdate != "" {
		settings.OnUpdate = &o.OnUpdate
	}
	for _, bound := range []struct {
		flag, text string
		to         **float64
	}{{"min", o.Min, &settings.Min}, {"max", o.Max, &settings.Max}, {"exclusive-min", o.ExclusiveMin, &settings.ExclusiveMin}, {"exclusive-max", o.ExclusiveMax, &settings.ExclusiveMax}} {
		if bound.text == "" {
			continue
		}
		number, err := strconv.ParseFloat(strings.TrimSpace(bound.text), 64)
		if err != nil {
			return settings, fmt.Errorf("--%s is a number, such as 0 or 2.5", bound.flag)
		}
		*bound.to = &number
	}
	if o.MaxLength != "" {
		length, err := strconv.Atoi(strings.TrimSpace(o.MaxLength))
		if err != nil {
			return settings, errors.New("--max-length is a whole number, such as 80")
		}
		settings.MaxLength = &length
	}
	for _, key := range strings.Split(o.Clear, ",") {
		if key = strings.TrimSpace(key); key != "" {
			settings.Clear = append(settings.Clear, key)
		}
	}
	return settings, nil
}

// seed reads --seed and --no-seed. Neither leaves it as it is.
func (o *EditDataSamplesOptions) seed() (*bool, error) {
	if o.Seed && o.NoSeed {
		return nil, errors.New("give --seed or --no-seed, not both")
	}
	if !o.Seed && !o.NoSeed {
		return nil, nil
	}
	seed := o.Seed
	return &seed, nil
}

// DataPreview is what an object's computed values come to over its samples, as
// Constructor's canvas shows them.
type DataPreview struct {
	Object   string              `json:"object"`
	Computed []string            `json:"computed"`
	Samples  []map[string]string `json:"samples"`
}

// dataLogicTool runs viewtool's -data-logic in the project: on the object's data file,
// or on content, a data file that is not written yet. What it prints is a DataPreview,
// and an error is its refusal. Tests replace it.
var dataLogicTool = func(root, object string, content []byte) ([]byte, error) {
	modules, err := toolModuleFlags(root)
	if err != nil {
		return nil, err
	}
	backend, environment := toolBackend(root)
	args := []string{viewToolMain, "-dir", viewsDirectory, "-data-logic", object}
	if content != nil {
		args = append(args, "-stdin")
	}
	command := exec.Command("go", slices.Concat([]string{"run"}, modules, backend, args)...)
	command.Dir = root
	command.Env = slices.Concat(os.Environ(), toolTarget(runtime.GOOS), environment)
	if content != nil {
		command.Stdin = bytes.NewReader(content)
	}
	var output, failure bytes.Buffer
	command.Stdout, command.Stderr = &output, &failure
	if err := command.Run(); err != nil {
		var said []string
		for _, line := range strings.Split(failure.String(), "\n") {
			if !toolNoise(line) {
				said = append(said, line)
			}
		}
		if len(said) == 0 {
			return nil, err
		}
		return nil, errors.New(strings.Join(said, "\n"))
	}
	return output.Bytes(), nil
}

// dataLogic checks an object by the code an application runs, and works out its
// computed values over its samples. A nil object is the one in its data file.
func dataLogic(root, file string, object *dataobject.Object) (DataPreview, error) {
	var content []byte
	if object != nil {
		marshalled, err := dataobject.Marshal(object)
		if err != nil {
			return DataPreview{}, err
		}
		content = marshalled
	}
	output, err := dataLogicTool(root, file, content)
	if err != nil {
		return DataPreview{}, err
	}
	var preview DataPreview
	if err := json.Unmarshal(output, &preview); err != nil {
		return DataPreview{}, fmt.Errorf("the data check said something unexpected: %w: %s", err, bytes.TrimSpace(output))
	}
	return preview, nil
}

// updateData makes a change through viewgen.UpdateObject, as the Data tab does. With
// checked, the changed object must pass the code an application runs before anything
// is written.
func updateData(root, file string, checked bool, change func(*dataobject.Object) error) (viewgen.Change, error) {
	return viewgen.UpdateObject(filepath.Join(root, viewsDirectory), file, func(object *dataobject.Object) error {
		if err := change(object); err != nil {
			return err
		}
		if !checked {
			return nil
		}
		if err := object.Validate(); err != nil {
			return err
		}
		_, err := dataLogic(root, file, object)
		return err
	})
}

// setField changes a field's label, type, key or required. A new type is checked
// against the object's computed values and rules, which read the field, and against
// another object's, which can read it through a reference.
func setField(root, file, field string, settings viewgen.FieldSettings) (viewgen.Change, error) {
	object, err := viewgen.LoadObject(filepath.Join(root, viewsDirectory), file)
	if err != nil {
		return viewgen.Change{}, err
	}
	logic := hasLogic(object) || otherLogic(root, file)
	// A new type, or a reference made, moved or taken away, changes what the object's
	// computed values and rules read through the field, and what another object's
	// read through a reference to it.
	reads := func() bool {
		return settings.Type != nil || settings.References != nil || slices.Contains(settings.Clear, "references")
	}
	checked := logic && reads()
	if target, found := object.Field(field); found {
		objects, _ := viewgen.Objects(filepath.Join(root, viewsDirectory))
		settings = settings.WithProjectCurrency(objects, *target)
		if settings, err = settings.WithReferenceTarget(objects); err != nil {
			return viewgen.Change{}, err
		}
		checked = logic && reads()
	}
	return updateData(root, file, checked, func(object *dataobject.Object) error {
		return viewgen.ApplyFieldSettings(object, field, settings)
	})
}

// removeFieldLogic refuses to remove a field that a computed value reads or a rule
// uses, its object's or another's through a reference, which the application could no
// longer run: the object without the field is checked as it would run. Anything else wrong is left for viewgen.RemoveField to say,
// and --force does not pass this, as a computed value or a rule is no view and no
// record.
func removeFieldLogic(root, file, name string) error {
	return logicWithout(root, file, func(object *dataobject.Object) (string, bool) {
		field, found := object.Field(name)
		if !found || field.Key {
			return "", false
		}
		named := field.Name
		_, err := object.RetireField(name)
		return named, err == nil
	})
}

// removeComputedLogic refuses to remove a computed value that a rule or a schedule
// of its object reads, as removeFieldLogic does for a field. viewgen.RemoveComputed
// asks the views and the rules, not the schedules, and --force does not pass this
// either.
func removeComputedLogic(root, file, name string) error {
	return logicWithout(root, file, func(object *dataobject.Object) (string, bool) {
		at := viewgen.FindComputed(object, name)
		if at < 0 {
			return "", false
		}
		named := object.Computed[at].Name
		return named, viewgen.ApplyRemoveComputed(object, name) == nil
	})
}

// logicWithout checks the object in file, with remove's change made to it, by the
// code the application runs, when it has computed values, rules or schedules that
// could read what was removed. remove names what it took out, or says there is
// nothing to ask about, which is left for viewgen to say. A check that fails with
// nothing removed, as when a rule was broken already or go cannot be run, is not
// the removal's fault, and says so. Nothing is written.
func logicWithout(root, file string, remove func(*dataobject.Object) (string, bool)) error {
	load := func() (*dataobject.Object, error) {
		object, err := viewgen.LoadObject(filepath.Join(root, viewsDirectory), file)
		if err == nil {
			// Only the computed values, rules and schedules are being asked about.
			object.Samples, object.Seed = nil, false
		}
		return object, err
	}
	object, err := load()
	if err != nil {
		return nil
	}
	others := otherLogic(root, file)
	if !hasLogic(object) && !others {
		return nil
	}
	named, ok := remove(object)
	if !ok || !hasLogic(object) && !others {
		return nil
	}
	_, err = dataLogic(root, file, object)
	if err == nil {
		return nil
	}
	if as, loadErr := load(); loadErr == nil {
		if _, failed := dataLogic(root, file, as); failed != nil {
			return fmt.Errorf("%s was not removed, as the object's computed values, rules and schedules could not be checked: %w", named, failed)
		}
	}
	return fmt.Errorf("a computed value, a rule or a schedule uses %s, so it was not removed. Change or remove that first: %w", named, err)
}

// hasLogic says whether object has computed values, rules or schedules.
func hasLogic(object *dataobject.Object) bool {
	return len(object.Computed) > 0 || len(object.Rules) > 0 || len(object.Schedules) > 0
}

// otherLogic says whether an object besides file has computed values, rules or
// schedules, which can read file's fields through a reference: the check of a change
// to file refuses what it breaks there too.
func otherLogic(root, file string) bool {
	objects, _ := viewgen.Objects(filepath.Join(root, viewsDirectory))
	return slices.ContainsFunc(objects, func(object *dataobject.Object) bool { return object.File != file && hasLogic(object) })
}

// setComputed adds a computed value or changes one's expression.
func setComputed(root, file, name, expression string, label *string) (viewgen.Change, error) {
	return updateData(root, file, true, func(object *dataobject.Object) error {
		return viewgen.ApplyComputed(object, name, expression, label)
	})
}

// renameComputed renames a computed value and keeps its ID, and the views that name it
// follow.
func renameComputed(root, file, old, name string) (viewgen.Change, error) {
	return viewgen.RenameComputed(filepath.Join(root, viewsDirectory), file, old, dataobject.GoName(name))
}

// removeComputed takes a computed value out, refusing one a view names unless force
// says to, and one a rule or a schedule reads, whatever force says.
func removeComputed(root, file, name string, force bool) (viewgen.Change, error) {
	if err := removeComputedLogic(root, file, name); err != nil {
		return viewgen.Change{}, err
	}
	return viewgen.RemoveComputed(filepath.Join(root, viewsDirectory), file, name, force)
}

// setSamples replaces an object's samples.
func setSamples(root, file string, samples []map[string]any, seed *bool) (viewgen.Change, error) {
	return updateData(root, file, false, func(object *dataobject.Object) error {
		return viewgen.ApplySamples(object, samples, seed)
	})
}

// dataSamplesTool makes count sample records for object in the project at root, by
// the code the application runs, so they are records it would save. It runs the
// view tool, as dataLogicTool does; tests replace it.
var dataSamplesTool = func(root, object string, count int) ([]byte, error) {
	modules, err := toolModuleFlags(root)
	if err != nil {
		return nil, err
	}
	domain := filepath.Base(root)
	if absolute, err := filepath.Abs(root); err == nil {
		domain = filepath.Base(absolute)
	}
	backend, environment := toolBackend(root)
	args := []string{viewToolMain, "-dir", viewsDirectory, "-data-samples", object, "-count", strconv.Itoa(count), "-domain", domain}
	command := exec.Command("go", slices.Concat([]string{"run"}, modules, backend, args)...)
	command.Dir = root
	command.Env = slices.Concat(os.Environ(), toolTarget(runtime.GOOS), environment)
	var output, failure bytes.Buffer
	command.Stdout, command.Stderr = &output, &failure
	if err := command.Run(); err != nil {
		var said []string
		for _, line := range strings.Split(failure.String(), "\n") {
			if !toolNoise(line) {
				said = append(said, line)
			}
		}
		if len(said) == 0 {
			// Nothing ran to say why, as when go is not there.
			return nil, fmt.Errorf("could not make sample records: %w", err)
		}
		return nil, fmt.Errorf("could not make sample records: %s", strings.TrimSpace(strings.Join(said, "\n")))
	}
	return output.Bytes(), nil
}

// mostSuggestedSamples is datasamples.Most, which the CLI does not link: the view
// tool makes the records.
const mostSuggestedSamples = 50

// suggestSamples adds count sample records that fit an object to the ones it has:
// believable values, records that agree with the ones they refer to, and none the
// application would refuse.
func suggestSamples(root, file string, count int, seed *bool) (viewgen.Change, error) {
	if count < 1 || count > mostSuggestedSamples {
		return viewgen.Change{}, fmt.Errorf("suggest from 1 to %d sample records", mostSuggestedSamples)
	}
	if _, err := viewgen.LoadObject(filepath.Join(root, viewsDirectory), file); err != nil {
		return viewgen.Change{}, err
	}
	output, err := dataSamplesTool(root, file, count)
	if err != nil {
		return viewgen.Change{}, err
	}
	var made struct {
		Samples []map[string]any `json:"samples"`
	}
	if err := json.Unmarshal(output, &made); err != nil {
		return viewgen.Change{}, fmt.Errorf("the sample maker said something unexpected: %w: %s", err, bytes.TrimSpace(output))
	}
	return updateData(root, file, false, func(object *dataobject.Object) error {
		return viewgen.ApplySamples(object, append(slices.Clone(object.Samples), made.Samples...), seed)
	})
}

// setRule adds a rule, or puts it in place of the one with its ID.
func setRule(root, file string, rule dataobject.Rule) (viewgen.Change, error) {
	if err := emptyComparison(rule); err != nil {
		return viewgen.Change{}, err
	}
	return updateData(root, file, true, func(object *dataobject.Object) error {
		return viewgen.ApplyRule(object, rule)
	})
}

// removeRule takes a rule out.
func removeRule(root, file, id string) (viewgen.Change, error) {
	return updateData(root, file, false, func(object *dataobject.Object) error {
		return viewgen.ApplyRemoveRule(object, id)
	})
}

// previewData works an object's computed values out over its samples. A name and an
// expression try a computed value on a copy, which is not written.
func previewData(root, file, name, expression string) (DataPreview, error) {
	if name == "" && expression == "" {
		if _, err := viewgen.LoadObject(filepath.Join(root, viewsDirectory), file); err != nil {
			return DataPreview{}, err
		}
		return dataLogic(root, file, nil)
	}
	if name == "" || expression == "" {
		return DataPreview{}, errors.New("to try a computed value, give its name and its expression")
	}
	object, err := viewgen.LoadObject(filepath.Join(root, viewsDirectory), file)
	if err != nil {
		return DataPreview{}, err
	}
	if err := viewgen.ApplyComputed(object, name, expression, nil); err != nil {
		return DataPreview{}, err
	}
	if err := object.Validate(); err != nil {
		return DataPreview{}, err
	}
	return dataLogic(root, file, object)
}

// readDataJSON reads an argument that is JSON, or - for standard input. A key it does
// not know is refused, so a misspelt one is not dropped without a word.
func readDataJSON(argument string, into any) error {
	text := []byte(argument)
	if argument == "-" {
		read, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		text = read
	}
	decoder := json.NewDecoder(bytes.NewReader(text))
	decoder.UseNumber()
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(into); err != nil {
		return fmt.Errorf("not JSON that says this: %w", err)
	}
	// More says nothing of a closing bracket, so a second value is looked for: only
	// the end, after any space, will do.
	var after json.RawMessage
	if err := decoder.Decode(&after); !errors.Is(err, io.EOF) {
		return errors.New("not JSON that says this: there is more after it")
	}
	return nil
}

// plainNumbers turns the json.Numbers that readDataJSON keeps into float64s, as a tool's
// arguments arrive.
func plainNumbers(value any) any {
	switch typed := value.(type) {
	case json.Number:
		if number, err := typed.Float64(); err == nil {
			return number
		}
		return typed.String()
	case []any:
		for i, item := range typed {
			typed[i] = plainNumbers(item)
		}
	case map[string]any:
		for key, item := range typed {
			typed[key] = plainNumbers(item)
		}
	}
	return value
}

// EditDataSetField changes a field's label, type, key or required.
func EditDataSetField(options *EditDataSetFieldOptions, object, field string) error {
	return editDataCommand(func() (viewgen.Change, error) {
		settings, err := options.settings()
		if err != nil {
			return viewgen.Change{}, err
		}
		return setField(".", object, field, settings)
	})
}

// EditDataComputed adds a computed value, or changes one's expression.
func EditDataComputed(options *EditDataComputedOptions, object, name, expression string) error {
	return editDataCommand(func() (viewgen.Change, error) {
		if options.Label != "" && options.NoLabel {
			return viewgen.Change{}, errors.New("give --label or --no-label, not both")
		}
		var label *string
		if options.Label != "" || options.NoLabel {
			label = &options.Label
		}
		return setComputed(".", object, name, expression, label)
	})
}

// EditDataRenameComputed renames a computed value, and the views that name it follow.
func EditDataRenameComputed(object, old, name string) error {
	return editDataCommand(func() (viewgen.Change, error) {
		return renameComputed(".", object, old, name)
	})
}

// EditDataRemoveComputedOptions says whether to remove a value a view still names.
type EditDataRemoveComputedOptions struct {
	Force bool `name:"force" description:"Remove it although a view shows it. A data-source's order still refuses it"`
}

// EditDataRemoveComputed takes a computed value out, refusing one a view names.
func EditDataRemoveComputed(options *EditDataRemoveComputedOptions, object, name string) error {
	return editDataCommand(func() (viewgen.Change, error) {
		return removeComputed(".", object, name, options.Force)
	})
}

// EditDataSamples replaces an object's samples with a JSON list of records, or with
// --suggest adds that many records made to fit it.
func EditDataSamples(options *EditDataSamplesOptions, object, records string) error {
	return editDataCommand(func() (viewgen.Change, error) {
		seed, err := options.seed()
		if err != nil {
			return viewgen.Change{}, err
		}
		if options.Suggest != 0 {
			if records != "" {
				return viewgen.Change{}, errors.New("give --suggest or the records, not both")
			}
			return suggestSamples(".", object, options.Suggest, seed)
		}
		var samples []map[string]any
		if err := readDataJSON(records, &samples); err != nil {
			return viewgen.Change{}, fmt.Errorf("samples are a JSON list of records, such as [{\"title\": \"First\"}]: %w", err)
		}
		for _, sample := range samples {
			plainNumbers(sample)
		}
		return setSamples(".", object, samples, seed)
	})
}

// EditDataRule adds a rule from JSON, or puts it in place of the one with its ID.
func EditDataRule(object, rule string) error {
	return editDataCommand(func() (viewgen.Change, error) {
		var written dataobject.Rule
		if err := readDataJSON(rule, &written); err != nil {
			return viewgen.Change{}, fmt.Errorf(`a rule is JSON, such as {"name": "Say hello", "on": ["create"], "actions": [{"type": "notification.send", "params": {"title": "Added"}}]}: %w`, err)
		}
		return setRule(".", object, written)
	})
}

// EditDataRemoveRule takes a rule out, by its ID.
func EditDataRemoveRule(object, id string) error {
	return editDataCommand(func() (viewgen.Change, error) {
		return removeRule(".", object, id)
	})
}

// EditDataPreview prints what an object's computed values come to over its samples.
func EditDataPreview(options *EditDataPreviewOptions, object string) error {
	return editCodeCommand(func() error {
		preview, err := previewData(".", object, options.Name, options.Expr)
		if err != nil {
			return err
		}
		return printJSON(preview)
	})
}
