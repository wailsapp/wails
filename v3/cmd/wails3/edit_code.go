package main

import (
	"fmt"

	"github.com/leaanthony/clir"
	"github.com/wailsapp/wails/v3/internal/commands"
)

// addEditCodeCommands registers the changes wails3 edit makes to handwritten Go.
func addEditCodeCommands(edit *clir.Command) {
	add := edit.NewSubCommand("add", "Add state or an action to a view's Go model, then sync")
	property := add.NewSubCommand("property", "Add a property: wails3 edit add property <model>.<Name> <string|bool|float64|[]string|Struct|[]Struct>")
	property.Action(func() error {
		args := property.OtherArgs()
		if len(args) != 2 {
			return fmt.Errorf("usage: wails3 edit add property <model>.<Name> <string|bool|float64|[]string|Struct|[]Struct>")
		}
		return commands.EditAddProperty(args[0], args[1])
	})
	action := add.NewSubCommand("action", "Add an action: wails3 edit add action [--trigger <text>] [--takes <Struct>] <model>.<Name>")
	var actionOptions commands.EditAddActionOptions
	action.AddFlags(&actionOptions)
	action.Action(func() error {
		args := action.OtherArgs()
		if len(args) != 1 {
			return fmt.Errorf("usage: wails3 edit add action [--trigger <text>] [--takes <Struct>] <model>.<Name>")
		}
		return commands.EditAddAction(&actionOptions, args[0])
	})

	remove := edit.NewSubCommand("remove", "Remove an unused property or stub action from a view's Go model, then sync")
	removeProperty := remove.NewSubCommand("property", "Remove a property: wails3 edit remove property [--type <type>] <model>.<Name>")
	var removeOptions commands.EditRemovePropertyOptions
	removeProperty.AddFlags(&removeOptions)
	removeProperty.Action(func() error {
		args := removeProperty.OtherArgs()
		if len(args) != 1 {
			return fmt.Errorf("usage: wails3 edit remove property [--type <type>] <model>.<Name>")
		}
		return commands.EditRemoveProperty(&removeOptions, args[0])
	})
	removeAction := remove.NewSubCommand("action", "Remove an action: wails3 edit remove action <model>.<Name>")
	removeAction.Action(func() error {
		args := removeAction.OtherArgs()
		if len(args) != 1 {
			return fmt.Errorf("usage: wails3 edit remove action <model>.<Name>")
		}
		return commands.EditRemoveAction(args[0])
	})

	code := edit.NewSubCommand("code", "Read or replace one action's Go source or a whole Go file, as JSON")
	get := code.NewSubCommand("get", "Print an action's source: wails3 edit code get <model>.<Name>")
	get.Action(func() error {
		args := get.OtherArgs()
		if len(args) != 1 {
			return fmt.Errorf("usage: wails3 edit code get <model>.<Name>")
		}
		return commands.EditCodeGet(args[0])
	})
	set := code.NewSubCommand("set", "Replace an action's source from stdin: wails3 edit code set --hash <hash> <model>.<Name>")
	var setOptions commands.EditCodeSetOptions
	set.AddFlags(&setOptions)
	set.Action(func() error {
		args := set.OtherArgs()
		if len(args) != 1 {
			return fmt.Errorf("usage: wails3 edit code set --hash <hash> <model>.<Name>")
		}
		return commands.EditCodeSet(&setOptions, args[0])
	})
	getFile := code.NewSubCommand("get-file", "Print a whole Go file: wails3 edit code get-file <file.go|model|model.Name>")
	getFile.Action(func() error {
		args := getFile.OtherArgs()
		if len(args) != 1 {
			return fmt.Errorf("usage: wails3 edit code get-file <file.go|model|model.Name>")
		}
		return commands.EditCodeGetFile(args[0])
	})
	setFile := code.NewSubCommand("set-file", "Replace a whole Go file from stdin: wails3 edit code set-file --hash <hash> <file.go|model|model.Name>")
	var setFileOptions commands.EditCodeSetFileOptions
	setFile.AddFlags(&setFileOptions)
	setFile.Action(func() error {
		args := setFile.OtherArgs()
		if len(args) != 1 {
			return fmt.Errorf("usage: wails3 edit code set-file --hash <hash> <file.go|model|model.Name>")
		}
		return commands.EditCodeSetFile(&setFileOptions, args[0])
	})
	where := code.NewSubCommand("where", "Print where a property or action is declared: wails3 edit code where <model>.<Name>")
	where.Action(func() error {
		args := where.OtherArgs()
		if len(args) != 1 {
			return fmt.Errorf("usage: wails3 edit code where <model>.<Name>")
		}
		return commands.EditCodeWhere(args[0])
	})
	uses := code.NewSubCommand("uses", "Print whether each member of a view's model could be removed, and why not: wails3 edit code uses <name.view.json>")
	uses.Action(func() error {
		args := uses.OtherArgs()
		if len(args) != 1 {
			return fmt.Errorf("usage: wails3 edit code uses <name.view.json>")
		}
		return commands.EditCodeUses(args[0])
	})
}
