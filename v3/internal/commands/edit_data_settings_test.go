package commands

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/datasamples"
	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/flags"
	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// inProcessDataLogic stands in for viewtool's -data-logic, with the same code: a
// test binary may link what the CLI does not. The object is compiled beside the
// project's other data files, and a change is refused for what it breaks in them,
// as viewtool's compileWithProject and brokenElsewhere do. It counts its runs.
func inProcessDataLogic(t *testing.T) *int {
	t.Helper()
	runs := 0
	before := dataLogicTool
	dataLogicTool = func(root, name string, content []byte) ([]byte, error) {
		runs++
		dir := filepath.Join(root, viewsDirectory, dataobject.Folder)
		read := func(name string) (*dataobject.Object, error) {
			content, err := os.ReadFile(filepath.Join(dir, name+dataobject.Extension))
			if err != nil {
				return nil, err
			}
			object, err := dataobject.Parse(name, content)
			if err == nil {
				err = object.Validate()
			}
			return object, err
		}
		var object *dataobject.Object
		var err error
		if content == nil {
			object, err = read(name)
		} else if object, err = dataobject.Parse(name, content); err == nil {
			err = object.Validate()
		}
		if err != nil {
			return nil, err
		}
		objects, others := []*dataobject.Object{object}, []*dataobject.Object{}
		paths, _ := filepath.Glob(filepath.Join(dir, "*"+dataobject.Extension))
		for _, path := range paths {
			if other := strings.TrimSuffix(filepath.Base(path), dataobject.Extension); other != name {
				if parsed, err := read(other); err == nil {
					objects, others = append(objects, parsed), append(others, parsed)
				}
			}
		}
		set, _ := datalogic.CompileSet(objects)
		if err := set.Problem(name); err != nil {
			return nil, err
		}
		written := others
		if was, err := read(name); err == nil {
			written = append([]*dataobject.Object{was}, others...)
		}
		if was, _ := datalogic.CompileSet(written); was != nil {
			var broken []string
			for _, other := range others {
				if err := set.Problem(other.File); err != nil && was.Problem(other.File) == nil {
					broken = append(broken, err.Error())
				}
			}
			if len(broken) > 0 {
				return nil, errors.New(strings.Join(broken, "\n"))
			}
		}
		logic := set.Logic(name)
		return json.Marshal(DataPreview{Object: name, Computed: logic.Names(), Samples: logic.Samples()})
	}
	t.Cleanup(func() { dataLogicTool = before })
	return &runs
}

// inProcessDataSamples stands in for viewtool's -data-samples, with the same code.
func inProcessDataSamples(t *testing.T) {
	t.Helper()
	before := dataSamplesTool
	dataSamplesTool = func(root, name string, count int) ([]byte, error) {
		dir := filepath.Join(root, viewsDirectory, dataobject.Folder)
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		var objects []*dataobject.Object
		var object *dataobject.Object
		for _, entry := range entries {
			file, ok := strings.CutSuffix(entry.Name(), dataobject.Extension)
			if !ok {
				continue
			}
			content, err := os.ReadFile(filepath.Join(dir, entry.Name()))
			if err != nil {
				return nil, err
			}
			parsed, err := dataobject.Parse(file, content)
			if err != nil {
				return nil, err
			}
			objects = append(objects, parsed)
			if file == name {
				object = parsed
			}
		}
		return json.Marshal(map[string]any{"object": name, "samples": datasamples.Generate(objects, object, count, datalogic.SampleOptions(filepath.Base(root)))})
	}
	t.Cleanup(func() { dataSamplesTool = before })
	require.Equal(t, datasamples.Most, mostSuggestedSamples, "the CLI's limit is the generator's")
}

// viewFiles reads every file in a project's views folder, by its path there.
func viewFiles(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	views := filepath.Join(root, viewsDirectory)
	require.NoError(t, filepath.WalkDir(views, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		relative, _ := filepath.Rel(views, path)
		files[filepath.ToSlash(relative)] = string(content)
		return nil
	}))
	return files
}

func strPtr(text string) *string { return &text }

