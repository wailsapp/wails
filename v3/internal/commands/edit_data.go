package commands

import (
	"bytes"
	"errors"
	"fmt"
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

// EditDataNewOptions gives a new object its fields.
type EditDataNewOptions struct {
	Fields string `name:"fields" description:"Fields with commas, such as title!,body:text,done:bool. A ! makes one required. Types are string, text, bool, int, float64, time, []string, money and timeOfDay"`
}

// EditDataAddFieldOptions says more about a new field.
type EditDataAddFieldOptions struct {
	Required bool `name:"required" description:"A form cannot be submitted without it"`
}

// EditDataRemoveFieldOptions says what to do about values.
type EditDataRemoveFieldOptions struct {
	Force bool `name:"force" description:"Remove it although a view uses it or records hold a value. Its column and values stay"`
}

// EditDataScaffoldOptions says where a scaffold goes.
type EditDataScaffoldOptions struct {
	View    string `name:"view" description:"The view to write, one lowercase word. Defaults to the object's plural"`
	Replace bool   `name:"replace" description:"Write over a view that exists"`
}

// editDataCommand runs a change to a data object. What it prints is read by tools.
// A refusal is one plain line on stderr, and what the change left wrong elsewhere,
// which it cannot undo, is printed as JSON and fails the command too.
func editDataCommand(run func() (viewgen.Change, error)) error {
	return editCodeCommand(func() error {
		change, err := run()
		if err != nil {
			return err
		}
		if err := printJSON(change); err != nil {
			return err
		}
		if len(change.Problems) > 0 {
			return errors.New(strings.Join(change.Problems, "\n"))
		}
		return nil
	})
}

// parseFieldSpecs reads title!,body:text,done:bool.
func parseFieldSpecs(text string) ([]viewgen.FieldSpec, error) {
	var specs []viewgen.FieldSpec
	for _, part := range strings.Split(text, ",") {
		if part = strings.TrimSpace(part); part == "" {
			continue
		}
		spec, err := viewgen.ParseFieldSpec(part)
		if err != nil {
			return nil, err
		}
		specs = append(specs, spec)
	}
	return specs, nil
}

// EditDataNew makes a data file, and the Go generated from it.
func EditDataNew(options *EditDataNewOptions, name string) error {
	return editDataCommand(func() (viewgen.Change, error) {
		fields, err := parseFieldSpecs(options.Fields)
		if err != nil {
			return viewgen.Change{}, err
		}
		return newObject(".", name, fields)
	})
}

// newObject makes an object in a project. The first one is what makes a project import
// the database, so go.mod has to catch up before anything is built.
func newObject(root, name string, fields []viewgen.FieldSpec) (viewgen.Change, error) {
	change, err := viewgen.NewObject(filepath.Join(root, viewsDirectory), name, fields)
	if err != nil {
		return change, err
	}
	if err := bringInDatabase(root); err != nil {
		change.Problems = append(change.Problems, err.Error())
	}
	return change, nil
}

// bringInDatabase tidies go.mod if a project with a data file has not got what pkg/data
// imports yet, which a data file written by hand can reach as well as a command.
func bringInDatabase(root string) error {
	objects, err := filepath.Glob(filepath.Join(root, viewsDirectory, dataobject.Folder, "*"+dataobject.Extension))
	if err != nil || len(objects) == 0 {
		return err
	}
	module, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil || bytes.Contains(module, []byte(databaseModule)) {
		return err
	}
	if err := tidyProject(root); err != nil {
		return fmt.Errorf("go mod tidy failed, and go.mod needs what pkg/data imports before this builds: %w", err)
	}
	return nil
}

// databaseModule is what a project with data needs in go.mod.
const databaseModule = "modernc.org/sqlite"

// tidyProject brings go.mod up to date with what a project imports.
var tidyProject = func(root string) error {
	command := exec.Command("go", "mod", "tidy")
	command.Dir = root
	if output, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, bytes.TrimSpace(output))
	}
	return nil
}

// EditDataList prints the project's objects as JSON.
func EditDataList() error {
	return editCodeCommand(func() error {
		objects, err := listObjects(viewsDirectory)
		if err != nil {
			return err
		}
		return printJSON(objects)
	})
}

