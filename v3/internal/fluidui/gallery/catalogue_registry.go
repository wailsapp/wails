package gallery

import (
	"slices"
	"strings"
)

type CatalogueFamily string

const (
	CatalogueBorealis  CatalogueFamily = "borealis"
	CatalogueAustralis CatalogueFamily = "australis"
)

type CatalogueSection struct{ ID, Name string }
type CatalogueGroup struct {
	Name     string
	Sections []CatalogueSection
}

// CatalogueExample identifies a runnable component preview or gallery section.
// A section example can demonstrate a composed application/workload as well as
// primitive controls. Family describes styling, not a second behaviour engine.
type CatalogueExample struct {
	Family             CatalogueFamily
	Component, Section string
}
type CatalogueEntry struct {
	ID, Name, Category string
	Examples           []CatalogueExample
}

// CatalogueGroups is the authoritative order of the full Borealis gallery.
func CatalogueGroups() []CatalogueGroup {
	result := slices.Clone(catalogueGroups)
	for i := range result {
		result[i].Sections = slices.Clone(result[i].Sections)
	}
	return result
}

// Catalogue combines the existing public component registry with the native
// gallery's advanced controls and application specimens. It returns owned data.
func Catalogue() []CatalogueEntry {
	result := make([]CatalogueEntry, 0, len(componentCatalog)+48)
	for _, component := range componentCatalog {
		result = append(result, CatalogueEntry{ID: component.ID, Name: component.Name, Category: "Shared controls", Examples: []CatalogueExample{{Family: CatalogueBorealis, Component: component.ID, Section: catalogueSectionFor[component.ID]}, {Family: CatalogueAustralis, Component: component.ID}}})
	}
	for _, component := range []ComponentInfo{{"map", "Map"}, {"pdf", "PDF viewer"}, {"time-picker", "Time picker"}} {
		result = append(result, CatalogueEntry{ID: component.ID, Name: component.Name, Category: "Media and time", Examples: []CatalogueExample{{Family: CatalogueBorealis, Component: component.ID, Section: catalogueSectionFor[component.ID]}, {Family: CatalogueAustralis, Component: component.ID}}})
	}
	for _, group := range catalogueGroups {
		for _, section := range group.Sections {
			index := slices.IndexFunc(result, func(entry CatalogueEntry) bool { return entry.ID == section.ID })
			example := CatalogueExample{Family: CatalogueBorealis, Section: section.ID}
			if index >= 0 {
				result[index].Examples = append(result[index].Examples, example)
			} else {
				result = append(result, CatalogueEntry{ID: section.ID, Name: section.Name, Category: group.Name, Examples: []CatalogueExample{example}})
			}
		}
	}
	return result
}
func SearchCatalogue(query string, family CatalogueFamily) []CatalogueEntry {
	words := strings.Fields(strings.ToLower(query))
	var result []CatalogueEntry
	for _, entry := range Catalogue() {
		if family != "" && !slices.ContainsFunc(entry.Examples, func(example CatalogueExample) bool { return example.Family == family }) {
			continue
		}
		text := strings.ToLower(entry.ID + " " + entry.Name + " " + entry.Category)
		matches := true
		for _, word := range words {
			if !strings.Contains(text, word) {
				matches = false
				break
			}
		}
		if matches {
			result = append(result, entry)
		}
	}
	return result
}
func LookupCatalogue(id string) (CatalogueEntry, bool) {
	for _, entry := range Catalogue() {
		if entry.ID == id {
			return entry, true
		}
	}
	return CatalogueEntry{}, false
}

var catalogueGroups = []CatalogueGroup{
	{"Foundations", []CatalogueSection{{"dash-top", "Dashboard"}, {"curve", "Tone curve"}, {"charts", "Charts"}}},
	{"Controls", []CatalogueSection{
		{"dynamic-controls", "Dynamic controls"},
		{"shell", "App shell"}, {"buttons", "Buttons"}, {"hold-confirm", "Hold to confirm"},
		{"avatars", "Avatar groups"}, {"image-comparison", "Image comparison"}, {"inputs", "Controls"},
		{"tags", "Tag input"}, {"date-time", "Date & time"}, {"colors", "Colour"},
		{"sliders", "Sliders & dials"}, {"menus", "Menus"}, {"icons", "Icons & tools"},
	}},
	{"Data & structure", []CatalogueSection{
		{"grid-layout", "Grid layout"}, {"shared-controls", "Shared controls"}, {"structural-controls", "Combining controls"}, {"projection", "Spatial controls"},
		{"maps", "Map & city search"}, {"inspectors", "Inspectors"}, {"dock-workspace", "Docking"}, {"states", "Panel states"},
		{"tree", "Lists & trees"}, {"graph", "Relationship graph"}, {"workflow", "Workflow builder"}, {"virtual-grid", "Virtual grid"},
		{"editable-grid", "Editable grid"}, {"data-grid", "Data grid"}, {"pixel-grid", "Pixel grid"},
	}},
	{"Documents & dialogue", []CatalogueSection{
		{"pdf", "PDF viewer"}, {"markdown", "Markdown"}, {"rich-text", "Rich text"}, {"unified-patch", "Unified patches"},
		{"dialogs", "Dialogs"}, {"notices", "Notifications"}, {"card-stack", "Card stack"},
		{"type", "Typography"}, {"conversation", "Conversation"},
		{"terminal", "Terminal"}, {"progress", "Progress"},
	}},
}

var catalogueSectionFor = map[string]string{
	"map": "maps", "pdf": "pdf", "time-picker": "date-time",
	"accordion": "states", "alert": "notices", "alert-dialog": "dialogs", "aspect-ratio": "shared-controls",
	"attachment": "conversation", "avatar": "avatars", "badge": "buttons", "breadcrumb": "shell", "bubble": "conversation",
	"button": "buttons", "button-group": "buttons", "calendar": "date-time", "card": "card-stack", "carousel": "image-comparison",
	"chart": "charts", "checkbox": "inputs", "collapsible": "states", "combobox": "inputs", "command": "menus",
	"context-menu": "menus", "data-table": "data-grid", "date-picker": "date-time", "dialog": "dialogs", "direction": "type",
	"drawer": "dialogs", "dropdown-menu": "menus", "empty": "states", "field": "inputs", "form-of": "inputs", "hover-card": "shared-controls",
	"input": "inputs", "input-group": "inputs", "number-input": "inputs", "input-otp": "shared-controls", "item": "shared-controls", "kbd": "shared-controls",
	"label": "type", "list": "tree", "marker": "conversation", "menubar": "menus", "message": "conversation", "message-scroller": "conversation",
	"native-select": "inputs", "navigation-menu": "menus", "pages": "shell", "pagination": "data-grid", "popover": "menus", "progress": "progress", "prompt-input": "conversation",
	"questionnaire": "conversation", "radio-group": "inputs", "resizable": "dock-workspace", "scroll-area": "shared-controls",
	"select": "inputs", "separator": "shared-controls", "sheet": "dialogs", "sidebar": "shell", "skeleton": "progress",
	"slider": "sliders", "spinner": "progress", "status-dot": "conversation", "switch": "inputs", "table": "data-grid", "table-of": "data-grid", "tabs": "dock-workspace",
	"textarea": "inputs", "toast": "notices", "toggle": "buttons", "toggle-group": "buttons", "tool-call": "conversation", "tooltip": "shared-controls", "typography": "type", "work-group": "conversation", "approval-request": "conversation", "plan-card": "conversation", "reasoning": "conversation", "task-list": "conversation",
}