// The tools, the CLI and Constructor's Data tab make each of these changes through the
// same viewgen function, so three projects that make the same changes, one way each,
// hold the same bytes after every step.
func TestDataSettingsWriteWhatTheDataTabWrites(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "1")
	inProcessDataLogic(t)
	server, agent := dataMCPProject(t)
	_, tab := dataMCPProject(t)
	_, cli := dataMCPProject(t)
	ctx := context.Background()
	auth := mcpAuthInput{Token: "test"}
	tabViews := filepath.Join(tab, viewsDirectory)
	working, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chdir(working) })
	inCLI := func(run func() error) {
		t.Helper()
		require.NoError(t, os.Chdir(cli))
		defer func() { require.NoError(t, os.Chdir(working)) }()
		require.NoError(t, run())
	}

	for _, root := range []string{agent, tab, cli} {
		_, err := newObject(root, "product", []viewgen.FieldSpec{{Name: "Name", Type: "string", Required: true}, {Name: "Qty", Type: "float64"}, {Name: "Price", Type: "float64"}, {Name: "Code", Type: "string"}, {Name: "Supplier", Type: "int"}})
		require.NoError(t, err)
		_, err = newObject(root, "supplier", []viewgen.FieldSpec{{Name: "Name", Type: "string", Required: true}, {Name: "Town", Type: "string"}})
		require.NoError(t, err)
	}
	// The Data tab's reference control asks the project's objects what a reference
	// gives the field, as the tool and the CLI do (editor_data_references.go).
	tabReference := func(settings viewgen.FieldSettings) func(*dataobject.Object) error {
		return func(o *dataobject.Object) error {
			objects, err := viewgen.Objects(tabViews)
			if err != nil {
				return err
			}
			if settings, err = settings.WithReferenceTarget(objects); err != nil {
				return err
			}
			return viewgen.ApplyFieldSettings(o, "supplier", settings)
		}
	}
	steps := []struct {
		name  string
		agent func() error
		tab   func(*dataobject.Object) error
		cli   func() error
	}{
		{"label", func() error {
			_, _, err := server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "product", Field: "qty", Label: strPtr("Quantity")})
			return err
		}, func(o *dataobject.Object) error {
			return viewgen.ApplyFieldSettings(o, "qty", viewgen.FieldSettings{Label: strPtr("Quantity")})
		}, func() error {
			return EditDataSetField(&EditDataSetFieldOptions{Label: "Quantity"}, "product", "qty")
		}},
		{"reference", func() error {
			_, _, err := server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "product", Field: "supplier", References: strPtr("supplier"), Display: strPtr("Town")})
			return err
		}, tabReference(viewgen.FieldSettings{References: strPtr("supplier"), Display: strPtr("Town")}), func() error {
			return EditDataSetField(&EditDataSetFieldOptions{References: "supplier", Display: "Town"}, "product", "supplier")
		}},
		{"reference taken away", func() error {
			_, _, err := server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "product", Field: "supplier", References: strPtr("")})
			return err
		}, tabReference(viewgen.FieldSettings{References: strPtr("")}), func() error {
			return EditDataSetField(&EditDataSetFieldOptions{Clear: "references"}, "product", "supplier")
		}},
		{"type and required", func() error {
			_, _, err := server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "product", Field: "Code", Type: strPtr("int"), Required: boolPtr(true)})
			return err
		}, func(o *dataobject.Object) error {
			required := true
			return viewgen.ApplyFieldSettings(o, "Code", viewgen.FieldSettings{Type: strPtr("int"), Required: &required})
		}, func() error {
			return EditDataSetField(&EditDataSetFieldOptions{Type: "int", Required: true}, "product", "Code")
		}},
		{"key", func() error {
			_, _, err := server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "product", Field: "code", Key: true})
			return err
		}, func(o *dataobject.Object) error {
			return viewgen.ApplyFieldSettings(o, "code", viewgen.FieldSettings{Key: true})
		}, func() error {
			return EditDataSetField(&EditDataSetFieldOptions{Key: true}, "product", "code")
		}},
		{"computed", func() error {
			_, _, err := server.dataSetComputed(ctx, nil, mcpDataComputedInput{mcpAuthInput: auth, Object: "product", Name: "Value", Expr: " round(qty * price, 2) ", Label: strPtr("Stock value")})
			return err
		}, func(o *dataobject.Object) error {
			return viewgen.ApplyComputed(o, "Value", " round(qty * price, 2) ", strPtr("Stock value"))
		}, func() error {
			return EditDataComputed(&EditDataComputedOptions{Label: "Stock value"}, "product", "Value", " round(qty * price, 2) ")
		}},
		{"computed changed", func() error {
			_, _, err := server.dataSetComputed(ctx, nil, mcpDataComputedInput{mcpAuthInput: auth, Object: "product", Name: "value", Expr: "qty * price"})
			return err
		}, func(o *dataobject.Object) error {
			return viewgen.ApplyComputed(o, "value", "qty * price", nil)
		}, func() error {
			return EditDataComputed(&EditDataComputedOptions{}, "product", "value", "qty * price")
		}},
		{"computed label taken away", func() error {
			_, _, err := server.dataSetComputed(ctx, nil, mcpDataComputedInput{mcpAuthInput: auth, Object: "product", Name: "value", Expr: "qty * price", Label: strPtr("")})
			return err
		}, func(o *dataobject.Object) error {
			return viewgen.ApplyComputed(o, "value", "qty * price", strPtr(""))
		}, func() error {
			return EditDataComputed(&EditDataComputedOptions{NoLabel: true}, "product", "value", "qty * price")
		}},
		{"locale", func() error {
			_, _, err := server.dataSetObject(ctx, nil, mcpDataSetObjectInput{mcpAuthInput: auth, Object: "product", Locale: strPtr("de_de")})
			return err
		}, func(o *dataobject.Object) error {
			return viewgen.ApplyObjectLocale(o, "de-DE")
		}, func() error {
			return EditDataSetObject(&EditDataSetObjectOptions{Locale: "de-de"}, "product")
		}},
		{"samples", func() error {
			_, _, err := server.dataSetSamples(ctx, nil, mcpDataSamplesInput{mcpAuthInput: auth, Object: "product", Samples: []map[string]any{{"Name": "Cable", "qty": float64(12), "price": "4.5", "code": float64(7)}}, Seed: boolPtr(true)})
			return err
		}, func(o *dataobject.Object) error {
			sample := map[string]any{}
			for name, text := range map[string]string{"name": "Cable", "qty": "12", "price": "4.5", "code": "7"} {
				field, _ := o.Field(name)
				value, problem := viewgen.ParseSample(*field, text)
				if problem != "" {
					return errors.New(problem)
				}
				viewgen.SetSampleField(o, sample, *field, value)
			}
			o.Samples, o.Seed = []map[string]any{sample}, true
			return nil
		}, func() error {
			return EditDataSamples(&EditDataSamplesOptions{Seed: true}, "product", `[{"Name": "Cable", "qty": 12, "price": "4.5", "code": 7}]`)
		}},
		{"rule", func() error {
			_, _, err := server.dataSetRule(ctx, nil, mcpDataRuleInput{mcpAuthInput: auth, Object: "product", Rule: mcpDataRule{Name: "Confirm a new product", On: []string{"create"},
				Actions: []any{map[string]any{"type": "notification.send", "params": map[string]any{"title": "Product added", "body": "Added ${event.name}."}}}}})
			return err
		}, func(o *dataobject.Object) error {
			return viewgen.ApplyRule(o, dataobject.Rule{Name: "Confirm a new product", On: []string{"create"},
				Actions: []json.RawMessage{json.RawMessage(`{"type": "notification.send", "params": {"title": "Product added", "body": "Added ${event.name}."}}`)}})
		}, func() error {
			return EditDataRule("product", `{"name": "Confirm a new product", "on": ["create"], "actions": [{"type": "notification.send", "params": {"title": "Product added", "body": "Added ${event.name}."}}]}`)
		}},
		{"rule removed", func() error {
			_, _, err := server.dataRemoveRule(ctx, nil, mcpDataNamedInput{mcpAuthInput: auth, Object: "product", Name: "confirm-a-new-product"})
			return err
		}, func(o *dataobject.Object) error {
			return viewgen.ApplyRemoveRule(o, "confirm-a-new-product")
		}, func() error {
			return EditDataRemoveRule("product", "confirm-a-new-product")
		}},
		{"computed renamed", func() error {
			_, _, err := server.dataRenameComputed(ctx, nil, mcpDataRenameComputedInput{mcpAuthInput: auth, Object: "product", Computed: "Value", Name: "worth"})
			return err
		}, func(o *dataobject.Object) error {
			o.Computed[viewgen.FindComputed(o, "Value")].Name = "Worth"
			return nil
		}, func() error {
			return EditDataRenameComputed("product", "Value", "worth")
		}},
		{"computed removed", func() error {
			_, _, err := server.dataRemoveComputed(ctx, nil, mcpDataRemoveComputedInput{mcpAuthInput: auth, Object: "product", Name: "Worth"})
			return err
		}, func(o *dataobject.Object) error {
			return viewgen.ApplyRemoveComputed(o, "Worth")
		}, func() error {
			return EditDataRemoveComputed(&EditDataRemoveComputedOptions{}, "product", "Worth")
		}},
		{"label taken away", func() error {
			_, _, err := server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "product", Field: "qty", Label: strPtr("")})
			return err
		}, func(o *dataobject.Object) error {
			return viewgen.ApplyFieldSettings(o, "qty", viewgen.FieldSettings{Label: strPtr("")})
		}, func() error {
			return EditDataSetField(&EditDataSetFieldOptions{NoLabel: true}, "product", "qty")
		}},
		{"locale taken away", func() error {
			_, _, err := server.dataSetObject(ctx, nil, mcpDataSetObjectInput{mcpAuthInput: auth, Object: "product", Locale: strPtr("")})
			return err
		}, func(o *dataobject.Object) error {
			return viewgen.ApplyObjectLocale(o, "")
		}, func() error {
			return EditDataSetObject(&EditDataSetObjectOptions{NoLocale: true}, "product")
		}},
	}
	for _, step := range steps {
		require.NoError(t, step.agent(), step.name)
		_, err := viewgen.UpdateObject(tabViews, "product", step.tab)
		require.NoError(t, err, step.name)
		inCLI(step.cli)
		written := viewFiles(t, agent)
		require.Equal(t, viewFiles(t, tab), written, "after %s, the tool and the Data tab wrote different files", step.name)
		require.Equal(t, viewFiles(t, cli), written, "after %s, the CLI and the Data tab wrote different files", step.name)
		if step.name == "locale" {
			object, err := viewgen.LoadObject(filepath.Join(agent, viewsDirectory), "product")
			require.NoError(t, err)
			require.Equal(t, "de-DE", object.Locale, "a locale is written as BCP 47 writes it")
		}
	}
	object, err := viewgen.LoadObject(filepath.Join(agent, viewsDirectory), "product")
	require.NoError(t, err)
	require.Equal(t, "Code", object.Key().Name)
	require.Equal(t, []map[string]any{{"code": float64(7), "name": "Cable", "price": 4.5, "qty": float64(12)}}, object.Samples)
	require.True(t, object.Seed)
	require.Empty(t, object.Computed)
	require.Empty(t, object.Rules)
	require.Empty(t, object.Locale)
}

