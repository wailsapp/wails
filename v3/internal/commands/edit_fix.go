package commands

import (
	"errors"
	"path/filepath"
)

// EditFixOptions choose one fix from wails3 edit check --json, by the problem's ID or
// by the node or window it is about.
type EditFixOptions struct {
	View    string `name:"view" description:"The view file to change; defaults to the first view"`
	Fix     string `name:"fix" description:"The fix to apply, such as set-alt, from a problem's fixes"`
	Problem string `name:"problem" description:"The problem's ID, from wails3 edit check --json"`
	Node    string `name:"node" description:"The node the problem is about, when one problem there offers the fix"`
	Window  string `name:"window" description:"The window the problem is about, when one problem there offers the fix"`
	Value   string `name:"value" description:"The words the fix needs, such as what an image shows"`
	All     bool   `name:"all" description:"Apply the fix to every problem of its kind that offers it"`
}

// EditFix applies one of the fixes wails3 edit check offers, writes the view, and
// prints what it did and what is left in the view as JSON.
func EditFix(options *EditFixOptions) error {
	if options.Fix == "" {
		return errors.New("choose a fix with --fix, from a problem's fixes in wails3 edit check --json")
	}
	view, err := selectView(options.View)
	if err != nil {
		return err
	}
	return viewTool(editFixArgs(options, filepath.Base(view))...)
}

// editFixArgs are viewtool's flags for a fix to a view file.
func editFixArgs(options *EditFixOptions, view string) []string {
	args := []string{"-fix", options.Fix, "-view", view, "-dir", viewsDirectory}
	for _, pair := range [][2]string{{"-problem", options.Problem}, {"-node", options.Node}, {"-window", options.Window}, {"-value", options.Value}} {
		if pair[1] != "" {
			args = append(args, pair[0], pair[1])
		}
	}
	if options.All {
		args = append(args, "-all")
	}
	return args
}
