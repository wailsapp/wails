package main

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Activate real retained controls without injecting operating-system input.
func expandExample(catalog *gallery.ComponentCatalog) error {
	app := catalog.UI
	switch catalog.Selected() {
	case "tooltip":
		return app.Focus("demo-tooltip")
	case "context-menu":
		return app.OpenContextMenu("demo-context", 300, 220)
	case "hover-card":
		return app.OpenHoverCard("demo-hover")
	case "combobox":
		return app.OpenCombobox("demo-combobox")
	case "date-picker":
		return app.OpenDatePicker("demo-date")
	case "select":
		return app.OpenSelect("demo-select")
	case "native-select":
		return app.OpenSelect("demo-native-select")
	case "dropdown-menu":
		return app.OpenMenu("demo-menu")
	}
	triggers := map[string]string{
		"dialog": "demo-open", "alert-dialog": "demo-open", "sheet": "demo-open", "popover": "demo-open",
		"drawer": "demo-drawer-open", "toast": "demo-toast", "collapsible": "demo-collapse-trigger",
		"menubar": "demo-menubar::file", "navigation-menu": "demo-navigation::getting-started",
	}
	if id := triggers[catalog.Selected()]; id != "" {
		if err := app.Focus(id); err != nil {
			return err
		}
		return app.KeyDownWithModifiers(fluidui.KeyEnter, fluidui.Modifiers{})
	}
	return nil
}