// What the application could not run is refused, and nothing is written.
func TestDataSettingsRefuseWhatTheApplicationCannotRun(t *testing.T) {
	runs := inProcessDataLogic(t)
	server, root := dataMCPProject(t)
	ctx := context.Background()
	auth := mcpAuthInput{Token: "test"}
	_, err := newObject(root, "product", []viewgen.FieldSpec{{Name: "Qty", Type: "float64"}, {Name: "Price", Type: "float64"}})
	require.NoError(t, err)
	before := viewFiles(t, root)

	refused := []struct {
		name, says string
		call       func() error
	}{
		{"an unknown field in an expression", "qty, price", func() error {
			_, _, err := server.dataSetComputed(ctx, nil, mcpDataComputedInput{mcpAuthInput: auth, Object: "product", Name: "Value", Expr: "qty * cost"})
			return err
		}},
		{"an expression that does not parse", "not an expression", func() error {
			_, _, err := server.dataSetComputed(ctx, nil, mcpDataComputedInput{mcpAuthInput: auth, Object: "product", Name: "Value", Expr: "qty *"})
			return err
		}},
		{"no expression", "needs an expression", func() error {
			_, _, err := server.dataSetComputed(ctx, nil, mcpDataComputedInput{mcpAuthInput: auth, Object: "product", Name: "Value", Expr: " "})
			return err
		}},
		{"a computed value named as a field", "would both be", func() error {
			_, _, err := server.dataSetComputed(ctx, nil, mcpDataComputedInput{mcpAuthInput: auth, Object: "product", Name: "Qty", Expr: "price"})
			return err
		}},
		{"an action a write cannot run", "cannot run on a write", func() error {
			_, _, err := server.dataSetRule(ctx, nil, mcpDataRuleInput{mcpAuthInput: auth, Object: "product", Rule: mcpDataRule{On: []string{"create"}, Actions: []any{map[string]any{"type": "window.open"}}}})
			return err
		}},
		{"a rule on no write", "no write to follow", func() error {
			_, _, err := server.dataSetRule(ctx, nil, mcpDataRuleInput{mcpAuthInput: auth, Object: "product", Rule: mcpDataRule{Actions: []any{map[string]any{"type": "notification.send"}}}})
			return err
		}},
		{"an unknown field", "has no field", func() error {
			_, _, err := server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "product", Field: "cost", Label: strPtr("Cost")})
			return err
		}},
		{"an unknown type", "is not a type", func() error {
			_, _, err := server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "product", Field: "qty", Type: strPtr("decimal")})
			return err
		}},
		{"a key of the wrong type", "cannot be the key", func() error {
			_, _, err := server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "product", Field: "qty", Key: true})
			return err
		}},
		{"nothing to change", "say what to change", func() error {
			_, _, err := server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "product", Field: "qty"})
			return err
		}},
		{"a sample of the wrong type", "A number", func() error {
			_, _, err := server.dataSetSamples(ctx, nil, mcpDataSamplesInput{mcpAuthInput: auth, Object: "product", Samples: []map[string]any{{"qty": "twelve"}}})
			return err
		}},
		{"a sample of an unknown field", "not a field", func() error {
			_, _, err := server.dataSetSamples(ctx, nil, mcpDataSamplesInput{mcpAuthInput: auth, Object: "product", Samples: []map[string]any{{"cost": float64(1)}}})
			return err
		}},
		{"an unknown computed value", "no computed value", func() error {
			_, _, err := server.dataRemoveComputed(ctx, nil, mcpDataRemoveComputedInput{mcpAuthInput: auth, Object: "product", Name: "Value"})
			return err
		}},
		{"an unknown rule", "no rule", func() error {
			_, _, err := server.dataRemoveRule(ctx, nil, mcpDataNamedInput{mcpAuthInput: auth, Object: "product", Name: "nothing"})
			return err
		}},
		{"an unknown object", "", func() error {
			_, _, err := server.dataSetComputed(ctx, nil, mcpDataComputedInput{mcpAuthInput: auth, Object: "order", Name: "Value", Expr: "1"})
			return err
		}},
	}
	for _, check := range refused {
		err := check.call()
		require.Error(t, err, check.name)
		require.Contains(t, err.Error(), check.says, check.name)
		require.Equal(t, before, viewFiles(t, root), "%s wrote something", check.name)
	}
	require.Equal(t, 3, *runs, "only the expressions and rules that pass viewgen's own checks reach the application's")

	// A new type is tried against the computed values that read the field.
	_, _, err = server.dataSetComputed(ctx, nil, mcpDataComputedInput{mcpAuthInput: auth, Object: "product", Name: "Value", Expr: "qty * price"})
	require.NoError(t, err)
	*runs = 0
	_, _, err = server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "product", Field: "qty", Type: strPtr("int")})
	require.NoError(t, err)
	require.Equal(t, 1, *runs)
	_, _, err = server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "product", Field: "qty", Label: strPtr("Quantity")})
	require.NoError(t, err)
	require.Equal(t, 1, *runs, "a label cannot break an expression, so nothing is compiled")

	// The CLI refuses its own way: what it cannot read, and flags that disagree.
	t.Setenv(features.FluidUIEnv, "1")
	working, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(root))
	defer func() { require.NoError(t, os.Chdir(working)) }()
	require.Error(t, EditDataSamples(&EditDataSamplesOptions{}, "product", `{"qty": 1}`))
	require.Error(t, EditDataSamples(&EditDataSamplesOptions{Seed: true, NoSeed: true}, "product", `[]`))
	require.Error(t, EditDataSetField(&EditDataSetFieldOptions{Required: true, Optional: true}, "product", "qty"))
	require.Error(t, EditDataSetField(&EditDataSetFieldOptions{Label: "A", NoLabel: true}, "product", "qty"))
	require.Error(t, EditDataRule("product", `not json`))
	require.Error(t, EditDataRule("product", `{"on": ["create"], "condition": [], "actions": [{"type": "notification.send"}]}`), "a misspelt key is not dropped")
	require.Error(t, EditDataRule("product", `{"on": ["create"], "actions": [{"type": "notification.send"}]} {}`))
	require.Error(t, EditDataPreview(&EditDataPreviewOptions{Name: "Total"}, "product"))
	// It prints why, as every edit command does, and returns that it refused.
	written := viewFiles(t, ".")
	require.Error(t, EditDataComputed(&EditDataComputedOptions{}, "product", "Other", "qty * cost"))
	require.Error(t, EditDataSetField(&EditDataSetFieldOptions{Label: "Cost"}, "product", "cost"))
	require.Error(t, EditDataSamples(&EditDataSamplesOptions{}, "product", `[{"cost": 1}]`))
	require.Error(t, EditDataRule("product", `{"on": ["create"], "actions": [{"type": "window.open"}]}`))
	require.Error(t, EditDataRemoveComputed(&EditDataRemoveComputedOptions{}, "product", "Other"))
	require.Error(t, EditDataRemoveRule("product", "nothing"))
	require.Equal(t, written, viewFiles(t, "."), "a refused command wrote something")
	require.NoError(t, EditDataPreview(&EditDataPreviewOptions{}, "product"))
	require.NoError(t, EditDataPreview(&EditDataPreviewOptions{Name: "Double", Expr: "qty * 2"}, "product"))
	require.Equal(t, written, viewFiles(t, "."), "a preview wrote something")
}

