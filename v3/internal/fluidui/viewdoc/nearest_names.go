package viewdoc

import (
	"fmt"
	"slices"

	"github.com/wailsapp/wails/v3/internal/fluidui/hints"
)

// A name that is not one is answered with the names near it, so that an agent that
// guessed date-picker hears date, and need not read the whole catalogue to find it:
// what other toolkits call a thing first, then typos, then names that contain it or
// that it contains.

// componentTypeAliases are the names other toolkits give components, by the type
// that is one here. TestComponentTypeAliasesNameRealTypes keeps each a type, and none
// a type of its own.
var componentTypeAliases = map[string]string{
	"textbox": "input", "textfield": "input", "text-field": "input", "text-input": "input", "textinput": "input",
	"number": "input", "number-input": "input", "entry": "input", "edit": "input",
	"date-picker": "date", "datepicker": "date", "date-input": "date",
	"combo-box": "combobox", "select-box": "select", "picker": "select", "listbox": "select",
	"radio": "radio-group", "radios": "radio-group", "radio-button": "radio-group",
	"img": "image", "picture": "image", "progress-bar": "progress", "progressbar": "progress",
	"loader": "spinner", "loading": "spinner", "modal": "dialog", "popup": "dialog", "drawer": "sheet",
	"navbar": "toolbar", "app-bar": "titlebar", "appbar": "titlebar", "header": "titlebar", "footer": "statusbar",
	"container": "column", "box": "column", "div": "column", "stack": "column", "vstack": "column", "hstack": "row",
	"paragraph": "text", "p": "text", "span": "text", "h1": "heading", "title": "heading",
	"colour-picker": "color-picker", "colorpicker": "color-picker",
	"data-table": "table", "datagrid": "table", "data-grid": "table", "grid-view": "table",
	"listview": "list", "list-view": "list", "tab-bar": "tabs", "tabbar": "tabs",
	"dropdown-menu": "dropdown", "menu": "dropdown", "toast": "toaster", "notification": "toaster", "banner": "alert",
	"file-picker": "dropzone", "file-input": "dropzone", "upload": "dropzone",
	"separator": "divider", "hr": "divider", "chip": "badge", "tag": "badge", "pill": "badge",
	"icon-button": "iconbutton", "metric": "stat", "kpi": "stat", "card-view": "card",
}

// styleAliases are the names other styling systems give style properties.
var styleAliases = map[string]string{
	"bg": "background", "background-colour": "background-color", "colour": "color", "text-color": "color",
	"text-colour": "color", "font-color": "color", "radius": "border-radius", "corner-radius": "border-radius",
	"rounded": "border-radius", "shadow": "box-shadow", "spacing": "gap", "weight": "font-weight",
	"size": "font-size", "align": "align-items", "justify": "justify-content", "grow": "flex-grow",
	"shrink": "flex-shrink", "direction": "flex-direction", "wrap": "flex-wrap", "alpha": "opacity",
}

// nodeKeys a node has beside props, which a view writer often puts in them, each
// with how it is written.
var nodeKeyExamples = map[string]string{
	"tooltip": `"tooltip": "Saves the note"`,
	"hidden":  `"hidden": true`,
	"locked":  `"locked": true`,
	"name":    `"name": "Save button"`,
}

// ComponentTypeHint is the end of a message about a type that is no component: the
// types near it, among the catalogue's and others, or "".
func ComponentTypeHint(name string, others ...string) string {
	return hints.DidYouMeanAny(hints.NearestNames(name, append(ComponentTypes(), others...), componentTypeAliases))
}

// styleHint is the end of a message about a style property there is none of.
func styleHint(key string) string {
	return hints.DidYouMeanAny(hints.NearestNames(key, StyleProperties(), styleAliases))
}

// nodeKeyProblem says that a property is a key of the node, beside its props, when it
// is one and the component has no property of the name.
func nodeKeyProblem(key string, properties []string) (string, bool) {
	example, ok := nodeKeyExamples[key]
	if !ok || slices.Contains(properties, key) {
		return "", false
	}
	return fmt.Sprintf(`unknown property; %s is a key of the node, beside props, not one of its props: {"id": "…", "type": "…", %s, "props": {…}}`, key, example), true
}
