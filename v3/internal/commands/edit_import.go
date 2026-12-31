package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/internal/viewimport"
)

const defaultImportedSkin = "australis"

// EditImportTheme converts a shadcn stylesheet into a theme file.
func EditImportTheme(stylesheet, name string) error {
	if err := requireFluidUI(); err != nil {
		return err
	}
	if err := checkNewName(name); err != nil {
		return err
	}
	css, err := os.ReadFile(stylesheet)
	if err != nil {
		return err
	}
	theme, err := viewimport.ImportTheme(string(css), defaultImportedSkin)
	if err != nil {
		return fmt.Errorf("%s: %w", stylesheet, err)
	}
	if err := newViewFile(filepath.Join(viewsDirectory, "themes", name+".theme.json"), string(theme.File)); err != nil {
		return err
	}
	for _, variable := range theme.Skipped {
		fmt.Printf("Skipped %s, which is not a theme token\n", variable)
	}
	if err := syncViews(); err != nil {
		return err
	}
	fmt.Printf("Set \"theme\": {\"family\": %q} in a view to use it.\n", name)
	return nil
}

// EditImportConstructorOptions selects how wails3 edit import constructor reports.
type EditImportConstructorOptions struct {
	JSON bool `name:"json" description:"Print the files written and what did not come across as JSON"`
}

// EditImportConstructor converts a Constructor project (constructor.json) into view
// files of this project: a view for each of its windows, with its theme and
// assets. It writes nothing over a file that is there already, and it says what
// did not come across, such as the project's tables and rules, which become data
// objects. The toolkit does the converting, as it does for wails3 edit check.
func EditImportConstructor(source string, options *EditImportConstructorOptions) error {
	if err := requireFluidUI(); err != nil {
		return err
	}
	if err := requireProject(); err != nil {
		return err
	}
	folder, err := filepath.Abs(source)
	if err != nil {
		return err
	}
	if _, err := os.Stat(folder); err != nil {
		return fmt.Errorf("no Constructor project at %s: %w", source, err)
	}
	args := []string{"-import-constructor", folder, "-dir", viewsDirectory}
	if options != nil && options.JSON {
		args = append(args, "-json")
	}
	if err := viewTool(args...); err != nil {
		return err
	}
	return syncViewsQuietly()
}

// EditImportShadcn prints the work list for converting a React frontend.
func EditImportShadcn(root string) error {
	DisableFooter = true
	if err := requireFluidUI(); err != nil {
		return err
	}
	report, err := viewimport.ScanFrontend(root)
	if err != nil {
		return err
	}
	data, err := report.JSON()
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}