// An agent can see what a computed value comes to before it writes one.
func TestDataPreviewWorksOutComputedValuesOverTheSamples(t *testing.T) {
	inProcessDataLogic(t)
	server, root := dataMCPProject(t)
	ctx := context.Background()
	auth := mcpAuthInput{Token: "test"}
	_, err := newObject(root, "product", []viewgen.FieldSpec{{Name: "Name", Type: "string"}, {Name: "Qty", Type: "float64"}, {Name: "Price", Type: "float64"}})
	require.NoError(t, err)
	_, _, err = server.dataSetSamples(ctx, nil, mcpDataSamplesInput{mcpAuthInput: auth, Object: "product", Samples: []map[string]any{{"name": "Cable", "qty": float64(12), "price": 4.5}, {"name": "Hub", "qty": float64(0), "price": float64(32)}}})
	require.NoError(t, err)
	before := viewFiles(t, root)

	_, tried, err := server.dataPreview(ctx, nil, mcpDataPreviewInput{Object: "product", Name: "Value", Expr: "round(qty * price, 2)"})
	require.NoError(t, err)
	require.Equal(t, []string{"value"}, tried["computed"])
	samples := tried["samples"].([]map[string]string)
	require.Equal(t, "54", samples[0]["value"])
	require.Equal(t, "0", samples[1]["value"])
	require.Equal(t, before, viewFiles(t, root), "trying a value writes nothing")

	_, _, err = server.dataPreview(ctx, nil, mcpDataPreviewInput{Object: "product", Name: "Value", Expr: "qty * cost"})
	require.ErrorContains(t, err, "qty, price")
	_, plain, err := server.dataPreview(ctx, nil, mcpDataPreviewInput{Object: "product"})
	require.NoError(t, err)
	require.Empty(t, plain["computed"])
	require.Len(t, plain["samples"], 2)
	_, _, err = server.dataPreview(ctx, nil, mcpDataPreviewInput{Object: "order"})
	require.Error(t, err)
	_, _, err = server.dataPreview(ctx, nil, mcpDataPreviewInput{Object: "product", Expr: "qty"})
	require.ErrorContains(t, err, "its name and its expression")
}

