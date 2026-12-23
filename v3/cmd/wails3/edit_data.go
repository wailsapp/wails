package main

import (
	"fmt"

	"github.com/leaanthony/clir"
	"github.com/wailsapp/wails/v3/internal/commands"
)

// addEditDataCommands registers the changes wails3 edit makes to data objects.
func addEditDataCommands(edit *clir.Command) {
	data := edit.NewSubCommand("data", "Create and change data objects in views/data, with no Go, then sync. Results are JSON")
	usage := func(text string, count int, args []string) error {
		if len(args) != count {
			return fmt.Errorf("usage: wails3 edit data %s", text)
		}
		return nil
	}

	create := data.NewSubCommand("new", "Make an object: wails3 edit data new [--fields <fields>] <object>")
	var newOptions commands.EditDataNewOptions
	create.AddFlags(&newOptions)
	create.Action(func() error {
		if err := usage("new [--fields title!,body:text] <object>", 1, create.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataNew(&newOptions, create.OtherArgs()[0])
	})

	data.NewSubCommandFunction("list", "List the objects as JSON", func(*commands.EditListOptions) error { return commands.EditDataList() })

	show := data.NewSubCommand("show", "Print an object's data file: wails3 edit data show <object>")
	show.Action(func() error {
		if err := usage("show <object>", 1, show.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataShow(show.OtherArgs()[0])
	})

	addField := data.NewSubCommand("add-field", "Add a field: wails3 edit data add-field [--required] <object> <name[:type]>")
	var addOptions commands.EditDataAddFieldOptions
	addField.AddFlags(&addOptions)
	addField.Action(func() error {
		if err := usage("add-field [--required] <object> <name[:type]>", 2, addField.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataAddField(&addOptions, addField.OtherArgs()[0], addField.OtherArgs()[1])
	})

	rename := data.NewSubCommand("rename-field", "Rename a field and keep its ID and values: wails3 edit data rename-field <object> <field> <name>")
	rename.Action(func() error {
		if err := usage("rename-field <object> <field> <name>", 3, rename.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataRenameField(rename.OtherArgs()[0], rename.OtherArgs()[1], rename.OtherArgs()[2])
	})

	remove := data.NewSubCommand("remove-field", "Remove a field, keeping its column and values: wails3 edit data remove-field [--force] <object> <field>")
	var removeOptions commands.EditDataRemoveFieldOptions
	remove.AddFlags(&removeOptions)
	remove.Action(func() error {
		if err := usage("remove-field [--force] <object> <field>", 2, remove.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataRemoveField(&removeOptions, remove.OtherArgs()[0], remove.OtherArgs()[1])
	})

	scaffold := data.NewSubCommand("scaffold", "Write a view with a list, a form, New, Save and Delete: wails3 edit data scaffold [--view <name>] [--replace] <object>")
	var scaffoldOptions commands.EditDataScaffoldOptions
	scaffold.AddFlags(&scaffoldOptions)
	scaffold.Action(func() error {
		if err := usage("scaffold [--view <name>] [--replace] <object>", 1, scaffold.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataScaffold(&scaffoldOptions, scaffold.OtherArgs()[0])
	})

	hook := data.NewSubCommand("hook", "Add a hook's stub in handwritten Go: wails3 edit data hook <object> <BeforeSave|BeforeDelete>")
	hook.Action(func() error {
		if err := usage("hook <object> <BeforeSave|BeforeDelete>", 2, hook.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataHook(hook.OtherArgs()[0], hook.OtherArgs()[1])
	})
}
