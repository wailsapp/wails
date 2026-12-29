package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/wailsapp/wails/v3/internal/viewgen"
)

// EditAddActionOptions says what the new action's comment should mention.
type EditAddActionOptions struct {
	Trigger string `name:"trigger" description:"Finishes the sentence of the method's comment, such as: writes the note to disk"`
	Takes   string `name:"takes" description:"A struct beside the views the action is given, such as Note: func(row Note) error, which a list's row calls with that row"`
}

// EditRemovePropertyOptions says what the property must still be.
type EditRemovePropertyOptions struct {
	Type string `name:"type" description:"The type it was added with; the removal is refused if it has changed since"`
}

// EditCodeSetOptions says which version of the file the new source replaces.
type EditCodeSetOptions struct {
	Hash string `name:"hash" description:"The hash wails3 edit code get returned; the write is refused if the file has changed since"`
}

// EditCodeSetFileOptions says which version of the file the new text replaces.
type EditCodeSetFileOptions struct {
	Hash string `name:"hash" description:"The hash wails3 edit code get-file returned; the write is refused if the file has changed since"`
}

// editCodeCommand runs a change to handwritten Go. Its output is read by tools, so
// a refusal is one plain line on stderr and nothing else.
func editCodeCommand(run func() error) error {
	DisableFooter = true
	if err := requireFluidUI(); err != nil {
		return err
	}
	if err := requireProject(); err != nil {
		return err
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return &applicationExitError{err: errors.New("wails3 edit refused the change"), code: 1}
	}
	return nil
}

func printJSON(value any) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

// EditAddProperty adds a fluidui.Property field to a view's model and syncs.
func EditAddProperty(ref, kind string) error {
	return editCodeCommand(func() error {
		location, err := viewgen.AddProperty(viewsDirectory, ref, kind)
		if err != nil {
			return err
		}
		fmt.Printf("Added property %s at %s:%d\n", location.Name, location.File, location.Line)
		return nil
	})
}

// EditAddAction adds a func() error method to a view's model and syncs.
func EditAddAction(options *EditAddActionOptions, ref string) error {
	return editCodeCommand(func() error {
		location, err := viewgen.AddActionTaking(viewsDirectory, ref, options.Trigger, options.Takes)
		if err != nil {
			return err
		}
		fmt.Printf("Added action %s at %s:%d\n", location.Name, location.File, location.Line)
		return nil
	})
}

// EditRemoveProperty takes an unused fluidui.Property field off a view's model and syncs.
func EditRemoveProperty(options *EditRemovePropertyOptions, ref string) error {
	return editCodeCommand(func() error {
		if err := viewgen.RemoveProperty(viewsDirectory, ref, options.Type); err != nil {
			return err
		}
		fmt.Printf("Removed property %s\n", ref)
		return nil
	})
}

// EditRemoveAction takes an unused stub action off a view's model and syncs.
func EditRemoveAction(ref string) error {
	return editCodeCommand(func() error {
		if err := viewgen.RemoveAction(viewsDirectory, ref); err != nil {
			return err
		}
		fmt.Printf("Removed action %s\n", ref)
		return nil
	})
}

// EditCodeGet prints an action's source, its place and the file's hash as JSON.
func EditCodeGet(ref string) error {
	return editCodeCommand(func() error {
		method, err := viewgen.ReadMethod(viewsDirectory, ref)
		if err != nil {
			return err
		}
		return printJSON(method)
	})
}

// EditCodeSet replaces an action's source with what arrives on stdin, then prints
// the result as EditCodeGet does.
func EditCodeSet(options *EditCodeSetOptions, ref string) error {
	return editCodeCommand(func() error {
		if options.Hash == "" {
			return errors.New("--hash is required: use the hash wails3 edit code get printed")
		}
		source, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		method, err := viewgen.WriteMethod(viewsDirectory, ref, string(source), options.Hash)
		if err != nil {
			return err
		}
		return printJSON(method)
	})
}

// EditCodeGetFile prints a whole Go file, its hash and any parse problem as JSON. A
// file with a syntax error is printed like any other.
func EditCodeGetFile(target string) error {
	return editCodeCommand(func() error {
		file, err := viewgen.ReadFile(viewsDirectory, target)
		if err != nil {
			return err
		}
		return printJSON(file)
	})
}

// EditCodeSetFile replaces a whole Go file with what arrives on stdin, then prints
// the result as EditCodeGetFile does. Text that does not parse is written and
// reported in the result's problem.
func EditCodeSetFile(options *EditCodeSetFileOptions, target string) error {
	return editCodeCommand(func() error {
		if options.Hash == "" {
			return errors.New("--hash is required: use the hash wails3 edit code get-file printed")
		}
		source, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		file, err := viewgen.WriteFile(viewsDirectory, target, string(source), options.Hash)
		if err != nil {
			return err
		}
		return printJSON(file)
	})
}

// EditCodeWhere prints where a property or action is declared as JSON.
func EditCodeWhere(ref string) error {
	return editCodeCommand(func() error {
		location, err := viewgen.LocateMember(viewsDirectory, ref)
		if err != nil {
			return err
		}
		return printJSON(location)
	})
}

// EditCodeUses prints what removing each member of a view's model would meet as
// JSON, and changes nothing.
func EditCodeUses(view string) error {
	return editCodeCommand(func() error {
		uses, err := viewgen.Uses(viewsDirectory, view)
		if err != nil {
			return err
		}
		return printJSON(uses)
	})
}