func TestDataSettingToolsNeedTheToken(t *testing.T) {
	runs := inProcessDataLogic(t)
	server, root := dataMCPProject(t)
	ctx := context.Background()
	_, err := newObject(root, "product", []viewgen.FieldSpec{{Name: "Qty", Type: "float64"}})
	require.NoError(t, err)
	before := viewFiles(t, root)
	for name, call := range map[string]func(mcpAuthInput) error{
		"set field": func(a mcpAuthInput) error {
			_, _, err := server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: a, Object: "product", Field: "qty", Label: strPtr("Q")})
			return err
		},
		"set computed": func(a mcpAuthInput) error {
			_, _, err := server.dataSetComputed(ctx, nil, mcpDataComputedInput{mcpAuthInput: a, Object: "product", Name: "Double", Expr: "qty * 2"})
			return err
		},
		"remove computed": func(a mcpAuthInput) error {
			_, _, err := server.dataRemoveComputed(ctx, nil, mcpDataRemoveComputedInput{mcpAuthInput: a, Object: "product", Name: "Double"})
			return err
		},
		"set samples": func(a mcpAuthInput) error {
			_, _, err := server.dataSetSamples(ctx, nil, mcpDataSamplesInput{mcpAuthInput: a, Object: "product", Samples: []map[string]any{{"qty": float64(1)}}})
			return err
		},
		"set rule": func(a mcpAuthInput) error {
			_, _, err := server.dataSetRule(ctx, nil, mcpDataRuleInput{mcpAuthInput: a, Object: "product", Rule: mcpDataRule{On: []string{"create"}, Actions: []any{map[string]any{"type": "notification.send"}}}})
			return err
		},
		"remove rule": func(a mcpAuthInput) error {
			_, _, err := server.dataRemoveRule(ctx, nil, mcpDataNamedInput{mcpAuthInput: a, Object: "product", Name: "rule"})
			return err
		},
	} {
		require.Error(t, call(mcpAuthInput{}), "%s with no token", name)
		require.Error(t, call(mcpAuthInput{Token: "wrong"}), "%s with the wrong token", name)
	}
	require.Equal(t, before, viewFiles(t, root))
	require.Zero(t, *runs, "nothing is checked for a call that is refused")
}