type listedObject struct {
	Object string             `json:"object"`
	Struct string             `json:"struct"`
	Table  string             `json:"table"`
	File   string             `json:"file"`
	Go     string             `json:"go"`
	Fields []dataobject.Field `json:"fields"`
}

func listObjects(views string) ([]listedObject, error) {
	objects, err := viewgen.Objects(views)
	if err != nil {
		return nil, err
	}
	listed := make([]listedObject, len(objects))
	for i, object := range objects {
		listed[i] = listedObject{object.File, object.Name, object.Table,
			filepath.ToSlash(filepath.Join(viewsDirectory, dataobject.Folder, object.File+dataobject.Extension)),
			filepath.ToSlash(filepath.Join(viewsDirectory, viewgen.ObjectFile(object))), object.Fields}
	}
	return listed, nil
}

// EditDataShow prints an object's data file.
func EditDataShow(name string) error {
	return editCodeCommand(func() error {
		object, err := viewgen.LoadObject(viewsDirectory, name)
		if err != nil {
			return err
		}
		content, err := dataobject.Marshal(object)
		if err != nil {
			return err
		}
		_, err = os.Stdout.Write(content)
		return err
	})
}

// EditDataAddField adds a field. It compiles nothing.
func EditDataAddField(options *EditDataAddFieldOptions, object, field string) error {
	return editDataCommand(func() (viewgen.Change, error) {
		spec, err := viewgen.ParseFieldSpec(field)
		if err != nil {
			return viewgen.Change{}, err
		}
		spec.Required = spec.Required || options.Required
		return viewgen.AddField(viewsDirectory, object, spec)
	})
}

// EditDataRenameField changes a field's name and keeps its ID.
func EditDataRenameField(object, old, name string) error {
	return editDataCommand(func() (viewgen.Change, error) {
		return viewgen.RenameField(viewsDirectory, object, old, dataobject.GoName(name))
	})
}

// EditDataRemoveField retires a field, refusing one that holds data.
func EditDataRemoveField(options *EditDataRemoveFieldOptions, object, name string) error {
	return editDataCommand(func() (viewgen.Change, error) {
		return removeField(".", object, name, options.Force)
	})
}

// removeField needs the database, and only the toolkit's side links SQLite: the wails3
// CLI does not. So the question goes to viewtool in the project, as a view's does, and
// only when there is a database to ask.
func removeField(root, object, name string, force bool) (viewgen.Change, error) {
	views := filepath.Join(root, viewsDirectory)
	if err := removeFieldLogic(root, object, name); err != nil {
		return viewgen.Change{}, err
	}
	return viewgen.RemoveField(views, object, name, force, func(table, id string) (int, error) {
		path, err := viewgen.DatabasePath(views)
		if err != nil {
			return 0, err
		}
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}
		modules, err := toolModuleFlags(root)
		if err != nil {
			return 0, err
		}
		backend, environment := toolBackend(root)
		command := exec.Command("go", slices.Concat([]string{"run"}, modules, backend, []string{viewToolMain, "-held", table + "." + id, "-db", path})...)
		command.Dir = root
		command.Env = slices.Concat(os.Environ(), toolTarget(runtime.GOOS), environment)
		var output, failure bytes.Buffer
		command.Stdout, command.Stderr = &output, &failure
		if err := command.Run(); err != nil {
			return 0, fmt.Errorf("%w: %s", err, strings.TrimSpace(failure.String()))
		}
		return strconv.Atoi(strings.TrimSpace(output.String()))
	})
}

// EditDataScaffold writes a view for an object.
func EditDataScaffold(options *EditDataScaffoldOptions, object string) error {
	return editDataCommand(func() (viewgen.Change, error) {
		return viewgen.Scaffold(viewsDirectory, object, options.View, options.Replace)
	})
}

// EditDataHook adds a hook's stub in handwritten Go.
func EditDataHook(object, hook string) error {
	return editDataCommand(func() (viewgen.Change, error) {
		return viewgen.AddHook(viewsDirectory, object, hook)
	})
}
