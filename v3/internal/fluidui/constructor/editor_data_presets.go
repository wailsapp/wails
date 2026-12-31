package constructor

import (
	"errors"
	"fmt"
	"slices"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Under an object's computed values, the Data tab offers the ones its fields suggest
// (viewgen.ComputedPresets): a quantity beside a price suggests their total, a due date
// the days until it and whether it is overdue. Each shows its plain label and then its
// expression, and choosing one adds it with a name worth keeping, as one step; the
// expression is then edited like any typed one. Only a preset the app's own code
// accepts for this object is offered.

// dataPresets are the presets offered for object among the project's objects: those
// the app's own code accepts for it, beside its computed values and the records of
// the objects it refers to and that refer to it.
func dataPresets(object *dataobject.Object, objects []*dataobject.Object) []viewgen.ComputedPreset {
	presets := viewgen.ComputedPresetsIn(object, objects)
	if len(presets) == 0 {
		return nil
	}
	// Most often every preset compiles, which one compile of them all says.
	if presetsProblem(object, objects, presets) == nil {
		return presets
	}
	var offered []viewgen.ComputedPreset
	for _, preset := range presets {
		if presetsProblem(object, objects, []viewgen.ComputedPreset{preset}) == nil {
			offered = append(offered, preset)
		}
	}
	return offered
}

// presetsProblem is what the data logic finds wrong with object given presets as
// computed values beside its own, among the project's objects, or nil. A preset that
// reads only the record is judged as a typed value is, where the object itself does
// not compile among the others.
func presetsProblem(object *dataobject.Object, objects []*dataobject.Object, presets []viewgen.ComputedPreset) error {
	set := func(with []viewgen.ComputedPreset) []*dataobject.Object {
		trial := *object
		trial.Rules = nil
		trial.Computed = slices.Clone(object.Computed)
		for i, preset := range with {
			trial.Computed = append(trial.Computed, dataobject.Computed{ID: fmt.Sprintf("preset_%d", i+1), Name: fmt.Sprintf("Preset%d", i+1), Expr: preset.Expression})
		}
		all := []*dataobject.Object{&trial}
		for _, other := range objects {
			if other != nil && other.File != object.File {
				all = append(all, other)
			}
		}
		return all
	}
	if base, _ := datalogic.CompileSet(set(nil)); base == nil || base.Problem(object.File) != nil {
		for _, preset := range presets {
			if problem := computedProblem(object, "", preset.Expression); problem != "" {
				return errors.New(problem)
			}
		}
		return nil
	}
	compiled, err := datalogic.CompileSet(set(presets))
	if compiled == nil {
		return err
	}
	return compiled.Problem(object.File)
}

func (p *dataPage) computedPresets(object *dataobject.Object) {
	e := p.e
	presets := dataPresets(object, p.objects)
	if len(presets) == 0 {
		return
	}
	file := object.File
	var options []fluidui.SelectOption
	for _, preset := range presets {
		options = append(options, fluidui.SelectOption{Value: preset.Name, Label: preset.Label, Detail: preset.Expression, Group: preset.Group})
	}
	menu := p.choose("data:object:"+file+":computed-preset", "Add a suggested computed value", "", options, func(name string) {
		for _, preset := range presets {
			if preset.Name == name {
				e.dataAddPreset(file, preset)
				return
			}
		}
	})
	menu.Placeholder = "Choose one"
}

// dataAddPreset adds a preset's computed value to an object, labelled as the menu
// named it.
func (e *Editor) dataAddPreset(file string, preset viewgen.ComputedPreset) {
	label := "Add " + preset.Name
	done, err := e.recordData(label, false, func(dir string) (viewgen.Change, error) {
		return viewgen.UpdateObject(dir, file, func(object *dataobject.Object) error {
			if problem := computedProblem(object, "", preset.Expression); problem != "" {
				return errors.New(problem)
			}
			if viewgen.FindComputed(object, preset.Name) >= 0 {
				return fmt.Errorf("%s already has a computed value %s", object.Name, preset.Name)
			}
			return viewgen.ApplyComputed(object, preset.Name, preset.Expression, &preset.Label)
		})
	})
	if err != nil {
		e.Status = err.Error()
		e.inspectorDirty = true
		return
	}
	e.dataFinish(file, label+": "+preset.Label+", worked out as "+preset.Expression, "", done, nil)
}