// Each new tool's schema asks for what it needs, and its call through the protocol is
// refused without the session token.
func TestDataSettingToolSchemas(t *testing.T) {
	inProcessDataLogic(t)
	inProcessDataSamples(t)
	_, root := dataMCPProject(t)
	_, err := newObject(root, "product", []viewgen.FieldSpec{{Name: "Qty", Type: "float64"}, {Name: "Price", Type: "float64"}})
	require.NoError(t, err)
	serverSide, clientSide := mcp.NewInMemoryTransports()
	serving, err := (&mcpServer{root: root, token: "secret"}).protocolServer().Connect(t.Context(), serverSide, nil)
	require.NoError(t, err)
	defer serving.Close()
	client, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(t.Context(), clientSide, nil)
	require.NoError(t, err)
	defer client.Close()
	tools, err := client.ListTools(t.Context(), nil)
	require.NoError(t, err)
	byName := map[string]*mcp.Tool{}
	for _, tool := range tools.Tools {
		byName[tool.Name] = tool
	}
	for name, want := range map[string]struct {
		required, optional []string
		readOnly           bool
	}{
		"wails_data_set_field": {[]string{"token", "object", "field"}, []string{"path", "label", "type", "key", "required", "choices", "default", "onUpdate", "unique",
			"min", "max", "exclusiveMin", "exclusiveMax", "maxLength", "currency", "clear"}, false},
		"wails_data_set_computed":    {[]string{"token", "object", "name", "expr"}, []string{"path", "label"}, false},
		"wails_data_rename_computed": {[]string{"token", "object", "computed", "name"}, []string{"path"}, false},
		"wails_data_remove_computed": {[]string{"token", "object", "name"}, []string{"path", "force"}, false},
		"wails_data_set_samples":     {[]string{"token", "object", "samples"}, []string{"path", "seed"}, false},
		"wails_data_suggest_samples": {[]string{"token", "object", "count"}, []string{"path", "seed"}, false},
		"wails_data_set_rule":        {[]string{"token", "object", "rule"}, []string{"path"}, false},
		"wails_data_remove_rule":     {[]string{"token", "object", "name"}, []string{"path"}, false},
		"wails_data_preview":         {[]string{"object"}, []string{"path", "name", "expr"}, true},
		"wails_data_simulate":        {[]string{"object"}, []string{"path", "write", "values", "now"}, true},
	} {
		tool := byName[name]
		require.NotNil(t, tool, "wails3 mcp has no %s", name)
		require.Equal(t, want.readOnly, tool.Annotations.ReadOnlyHint, name)
		schema, err := json.Marshal(tool.InputSchema)
		require.NoError(t, err)
		var shape struct {
			Required   []string                   `json:"required"`
			Properties map[string]json.RawMessage `json:"properties"`
		}
		require.NoError(t, json.Unmarshal(schema, &shape))
		require.ElementsMatch(t, want.required, shape.Required, name)
		for _, key := range want.optional {
			require.Contains(t, shape.Properties, key, name)
		}
	}

	call := func(name string, args map[string]any) *mcp.CallToolResult {
		result, err := client.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
		require.NoError(t, err)
		return result
	}
	computed := map[string]any{"object": "product", "name": "Value", "expr": "qty * price", "label": "Stock value"}
	computed["token"] = "wrong"
	require.True(t, call("wails_data_set_computed", computed).IsError, "a wrong token is refused")
	computed["token"] = "secret"
	result := call("wails_data_set_computed", computed)
	require.False(t, result.IsError, "%v", result.Content)
	require.Equal(t, false, result.StructuredContent.(map[string]any)["rebuild"], "a computed value needs no build")
	rule := call("wails_data_set_rule", map[string]any{"token": "secret", "object": "product", "rule": map[string]any{"name": "Hello", "on": []any{"create"},
		"actions": []any{map[string]any{"type": "notification.send", "params": map[string]any{"title": "Hello"}}}}})
	require.False(t, rule.IsError, "%v", rule.Content)
	misspelt := call("wails_data_set_rule", map[string]any{"token": "secret", "object": "product", "rule": map[string]any{"on": []any{"create"}, "condition": []any{},
		"actions": []any{map[string]any{"type": "notification.send"}}}})
	require.True(t, misspelt.IsError, "a misspelt key in a rule is refused, not dropped")
	samples := call("wails_data_set_samples", map[string]any{"token": "secret", "object": "product", "samples": []any{map[string]any{"qty": 2, "price": 3}}, "seed": true})
	require.False(t, samples.IsError, "%v", samples.Content)
	suggested := call("wails_data_suggest_samples", map[string]any{"token": "secret", "object": "product", "count": 3})
	require.False(t, suggested.IsError, "%v", suggested.Content)
	product, err := viewgen.LoadObject(filepath.Join(root, viewsDirectory), "product")
	require.NoError(t, err)
	require.Len(t, product.Samples, 4, "three suggested records follow the one there was")
	require.True(t, call("wails_data_suggest_samples", map[string]any{"token": "secret", "object": "product", "count": 0}).IsError, "no records is refused")
	field := call("wails_data_set_field", map[string]any{"token": "secret", "object": "product", "field": "qty", "required": true})
	require.False(t, field.IsError, "%v", field.Content)
	preview := call("wails_data_preview", map[string]any{"object": "product"})
	require.False(t, preview.IsError, "%v", preview.Content)
	require.Contains(t, mcpText(preview), `"value":"6"`)
}

// mcpText is a result's text, which carries its structured content as JSON.
func mcpText(result *mcp.CallToolResult) string {
	var text strings.Builder
	for _, content := range result.Content {
		if part, ok := content.(*mcp.TextContent); ok {
			text.WriteString(part.Text)
		}
	}
	return text.String()
}

