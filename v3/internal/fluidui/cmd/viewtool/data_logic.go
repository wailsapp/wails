package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/internal/datalogic"
	"github.com/wailsapp/wails/v3/internal/dataobject"
)

// dataLogicResult is what -data-logic prints: the computed values an object has, by
// the names a view uses, and its samples as a view shows them, with those values
// worked out.
type dataLogicResult struct {
	Object   string              `json:"object"`
	Computed []string            `json:"computed"`
	Samples  []map[string]string `json:"samples"`
}

// runDataLogic checks an object's computed values and rules by the code an
// application runs, and works them out over its samples, which is what Constructor's
// canvas shows. The wails3 CLI asks here because it does not link that code. The
// object is its data file in the views folder, or, with fromInput, a data file read
// from in, which is how a change is tried before it is written.
func runDataLogic(folder, name string, fromInput bool, in io.Reader, out io.Writer) error {
	var content []byte
	var err error
	if fromInput {
		content, err = io.ReadAll(in)
	} else {
		content, err = os.ReadFile(filepath.Join(folder, dataobject.Folder, name+dataobject.Extension))
	}
	if err != nil {
		return err
	}
	object, err := dataobject.Parse(name, content)
	if err != nil {
		return err
	}
	if err := object.Validate(); err != nil {
		return err
	}
	logic, err := compileWithProject(folder, object)
	if err != nil {
		return err
	}
	result := dataLogicResult{Object: name, Computed: logic.Names(), Samples: logic.Samples()}
	if result.Computed == nil {
		result.Computed = []string{}
	}
	if result.Samples == nil {
		result.Samples = []map[string]string{}
	}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(result); err != nil {
		return fmt.Errorf("write the result: %w", err)
	}
	return nil
}

// compileWithProject compiles object with the project's other data files, as the app
// and wails3 edit check compile them, so that a reference, a lookup or a total
// reading another object is checked against it rather than refused. Only object's
// own problems are its refusal: another file that does not read or compile is left
// for wails3 edit check to say.
func compileWithProject(folder string, object *dataobject.Object) (*datalogic.Logic, error) {
	objects := []*dataobject.Object{object}
	paths, _ := filepath.Glob(filepath.Join(folder, dataobject.Folder, "*"+dataobject.Extension))
	for _, path := range paths {
		name := strings.TrimSuffix(filepath.Base(path), dataobject.Extension)
		if name == object.File {
			continue
		}
		content, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		other, err := dataobject.Parse(name, content)
		if err != nil || other.Validate() != nil {
			continue
		}
		objects = append(objects, other)
	}
	if err := dataobject.Check(objects); err != nil {
		var own []string
		for _, line := range strings.Split(err.Error(), "\n") {
			if strings.HasPrefix(line, object.File+dataobject.Extension+": ") {
				own = append(own, line)
			}
		}
		if len(own) > 0 {
			return nil, fmt.Errorf("%s", strings.Join(own, "\n"))
		}
	}
	set, _ := datalogic.CompileSet(objects)
	if err := set.Problem(object.File); err != nil {
		return nil, err
	}
	if err := brokenElsewhere(folder, objects, set); err != nil {
		return nil, err
	}
	return set.Logic(object.File), nil
}

// brokenElsewhere is what objects[0], a change tried before it is written, breaks in
// the project's other objects: a computed value or a rule that reads it through a
// reference, which compiles beside the data file as it is and not beside the change.
// What another object had wrong already is left for wails3 edit check to say.
func brokenElsewhere(folder string, objects []*dataobject.Object, set *datalogic.Set) error {
	var failing []*dataobject.Object
	for _, other := range objects[1:] {
		if set.Problem(other.File) != nil {
			failing = append(failing, other)
		}
	}
	if len(failing) == 0 {
		return nil
	}
	written := objects[1:]
	if content, err := os.ReadFile(filepath.Join(folder, dataobject.Folder, objects[0].File+dataobject.Extension)); err == nil {
		if was, err := dataobject.Parse(objects[0].File, content); err == nil && was.Validate() == nil {
			written = append([]*dataobject.Object{was}, written...)
		}
	}
	before, _ := datalogic.CompileSet(written)
	if before == nil {
		return nil
	}
	var broken []string
	for _, other := range failing {
		if before.Problem(other.File) == nil {
			broken = append(broken, set.Problem(other.File).Error())
		}
	}
	if len(broken) == 0 {
		return nil
	}
	return errors.New(strings.Join(broken, "\n"))
}
