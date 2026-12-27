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

	link := data.NewSubCommand("link", "Link two objects, for many-to-many: wails3 edit data link [--name <object>] <object> <other>")
	var linkOptions commands.EditDataLinkOptions
	link.AddFlags(&linkOptions)
	link.Action(func() error {
		if err := usage("link [--name enrolment] <object> <other>", 2, link.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataLink(&linkOptions, link.OtherArgs()[0], link.OtherArgs()[1])
	})

	data.NewSubCommandFunction("list", "List the objects as JSON: wails3 edit data list [--json]", func(*commands.EditListOptions) error { return commands.EditDataList() })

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

	setField := data.NewSubCommand("set-field", "Change a field's label, type, key or required, and what its values may be: wails3 edit data set-field [--label <text>|--no-label] [--type <type>] [--key] [--required|--optional] [--choices <a,b>] [--default <value>] [--on-update now] [--unique|--not-unique] [--min|--max|--exclusive-min|--exclusive-max <n>] [--max-length <n>] [--currency <code>] [--references <object> [--display <field>]] [--clear <keys>] <object> <field>")
	var setFieldOptions commands.EditDataSetFieldOptions
	setField.AddFlags(&setFieldOptions)
	setField.Action(func() error {
		if err := usage("set-field [--label <text>|--no-label] [--type <type>] [--key] [--required|--optional] [--choices <a,b>] [--default <value>] [--on-update now] [--unique|--not-unique] [--min|--max|--exclusive-min|--exclusive-max <n>] [--max-length <n>] [--currency <code>] [--references <object> [--display <field>]] [--clear <keys>] <object> <field>", 2, setField.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataSetField(&setFieldOptions, setField.OtherArgs()[0], setField.OtherArgs()[1])
	})

	exportCSV := data.NewSubCommand("export-csv", "Print a CSV file of an object's records, from the development database or else the samples, as JSON, or write it to a new file: wails3 edit data export-csv [--samples] [--out <file.csv>] <object>")
	var exportCSVOptions commands.EditDataExportCSVOptions
	exportCSV.AddFlags(&exportCSVOptions)
	exportCSV.Action(func() error {
		if err := usage("export-csv [--samples] [--out <file.csv>] <object>", 1, exportCSV.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataExportCSV(&exportCSVOptions, exportCSV.OtherArgs()[0])
	})

	importCSV := data.NewSubCommand("import-csv", "Import a CSV file's rows, or - to read them, into an object's records, through its defaults, rules and checks: the development database's, or else the samples: wails3 edit data import-csv [--samples] <object> <file.csv>")
	var importCSVOptions commands.EditDataImportCSVOptions
	importCSV.AddFlags(&importCSVOptions)
	importCSV.Action(func() error {
		if err := usage("import-csv [--samples] <object> <file.csv>", 2, importCSV.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataImportCSV(&importCSVOptions, importCSV.OtherArgs()[0], importCSV.OtherArgs()[1])
	})

	setObject := data.NewSubCommand("set-object", "Change what an object sets for itself: the locale its numbers and money are written in: wails3 edit data set-object --locale <tag>|--no-locale <object>")
	var setObjectOptions commands.EditDataSetObjectOptions
	setObject.AddFlags(&setObjectOptions)
	setObject.Action(func() error {
		if err := usage("set-object --locale <tag>|--no-locale <object>", 1, setObject.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataSetObject(&setObjectOptions, setObject.OtherArgs()[0])
	})

	computed := data.NewSubCommand("computed", "Add a computed value, or change one's expression, checked by the code the app runs: wails3 edit data computed [--label <text>|--no-label] <object> <name> <expression>")
	var computedOptions commands.EditDataComputedOptions
	computed.AddFlags(&computedOptions)
	computed.Action(func() error {
		if err := usage("computed [--label <text>|--no-label] <object> <name> <expression>", 3, computed.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataComputed(&computedOptions, computed.OtherArgs()[0], computed.OtherArgs()[1], computed.OtherArgs()[2])
	})

	renameComputed := data.NewSubCommand("rename-computed", "Rename a computed value and keep its ID, and change the views that name it: wails3 edit data rename-computed <object> <name> <new name>")
	renameComputed.Action(func() error {
		if err := usage("rename-computed <object> <name> <new name>", 3, renameComputed.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataRenameComputed(renameComputed.OtherArgs()[0], renameComputed.OtherArgs()[1], renameComputed.OtherArgs()[2])
	})

	removeComputed := data.NewSubCommand("remove-computed", "Take a computed value out, refused while a view names it or a rule reads it: wails3 edit data remove-computed [--force] <object> <name>")
	var removeComputedOptions commands.EditDataRemoveComputedOptions
	removeComputed.AddFlags(&removeComputedOptions)
	removeComputed.Action(func() error {
		if err := usage("remove-computed [--force] <object> <name>", 2, removeComputed.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataRemoveComputed(&removeComputedOptions, removeComputed.OtherArgs()[0], removeComputed.OtherArgs()[1])
	})

	samples := data.NewSubCommand("samples", "Replace the samples with a JSON list of records, or - to read it, or add records made to fit: wails3 edit data samples [--seed|--no-seed] <object> <json> | --suggest <count> <object>")
	var samplesOptions commands.EditDataSamplesOptions
	samples.AddFlags(&samplesOptions)
	samples.Action(func() error {
		if samplesOptions.Suggest != 0 {
			if err := usage("samples --suggest <count> [--seed|--no-seed] <object>", 1, samples.OtherArgs()); err != nil {
				return err
			}
			return commands.EditDataSamples(&samplesOptions, samples.OtherArgs()[0], "")
		}
		if err := usage("samples [--seed|--no-seed] <object> <json> | --suggest <count> [--seed|--no-seed] <object>", 2, samples.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataSamples(&samplesOptions, samples.OtherArgs()[0], samples.OtherArgs()[1])
	})

	rule := data.NewSubCommand("rule", "Add a rule from JSON, or - to read it, or replace the one with its id, checked by the code the app runs: wails3 edit data rule <object> <json>")
	rule.Action(func() error {
		if err := usage("rule <object> <json>", 2, rule.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataRule(rule.OtherArgs()[0], rule.OtherArgs()[1])
	})

	removeRule := data.NewSubCommand("remove-rule", "Take a rule out, by its id: wails3 edit data remove-rule <object> <id>")
	removeRule.Action(func() error {
		if err := usage("remove-rule <object> <id>", 2, removeRule.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataRemoveRule(removeRule.OtherArgs()[0], removeRule.OtherArgs()[1])
	})

	schedule := data.NewSubCommand("schedule", "Add a schedule from JSON, or - to read it, or replace the one with its id, checked by the code the app runs: wails3 edit data schedule <object> <json>")
	schedule.Action(func() error {
		if err := usage("schedule <object> <json>", 2, schedule.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataSchedule(schedule.OtherArgs()[0], schedule.OtherArgs()[1])
	})

	removeSchedule := data.NewSubCommand("remove-schedule", "Take a schedule out, by its id: wails3 edit data remove-schedule <object> <id>")
	removeSchedule.Action(func() error {
		if err := usage("remove-schedule <object> <id>", 2, removeSchedule.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataRemoveSchedule(removeSchedule.OtherArgs()[0], removeSchedule.OtherArgs()[1])
	})

	preview := data.NewSubCommand("preview", "Print the samples with their computed values worked out, as JSON: wails3 edit data preview [--name <name> --expr <expression>] <object>")
	var previewOptions commands.EditDataPreviewOptions
	preview.AddFlags(&previewOptions)
	preview.Action(func() error {
		if err := usage("preview [--name <name> --expr <expression>] <object>", 1, preview.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataPreview(&previewOptions, preview.OtherArgs()[0])
	})

	simulate := data.NewSubCommand("simulate", "Print what a write would do on the samples, through the checks and rules the app runs, as JSON; nothing is written: wails3 edit data simulate [--write create|update|save|delete] [--values <json>|-] [--now <time>] <object>")
	var simulateOptions commands.EditDataSimulateOptions
	simulate.AddFlags(&simulateOptions)
	simulate.Action(func() error {
		if err := usage("simulate [--write create|update|save|delete] [--values <json>|-] [--now <time>] <object>", 1, simulate.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataSimulate(&simulateOptions, simulate.OtherArgs()[0])
	})

	suggest := data.NewSubCommand("suggest", "Print the fields a new object of a name usually has, shaped by the project's other objects, as JSON; nothing is written: wails3 edit data suggest <name>")
	suggest.Action(func() error {
		if err := usage("suggest <name>", 1, suggest.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataSuggest(suggest.OtherArgs()[0])
	})

	hook := data.NewSubCommand("hook", "Add a hook's stub in handwritten Go: wails3 edit data hook <object> <BeforeSave|BeforeDelete>")
	hook.Action(func() error {
		if err := usage("hook <object> <BeforeSave|BeforeDelete>", 2, hook.OtherArgs()); err != nil {
			return err
		}
		return commands.EditDataHook(hook.OtherArgs()[0], hook.OtherArgs()[1])
	})
}