// The CLI checks expressions by running viewtool in the project, so it links none of the
// code that runs them, nor the toolkit or the database. It does link the expression
// parser, which has nothing but the standard library under it: a rename rewrites the
// names an expression reads on its parsed form, which text replacement cannot do.
func TestTheCLILinksNoDataLogic(t *testing.T) {
	const parser = "github.com/wailsapp/wails/v3/internal/fluidui/constructor/expr"
	command := exec.Command("go", "list", "-deps", "../../cmd/wails3")
	command.Env = childBuildEnv()
	output, err := command.Output()
	require.NoError(t, err)
	for _, linked := range strings.Fields(string(output)) {
		if linked == parser {
			continue
		}
		for _, forbidden := range []string{
			"github.com/wailsapp/wails/v3/internal/datalogic",
			"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc",
			"github.com/wailsapp/wails/v3/internal/fluidui/constructor",
			"github.com/wailsapp/wails/v3/pkg/fluidui",
			"github.com/wailsapp/wails/v3/pkg/data",
			"modernc.org/sqlite",
		} {
			require.False(t, linked == forbidden || strings.HasPrefix(linked, forbidden+"/"), "wails3 links %s", linked)
		}
	}
}

// In a real project, the check runs viewtool through the project's go.mod, as wails3
// edit check does, and what it refuses is not written.
func TestDataLogicRunsInTheProject(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles the toolkit")
	}
	cleanGit(t)
	root := initNative(t, t.TempDir(), func(options *flags.Init) {
		options.TemplateName, options.SkipGoModTidy, options.NoGit = "fluid-views", false, true
	})
	require.NoError(t, os.Chdir(root))
	require.NoError(t, EditDataNew(&EditDataNewOptions{Fields: "name!,qty:float64,price:float64"}, "product"))
	require.NoError(t, EditDataSamples(&EditDataSamplesOptions{Seed: true}, "product", `[{"name": "Cable", "qty": 12, "price": 4.5}]`))
	before := viewFiles(t, ".")
	_, err := setComputed(".", "product", "Value", "round(qty * cost, 2)", nil)
	require.ErrorContains(t, err, "qty, price")
	require.Equal(t, before, viewFiles(t, "."))
	_, err = setComputed(".", "product", "Value", "round(qty * price, 2)", nil)
	require.NoError(t, err)
	preview, err := previewData(".", "product", "", "")
	require.NoError(t, err)
	require.Equal(t, []string{"value"}, preview.Computed)
	require.Equal(t, "54", preview.Samples[0]["value"])
	require.NoError(t, EditCheck(&EditCheckOptions{}))
}

// A field a computed value reads or a rule sets is not removed, as the application
// could no longer run them. Removing the computed value first lets it go.
func TestAFieldAComputedValueReadsIsNotRemoved(t *testing.T) {
	inProcessDataLogic(t)
	server, root := dataMCPProject(t)
	ctx := context.Background()
	auth := mcpAuthInput{Token: "test"}
	_, err := newObject(root, "product", []viewgen.FieldSpec{{Name: "Qty", Type: "float64"}, {Name: "Price", Type: "float64"}, {Name: "Note", Type: "string"}, {Name: "Stage", Type: "string"}})
	require.NoError(t, err)
	_, _, err = server.dataSetRule(ctx, nil, mcpDataRuleInput{mcpAuthInput: auth, Object: "product", Rule: mcpDataRule{Name: "Start new", On: []string{"create"},
		Actions: []any{map[string]any{"type": "record.set", "params": map[string]any{"field": "stage", "value": "New"}}}}})
	require.NoError(t, err)
	_, _, err = server.dataSetSamples(ctx, nil, mcpDataSamplesInput{mcpAuthInput: auth, Object: "product", Samples: []map[string]any{{"qty": float64(2), "price": float64(3)}}})
	require.NoError(t, err)
	_, _, err = server.dataSetComputed(ctx, nil, mcpDataComputedInput{mcpAuthInput: auth, Object: "product", Name: "Value", Expr: "qty * price"})
	require.NoError(t, err)
	before := viewFiles(t, root)
	for _, force := range []bool{false, true} {
		_, err = removeField(root, "product", "qty", force)
		require.ErrorContains(t, err, "a computed value, a rule or a schedule uses Qty")
		require.ErrorContains(t, err, "unknown name")
		require.Equal(t, before, viewFiles(t, root))
	}
	_, err = removeField(root, "product", "stage", true)
	require.ErrorContains(t, err, "a computed value, a rule or a schedule uses Stage")
	require.ErrorContains(t, err, "not a field")
	require.Equal(t, before, viewFiles(t, root))
	_, err = removeField(root, "product", "note", false)
	require.NoError(t, err, "a field no computed value reads goes")
	_, _, err = server.dataRemoveComputed(ctx, nil, mcpDataRemoveComputedInput{mcpAuthInput: auth, Object: "product", Name: "Value"})
	require.NoError(t, err)
	_, _, err = server.dataRemoveRule(ctx, nil, mcpDataNamedInput{mcpAuthInput: auth, Object: "product", Name: "start-new"})
	require.NoError(t, err)
	require.NoError(t, removeFieldLogic(root, "product", "qty"), "with nothing to read it, nothing stops it")
}

