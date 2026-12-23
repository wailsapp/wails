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