// A field's choices, default, uniqueness and bounds are set by the tool and the CLI to
// the same bytes as the change made directly through viewgen.UpdateObject, and what no
// record could meet is refused with nothing written.
func TestSetFieldSaysWhatAValueMayBe(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "1")
	runs := inProcessDataLogic(t)
	server, agent := dataMCPProject(t)
	_, direct := dataMCPProject(t)
	_, cli := dataMCPProject(t)
	ctx := context.Background()
	auth := mcpAuthInput{Token: "test"}
	for _, root := range []string{agent, direct, cli} {
		_, err := newObject(root, "member", []viewgen.FieldSpec{{Name: "Level", Type: "string"}, {Name: "Visits", Type: "int"}, {Name: "Email", Type: "string"}, {Name: "Seen", Type: "time"}})
		require.NoError(t, err)
	}
	zero, hundred, length := 0.0, 100.0, 80
	_, _, err := server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "member", Field: "level", Choices: &[]string{"Adult", "Junior"}, Default: strPtr("Adult")})
	require.NoError(t, err)
	_, _, err = server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "member", Field: "visits", Min: &zero, ExclusiveMax: &hundred, Default: strPtr("0")})
	require.NoError(t, err)
	_, _, err = server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "member", Field: "email", Unique: boolPtr(true), MaxLength: &length})
	require.NoError(t, err)
	_, _, err = server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "member", Field: "seen", OnUpdate: strPtr("now"), Default: strPtr("now")})
	require.NoError(t, err)
	_, _, err = server.dataSetField(ctx, nil, mcpDataSetFieldInput{mcpAuthInput: auth, Object: "member", Field: "visits", Clear: []string{"exclusiveMax"}})
	require.NoError(t, err)

	_, err = viewgen.UpdateObject(filepath.Join(direct, viewsDirectory), "member", func(o *dataobject.Object) error {
		level, _ := o.Field("level")
		level.Choices, level.Default = []string{"Adult", "Junior"}, "Adult"
		visits, _ := o.Field("visits")
		visits.Min, visits.Default = &zero, "0"
		email, _ := o.Field("email")
		email.Unique, email.MaxLength = true, &length
		seen, _ := o.Field("seen")
		seen.OnUpdate, seen.Default = "now", "now"
		return nil
	})
	require.NoError(t, err)

	working, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(cli))
	defer func() { require.NoError(t, os.Chdir(working)) }()
	require.NoError(t, EditDataSetField(&EditDataSetFieldOptions{Choices: "Adult, Junior", Default: "Adult"}, "member", "level"))
	require.NoError(t, EditDataSetField(&EditDataSetFieldOptions{Min: "0", ExclusiveMax: "100", Default: "0"}, "member", "visits"))
	require.NoError(t, EditDataSetField(&EditDataSetFieldOptions{Unique: true, MaxLength: "80"}, "member", "email"))
	require.NoError(t, EditDataSetField(&EditDataSetFieldOptions{OnUpdate: "now", Default: "now"}, "member", "seen"))
	require.NoError(t, EditDataSetField(&EditDataSetFieldOptions{Clear: "exclusiveMax"}, "member", "visits"))
	require.NoError(t, os.Chdir(working))

	written := viewFiles(t, agent)
	require.Equal(t, viewFiles(t, direct), written, "the tool and a direct change wrote different files")
	require.Equal(t, viewFiles(t, cli), written, "the CLI and a direct change wrote different files")
	require.Zero(t, *runs, "what a value may be compiles no expression")

	for what, in := range map[string]mcpDataSetFieldInput{
		"a default that is not a choice": {Field: "level", Default: strPtr("Senior")},
		"a bound on text":                {Field: "email", Min: &zero},
		"a default of the wrong type":    {Field: "visits", Default: strPtr("often")},
		"an unknown key to clear":        {Field: "visits", Clear: []string{"colour"}},
		"choices that are the same":      {Field: "level", Choices: &[]string{"Adult", "adult"}},
	} {
		in.mcpAuthInput, in.Object = auth, "member"
		_, _, err := server.dataSetField(ctx, nil, in)
		require.Error(t, err, what)
		require.Equal(t, written, viewFiles(t, agent), "%s wrote something", what)
	}
	require.NoError(t, os.Chdir(cli))
	for what, options := range map[string]*EditDataSetFieldOptions{
		"a bound that is not a number": {Min: "low"},
		"a length that is not whole":   {MaxLength: "8.5"},
		"choices that are not a list":  {Choices: `["Adult"`},
		"unique and not":               {Unique: true, NotUnique: true},
	} {
		require.Error(t, EditDataSetField(options, "member", "visits"), what)
	}
	require.Equal(t, written, viewFiles(t, "."))
}

// Taking away a reference that a computed value reads through is refused by the tool
// and the CLI, as the Data tab refuses it, and nothing is written: an order's tier
// reads customer.tier.
func TestTakingAwayAReferenceAComputedValueReadsIsRefused(t *testing.T) {
	t.Setenv(features.FluidUIEnv, "1")
	inProcessDataLogic(t)
	server, root := dataMCPProject(t)
	views := filepath.Join(root, viewsDirectory)
	require.NoError(t, os.CopyFS(filepath.Join(views, "data"), os.DirFS(filepath.Join("..", "..", "pkg", "fluidui", "view", "datasource", "testdata", "orders", "views", "data"))))
	before := viewFiles(t, root)
	_, _, err := server.dataSetField(context.Background(), nil, mcpDataSetFieldInput{mcpAuthInput: mcpAuthInput{Token: "test"}, Object: "order", Field: "customer", References: strPtr("")})
	require.ErrorContains(t, err, "tier")
	require.Equal(t, before, viewFiles(t, root), "the tool wrote an order whose tier reads nothing")

	working, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(root))
	t.Cleanup(func() { _ = os.Chdir(working) })
	require.Error(t, EditDataSetField(&EditDataSetFieldOptions{Clear: "references"}, "order", "customer"))
	require.Equal(t, before, viewFiles(t, root), "the CLI wrote an order whose tier reads nothing")
}
